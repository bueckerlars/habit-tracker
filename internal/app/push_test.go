package app_test

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"habit-tracker/internal/adapter/bcrypt"
	"habit-tracker/internal/adapter/sqlite"
	"habit-tracker/internal/adapter/webauthn"
	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

// fakePush notes what is sent as "endpoint names".
type fakePush struct {
	mu   sync.Mutex
	sent []string
	gone bool
}

func (*fakePush) Key() string { return "key" }

func (f *fakePush) Send(_ context.Context, s domain.Subscription, payload []byte) error {
	var m struct {
		Names  []string
		More   int
		Locale string
	}
	if err := json.Unmarshal(payload, &m); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone {
		return domain.ErrNotFound
	}
	text := strings.TrimPrefix(s.Endpoint, "https://push.example/") + " " + strings.Join(m.Names, ",")
	if m.More > 0 {
		text += fmt.Sprint("+", m.More)
	}
	f.sent = append(f.sent, text)
	return nil
}

// pushTest must be used in a synctest bubble, which can wait for notifications.
type pushTest struct {
	*testing.T
	*app.App
	push *fakePush
	now  *time.Time
}

func newPushTest(t *testing.T) pushTest {
	t.Helper()
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	expect(t, err, nil)
	t.Cleanup(func() { _ = store.Close() })
	push, now := &fakePush{}, time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	core, err := app.New(store, bcrypt.Hasher{Cost: 4}, webauthn.Verifier{}, push, func() time.Time { return now })
	expect(t, err, nil)
	return pushTest{t, core, push, &now}
}

func subscription(name string) domain.Subscription {
	key, _ := ecdh.P256().GenerateKey(rand.Reader)
	return domain.Subscription{Endpoint: "https://push.example/" + name, PublicKey: key.PublicKey().Bytes(), Auth: make([]byte, 16), Locale: "de"}
}

// device logs someone in and switches push on; an empty zone leaves theirs alone.
func (t pushTest) device(actor app.Actor, name string, version int, zone string) app.Session {
	t.Helper()
	s := app.Session{ID: name, UserID: actor.UserID, TokenVersion: version, ExpiresAt: t.now.AddDate(1, 0, 0), TimeZone: zone}
	_, err := t.Authenticate(t.Context(), s)
	expect(t.T, err, nil)
	expect(t.T, t.Subscribe(t.Context(), s, subscription(name)), nil)
	return s
}

// at moves the clock and returns what is sent then.
func (t pushTest) at(now string) []string {
	t.Helper()
	var err error
	*t.now, err = time.Parse("2006-01-02 15:04", now)
	expect(t.T, err, nil)
	expect(t.T, t.SendReminders(t.Context()), nil)
	synctest.Wait()
	sent := t.push.sent
	t.push.sent = nil
	slices.Sort(sent)
	return sent
}

func (t pushTest) want(now string, want ...string) {
	t.Helper()
	if got := t.at(now); !slices.Equal(got, want) {
		t.Errorf("%s: sent %q, want %q", now, got, want)
	}
}

