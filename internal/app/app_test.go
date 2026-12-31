package app_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"habit-tracker/internal/adapter/bcrypt"
	"habit-tracker/internal/adapter/sqlite"
	"habit-tracker/internal/adapter/webauthn"
	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// newApp runs the core with its real adapters; only the clock is under test control.
func newApp(t *testing.T) (*app.App, *time.Time) {
	t.Helper()
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	core, err := app.New(store, bcrypt.Hasher{Cost: 4}, webauthn.Verifier{}, nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return core, &now
}

func register(t *testing.T, core *app.App, name string) app.Actor {
	t.Helper()
	u, err := core.Register(t.Context(), "client", name, "password1", "")
	if err != nil {
		t.Fatal(err)
	}
	return app.Actor{UserID: u.ID, Today: "2026-12-30"}
}

func expect(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error %v, want %v", got, want)
	}
}

func daily(target int) domain.Details {
	return domain.Details{Name: "Run", Emoji: "🏃", Color: "green", Rule: streak.Rule{Kind: "daily", Target: target}}
}

func TestLinksExpire(t *testing.T) {
	core, now := newApp(t)
	admin := register(t, core, "admin")
	expect(t, core.SetRegistrationMode(t.Context(), admin, domain.RegistrationInvite), nil)
	invite, err := core.CreateInvite(t.Context(), admin)
	expect(t, err, nil)
	reset, err := core.CreateReset(t.Context(), admin, admin.UserID)
	expect(t, err, nil)

	*now = now.Add(24 * time.Hour)
	_, err = core.ResetPassword(t.Context(), "client", reset, "password2")
	expect(t, err, domain.ErrBadLink)

	*now = now.Add(6*24*time.Hour - time.Second)
	_, err = core.Register(t.Context(), "client", "bob", "short", invite)
	expect(t, err, domain.ErrPasswordLength) // still valid, and not used up by the failure
	*now = now.Add(time.Second)
	_, err = core.Register(t.Context(), "client", "bob", "password1", invite)
	expect(t, err, domain.ErrBadLink)
}

func TestLoginBlockEnds(t *testing.T) {
	core, now := newApp(t)
	register(t, core, "admin")
	for range 10 {
		_, err := core.Login(t.Context(), "client", "Admin", "wrong")
		expect(t, err, domain.ErrLogin)
	}
	_, err := core.Login(t.Context(), "client", "admin", "password1")
	expect(t, err, domain.ErrTooManyAttempts)
	*now = now.Add(15 * time.Minute)
	_, err = core.Login(t.Context(), "client", "admin", "password1")
	expect(t, err, nil)
}

func TestAdminRightsAreCheckedInTheCore(t *testing.T) {
	core, _ := newApp(t)
	admin := register(t, core, "admin")
	expect(t, core.SetRegistrationMode(t.Context(), admin, domain.RegistrationOpen), nil)
	bob := register(t, core, "bob")

	_, err := core.AdminOverview(t.Context(), bob)
	expect(t, err, domain.ErrForbidden)
	_, err = core.CreateInvite(t.Context(), bob)
	expect(t, err, domain.ErrForbidden)
	_, err = core.CreateReset(t.Context(), bob, admin.UserID)
	expect(t, err, domain.ErrForbidden)
	expect(t, core.DeleteInvite(t.Context(), bob, 1), domain.ErrForbidden)
	expect(t, core.SetAdmin(t.Context(), bob, bob.UserID, true), domain.ErrForbidden)
	expect(t, core.DeleteUser(t.Context(), bob, admin.UserID), domain.ErrForbidden)
	expect(t, core.SetRegistrationMode(t.Context(), bob, domain.RegistrationClosed), domain.ErrForbidden)
}

// Flying west across the date line makes today earlier than the last change.
func TestTravellingWest(t *testing.T) {
	core, _ := newApp(t)
	ahead := register(t, core, "admin")
	behind := ahead
	ahead.Today = "2026-12-31"

	p, err := core.CreateHabit(t.Context(), ahead, daily(1))
	expect(t, err, nil)
	expect(t, core.UpdateHabit(t.Context(), ahead, p.ID, daily(5)), nil)

	p, err = core.Habit(t.Context(), behind, p.ID)
	expect(t, err, nil)
	if !p.Due {
		t.Error("a daily habit must be due even before its first day")
	}

	expect(t, core.UpdateHabit(t.Context(), behind, p.ID, daily(2)), nil)
	p, err = core.SetDay(t.Context(), behind, p.ID, behind.Today, 2, false)
	expect(t, err, nil)
	if p.Rule.Target != 2 || !p.DoneToday || p.Current != 1 {
		t.Errorf("target %d, done %v, streak %d: the latest edit must win", p.Rule.Target, p.DoneToday, p.Current)
	}
}

