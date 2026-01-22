package server

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var frontendFS embed.FS

// staticHandler returns a handler for serving embedded frontend files
func staticHandler() http.Handler {
	dist, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(dist))
}
