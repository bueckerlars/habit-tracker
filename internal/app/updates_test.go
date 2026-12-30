package app

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// published is a release list whose latest entry the test decides.
type published struct {
	version string
	offline atomic.Bool
	asked   int
}

func (p *published) Latest(context.Context) (string, error) {
	p.asked++
	if p.offline.Load() {
		return "", errors.New("offline")
	}
	return p.version, nil
}

func TestNewerVersions(t *testing.T) {
	for _, test := range []struct{ running, latest, want string }{
		{"v0.2.0", "v0.3.0", "v0.3.0"},
		{"v0.9.0", "v0.10.0", "v0.10.0"},
		{"v0.2.0", "v0.2.0", ""},
		{"v0.3.0", "v0.2.9", ""},
		{"v0.3.0-rc.1", "v0.3.0", "v0.3.0"},
		{"v0.3.0-rc.1", "v0.2.0", ""},
		{"v0.2.0", "nightly", ""},
		{"v0.2.0", "", ""},
	} {
		u := NewUpdates(test.running)
		u.check(t.Context(), &published{version: test.latest})
		if got := u.Newer(); got != test.want {
			t.Errorf("running %s, latest %q: got %q, want %q", test.running, test.latest, got, test.want)
		}
	}
}

func TestWatchingForUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		u, releases := NewUpdates("v0.2.0"), &published{version: "v0.3.0"}
		go u.Watch(ctx, releases)
		synctest.Wait()
		if u.Newer() != "v0.3.0" {
			t.Error("not checked at the start")
		}
		releases.offline.Store(true)
		time.Sleep(updateInterval)
		synctest.Wait()
		if releases.asked != 2 || u.Newer() != "v0.3.0" {
			t.Errorf("after a failure: asked %d times, newer %q", releases.asked, u.Newer())
		}
		stop()

		dev := &published{version: "v0.3.0"}
		NewUpdates("dev").Watch(t.Context(), dev) // returns at once
		if dev.asked != 0 {
			t.Error("a development build looked for updates")
		}
	})
}
