package app_test

import (
	"path/filepath"
	"testing"
	"time"

	"habit-tracker/internal/adapter/bcrypt"
	"habit-tracker/internal/adapter/sqlite"
	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func review(t *testing.T, core *app.App, actor app.Actor, year int) app.Review {
	t.Helper()
	r, err := core.Review(t.Context(), actor, year)
	expect(t, err, nil)
	return r
}

// daysFrom returns n days in a row.
func daysFrom(first string, n int) (days []string) {
	for i := range n {
		days = append(days, streak.AddDays(first, i))
	}
	return
}

func TestReview(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	started := on(actor, "2025-12-22")
	run := create(t, core, started, "Run").ID
	read := create(t, core, started, "Read").ID
	log(t, core, actor, run, daysFrom("2025-12-22", 20)...) // 10 days of it in 2026
	log(t, core, actor, run, "2026-06-01")
	log(t, core, actor, read, daysFrom("2025-12-22", 51)...) // to 2026-02-10
	log(t, core, actor, read, "2026-03-05")
	expect(t, core.ArchiveHabit(t.Context(), on(actor, "2026-02-20"), read), nil)

	r := review(t, core, actor, 2026)
	if r.FirstYear != 2025 || r.ActiveDays != 43 || r.Done != 11+42 || r.BestMonth != 0 {
		t.Errorf("since %d, %d days, %d done, month %d", r.FirstYear, r.ActiveDays, r.Done, r.BestMonth)
	}
	if r.Streak == nil || r.Streak.Habit.ID != read || r.Streak.Length != 41 || r.Streak.Weekly {
		t.Errorf("streak %+v, want only its days in 2026", r.Streak)
	}
	// Until it was archived 41 of 50 days, and one more after that.
	if r.Regular == nil || r.Regular.Habit.ID != read || r.Regular.Rate != 82 {
		t.Errorf("regular %+v", r.Regular)
	}
	for day, want := range map[string]streak.Share{
		"2026-01-01": {Done: 2, Of: 2}, "2026-01-20": {Done: 1, Of: 2}, "2026-03-05": {Done: 1, Of: 2},
		"2026-03-06": {Of: 1}, "2026-12-30": {Of: 1}, "2025-12-31": {},
	} {
		if r.Days[day] != want {
			t.Errorf("%s: %+v, want %+v", day, r.Days[day], want)
		}
	}

	r = review(t, core, actor, 2025)
	if r.ActiveDays != 10 || r.Done != 20 || r.Streak.Length != 10 || r.Regular != nil || r.BestMonth != 11 {
		t.Errorf("2025: %+v", r)
	}
	if r.BestWeekday != -1 { // Monday to Wednesday were there twice
		t.Errorf("weekday %d, want none", r.BestWeekday)
	}
	for _, year := range []int{-1, 0, 1999, 2027, 99999} {
		_, err := core.Review(t.Context(), actor, year)
		expect(t, err, domain.ErrNotFound)
	}
}

func TestReviewOfWeeklyHabits(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	weekly := daily(1)
	weekly.Rule = streak.Rule{Kind: "weekly", Times: 1, Target: 1}
	p, err := core.CreateHabit(t.Context(), actor, weekly)
	expect(t, err, nil)
	run := create(t, core, actor, "Run").ID
	log(t, core, actor, run, daysFrom("2026-11-20", 30)...)
	for i := range 40 {
		log(t, core, actor, p.ID, streak.AddDays("2026-01-07", 7*i)) // Wednesdays
	}
	r := review(t, core, actor, 2026)
	if r.Streak.Habit.ID != p.ID || r.Streak.Length != 40 || !r.Streak.Weekly || r.BestWeekday != 2 {
		t.Errorf("streak %+v, weekday %d", r.Streak, r.BestWeekday)
	}
	if r.Regular == nil || r.Regular.Habit.ID != run {
		t.Errorf("regular %+v, but a weekly habit expects no certain day", r.Regular)
	}
}

func TestRegularHabitsKeepTheirSchedule(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	started := on(actor, "2026-01-05") // a Monday
	mondays := daily(1)
	mondays.Rule = streak.Rule{Kind: "weekdays", Weekdays: 1, Target: 1}
	p, err := core.CreateHabit(t.Context(), started, mondays)
	expect(t, err, nil)
	for i := range 45 {
		log(t, core, actor, p.ID, daysFrom(streak.AddDays("2026-01-06", 7*i), 6)...) // every day but Monday
	}
	if r := review(t, core, actor, 2026); r.Regular != nil {
		t.Errorf("%d %% regular without a single Monday", r.Regular.Rate)
	}

	run := create(t, core, on(actor, "2026-09-21"), "Run").ID // 100 days before today
	log(t, core, actor, run, daysFrom("2026-09-21", 57)...)
	if r := review(t, core, actor, 2026); r.Regular == nil || r.Regular.Rate != 57 {
		t.Errorf("regular %+v, want 57 %%", r.Regular)
	}
}

func TestReviewWithLittleInIt(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	if r := review(t, core, actor, 2026); r.FirstYear != 2026 || r.ActiveDays != 0 || len(r.Days) != 0 || r.Streak != nil || r.Clean != nil {
		t.Errorf("empty: %+v", r)
	}

	// With only habits to quit the grid shows their clean days.
	quit, err := core.CreateHabit(t.Context(), on(actor, "2025-12-30"), quitting())
	expect(t, err, nil)
	log(t, core, actor, quit.ID, "2026-05-01")
	r := review(t, core, actor, 2026)
	if r.FirstYear != 2025 || r.ActiveDays != 0 || r.Done != 0 || len(r.Clean) != 1 || r.Clean[0].Days != 362 || r.Days["2026-04-30"].Done != 1 || r.Days["2026-05-01"] != (streak.Share{Of: 1}) {
		t.Errorf("only quitting: %+v", r.Clean)
	}

	// A single entry: the grid is about what was done again.
	run := create(t, core, actor, "Run").ID
	log(t, core, actor, run, "2026-05-05")
	r = review(t, core, actor, 2026)
	if r.ActiveDays != 1 || r.Done != 1 || r.Days["2026-05-01"] != (streak.Share{}) || r.Streak.Length != 1 || r.Regular != nil || r.BestWeekday != 1 || r.BestMonth != 4 || r.Clean[0].Days != 362 {
		t.Errorf("one entry: %+v", r)
	}
}

func TestReviewIsOnlyAboutTheActor(t *testing.T) {
	core, owner, member, _, group := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), on(owner, "2026-12-01"), group, daily(1))
	expect(t, err, nil)
	log(t, core, owner, h.ID, "2026-12-01", "2026-12-02")
	expect(t, core.JoinHabit(t.Context(), on(member, "2026-12-10"), h.ID, 0, ""), nil)
	log(t, core, member, h.ID, "2026-12-11")
	if r := review(t, core, member, 2026); r.Done != 1 || r.Streak.Length != 1 {
		t.Errorf("member: %+v", r)
	}
}

// Someone with 200 habits, each done daily for 10 years.
func BenchmarkReview(b *testing.B) {
	store, err := sqlite.Open(b.Context(), filepath.Join(b.TempDir(), "test.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = store.Close() })
	core, err := app.New(store, bcrypt.Hasher{Cost: 4}, nil, nil, time.Now)
	if err != nil {
		b.Fatal(err)
	}
	u, err := core.Register(b.Context(), "client", "admin", "password1", "")
	if err != nil {
		b.Fatal(err)
	}
	actor := app.Actor{UserID: u.ID, Today: "2026-12-30"}
	entries := map[string]int{}
	for _, d := range daysFrom("2017-01-01", 3650) {
		entries[d] = 1
	}
	for range domain.MaxHabits {
		p, err := core.CreateHabit(b.Context(), actor, daily(1))
		if err != nil {
			b.Fatal(err)
		}
		if err := store.InTx(b.Context(), func(tx app.Tx) error { return tx.AddEntries(p.ID, u.ID, entries) }); err != nil {
			b.Fatal(err)
		}
	}
	for b.Loop() {
		if r, err := core.Review(b.Context(), actor, 2026); err != nil || r.ActiveDays == 0 {
			b.Fatal(r.ActiveDays, err)
		}
	}
}
