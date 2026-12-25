package httpapi

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSONCompression(t *testing.T) {
	// Two quotes and the encoder's trailing newline count toward the threshold.
	get := func(size int, encodings ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/items", nil)
		for _, enc := range encodings {
			r.Header.Add("Accept-Encoding", enc)
		}
		w := httptest.NewRecorder()
		serve(func(*http.Request) (any, error) {
			return strings.Repeat("x", size-3), nil
		})(w, r)
		return w
	}
	raw := get(1024)
	if raw.Body.Len() != 1024 || raw.Header().Get("Content-Encoding") != "" || raw.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatal(raw.Header(), raw.Body.Len())
	}
	for _, enc := range []string{"br", "gzip;q=0, *", "xgzip", "gzip;q=bad"} {
		if w := get(1024, enc); w.Header().Get("Content-Encoding") != "" || !bytes.Equal(raw.Body.Bytes(), w.Body.Bytes()) {
			t.Errorf("unexpected compression for %q", enc)
		}
	}
	if w := get(1023, "gzip"); w.Body.Len() != 1023 || w.Header().Get("Content-Encoding") != "" {
		t.Fatal(w.Header())
	}
	for _, enc := range []string{"gzip", "GZip;q=0.7", "*"} {
		w := get(1024, "br", enc)
		h := w.Result().Header
		if w.Code != 200 || h.Get("Content-Encoding") != "gzip" || h.Get("Vary") != "Accept-Encoding" || h.Get("Cache-Control") != "no-store" || h.Get("Content-Type") != "application/json; charset=utf-8" {
			t.Fatal(enc, h)
		}
		z, err := gzip.NewReader(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(z)
		z.Close()
		if err != nil || !bytes.Equal(got, raw.Body.Bytes()) {
			t.Fatal("JSON changed", err)
		}
	}
}