func TestReminders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPushTest(t)
		lars := register(t, p.App, "lars")
		p.device(lars, "phone", 1, "Europe/Berlin") // an hour ahead
		p.device(lars, "laptop", 1, "")
		remind := func(name, at string) string {
			t.Helper()
			id := create(t, p.App, lars, name).ID
			expect(t, p.SetReminder(t.Context(), lars, id, at), nil)
			return id
		}
		run, read := remind("Run", "20:00"), remind("Read", "20:00")
		remind("Early", "08:00") // too late for today
		done, old := remind("Done", "20:00"), remind("Old", "20:00")
		log(t, p.App, lars, done, lars.Today)
		expect(t, p.ArchiveHabit(t.Context(), lars, old), nil)
		paused := remind("Paused", "20:00")
		expect(t, p.AddBreak(t.Context(), lars, paused, lars.Today, "2027-01-31"), nil)

		p.want("2026-12-30 18:59")
		p.want("2026-12-30 19:00", "laptop Run,Read", "phone Run,Read")
		p.want("2026-12-30 19:01")

		p.want("2026-12-31 07:00", "laptop Early", "phone Early")
		p.want("2026-12-31 20:01") // the server was off for more than an hour
		p.want("2027-01-01 20:00", "laptop Run,Read,Done", "phone Run,Read,Done")

		// A new time counts on the same day, but only if it is still to come.
		expect(t, p.SetReminder(t.Context(), lars, run, "21:30"), nil)
		expect(t, p.SetReminder(t.Context(), lars, read, "20:30"), nil)
		p.want("2027-01-01 20:30", "laptop Run", "phone Run")
		expect(t, p.SetReminder(t.Context(), lars, run, ""), nil)

		p.want("2027-01-02 19:30", "laptop Read,Done", "phone Read,Done")

		// Flying west: the same evening comes a second time.
		_, err := p.Authenticate(t.Context(), app.Session{ID: "phone", UserID: lars.UserID, TokenVersion: 1, ExpiresAt: p.now.AddDate(1, 0, 0), TimeZone: "America/New_York"})
		expect(t, err, nil)
		p.want("2027-01-03 01:00")
		p.want("2027-01-04 01:00", "laptop Done", "phone Done")
		p.want("2027-01-04 01:30", "laptop Read", "phone Read")
	})
}

func TestRemindersWhenClocksChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPushTest(t)
		lars := register(t, p.App, "lars")
		phone := p.device(lars, "phone", 1, "Europe/Berlin")
		expect(t, p.SetReminder(t.Context(), lars, create(t, p.App, lars, "Run").ID, "02:30"), nil)
		p.want("2027-03-28 00:59")
		p.want("2027-03-28 01:00", "phone Run") // 3 o'clock right after 1:59
		p.want("2027-03-28 01:01")
		p.want("2027-10-31 00:30", "phone Run")
		p.want("2027-10-31 01:30") // 2:30 for the second time

		// Shortly after midnight, yesterday's reminders are out of date.
		late := create(t, p.App, lars, "Late").ID
		expect(t, p.SetReminder(t.Context(), lars, late, "23:50"), nil)
		p.want("2027-11-01 23:10")

		// Nonsense from the browser changes nothing.
		for _, zone := range []string{"", "Local", "Nowhere/Town", "../../etc/passwd"} {
			phone.TimeZone = zone
			_, err := p.Authenticate(t.Context(), phone)
			expect(t, err, nil)
			if u, _ := p.Authenticate(t.Context(), phone); u.TimeZone != "Europe/Berlin" {
				t.Errorf("%q changed the time zone to %q", zone, u.TimeZone)
			}
		}
	})
}

func TestLoggingOutEndsPush(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPushTest(t)
		lars := register(t, p.App, "lars")
		expect(t, p.SetRegistrationMode(t.Context(), lars, domain.RegistrationOpen), nil)
		anna := register(t, p.App, "anna")
		for _, a := range []app.Actor{lars, anna} {
			for i := range 7 {
				expect(t, p.SetReminder(t.Context(), a, create(t, p.App, a, fmt.Sprint(i)).ID, "18:00"), nil)
			}
		}
		const names = " 0,1,2,3,4+2"
		p.device(anna, "anna", 1, "")
		day := *p.now
		check := func(want ...string) {
			t.Helper()
			day = day.AddDate(0, 0, 1)
			for i := range want {
				want[i] += names
			}
			p.want(day.Format("2006-01-02")+" 18:00", want...)
		}
		first, second := p.device(lars, "first", 1, ""), p.device(lars, "second", 1, "")
		check("anna", "first", "second")

		expect(t, p.Logout(t.Context(), first), nil)
		expect(t, p.Subscribe(t.Context(), first, subscription("first")), domain.ErrLoginRequired)
		check("anna", "second")

		third := p.device(lars, "third", 1, "")
		devices, err := p.Devices(t.Context(), third)
		expect(t, err, nil)
		expect(t, p.LogoutDevice(t.Context(), third, devices[1].ID), nil)
		check("anna", "third")

		_, err = p.LogoutOthers(t.Context(), third)
		expect(t, err, nil)
		check("anna")

		p.device(lars, "fourth", 2, "")
		_, err = p.ChangePassword(t.Context(), lars, "password1", "password2")
		expect(t, err, nil)
		check("anna")

		// The next one on the same browser takes it over, and each session has one browser.
		browser := p.device(lars, "browser", 3, "")
		expect(t, p.Subscribe(t.Context(), browser, subscription("anna")), nil)
		check("anna")
		expect(t, p.Subscribe(t.Context(), browser, subscription("renewed")), nil)
		check("renewed")
		expect(t, p.Unsubscribe(t.Context(), second), nil) // not theirs
		check("renewed")

		p.push.gone = true
		check()
		p.push.gone = false
		check()
		expect(t, p.TestPush(t.Context(), browser), domain.ErrPush)

		for i := range domain.MaxSubscriptions + 1 {
			p.device(lars, fmt.Sprint(i), 3, "")
		}
		day = day.AddDate(0, 0, 1)
		if n := len(p.at(day.Format("2006-01-02") + " 18:00")); n != domain.MaxSubscriptions {
			t.Errorf("%d devices, want %d", n, domain.MaxSubscriptions)
		}
		*p.now = p.now.AddDate(2, 0, 0) // all sessions have expired
		day = *p.now
		check()
	})
}

