// Package github implements app.Releases.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"habit-tracker/internal/app"
)

const LatestRelease = "https://api.github.com/repos/bueckerlars/habit-tracker/releases/latest"

// Releases reads the latest release from URL.
type Releases struct{ URL string }

var _ app.Releases = Releases{}

func (r Releases) Latest(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, r.URL, http.NoBody)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub answered %s", response.Status)
	}
	var release struct {
		Tag string `json:"tag_name"`
	}
	err = json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release)
	return release.Tag, err
}
