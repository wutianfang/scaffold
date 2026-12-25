// Package web embeds the Vite build. Run pnpm --dir web build before go build.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/wutianfang/scaffold/internal/httpgzip"
)

//go:embed dist
var assets embed.FS

type asset struct {
	raw, compressed []byte
	etag, mediaType string
}

func loadAsset(name string) (asset, error) {
	data, err := assets.ReadFile(name)
	if err != nil {
		return asset{}, err
	}
	ext := path.Ext(name)
	a := asset{raw: data, mediaType: mime.TypeByExtension(ext), etag: fmt.Sprintf(`W/"%x"`, sha256.Sum256(data))}
	switch ext {
	case ".js", ".css", ".html", ".svg":
		a.compressed = httpgzip.Compress(data)
	}
	return a, nil
}

func Handler() http.Handler {
	// Build both representations once, not on every phone launch.
	files := map[string]asset{}
	err := fs.WalkDir(assets, "dist", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		a, err := loadAsset(name)
		if err != nil {
			return err
		}
		files[strings.TrimPrefix(name, "dist")] = a
		return nil
	})
	if err != nil {
		panic(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Path
		if name == "/" {
			name = "/index.html"
		}
		a, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		switch {
		case strings.HasPrefix(name, "/assets/"):
			// Vite includes a content hash in the filenames in this directory.
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		case name == "/index.html" || name == "/site.webmanifest":
			h.Set("Cache-Control", "no-cache")
		default:
			h.Set("Cache-Control", "public, max-age=86400")
		}
		h.Set("ETag", a.etag)
		if a.mediaType != "" {
			h.Set("Content-Type", a.mediaType)
		}
		data := a.raw
		if a.compressed != nil {
			h.Set("Vary", "Accept-Encoding")
			if httpgzip.Accepts(r) {
				data = a.compressed
				h.Set("Content-Encoding", "gzip")
			}
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	})
}
