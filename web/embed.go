// Package web embeds and serves the built frontend.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// Serve serves built files and falls back to index.html for app routes.
func Serve(w http.ResponseWriter, r *http.Request) {
	files, _ := fs.Sub(dist, "dist")
	name := strings.TrimPrefix(r.URL.Path, "/")
	if info, err := fs.Stat(files, name); err != nil || info.IsDir() {
		name = "index.html"
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeFileFS(w, r, files, name)
}
