package app

import (
	"context"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const updateInterval = 12 * time.Hour

// Updates knows the running version and whether a newer one was released.
type Updates struct {
	version string
	newer   atomic.Value // string
}

func NewUpdates(version string) *Updates { return &Updates{version: version} }

func (u *Updates) Version() string { return u.version }

// Newer returns the latest release if it is newer than the running version, or "".
func (u *Updates) Newer() string {
	newer, _ := u.newer.Load().(string)
	return newer
}

// Watch looks for new releases until ctx ends. Development builds have nothing to compare.
func (u *Updates) Watch(ctx context.Context, releases Releases) {
	if parseVersion(u.version) == nil {
		return
	}
	ticker := time.NewTicker(updateInterval)
	defer ticker.Stop()
	for {
		u.check(ctx, releases)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (u *Updates) check(ctx context.Context, releases Releases) {
	latest, err := releases.Latest(ctx)
	if err != nil {
		slog.Info("cannot look for a new version", "error", err)
		return
	}
	if slices.Compare(parseVersion(latest), parseVersion(u.version)) <= 0 {
		latest = ""
	}
	u.newer.Store(latest)
}

// parseVersion turns v1.2.3 into comparable numbers, with pre-releases like
// v1.2.3-rc.1 before the release itself. It returns nil for anything else.
// shortcut: all pre-releases of a version count as equal, compare their names once there are updates between them
func parseVersion(s string) []int {
	s, ok := strings.CutPrefix(s, "v")
	core, _, pre := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if !ok || len(parts) != 3 {
		return nil
	}
	var numbers []int
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil
		}
		numbers = append(numbers, n)
	}
	if pre {
		return append(numbers, 0)
	}
	return append(numbers, 1)
}
