package github

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatest(t *testing.T) {
	status, body := http.StatusOK, `{"tag_name": "v1.2.3", "name": "First"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer server.Close()
	releases := Releases{URL: server.URL}
	if version, err := releases.Latest(t.Context()); version != "v1.2.3" || err != nil {
		t.Errorf("got %q, %v", version, err)
	}
	status, body = http.StatusForbidden, `{"message": "rate limit"}`
	if _, err := releases.Latest(t.Context()); err == nil {
		t.Error("a refusal is no error")
	}
	status, body = http.StatusOK, `<html>`
	if _, err := releases.Latest(t.Context()); err == nil {
		t.Error("broken JSON is no error")
	}
}
