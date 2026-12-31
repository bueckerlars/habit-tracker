package app_test

import (
	"slices"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func quitting() domain.Details {
	return domain.Details{Name: "Smoking", Emoji: "🚭", Color: "teal", Rule: streak.Rule{Kind: "quit", Weekdays: 3, Times: 2, Target: 5}}
}

func get(t *testing.T, core *app.App, actor app.Actor, id string) app.Progress {
	t.Helper()
	p, err := core.Habit(t.Context(), actor, id)
	expect(t, err, nil)
	return p
}

func TestQuitting(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	p, err := core.CreateHabit(t.Context(), on(actor, "2026-12-20"), quitting())
	expect(t, err, nil)
	if want := (streak.Rule{From: domain.FirstDay, Kind: "quit", Target: 1}); p.Rule != want {
		t.Errorf("rule %+v, want %+v", p.Rule, want)
	}
	run := create(t, core, actor, "Run").ID

	// The kind stays, everything else can change.
	expect(t, core.UpdateHabit(t.Context(), actor, p.ID, daily(1)), domain.ErrInvalid)
	expect(t, core.UpdateHabit(t.Context(), actor, run, quitting()), domain.ErrInvalid)
	renamed := quitting()
	renamed.Name = "Cigarettes"
	expect(t, core.UpdateHabit(t.Context(), actor, p.ID, renamed), nil)
	if got := get(t, core, actor, p.ID); got.Name != "Cigarettes" || got.Current != 10 {
		t.Errorf("name %s, streak %d", got.Name, got.Current)
	}

	expect(t, core.SetReminder(t.Context(), actor, p.ID, "20:00"), domain.ErrForbidden)
	expect(t, core.AddBreak(t.Context(), actor, p.ID, "2026-12-22", ""), domain.ErrForbidden)
	expect(t, core.AddBreak(t.Context(), actor, "", "2026-12-22", ""), nil)
	if got := get(t, core, actor, p.ID); got.Current != 10 || got.Paused || len(got.Breaks) != 0 {
		t.Errorf("a break for all habits must not change it: %+v", got)
	}

	// The time in the archive counts neither way, and the grid must know it.
	expect(t, core.ArchiveHabit(t.Context(), on(actor, "2026-12-25"), p.ID), nil)
	expect(t, core.RestoreHabit(t.Context(), on(actor, "2026-12-28"), p.ID), nil)
	got := get(t, core, actor, p.ID)
	if got.Current != 7 || got.Since != "2026-12-20" || !slices.Equal(got.Breaks, []streak.Pause{{Start: "2026-12-25", End: "2026-12-28"}}) {
		t.Errorf("streak %d since %s, breaks %v", got.Current, got.Since, got.Breaks)
	}
	if got := log(t, core, actor, p.ID, actor.Today); got.Current != 0 || got.Longest != 7 {
		t.Errorf("after a relapse: %+v", got.Stats)
	}

	expect(t, core.SetRegistrationMode(t.Context(), actor, domain.RegistrationOpen), nil)
	other := register(t, core, "other")
	expect(t, core.Import(t.Context(), other, export(t, core, actor)), nil)
	mine, err := core.Habits(t.Context(), other, false)
	expect(t, err, nil)
	if mine[0].Longest != 7 || mine[0].Current != 0 || mine[0].Rate != 100 || mine[0].Rule.Kind != "quit" {
		t.Errorf("imported %+v", mine[0])
	}
}

func TestQuittingInAGroup(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), on(owner, "2026-12-10"), id, quitting())
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), on(member, "2026-12-10"), h.ID, 0, ""), nil)
	for _, p := range detail(t, core, owner, id).Habits[0].Participants {
		if p.CanNudge || p.Habit.Current != 20 {
			t.Errorf("%s: nudge %v, streak %d", p.User.Username, p.CanNudge, p.Habit.Current)
		}
	}
	expect(t, core.Nudge(t.Context(), owner, id, member.UserID), domain.ErrCannotNudge)

	// Clean days have no entries, but leaving must keep them.
	expect(t, core.LeaveHabit(t.Context(), on(member, "2026-12-20"), h.ID), nil)
	kept := archived(t, core, member)
	if len(kept) != 1 || kept[0].Current != 10 {
		t.Fatalf("kept %+v", kept)
	}

	// Only a habit of the same kind can come along.
	twin := daily(1)
	twin.Name = h.Name
	_, err = core.CreateHabit(t.Context(), member, twin)
	expect(t, err, nil)
	previous := detail(t, core, member, id).Habits[0].Previous
	if len(previous) != 1 || previous[0].ID != kept[0].ID || previous[0].Differs {
		t.Fatalf("previous %+v", previous)
	}
	expect(t, core.RejoinHabit(t.Context(), on(member, "2026-12-25"), h.ID, kept[0].ID, 0, ""), nil)
	p := get(t, core, member, h.ID)
	if p.Current != 15 || p.Since != "2026-12-10" || !slices.Equal(p.Breaks, []streak.Pause{{Start: "2026-12-20", End: "2026-12-25"}}) {
		t.Errorf("streak %d since %s, breaks %v: the time away counts neither way", p.Current, p.Since, p.Breaks)
	}

	// Nobody gets a copy who joined today or never did.
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	expect(t, core.RemoveMember(t.Context(), owner, id, member.UserID), nil)
	if n := len(archived(t, core, member)); n != 1 {
		t.Errorf("%d copies, want 1", n)
	}
}
