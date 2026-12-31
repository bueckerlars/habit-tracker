package app_test

import (
	"maps"
	"strings"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func notes(t *testing.T, core *app.App, actor app.Actor, habitID string) map[string]string {
	t.Helper()
	p, err := core.Habit(t.Context(), actor, habitID)
	expect(t, err, nil)
	return p.Notes
}

func TestNotes(t *testing.T) {
	core, owner, member, _, group := newGroup(t)
	h := create(t, core, member, "Read").ID
	set := func(actor app.Actor, habitID string, day, text string) error {
		_, err := core.SetNote(t.Context(), actor, habitID, day, text)
		return err
	}

	// A note needs no entry, creates none and survives one.
	expect(t, set(member, h, "2026-12-29", " Tired\n"), nil)
	if p := log(t, core, member, h, "2026-12-29"); p.Total != 1 || p.Notes["2026-12-29"] != "Tired" {
		t.Errorf("total %d, notes %v", p.Total, p.Notes)
	}
	p, err := core.SetDay(t.Context(), member, h, "2026-12-29", 0, false) // a note does not count as something attached
	expect(t, err, nil)
	if len(p.Days) != 0 || p.Notes["2026-12-29"] != "Tired" {
		t.Errorf("days %v, notes %v", p.Days, p.Notes)
	}

	expect(t, set(member, h, member.Today, strings.Repeat("ü", 1000)), nil)
	expect(t, set(member, h, member.Today, strings.Repeat("ü", 1001)), domain.ErrInvalid)
	expect(t, set(member, h, "2026-12-31", "x"), domain.ErrInvalid)
	expect(t, set(member, h, "yesterday", "x"), domain.ErrInvalid)
	expect(t, set(owner, h, owner.Today, "x"), domain.ErrNotFound)
	expect(t, set(member, h, member.Today, " "), nil)

	g, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	expect(t, set(member, g.ID, member.Today, "x"), domain.ErrForbidden) // has not joined
	expect(t, core.JoinHabit(t.Context(), member, g.ID, 0, ""), nil)
	expect(t, set(member, g.ID, "2026-12-29", "x"), domain.ErrBeforeJoining)

	expect(t, core.ArchiveHabit(t.Context(), member, h), nil)
	expect(t, set(member, h, member.Today, "x"), domain.ErrForbidden)
	if got := notes(t, core, member, h); !maps.Equal(got, map[string]string{"2026-12-29": "Tired"}) {
		t.Errorf("notes %v", got)
	}
	expect(t, set(member, h, "2026-12-29", ""), nil)
	if got := notes(t, core, member, h); len(got) != 0 {
		t.Errorf("notes %v", got)
	}
}

func TestNotesFollowTheirAuthor(t *testing.T) {
	core, owner, member, _, group := newGroup(t)
	left, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	removed, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	for _, h := range []string{left.ID, removed.ID} {
		expect(t, core.JoinHabit(t.Context(), member, h, 0, ""), nil)
		for _, actor := range []app.Actor{owner, member} {
			_, err = core.SetNote(t.Context(), actor, h, actor.Today, "Mine") // without any entry
			expect(t, err, nil)
		}
	}
	expect(t, core.LeaveHabit(t.Context(), member, left.ID), nil)
	expect(t, core.RemoveMember(t.Context(), owner, group, member.UserID), nil)

	kept := archived(t, core, member)
	if len(kept) != 2 {
		t.Fatalf("kept %+v", kept)
	}
	for _, h := range kept {
		if got := notes(t, core, member, h.ID); got[member.Today] != "Mine" {
			t.Errorf("notes %v", got)
		}
	}
	if got := notes(t, core, owner, left.ID); got[owner.Today] != "Mine" {
		t.Errorf("the owner's notes %v", got)
	}
}