func TestNewResetLinkReplacesTheOldOne(t *testing.T) {
	core, _ := newApp(t)
	admin := register(t, core, "admin")
	first, err := core.CreateReset(t.Context(), admin, admin.UserID)
	expect(t, err, nil)
	second, err := core.CreateReset(t.Context(), admin, admin.UserID)
	expect(t, err, nil)
	_, err = core.ResetPassword(t.Context(), "client", first, "password2")
	expect(t, err, domain.ErrBadLink)
	_, err = core.ResetPassword(t.Context(), "client", second, "short")
	expect(t, err, domain.ErrPasswordLength) // the link survives a rejected password
	_, err = core.ResetPassword(t.Context(), "client", second, "password2")
	expect(t, err, nil)

	third, err := core.CreateReset(t.Context(), admin, admin.UserID)
	expect(t, err, nil)
	_, err = core.ChangePassword(t.Context(), admin, "password2", "password3")
	expect(t, err, nil)
	_, err = core.ResetPassword(t.Context(), "client", third, "password4")
	expect(t, err, domain.ErrBadLink) // a new password voids open links
}

func TestDeletingUsers(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	own := create(t, core, outsider, "Untouched").ID
	create(t, core, owner, "Gone")
	h, err := core.CreateGroupHabit(t.Context(), owner, id, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	log(t, core, member, h.ID, member.Today)
	_, err = core.CreateGroup(t.Context(), owner, "Alone")
	expect(t, err, nil)

	expect(t, core.DeleteOwnAccount(t.Context(), owner, "wrong"), domain.ErrPassword)
	expect(t, core.DeleteOwnAccount(t.Context(), owner, "password1"), domain.ErrLastAdmin)
	expect(t, core.SetAdmin(t.Context(), owner, outsider.UserID, true), nil)
	expect(t, core.DeleteOwnAccount(t.Context(), owner, "password1"), nil)

	d := detail(t, core, member, id)
	if d.OwnerID != member.UserID || len(d.Habits) != 1 || len(d.Habits[0].Participants) != 1 {
		t.Errorf("the group must live on with its habit: %+v", d)
	}
	_, err = core.Habit(t.Context(), outsider, own)
	expect(t, err, nil)
	_, err = core.Login(t.Context(), "client", "owner", "password1")
	expect(t, err, domain.ErrLogin)

	// The name is free again, but the new account inherits nothing.
	reborn := register(t, core, "owner")
	groups, err := core.Groups(t.Context(), reborn)
	expect(t, err, nil)
	habits, err := core.Habits(t.Context(), reborn, false)
	expect(t, err, nil)
	if reborn.UserID == owner.UserID || len(groups) != 0 || len(habits) != 0 {
		t.Errorf("id %d, groups %v, habits %v", reborn.UserID, groups, habits)
	}
}

// Guesses that arrive together must share one limit.
func TestParallelLoginsShareTheLimit(t *testing.T) {
	core, _ := newApp(t)
	register(t, core, "admin")
	var checked atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if _, err := core.Login(t.Context(), "client", "admin", "wrong"); errors.Is(err, domain.ErrLogin) {
				checked.Add(1)
			}
		})
	}
	wg.Wait()
	if n := checked.Load(); n != 10 {
		t.Errorf("%d passwords were checked, want 10", n)
	}
}

func TestImpossibleUsernamesAreNotRemembered(t *testing.T) {
	core, _ := newApp(t)
	for range 11 { // the limiter would answer ErrTooManyAttempts
		_, err := core.Login(t.Context(), "client", strings.Repeat("x", 60_000), "password1")
		expect(t, err, domain.ErrLogin)
	}
}

func TestStrangersCannotLockSomeoneOut(t *testing.T) {
	core, _ := newApp(t)
	register(t, core, "admin")
	for range 10 {
		_, err := core.Login(t.Context(), "stranger", "admin", "wrong")
		expect(t, err, domain.ErrLogin)
	}
	_, err := core.Login(t.Context(), "stranger", "admin", "password1")
	expect(t, err, domain.ErrTooManyAttempts)
	_, err = core.Login(t.Context(), "owner", "admin", "password1")
	expect(t, err, nil)
}

