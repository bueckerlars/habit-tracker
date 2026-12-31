package app_test

import (
	"slices"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

// newGroup returns an owner, a member and an outsider with the group they are in or not in.
func newGroup(t *testing.T) (core *app.App, owner, member, outsider app.Actor, groupID int64) {
	t.Helper()
	core, _ = newApp(t)
	owner = register(t, core, "owner")
	expect(t, core.SetRegistrationMode(t.Context(), owner, domain.RegistrationOpen), nil)
	member, outsider = register(t, core, "member"), register(t, core, "outsider")
	g, err := core.CreateGroup(t.Context(), owner, " Runners ")
	expect(t, err, nil)
	if g.Name != "Runners" || g.MemberCount != 1 {
		t.Fatalf("group %+v", g)
	}
	_, err = core.JoinGroup(t.Context(), member, g.JoinToken)
	expect(t, err, nil)
	return core, owner, member, outsider, g.ID
}

func detail(t *testing.T, core *app.App, actor app.Actor, id int64) app.GroupDetail {
	t.Helper()
	d, err := core.Group(t.Context(), actor, id)
	expect(t, err, nil)
	return d
}

func archived(t *testing.T, core *app.App, actor app.Actor) []app.Progress {
	t.Helper()
	habits, err := core.Habits(t.Context(), actor, true)
	expect(t, err, nil)
	return habits
}

func TestJoinLink(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	old := detail(t, core, owner, id).JoinToken
	_, err := core.JoinGroup(t.Context(), member, old) // joining twice changes nothing
	expect(t, err, nil)
	if d := detail(t, core, member, id); len(d.Members) != 2 || d.JoinToken != "" {
		t.Errorf("members %v, token visible: %v", d.Members, d.JoinToken != "")
	}
	expect(t, core.RenewJoinToken(t.Context(), member, id), domain.ErrForbidden)
	expect(t, core.RenewJoinToken(t.Context(), owner, id), nil)
	for _, token := range []string{old, ""} {
		_, err = core.JoinGroup(t.Context(), outsider, token)
		expect(t, err, domain.ErrBadLink)
	}
}

func TestOwnership(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	expect(t, core.RemoveMember(t.Context(), owner, id, owner.UserID), domain.ErrOwnerCannotLeave)
	expect(t, core.TransferGroup(t.Context(), owner, id, outsider.UserID), domain.ErrNotFound)
	expect(t, core.TransferGroup(t.Context(), member, id, member.UserID), domain.ErrForbidden)
	expect(t, core.RemoveMember(t.Context(), owner, id, outsider.UserID), domain.ErrNotFound)
	expect(t, core.DeleteGroup(t.Context(), outsider, id), domain.ErrNotFound)

	expect(t, core.TransferGroup(t.Context(), owner, id, member.UserID), nil)
	expect(t, core.RenameGroup(t.Context(), owner, id, "Mine"), domain.ErrForbidden)
	expect(t, core.RemoveMember(t.Context(), owner, id, owner.UserID), nil)
	if d := detail(t, core, member, id); len(d.Members) != 1 || d.OwnerID != member.UserID {
		t.Errorf("group %+v", d)
	}
}

func TestLeavingMovesHistoryAndRejoiningStartsFresh(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, id, daily(1))
	expect(t, err, nil)
	early := on(member, "2026-12-28")
	expect(t, core.JoinHabit(t.Context(), early, h.ID, 0, ""), nil)
	log(t, core, member, h.ID, "2026-12-28", "2026-12-29", "2026-12-30")
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil) // joining twice must not move the first day
	p, err := core.Habit(t.Context(), member, h.ID)
	expect(t, err, nil)
	if p.FirstDay != "2026-12-28" {
		t.Errorf("first day %s", p.FirstDay)
	}

	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	kept := archived(t, core, member)
	if len(kept) != 1 || kept[0].Group != nil || !kept[0].CanEdit || kept[0].Current != 3 {
		t.Fatalf("kept %+v", kept)
	}
	expect(t, core.RestoreHabit(t.Context(), member, kept[0].ID), nil) // it is an ordinary habit now

	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	p, err = core.Habit(t.Context(), member, h.ID)
	expect(t, err, nil)
	if p.Total != 0 || p.FirstDay != "2026-12-30" {
		t.Errorf("total %d, first day %s", p.Total, p.FirstDay)
	}
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	if n := len(archived(t, core, member)); n != 0 {
		t.Errorf("%d archived habits: leaving without entries must not leave a copy", n)
	}
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), domain.ErrForbidden)
}

