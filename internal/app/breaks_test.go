package app_test

import (
	"slices"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func breaksOf(t *testing.T, core *app.App, actor app.Actor) []domain.Break {
	t.Helper()
	breaks, err := core.Breaks(t.Context(), actor)
	expect(t, err, nil)
	return breaks
}

func TestBreaks(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	run := create(t, core, on(actor, "2026-12-20"), "Run").ID
	read := create(t, core, on(actor, "2026-12-20"), "Read").ID
	log(t, core, actor, run, "2026-12-20", "2026-12-21")
	log(t, core, actor, read, "2026-12-20", "2026-12-21")

	expect(t, core.AddBreak(t.Context(), actor, run, "2026-12-22", ""), nil)
	p, err := core.Habit(t.Context(), actor, run)
	expect(t, err, nil)
	if !p.Paused || p.Due || p.Current != 2 || !slices.Equal(p.Breaks, []streak.Pause{{Start: "2026-12-22", End: "2026-12-31"}}) {
		t.Errorf("on a break: %+v", p.Stats)
	}
	p, err = core.Habit(t.Context(), actor, read)
	expect(t, err, nil)
	if p.Paused || !p.Due || p.Current != 0 || len(p.Breaks) != 0 {
		t.Errorf("another habit: %+v", p.Stats)
	}

	first := breaksOf(t, core, actor)[0].ID
	expect(t, core.EndBreak(t.Context(), actor, first), nil)
	p, err = core.Habit(t.Context(), actor, run)
	expect(t, err, nil)
	if p.Paused || !p.Due || p.Current != 2 {
		t.Errorf("after the break: %+v", p.Stats)
	}

	// A break for everything that is taken back on its first day leaves no trace.
	expect(t, core.AddBreak(t.Context(), actor, "", "2026-12-30", "2027-01-05"), nil)
	habits, err := core.Habits(t.Context(), actor, false)
	expect(t, err, nil)
	if !habits[0].Paused || !habits[1].Paused {
		t.Error("a break for all habits must pause each of them")
	}
	expect(t, core.EndBreak(t.Context(), actor, breaksOf(t, core, actor)[0].ID), nil)
	left := breaksOf(t, core, actor)
	if len(left) != 1 || left[0].HabitID != run || left[0].End != "2026-12-30" {
		t.Errorf("breaks %+v", left)
	}
	expect(t, core.EndBreak(t.Context(), actor, first), nil) // it is over already, for example on another device
	expect(t, core.DeleteBreak(t.Context(), actor, left[0].ID), nil)
	expect(t, core.DeleteBreak(t.Context(), actor, left[0].ID), domain.ErrNotFound)

	expect(t, core.ArchiveHabit(t.Context(), actor, run), nil)
	expect(t, core.AddBreak(t.Context(), actor, run, "2026-12-30", ""), domain.ErrForbidden)
	if archived(t, core, actor)[0].Paused {
		t.Error("the archive is not a break")
	}
}

func TestBreakLimits(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	for _, days := range [][2]string{
		{"", ""},
		{"2026-02-30", ""},
		{"1999-12-31", ""},
		{"2029-06-01", ""},
		{"2026-12-30", "2026-12-29"},
		{"2026-12-30", "soon"},
		{"2026-12-30", "2029-06-01"},
	} {
		expect(t, core.AddBreak(t.Context(), actor, "", days[0], days[1]), domain.ErrInvalid)
	}
	for range domain.MaxBreaks {
		expect(t, core.AddBreak(t.Context(), actor, "", "2026-12-30", "2026-12-30"), nil)
	}
	expect(t, core.AddBreak(t.Context(), actor, "", "2026-12-30", ""), domain.ErrTooManyBreaks)
}

func TestListsLeaveOutOldBreaks(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	h := create(t, core, actor, "Run").ID
	expect(t, core.AddBreak(t.Context(), actor, "", "2020-01-01", "2020-01-31"), nil)
	expect(t, core.AddBreak(t.Context(), actor, "", "2026-12-01", "2026-12-02"), nil)
	habits, err := core.Habits(t.Context(), actor, false)
	expect(t, err, nil)
	full, err := core.Habit(t.Context(), actor, h)
	expect(t, err, nil)
	if len(habits[0].Breaks) != 1 || len(full.Breaks) != 2 {
		t.Errorf("list %v, page %v", habits[0].Breaks, full.Breaks)
	}
}

func TestBreaksInGroups(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, id, daily(1))
	expect(t, err, nil)
	expect(t, core.AddBreak(t.Context(), member, h.ID, "2026-12-29", ""), domain.ErrForbidden)
	expect(t, core.AddBreak(t.Context(), outsider, h.ID, "2026-12-29", ""), domain.ErrNotFound)

	expect(t, core.JoinHabit(t.Context(), on(member, "2026-12-28"), h.ID, 0, ""), nil)
	log(t, core, member, h.ID, "2026-12-28")
	expect(t, core.AddBreak(t.Context(), member, h.ID, "2026-12-29", "2027-02-01"), nil)
	expect(t, core.AddBreak(t.Context(), member, "", "2026-12-01", "2026-12-28"), nil)
	expect(t, core.AddBreak(t.Context(), member, "", "2027-03-01", ""), nil)
	expect(t, core.AddBreak(t.Context(), owner, h.ID, "2026-12-01", "2026-12-02"), nil)
	mine := breaksOf(t, core, member)
	expect(t, core.DeleteBreak(t.Context(), owner, mine[0].ID), domain.ErrNotFound)
	expect(t, core.EndBreak(t.Context(), owner, mine[1].ID), domain.ErrNotFound)

	// Others see that it is paused, but neither plans nor what was before joining.
	people := detail(t, core, owner, id).Habits[0].Participants
	if people[0].Habit.Paused || !people[1].Habit.Paused {
		t.Error("only the member is on a break")
	}
	want := []streak.Pause{{Start: "2026-12-29", End: "2026-12-31"}, {Start: "2026-12-28", End: "2026-12-29"}}
	if got := people[1].Habit.Breaks; !slices.Equal(got, want) {
		t.Errorf("visible breaks %v, want %v", got, want)
	}

	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	kept := archived(t, core, member)[0]
	if b := breaksOf(t, core, member); len(b) != 3 || b[1].HabitID != kept.ID || kept.Current != 1 {
		t.Errorf("breaks %+v must follow to habit %s", b, kept.ID)
	}

	// Without entries there is no copy, and nothing may wait for the next time.
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	expect(t, core.AddBreak(t.Context(), member, h.ID, "2026-12-30", ""), nil)
	expect(t, core.RemoveMember(t.Context(), owner, id, member.UserID), nil)
	if b := breaksOf(t, core, member); len(b) != 3 {
		t.Errorf("breaks %+v", b)
	}
	if b := breaksOf(t, core, owner); len(b) != 1 || b[0].HabitID != h.ID {
		t.Errorf("the break of someone else changed: %+v", b)
	}
}