func TestSubscriptionsAreChecked(t *testing.T) {
	p := newPushTest(t)
	lars := register(t, p.App, "lars")
	phone := p.device(lars, "phone", 1, "")
	for name, change := range map[string]func(*domain.Subscription){
		"no HTTPS":  func(s *domain.Subscription) { s.Endpoint = "http://push.example/1" },
		"no host":   func(s *domain.Subscription) { s.Endpoint = "https:///1" },
		"password":  func(s *domain.Subscription) { s.Endpoint = "https://a:b@push.example/1" },
		"long":      func(s *domain.Subscription) { s.Endpoint += strings.Repeat("a", 2048) },
		"short key": func(s *domain.Subscription) { s.PublicKey = s.PublicKey[:64] },
		"no point":  func(s *domain.Subscription) { s.PublicKey[64]++ },
		"auth":      func(s *domain.Subscription) { s.Auth = nil },
		"locale":    func(s *domain.Subscription) { s.Locale = strings.Repeat("a", 36) },
	} {
		s := subscription("1")
		change(&s)
		if err := p.Subscribe(t.Context(), phone, s); err != domain.ErrInvalid { //nolint:errorlint // exactly this one
			t.Errorf("%s: error %v", name, err)
		}
	}
}

func TestRemindersInGroups(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	expect(t, core.SetReminder(t.Context(), outsider, h.ID, "20:00"), domain.ErrNotFound)
	expect(t, core.SetReminder(t.Context(), member, h.ID, "20:00"), domain.ErrForbidden) // has not joined
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	for _, at := range []string{"7:05", "24:00", "20:00:00", "soon"} {
		expect(t, core.SetReminder(t.Context(), member, h.ID, at), domain.ErrInvalid)
	}
	expect(t, core.SetReminder(t.Context(), member, h.ID, "20:00"), nil)
	expect(t, core.SetReminder(t.Context(), owner, h.ID, "07:05"), nil)
	expect(t, core.ReorderHabits(t.Context(), member, []string{h.ID}), nil) // replaces the participant
	for actor, want := range map[app.Actor]string{member: "20:00", owner: "07:05"} {
		d := detail(t, core, actor, group).Habits[0]
		if d.Reminder != want {
			t.Errorf("reminder %q, want %q", d.Reminder, want)
		}
		for _, p := range d.Participants {
			if p.Habit.Reminder != want { // always that of whoever looks
				t.Errorf("shows %q for %s", p.Habit.Reminder, p.User.Username)
			}
		}
	}

	log(t, core, member, h.ID, member.Today)
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	if kept := archived(t, core, member)[0]; kept.Reminder != "20:00" {
		t.Errorf("reminder %q did not follow its owner", kept.Reminder)
	}
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	if p, err := core.Habit(t.Context(), member, h.ID); err != nil || p.Reminder != "" {
		t.Errorf("reminder %q after joining again, error %v", p.Reminder, err)
	}
}