func TestRejoiningWithTheHistory(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	run := daily(1)
	run.Unit, run.Step, run.Amounts = "km", 5, []int{10}
	h, err := core.CreateGroupHabit(t.Context(), owner, id, run)
	expect(t, err, nil)
	early := on(member, "2026-12-20")
	expect(t, core.JoinHabit(t.Context(), early, h.ID, 0, ""), nil)
	log(t, core, early, h.ID, "2026-12-20")
	_, err = core.SetNote(t.Context(), early, h.ID, "2026-12-20", "Rain")
	expect(t, err, nil)
	photo := domain.EntryID{HabitID: h.ID, UserID: member.UserID, Day: "2026-12-20"}
	expect(t, core.SetReminder(t.Context(), early, h.ID, "20:00"), nil)
	expect(t, core.Comment(t.Context(), owner, photo, "Nice", 0), nil)
	expect(t, core.LeaveHabit(t.Context(), on(member, "2026-12-21"), h.ID), nil)
	personal := archived(t, core, member)[0].ID
	if kept := archived(t, core, member)[0]; kept.Unit != "km" || kept.Step != 5 || !slices.Equal(kept.Amounts, []int{10}) {
		t.Errorf("the copy counts %d %v %q", kept.Step, kept.Amounts, kept.Unit)
	}
	other := create(t, core, member, "Something else").ID
	foreign := create(t, core, outsider, "Run").ID

	previous := detail(t, core, member, id).Habits[0].Previous
	if len(previous) != 1 || previous[0].ID != personal || previous[0].Days != 1 || previous[0].Differs {
		t.Fatalf("offered %+v", previous)
	}
	run.Unit = "miles"
	expect(t, core.UpdateHabit(t.Context(), owner, h.ID, run), nil)
	if !detail(t, core, member, id).Habits[0].Previous[0].Differs {
		t.Error("the other unit is not mentioned")
	}
	for _, wrong := range []string{other, foreign, h.ID, ""} {
		expect(t, core.RejoinHabit(t.Context(), member, h.ID, wrong, 0, ""), domain.ErrNotFound)
	}
	expect(t, core.RejoinHabit(t.Context(), outsider, h.ID, foreign, 0, ""), domain.ErrNotFound)

	expect(t, core.RejoinHabit(t.Context(), member, h.ID, personal, 0, ""), nil)
	p, err := core.Habit(t.Context(), member, h.ID)
	expect(t, err, nil)
	if p.FirstDay != "2026-12-20" || p.Total != 1 || p.Current != 1 || p.Paused || !p.Due {
		t.Errorf("the time away must not end the streak: first day %s, %+v", p.FirstDay, p.Stats)
	}
	if n := len(archived(t, core, member)); n != 0 {
		t.Errorf("%d copies left", n)
	}
	item, err := core.Entry(t.Context(), owner, photo)
	expect(t, err, nil)
	if len(item.Comments) != 1 {
		t.Errorf("comments %v", item.Comments)
	}
	if p.Reminder != "20:00" {
		t.Errorf("reminder %q", p.Reminder)
	}
	if len(detail(t, core, member, id).Habits[0].Previous) != 0 {
		t.Error("still offered after joining")
	}
	expect(t, core.RejoinHabit(t.Context(), member, h.ID, personal, 0, ""), domain.ErrForbidden)

	// Copies from before the update are found by their name.
	named := create(t, core, owner, "Run")
	expect(t, core.LeaveHabit(t.Context(), owner, h.ID), nil)
	if got := detail(t, core, owner, id).Habits[0].Previous; len(got) != 1 || got[0].ID != named.ID {
		t.Errorf("offered %+v", got)
	}
}

func TestRejoiningWithSomethingToQuit(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	quit := daily(1)
	quit.Rule.Kind = "quit"
	h, err := core.CreateGroupHabit(t.Context(), owner, id, quit)
	expect(t, err, nil)
	own, err := core.CreateHabit(t.Context(), member, quit)
	expect(t, err, nil)
	log(t, core, member, own.ID, "2026-12-20")
	_, err = core.SetNote(t.Context(), member, own.ID, "2025-12-30", "I want to stop some day")
	expect(t, err, nil)
	before, err := core.Habit(t.Context(), member, own.ID)
	expect(t, err, nil)

	expect(t, core.RejoinHabit(t.Context(), member, h.ID, own.ID, 0, ""), nil)
	after, err := core.Habit(t.Context(), member, h.ID)
	expect(t, err, nil)
	if after.Total != before.Total || after.Since != before.Since || before.Total == 0 {
		t.Errorf("%d clean days since %s became %d since %s", before.Total, before.Since, after.Total, after.Since)
	}
}

func TestRejoiningWithAnotherHabitOfThatName(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	weekly := daily(5)
	weekly.Rule.Kind, weekly.Rule.Times = "weekly", 3
	h, err := core.CreateGroupHabit(t.Context(), owner, id, weekly)
	expect(t, err, nil)
	own := create(t, core, member, "run").ID
	log(t, core, member, own, member.Today)
	_, err = core.SetNote(t.Context(), member, own, "2026-12-10", "Before the first entry")
	expect(t, err, nil)

	// An entry that was taken back leaves only the time of its change.
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	log(t, core, member, h.ID, member.Today)
	_, err = core.SetDay(t.Context(), member, h.ID, member.Today, 0, false)
	expect(t, err, nil)
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)

	if got := detail(t, core, member, id).Habits[0].Previous; len(got) != 1 || !got[0].Differs {
		t.Errorf("offered %+v", got)
	}
	expect(t, core.RejoinHabit(t.Context(), member, h.ID, own, 0, ""), nil)
	_, err = core.SetNote(t.Context(), member, h.ID, "2026-12-10", "Still mine")
	expect(t, err, nil)
}

