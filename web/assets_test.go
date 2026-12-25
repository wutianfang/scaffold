package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLaunchCache(t *testing.T) {
	h := Handler()
	get := func(path, encoding, tag string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept-Encoding", encoding)
		if tag != "" {
			r.Header.Set("If-None-Match", tag)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	paths, err := fs.Glob(assets, "dist/assets/index-*.js")
	if err != nil || len(paths) != 1 {
		t.Fatal(paths, err)
	}
	for _, path := range []string{"/", strings.TrimPrefix(paths[0], "dist")} {
		raw := get(path, "gzip;q=0, br", "")
		enc := get(path, "br, gzip;q=0.8", "")
		tag := raw.Header().Get("ETag")
		if raw.Code != 200 || tag == "" || raw.Header().Get("Content-Encoding") != "" || enc.Header().Get("Content-Encoding") != "gzip" || enc.Header().Get("Vary") != "Accept-Encoding" {
			t.Fatal(path, raw.Header(), enc.Header())
		}
		if path == "/" {
			if raw.Header().Get("Cache-Control") != "no-cache" {
				t.Fatal(raw.Header())
			}
		} else if !strings.Contains(raw.Header().Get("Cache-Control"), "immutable") {
			t.Fatal(raw.Header())
		}
		z, err := gzip.NewReader(enc.Body)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(z)
		z.Close()
		if err != nil || !bytes.Equal(body, raw.Body.Bytes()) {
			t.Fatal(path, err)
		}
		if cached := get(path, "gzip", tag); cached.Code != 304 || cached.Body.Len() != 0 {
			t.Fatal(path, cached.Code)
		}
		if changed := get(path, "", `"previous"`); changed.Code != 200 {
			t.Fatal(path, changed.Code)
		}
	}
	if missing := get("/assets/unknown.js", "gzip", ""); missing.Code != 404 || missing.Header().Get("Cache-Control") != "" {
		t.Fatal(missing.Header())
	}
}

func TestUncompressedAssets(t *testing.T) {
	h := Handler()
	for _, path := range []string{"/logo.svg", "/icon-512.png"} {
		file, err := assets.ReadFile("dist" + path)
		if err != nil {
			t.Fatal(err)
		}
		if path == "/logo.svg" && len(file) >= 1024 {
			continue
		} // A larger future logo can use gzip.
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("Content-Encoding") != "" || !bytes.Equal(file, w.Body.Bytes()) {
			t.Fatal(path, w.Header())
		}
	}
}
