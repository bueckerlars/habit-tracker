package app_test

import (
	"strings"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func TestPlacesAreValidated(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	place := domain.Place{TimeOfDay: "morning", Category: " " + strings.Repeat("ü", 30) + "\n"}
	expect(t, core.SetPlace(t.Context(), outsider, h.ID, place), domain.ErrNotFound)
	expect(t, core.SetPlace(t.Context(), member, h.ID, place), domain.ErrForbidden) // has not joined
	expect(t, core.SetPlace(t.Context(), owner, h.ID, domain.Place{TimeOfDay: "night"}), domain.ErrInvalid)
	expect(t, core.SetPlace(t.Context(), owner, h.ID, domain.Place{Category: strings.Repeat("ü", 31)}), domain.ErrInvalid)

	expect(t, core.SetPlace(t.Context(), owner, h.ID, place), nil)
	p, err := core.Habit(t.Context(), owner, h.ID)
	expect(t, err, nil)
	if p.Place.Category != strings.Repeat("ü", 30) {
		t.Errorf("category %q", p.Place.Category)
	}
	expect(t, core.ArchiveHabit(t.Context(), owner, h.ID), nil)
	expect(t, core.SetPlace(t.Context(), owner, h.ID, domain.Place{}), domain.ErrForbidden)
}

func TestNobodyElseSeesPlaces(t *testing.T) {
	core, owner, member, _, group := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	shared := create(t, core, member, "Guitar").ID
	expect(t, core.ShareHabit(t.Context(), member, shared, []int64{group}), nil)
	places := map[app.Actor]domain.Place{member: {TimeOfDay: "evening", Category: "Duty"}, owner: {TimeOfDay: "morning", Category: "Fun"}}
	expect(t, core.SetPlace(t.Context(), member, h.ID, places[member]), nil)
	expect(t, core.SetPlace(t.Context(), member, shared, places[member]), nil)
	expect(t, core.SetPlace(t.Context(), owner, h.ID, places[owner]), nil)

	for actor, own := range places {
		d := detail(t, core, actor, group)
		if d.Habits[0].Place != own {
			t.Errorf("place %v, want %v", d.Habits[0].Place, own)
		}
		for _, p := range d.Habits[0].Participants {
			if p.Habit.Place != own { // always that of whoever looks
				t.Errorf("shows %v for %s", p.Habit.Place, p.User.Username)
			}
		}
	}
	if p := detail(t, core, owner, group).Shared[0]; p.Habit.Place != (domain.Place{}) {
		t.Errorf("the shared habit shows %v", p.Habit.Place)
	}
	for id, want := range map[string]domain.Place{h.ID: places[owner], shared: {}} {
		p, err := core.MemberHabit(t.Context(), owner, group, id, member.UserID)
		expect(t, err, nil)
		if p.Habit.Place != want {
			t.Errorf("the page of the member shows %v, want %v", p.Habit.Place, want)
		}
	}
}

func TestPlacesFollowTheirOwner(t *testing.T) {
	core, owner, member, _, group := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	place := domain.Place{TimeOfDay: "evening", Category: "Duty"}
	expect(t, core.SetPlace(t.Context(), member, h.ID, place), nil)
	expect(t, core.ReorderHabits(t.Context(), member, []string{h.ID}), nil) // replaces the participant
	log(t, core, member, h.ID, member.Today)

	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	kept := archived(t, core, member)[0]
	if kept.Place != place {
		t.Errorf("the copy has %v", kept.Place)
	}
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	if p, err := core.Habit(t.Context(), member, h.ID); err != nil || p.Place != (domain.Place{}) {
		t.Errorf("place %v after a fresh start, error %v", p.Place, err)
	}
	expect(t, core.LeaveHabit(t.Context(), member, h.ID), nil)
	expect(t, core.RejoinHabit(t.Context(), member, h.ID, kept.ID, 0, ""), nil)
	if p, err := core.Habit(t.Context(), member, h.ID); err != nil || p.Place != place {
		t.Errorf("place %v after coming back with the history, error %v", p.Place, err)
	}
}
