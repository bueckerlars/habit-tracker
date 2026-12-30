// Package web embeds and serves the built frontend.
package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

//go:embed all:dist
var dist embed.FS

type file struct {
	content []byte
	gzipped []byte // empty for formats that are already compressed
	etag    string
}

// files loads and compresses everything once.
var files = sync.OnceValue(func() map[string]file {
	files := map[string]file{}
	root, _ := fs.Sub(dist, "dist")
	_ = fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(root, name)
		sum := sha256.Sum256(content)
		f := file{content: content, etag: hex.EncodeToString(sum[:8])}
		switch path.Ext(name) {
		case ".html", ".js", ".css", ".svg", ".webmanifest":
			var b bytes.Buffer
			z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
			_, _ = z.Write(content) // a buffer never fails
			_ = z.Close()
			f.gzipped = b.Bytes()
		}
		files[name] = f
		return err
	})
	return files
})

// Serve serves built files and falls back to index.html for app routes.
func Serve(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	f, ok := files()[name]
	if !ok && strings.HasPrefix(name, "assets/") {
		http.NotFound(w, r) // part of another version; the service worker must not keep a page in its place
		return
	}
	if !ok {
		name = "index.html"
		if f, ok = files()[name]; !ok {
			http.NotFound(w, r) // the frontend was not built
			return
		}
	}
	h := w.Header()
	if strings.HasPrefix(name, "assets/") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	content, etag := f.content, f.etag
	if f.gzipped != nil {
		h.Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			h.Set("Content-Encoding", "gzip")
			content, etag = f.gzipped, etag+"-gzip"
		}
	}
	h.Set("ETag", `"`+etag+`"`)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(content))
}
