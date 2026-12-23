// Command server serves the personal assistant UI and API from one origin.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wutianfang/scaffold/internal/database"
	"github.com/wutianfang/scaffold/internal/httpapi"
	"github.com/wutianfang/scaffold/web"
)

type config struct{ db, httpAddr, httpsAddr, cert, key string }

func main() {
	var cfg config
	flag.StringVar(&cfg.db, "db", "data/scaffold.db", "SQLite 数据库路径")
	flag.StringVar(&cfg.httpAddr, "http", "127.0.0.1:8080", "HTTP 监听地址，空值关闭")
	flag.StringVar(&cfg.httpsAddr, "https", "", "HTTPS 监听地址，空值关闭")
	flag.StringVar(&cfg.cert, "cert", "", "HTTPS 证书链路径")
	flag.StringVar(&cfg.key, "key", "", "HTTPS 私钥路径")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		slog.Error("服务启动或运行失败", "error", err)
		os.Exit(1)
	}
}

func handler(api http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/mcp", api)
	mux.Handle("/", web.Handler())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
		mux.ServeHTTP(w, r)
	})
}

func run(ctx context.Context, cfg config) error {
	if cfg.httpAddr == "" && cfg.httpsAddr == "" {
		return errors.New("请配置至少一个监听地址")
	}
	if cfg.httpsAddr == "" && (cfg.cert != "" || cfg.key != "") {
		return errors.New("使用证书时须指定 -https")
	}
	var certificate tls.Certificate
	if cfg.httpsAddr != "" {
		var err error
		certificate, err = tls.LoadX509KeyPair(cfg.cert, cfg.key)
		if err != nil {
			return fmt.Errorf("加载 TLS 证书失败: %w", err)
		}
	}
	// Bind all configured addresses before serving on any of them.
	listeners := make(map[string]net.Listener)
	for scheme, addr := range map[string]string{"http": cfg.httpAddr, "https": cfg.httpsAddr} {
		if addr == "" {
			continue
		}
		l, err := net.Listen("tcp", addr)
		if err != nil {
			return err
		}
		defer l.Close()
		listeners[scheme] = l
	}
	db, err := database.Open(cfg.db)
	if err != nil {
		return err
	}
	defer db.Close()
	srv := &http.Server{
		Handler:           handler(httpapi.New(db)),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 90 * time.Second,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12},
	}
	failures := make(chan error, len(listeners))
	for scheme, l := range listeners {
		slog.Info("个人助理已启动", "url", scheme+"://"+l.Addr().String())
		go func() {
			if scheme == "https" {
				failures <- srv.ServeTLS(l, "", "")
			} else {
				failures <- srv.Serve(l)
			}
		}()
	}
	select {
	case <-ctx.Done():
	case err = <-failures:
	}
	timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if stopErr := srv.Shutdown(timeout); stopErr != nil {
		return stopErr
	}
	return err
}
