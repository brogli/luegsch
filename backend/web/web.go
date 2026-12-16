// Package web serves the built frontend, embedded into the binary.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var dist embed.FS

// Handler serves the frontend, or a hint if it was not built into the binary.
func Handler() http.Handler {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // dist is embedded at compile time
	}
	if _, err := fs.Stat(files, "index.html"); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "frontend not built: build frontend/ into backend/web/dist, then rebuild", http.StatusServiceUnavailable)
		})
	}
	return http.FileServerFS(files)
}
