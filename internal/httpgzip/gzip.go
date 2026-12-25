// Package httpgzip shares encoding negotiation between embedded assets and JSON.
package httpgzip

import (
	"bytes"
	"compress/gzip"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

const MinSize = 1024

// Accepts gives an explicit gzip preference priority over the wildcard.
func Accepts(r *http.Request) bool {
	wildcard := false
	for _, line := range r.Header.Values("Accept-Encoding") {
		for coding := range strings.SplitSeq(line, ",") {
			encoding, params, err := mime.ParseMediaType(coding)
			if encoding != "gzip" && encoding != "*" {
				continue
			}
			allowed := err == nil
			if q, ok := params["q"]; ok {
				weight, err := strconv.ParseFloat(q, 64)
				allowed = allowed && err == nil && weight > 0 && weight <= 1
			}
			if encoding == "gzip" {
				return allowed
			}
			wildcard = allowed
		}
	}
	return wildcard
}

var writers = sync.Pool{New: func() any { return gzip.NewWriter(io.Discard) }}

// Compress returns nil when the original representation is preferable.
func Compress(data []byte) []byte {
	if len(data) < MinSize {
		return nil
	}
	var b bytes.Buffer
	z := writers.Get().(*gzip.Writer)
	z.Reset(&b)
	_, err := z.Write(data)
	closeErr := z.Close()
	z.Reset(io.Discard)
	writers.Put(z)
	if err != nil || closeErr != nil || b.Len() >= len(data) {
		return nil
	}
	return b.Bytes()
}
