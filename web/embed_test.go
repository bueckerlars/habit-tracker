package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(path string, headers ...string) *http.Response {
	r := httptest.NewRequest("GET", path, nil)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	Serve(w, r)
	return w.Result()
}

func TestServe(t *testing.T) {
	if len(files()) < 3 {
		t.Skip("the frontend is not built")
	}
	plain, _ := io.ReadAll(get("/").Body)
	zipped := get("/habits/1", "Accept-Encoding", "gzip, br") // an app route
	z, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body, err := io.ReadAll(z); err != nil || !bytes.Equal(body, plain) || !strings.Contains(string(body), "<div id=\"app\"") {
		t.Errorf("error %v, body %s", err, body)
	}
	if r := get("/", "Accept-Encoding", "gzip", "If-None-Match", zipped.Header.Get("ETag")); r.StatusCode != http.StatusNotModified {
		t.Errorf("unchanged page: status %d", r.StatusCode)
	}
	if r := get("/assets/old.js"); r.StatusCode != http.StatusNotFound {
		t.Errorf("file of another version: status %d", r.StatusCode)
	}
	for name, f := range files() {
		r := get("/"+name, "Accept-Encoding", "gzip")
		if name == "index.html" || name == ".gitkeep" {
			continue
		}
		if r.StatusCode != 200 || strings.HasPrefix(r.Header.Get("Content-Type"), "text/plain") {
			t.Errorf("%s: status %d, type %s", name, r.StatusCode, r.Header.Get("Content-Type"))
		}
		if (f.gzipped != nil) != (r.Header.Get("Content-Encoding") == "gzip") {
			t.Errorf("%s: encoding %q", name, r.Header.Get("Content-Encoding"))
		}
		if strings.HasPrefix(name, "assets/") != strings.Contains(r.Header.Get("Cache-Control"), "immutable") {
			t.Errorf("%s: cache %q", name, r.Header.Get("Cache-Control"))
		}
	}
}
