// Package web embeds the Vite build. Run pnpm --dir web build before go build.
package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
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
	if ext == ".js" || ext == ".css" || ext == ".html" {
		var b bytes.Buffer
		z := gzip.NewWriter(&b)
		if _, err = z.Write(data); err != nil {
			return asset{}, err
		}
		if err = z.Close(); err != nil {
			return asset{}, err
		}
		a.compressed = b.Bytes()
	}
	return a, nil
}

func acceptsGzip(header string) bool {
	for _, coding := range strings.Split(header, ",") {
		encoding, params, err := mime.ParseMediaType(coding)
		if err != nil || encoding != "gzip" {
			continue
		}
		if q, ok := params["q"]; ok {
			weight, err := strconv.ParseFloat(q, 64)
			return err == nil && weight > 0 && weight <= 1
		}
		return true
	}
	return false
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
			if acceptsGzip(r.Header.Get("Accept-Encoding")) {
				data = a.compressed
				h.Set("Content-Encoding", "gzip")
			}
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	})
}
