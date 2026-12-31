package app_test

import (
	"slices"
	"testing"
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func create(t *testing.T, core *app.App, actor app.Actor, name string) app.Progress {
	t.Helper()
	d := daily(1)
	d.Name = name
	p, err := core.CreateHabit(t.Context(), actor, d)
	expect(t, err, nil)
	return p
}

func log(t *testing.T, core *app.App, actor app.Actor, id string, days ...string) app.Progress {
	t.Helper()
	var p app.Progress
	for _, d := range days {
		var err error
		p, err = core.SetDay(t.Context(), actor, id, d, 1, false)
		expect(t, err, nil)
	}
	return p
}

func names(habits []app.Progress) (out []string) {
	for _, h := range habits {
		out = append(out, h.Name)
	}
	return
}

func on(actor app.Actor, today string) app.Actor {
	actor.Today = today
	return actor
}

func TestScheduleChangesKeepHistory(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	id := create(t, core, on(actor, "2026-12-28"), "Water").ID
	log(t, core, actor, id, "2026-12-28", "2026-12-29", "2026-12-30")

	expect(t, core.UpdateHabit(t.Context(), actor, id, daily(8)), nil)
	p, err := core.Habit(t.Context(), actor, id)
	expect(t, err, nil)
	if p.Current != 2 {
		t.Errorf("streak %d, want 2: past days keep their target and today is still open", p.Current)
	}
	if p.Days["2026-12-29"].Level != 4 || p.Days["2026-12-30"].Level != 1 {
		t.Errorf("the new target must only apply from today: %v", p.Days)
	}

	// Changing back on the same day leaves no trace.
	expect(t, core.UpdateHabit(t.Context(), actor, id, daily(1)), nil)
	p, err = core.Habit(t.Context(), actor, id)
	expect(t, err, nil)
	if p.Current != 3 || p.Days["2026-12-30"].Level != 4 {
		t.Errorf("streak %d, days %v", p.Current, p.Days)
	}
}

func TestEditOnTheFirstDayKeepsEarlierDays(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	id := create(t, core, actor, "Water").ID
	log(t, core, actor, id, "2026-12-28", "2026-12-29", "2026-12-30")
	expect(t, core.UpdateHabit(t.Context(), actor, id, daily(8)), nil)
	p, err := core.Habit(t.Context(), actor, id)
	expect(t, err, nil)
	if p.Current != 2 || p.Days["2026-12-29"].Level != 4 {
		t.Errorf("streak %d, days %v", p.Current, p.Days)
	}
}

func TestZeroRemovesTheEntry(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	id := create(t, core, actor, "Run").ID
	log(t, core, actor, id, "2026-12-30")
	p, err := core.SetDay(t.Context(), actor, id, "2026-12-30", 0, false)
	expect(t, err, nil)
	if len(p.Days) != 0 || p.Total != 0 {
		t.Errorf("days %v", p.Days)
	}
	_, err = core.SetDay(t.Context(), actor, id, "2026-12-30", 0, false) // clearing an empty day is fine
	expect(t, err, nil)
}

func TestTheLastChangeWins(t *testing.T) {
	core, now := newApp(t)
	actor := register(t, core, "admin")
	id := create(t, core, actor, "Run").ID
	set := func(count int, secondsAgo float64, want int) {
		t.Helper()
		p, err := core.SetDayLate(t.Context(), actor, id, "2026-12-30", count, false, secondsAgo)
		expect(t, err, nil)
		if got := p.Days["2026-12-30"].Count; got != want {
			t.Errorf("count %d, want %d", got, want)
		}
	}
	set(1, 100, 1)
	set(2, 200, 1) // older than what is there
	set(3, 50, 3)
	*now = now.Add(time.Minute)
	set(0, 0, 0)
	set(4, 30, 0) // the entry was removed after this
	*now = now.Add(time.Minute)
	set(5, 30, 5)

	*now = now.Add(domain.MaxChangeAge)
	for secondsAgo, want := range map[float64]error{-1: domain.ErrInvalid, domain.MaxChangeAge.Seconds() + 1: domain.ErrChangeTooOld, 1e300: domain.ErrChangeTooOld} {
		_, err := core.SetDayLate(t.Context(), actor, id, "2026-12-30", 1, false, secondsAgo)
		expect(t, err, want)
	}
}

func TestArchivePausesTheStreak(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	id := create(t, core, actor, "Run").ID
	log(t, core, actor, id, "2026-12-29", "2026-12-30")

	expect(t, core.ArchiveHabit(t.Context(), actor, id), nil)
	expect(t, core.ArchiveHabit(t.Context(), on(actor, "2027-01-05"), id), nil) // must not restart the pause
	expect(t, core.UpdateHabit(t.Context(), actor, id, daily(2)), domain.ErrForbidden)

	later := on(actor, "2027-02-01")
	expect(t, core.RestoreHabit(t.Context(), later, id), nil)
	expect(t, core.RestoreHabit(t.Context(), on(actor, "2027-02-02"), id), nil) // must not extend it
	p, err := core.Habit(t.Context(), later, id)
	expect(t, err, nil)
	if p.Current != 2 {
		t.Errorf("streak %d after a month in the archive, want 2", p.Current)
	}
	p, err = core.Habit(t.Context(), on(actor, "2027-02-02"), id)
	expect(t, err, nil)
	if p.Current != 0 {
		t.Errorf("streak %d, but 2027-02-01 was missed after restoring", p.Current)
	}

	// Archived and restored on one day: as if nothing happened.
	expect(t, core.ArchiveHabit(t.Context(), later, id), nil)
	expect(t, core.RestoreHabit(t.Context(), later, id), nil)
	p, err = core.Habit(t.Context(), on(actor, "2027-02-02"), id)
	expect(t, err, nil)
	if p.Current != 0 {
		t.Errorf("streak %d, an empty pause must not protect the day", p.Current)
	}
}

func TestReorderOnlyAffectsOwnHabits(t *testing.T) {
	core, _ := newApp(t)
	admin := register(t, core, "admin")
	expect(t, core.SetRegistrationMode(t.Context(), admin, domain.RegistrationOpen), nil)
	bob := register(t, core, "bob")
	a, b, c := create(t, core, admin, "a").ID, create(t, core, admin, "b").ID, create(t, core, admin, "c").ID
	foreign := create(t, core, bob, "bob's").ID

	expect(t, core.ReorderHabits(t.Context(), admin, []string{c, foreign, "999", a, b}), nil)
	habits, err := core.Habits(t.Context(), admin, false)
	expect(t, err, nil)
	if got := names(habits); !slices.Equal(got, []string{"c", "a", "b"}) {
		t.Errorf("order %v", got)
	}
	create(t, core, admin, "d")
	habits, err = core.Habits(t.Context(), admin, false)
	expect(t, err, nil)
	if got := names(habits); got[len(got)-1] != "d" {
		t.Errorf("new habits belong at the end: %v", got)
	}
}

func TestListLeavesOutOldDaysButCountsThem(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	id := create(t, core, actor, "Run").ID
	log(t, core, actor, id, "2020-01-01", "2026-12-30")
	habits, err := core.Habits(t.Context(), actor, false)
	expect(t, err, nil)
	if h := habits[0]; len(h.Days) != 1 || h.Total != 2 {
		t.Errorf("days %v, total %d", h.Days, h.Total)
	}
	p, err := core.Habit(t.Context(), actor, id)
	expect(t, err, nil)
	if len(p.Days) != 2 {
		t.Errorf("the detail view must have the full history: %v", p.Days)
	}
}

func TestWeeklyGoalMovesToNotDue(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	d := daily(1)
	d.Rule = streak.Rule{Kind: "weekly", Times: 2, Target: 1}
	p, err := core.CreateHabit(t.Context(), actor, d)
	expect(t, err, nil)
	if p = log(t, core, actor, p.ID, "2026-12-28", "2026-12-30"); !p.Due || p.WeekDone != 2 {
		t.Errorf("due %v, week %d: a habit done today stays in the list", p.Due, p.WeekDone)
	}
	p, err = core.Habit(t.Context(), on(actor, "2026-12-31"), p.ID)
	expect(t, err, nil)
	if p.Due {
		t.Error("the goal is met, so it is not due tomorrow")
	}
	p, err = core.Habit(t.Context(), on(actor, "2027-01-04"), p.ID)
	expect(t, err, nil)
	if !p.Due || p.WeekDone != 0 || p.Current != 1 {
		t.Errorf("new week: due %v, week %d, streak %d", p.Due, p.WeekDone, p.Current)
	}
}

func TestHabitLimit(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	var id string
	for range domain.MaxHabits {
		id = create(t, core, actor, "Run").ID
	}
	_, err := core.CreateHabit(t.Context(), actor, daily(1))
	expect(t, err, domain.ErrTooManyHabits)
	expect(t, core.ArchiveHabit(t.Context(), actor, id), nil)
	expect(t, core.DeleteHabit(t.Context(), actor, id), nil)
	create(t, core, actor, "Run")
}

func TestOlderBrowsersKeepTheUnit(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	d := daily(2000)
	d.Unit, d.Step, d.Amounts = "ml", 250, []int{330, 500}
	h, err := core.CreateHabit(t.Context(), actor, d)
	expect(t, err, nil)
	d.Name, d.Unit, d.Step, d.Amounts = "Water", "", 0, nil
	expect(t, core.UpdateHabit(t.Context(), actor, h.ID, d), nil)
	h, err = core.Habit(t.Context(), actor, h.ID)
	expect(t, err, nil)
	if h.Name != "Water" || h.Unit != "ml" || h.Step != 250 || !slices.Equal(h.Amounts, []int{330, 500}) {
		t.Errorf("got %+v", h.Details)
	}
	d.Unit, d.Step, d.Amounts = "ml", 250, []int{} // unlike a missing list, an empty one removes them
	expect(t, core.UpdateHabit(t.Context(), actor, h.ID, d), nil)
	h, err = core.Habit(t.Context(), actor, h.ID)
	expect(t, err, nil)
	if len(h.Amounts) != 0 {
		t.Errorf("amounts %v are left", h.Amounts)
	}
}
