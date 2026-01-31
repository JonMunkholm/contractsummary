package server

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed all:dist
var frontendFS embed.FS

// staticHandler returns a handler for serving embedded frontend files
func staticHandler() http.Handler {
	dist, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		// Log error and return a handler that serves a fallback message
		log.Printf("Warning: Could not load embedded frontend: %v", err)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`<!DOCTYPE html>
<html>
<head><title>ContractSummary</title></head>
<body>
<h1>Frontend Not Available</h1>
<p>The embedded frontend assets could not be loaded. Please rebuild the application.</p>
</body>
</html>`))
		})
	}
	return http.FileServer(http.FS(dist))
}
