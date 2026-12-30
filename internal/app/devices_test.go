package app_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

// listed returns the session ids of all devices.
func listed(t *testing.T, core *app.App, s app.Session) (ids []string) {
	t.Helper()
	devices, err := core.Devices(t.Context(), s)
	expect(t, err, nil)
	for _, d := range devices {
		ids = append(ids, d.SessionID)
	}
	return
}

func TestDevicesOfOldSessions(t *testing.T) {
	core, now := newApp(t)
	admin := register(t, core, "admin")
	// a valid token that no row belongs to, as before the update
	old := app.Session{ID: "old", UserID: admin.UserID, TokenVersion: 1, ExpiresAt: now.Add(3 * time.Hour), UserAgent: strings.Repeat("ä", 1000)}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := core.Authenticate(t.Context(), old); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	devices, err := core.Devices(t.Context(), old)
	expect(t, err, nil)
	if len(devices) != 1 || len(devices[0].UserAgent) != 300 {
		t.Fatalf("got %+v", devices)
	}

	used := func() int64 {
		devices, err := core.Devices(t.Context(), old)
		expect(t, err, nil)
		return devices[0].LastUsed
	}
	first := used()
	for _, step := range []struct {
		wait time.Duration
		want int64
	}{{59 * time.Minute, first}, {time.Minute, first + 3600}} {
		*now = now.Add(step.wait)
		_, err := core.Authenticate(t.Context(), old)
		expect(t, err, nil)
		if used() != step.want {
			t.Errorf("last used %d, want %d", used(), step.want)
		}
	}

	expect(t, core.Logout(t.Context(), old), nil)
	*now = now.Add(time.Hour) // when an active session would be noted again
	_, err = core.Authenticate(t.Context(), old)
	expect(t, err, domain.ErrLoginRequired)
	expect(t, core.SaveSession(t.Context(), old), domain.ErrLoginRequired)
	if ids := listed(t, core, old); len(ids) != 0 {
		t.Errorf("listed after the logout: %v", ids)
	}
}

func TestLoggingOutDevices(t *testing.T) {
	core, now := newApp(t)
	admin := register(t, core, "admin")
	expect(t, core.SetRegistrationMode(t.Context(), admin, domain.RegistrationOpen), nil)
	bob := register(t, core, "bob")
	start := func(actor app.Actor, id string, version int, lifetime time.Duration) app.Session {
		t.Helper()
		s := app.Session{ID: id, UserID: actor.UserID, TokenVersion: version, ExpiresAt: now.Add(lifetime)}
		expect(t, core.SaveSession(t.Context(), s), nil)
		return s
	}
	laptop := start(admin, "laptop", 1, 24*time.Hour)
	phone := start(admin, "phone", 1, 24*time.Hour)
	start(admin, "short", 1, time.Minute)
	stranger := start(bob, "stranger", 1, 24*time.Hour)

	*now = now.Add(time.Minute)
	devices, err := core.Devices(t.Context(), laptop)
	expect(t, err, nil)
	if ids := listed(t, core, laptop); !slices.Equal(ids, []string{"laptop", "phone"}) {
		t.Fatalf("listed %v", ids)
	}
	expect(t, core.LogoutDevice(t.Context(), stranger, devices[1].ID), domain.ErrNotFound)
	_, err = core.Authenticate(t.Context(), phone)
	expect(t, err, nil)
	expect(t, core.LogoutDevice(t.Context(), laptop, devices[1].ID), nil)
	_, err = core.Authenticate(t.Context(), phone)
	expect(t, err, domain.ErrLoginRequired)
	expect(t, core.LogoutDevice(t.Context(), laptop, devices[1].ID), domain.ErrNotFound)
	_, err = core.LogoutOthers(t.Context(), phone)
	expect(t, err, domain.ErrLoginRequired)

	// This one is still not listed, but must not survive either.
	unlisted := app.Session{ID: "unlisted", UserID: admin.UserID, TokenVersion: 1, ExpiresAt: now.Add(time.Hour)}
	u, err := core.LogoutOthers(t.Context(), laptop)
	expect(t, err, nil)
	_, err = core.Authenticate(t.Context(), unlisted)
	expect(t, err, domain.ErrLoginRequired)
	next := start(admin, "next", u.TokenVersion, 24*time.Hour)
	if ids := listed(t, core, next); !slices.Equal(ids, []string{"next"}) {
		t.Errorf("listed %v", ids)
	}

	u, err = core.ChangePassword(t.Context(), admin, "password1", "password2")
	expect(t, err, nil)
	expect(t, core.SaveSession(t.Context(), next), domain.ErrLoginRequired) // a login that the change overtook
	if ids := listed(t, core, next); len(ids) != 0 {
		t.Errorf("listed after a new password: %v", ids)
	}
	if ids := listed(t, core, stranger); !slices.Equal(ids, []string{"stranger"}) {
		t.Errorf("someone else has %v", ids)
	}

	// Scripts that always log in again push devices off the list, but not out.
	first := start(admin, "first", u.TokenVersion, 24*time.Hour)
	for i := range domain.MaxDevices {
		start(admin, fmt.Sprint("script", i), u.TokenVersion, 24*time.Hour)
	}
	if ids := listed(t, core, first); len(ids) != domain.MaxDevices {
		t.Errorf("%d listed", len(ids))
	}
	_, err = core.Authenticate(t.Context(), first)
	expect(t, err, nil)
	if ids := listed(t, core, first); len(ids) != domain.MaxDevices || ids[0] != "first" {
		t.Errorf("%d listed, first is %s", len(ids), ids[0])
	}
}

func TestOnlySomeSessionsAreListed(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	sessions := make([]app.Session, domain.MaxDevices+5)
	for i := range sessions {
		sessions[i] = app.Session{ID: fmt.Sprint(i), UserID: actor.UserID, TokenVersion: 1, ExpiresAt: time.Date(2027, 1, 30, 0, 0, 0, 0, time.UTC)}
		expect(t, core.SaveSession(t.Context(), sessions[i]), nil)
	}
	devices, err := core.Devices(t.Context(), sessions[0])
	expect(t, err, nil)
	if len(devices) != domain.MaxDevices || devices[0].SessionID != "0" {
		t.Errorf("%d devices, first %+v", len(devices), devices[0])
	}
}
