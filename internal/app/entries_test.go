package app_test

import (
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func reactions(t *testing.T, core *app.App, actor app.Actor, e domain.EntryID) int {
	t.Helper()
	entry, err := core.Entry(t.Context(), actor, e)
	expect(t, err, nil)
	return len(entry.Reactions)
}

func TestOnlyThoseWhoSeeAnEntryCanReact(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	h := create(t, core, member, "Read").ID
	log(t, core, member, h, member.Today)
	e := domain.EntryID{HabitID: h, UserID: member.UserID, Day: member.Today}
	react := func(actor app.Actor, on bool) error { return core.React(t.Context(), actor, e, "🔥", on) }

	expect(t, react(owner, true), domain.ErrNotFound) // still private
	expect(t, react(member, true), nil)
	expect(t, core.ShareHabit(t.Context(), member, h, []int64{group}), nil)
	expect(t, react(owner, true), nil)
	expect(t, react(owner, true), nil) // twice counts once
	expect(t, react(outsider, true), domain.ErrNotFound)
	_, err := core.Entry(t.Context(), outsider, e)
	expect(t, err, domain.ErrNotFound)
	if n := reactions(t, core, owner, e); n != 2 {
		t.Errorf("%d reactions", n)
	}
	if s := detail(t, core, owner, group).Shared; len(s) != 1 || len(s[0].Reactions) != 2 {
		t.Errorf("shared %+v", s)
	}
	expect(t, core.React(t.Context(), owner, e, "💩", true), domain.ErrInvalid)
	empty := e
	empty.Day = "2026-12-29"
	expect(t, core.React(t.Context(), owner, empty, "🔥", true), domain.ErrNotFound)
	stranger := e
	stranger.UserID = outsider.UserID // does not track this habit
	expect(t, core.React(t.Context(), owner, stranger, "🔥", true), domain.ErrNotFound)

	expect(t, react(owner, false), nil)
	expect(t, core.ArchiveHabit(t.Context(), member, h), nil)
	expect(t, react(owner, true), domain.ErrNotFound)
	expect(t, react(member, true), domain.ErrForbidden)
	expect(t, react(member, false), nil)
}

func TestReactionsStayWithTheEntry(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	g, err := core.CreateGroupHabit(t.Context(), owner, group, daily(8))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, g.ID), nil)
	log(t, core, member, g.ID, member.Today)
	e := domain.EntryID{HabitID: g.ID, UserID: member.UserID, Day: member.Today}
	expect(t, core.React(t.Context(), owner, e, "👏", true), nil)
	expect(t, core.React(t.Context(), outsider, e, "👏", true), domain.ErrNotFound)

	set := func(count int, discard bool) error {
		_, err := core.SetDay(t.Context(), member, g.ID, member.Today, count, discard)
		return err
	}
	expect(t, set(2, false), nil)
	if reactions(t, core, member, e) != 1 {
		t.Error("changing the count lost the reaction")
	}
	expect(t, set(0, false), domain.ErrEntryInUse)

	expect(t, core.LeaveHabit(t.Context(), member, g.ID), nil)
	e.HabitID = archived(t, core, member)[0].ID
	if reactions(t, core, member, e) != 1 {
		t.Error("the reaction did not move to the personal copy")
	}

	expect(t, core.RestoreHabit(t.Context(), member, e.HabitID), nil)
	_, err = core.SetDay(t.Context(), member, e.HabitID, e.Day, 0, true)
	expect(t, err, nil)
	log(t, core, member, e.HabitID, e.Day)
	if reactions(t, core, member, e) != 0 {
		t.Error("the reaction survived its entry")
	}
}