func TestChangeTimesFollowTheEntries(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, id, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	log(t, core, member, h.ID, member.Today)
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	kept := archived(t, core, member)[0].ID
	expect(t, core.RestoreHabit(t.Context(), member, kept), nil)
	p, err := core.SetDayLate(t.Context(), member, kept, member.Today, 0, false, 60)
	expect(t, err, nil)
	if p.Total != 1 {
		t.Error("an older change must not remove the entry")
	}
}

func TestDeletingAGroupKeepsEveryonesHistory(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	active, err := core.CreateGroupHabit(t.Context(), owner, id, daily(1))
	expect(t, err, nil)
	stopped, err := core.CreateGroupHabit(t.Context(), owner, id, daily(1))
	expect(t, err, nil)
	for _, h := range []string{active.ID, stopped.ID} {
		expect(t, core.JoinHabit(t.Context(), member, h, 0, ""), nil)
		log(t, core, member, h, "2026-12-30")
		log(t, core, owner, h, "2026-12-30")
	}
	expect(t, core.ArchiveHabit(t.Context(), owner, stopped.ID), nil)
	if n := len(archived(t, core, member)); n != 1 {
		t.Errorf("the owner's archive applies to everyone, member has %d", n)
	}
	expect(t, core.RestoreHabit(t.Context(), member, stopped.ID), domain.ErrForbidden)

	expect(t, core.DeleteGroup(t.Context(), owner, id), nil)
	for _, actor := range []app.Actor{owner, member} {
		kept := archived(t, core, actor)
		if len(kept) != 2 || kept[0].Total != 1 || kept[1].Total != 1 {
			t.Errorf("user %d kept %d habits", actor.UserID, len(kept))
		}
	}
	_, err = core.Group(t.Context(), member, id)
	expect(t, err, domain.ErrNotFound)
}

func TestSharing(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	h := create(t, core, member, "Read").ID
	see := func() error {
		_, err := core.MemberHabit(t.Context(), owner, id, h, member.UserID)
		return err
	}
	expect(t, see(), domain.ErrNotFound)

	expect(t, core.ShareHabit(t.Context(), member, h, []int64{id, 999}), domain.ErrNotFound)
	expect(t, see(), domain.ErrNotFound) // one bad group shares with none
	expect(t, core.ShareHabit(t.Context(), member, h, []int64{id, id}), nil)
	expect(t, see(), nil)
	_, err := core.MemberHabit(t.Context(), outsider, id, h, member.UserID)
	expect(t, err, domain.ErrNotFound)
	_, err = core.MemberHabit(t.Context(), owner, id, h, owner.UserID) // wrong person for this habit
	expect(t, err, domain.ErrNotFound)

	// Seeing is not touching.
	_, err = core.Habit(t.Context(), owner, h)
	expect(t, err, domain.ErrNotFound)
	_, err = core.SetDay(t.Context(), owner, h, owner.Today, 1, false)
	expect(t, err, domain.ErrNotFound)
	if s := detail(t, core, owner, id).Shared; len(s) != 1 || s[0].Habit.CanEdit || len(s[0].Habit.Shares) != 0 {
		t.Errorf("shared %+v", s)
	}

	expect(t, core.ArchiveHabit(t.Context(), member, h), nil)
	expect(t, see(), domain.ErrNotFound)
	expect(t, core.RestoreHabit(t.Context(), member, h), nil)
	expect(t, see(), nil)

	// Leaving ends the sharing for good, even after coming back.
	token := detail(t, core, owner, id).JoinToken
	expect(t, core.RemoveMember(t.Context(), member, id, member.UserID), nil)
	_, err = core.JoinGroup(t.Context(), member, token)
	expect(t, err, nil)
	expect(t, see(), domain.ErrNotFound)

	g, err := core.CreateGroupHabit(t.Context(), owner, id, daily(1))
	expect(t, err, nil)
	expect(t, core.ShareHabit(t.Context(), owner, g.ID, []int64{id}), domain.ErrForbidden)
}

func TestRemovedMembersCannotRejoin(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	link := detail(t, core, owner, id).JoinToken
	_, err := core.JoinGroup(t.Context(), outsider, link)
	expect(t, err, nil)
	expect(t, core.RemoveMember(t.Context(), outsider, id, outsider.UserID), nil)
	if detail(t, core, owner, id).JoinToken != link {
		t.Error("the link must stay when someone leaves on their own")
	}
	expect(t, core.RemoveMember(t.Context(), owner, id, member.UserID), nil)
	_, err = core.JoinGroup(t.Context(), member, link)
	expect(t, err, domain.ErrBadLink)
	_, err = core.JoinGroup(t.Context(), outsider, detail(t, core, owner, id).JoinToken)
	expect(t, err, nil)
}
