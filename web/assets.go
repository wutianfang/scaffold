// Package web embeds the Vite build. Run pnpm --dir web build before go build.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist
var assets embed.FS

func Handler() http.Handler {
	public, err := fs.Sub(assets, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServerFS(public)
}