func TestConfirmingThePasswordIsLimited(t *testing.T) {
	core, now := newApp(t)
	admin := register(t, core, "admin")
	for range 5 {
		_, err := core.ChangePassword(t.Context(), admin, "wrong", "password2")
		expect(t, err, domain.ErrPassword)
		expect(t, core.DeleteOwnAccount(t.Context(), admin, "wrong"), domain.ErrPassword)
	}
	_, err := core.ChangePassword(t.Context(), admin, "password1", "password2")
	expect(t, err, domain.ErrTooManyAttempts)
	_, err = core.Login(t.Context(), "client", "admin", "password1")
	expect(t, err, nil) // whoever stole the session cannot block the login
	*now = now.Add(15 * time.Minute)
	_, err = core.ChangePassword(t.Context(), admin, "password1", "password2")
	expect(t, err, nil)
}

func TestOpenRegistrationIsLimitedPerClient(t *testing.T) {
	core, _ := newApp(t)
	admin := register(t, core, "admin")
	expect(t, core.SetRegistrationMode(t.Context(), admin, domain.RegistrationOpen), nil)
	for i := range 10 {
		register(t, core, fmt.Sprint("user", i))
	}
	_, err := core.Register(t.Context(), "client", "one-more", "password1", "")
	expect(t, err, domain.ErrTooManyAttempts)
	_, err = core.Register(t.Context(), "other", "one-more", "password1", "")
	expect(t, err, nil)
}

// busyHasher uses the app while it hashes, like another visitor would.
type busyHasher struct {
	bcrypt.Hasher
	visit func()
}

func (h *busyHasher) Hash(password string) (string, error) {
	h.visit()
	return h.Hasher.Hash(password)
}

func (h *busyHasher) Matches(hash, password string) bool {
	h.visit()
	return h.Hasher.Matches(hash, password)
}

func newBusyApp(t *testing.T) (*app.App, *busyHasher) {
	t.Helper()
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	expect(t, err, nil)
	t.Cleanup(func() { _ = store.Close() })
	hasher := &busyHasher{Hasher: bcrypt.Hasher{Cost: 4}, visit: func() {}}
	core, err := app.New(store, hasher, webauthn.Verifier{}, nil, time.Now)
	expect(t, err, nil)
	return core, hasher
}

func TestHashingDoesNotBlockOthers(t *testing.T) {
	core, hasher := newBusyApp(t)
	visits := 0
	hasher.visit = func() {
		visits++
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		if _, err := core.RegistrationMode(ctx); err != nil {
			t.Errorf("blocked while hashing: %v", err)
		}
	}
	admin := register(t, core, "admin")
	_, err := core.Login(t.Context(), "client", "admin", "password1")
	expect(t, err, nil)
	_, err = core.ChangePassword(t.Context(), admin, "password1", "password2")
	expect(t, err, nil)
	token, err := core.CreateReset(t.Context(), admin, admin.UserID)
	expect(t, err, nil)
	_, err = core.ResetPassword(t.Context(), "client", token, "password3")
	expect(t, err, nil)
	expect(t, core.DeleteOwnAccount(t.Context(), admin, "password3"), domain.ErrLastAdmin)
	if visits != 6 {
		t.Errorf("%d visits", visits)
	}
}

// Hashing is expensive, so requests that cannot succeed must fail before it.
func TestInvalidLinksCostNothing(t *testing.T) {
	core, hasher := newBusyApp(t)
	admin := register(t, core, "admin")
	expect(t, core.SetRegistrationMode(t.Context(), admin, domain.RegistrationInvite), nil)
	hasher.visit = func() { t.Error("hashed a password for an invalid link") }
	_, err := core.ResetPassword(t.Context(), "client", "guess", "password1")
	expect(t, err, domain.ErrBadLink)
	_, err = core.Register(t.Context(), "client", "bob", "password1", "guess")
	expect(t, err, domain.ErrBadLink)
}

func TestHashingLeavesProcessorsFree(t *testing.T) {
	core, hasher := newBusyApp(t)
	register(t, core, "admin")
	var running, most atomic.Int32
	hasher.visit = func() {
		n := running.Add(1)
		for old := most.Load(); n > old && !most.CompareAndSwap(old, n); old = most.Load() {
		}
		time.Sleep(time.Millisecond)
		running.Add(-1)
	}
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() { _, _ = core.Login(t.Context(), fmt.Sprint(i), "admin", "wrong") })
	}
	wg.Wait()
	if limit := max(1, runtime.GOMAXPROCS(0)/2); int(most.Load()) > limit {
		t.Errorf("%d passwords were hashed at once, want at most %d", most.Load(), limit)
	}
}
