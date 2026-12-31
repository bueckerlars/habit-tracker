package app_test

import (
	"errors"
	"sync"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func nudges(t *testing.T, core *app.App, actor app.Actor) (unseen int) {
	t.Helper()
	news, err := core.ReadNews(t.Context(), actor)
	expect(t, err, nil)
	for _, n := range news {
		if n.Kind == domain.NewsNudge && n.Unseen {
			unseen++
		}
	}
	return
}

func TestWhoCanBeNudged(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	nudge := func(from, to app.Actor) error { return core.Nudge(t.Context(), from, group, to.UserID) }
	// refused checks both what the group page offers and what the core accepts.
	refused := func(why string) {
		t.Helper()
		for _, p := range detail(t, core, owner, group).Shared {
			if p.CanNudge {
				t.Errorf("%s: the group page offers a nudge", why)
			}
		}
		if err := nudge(owner, member); !errors.Is(err, domain.ErrCannotNudge) {
			t.Errorf("%s: error %v", why, err)
		}
	}

	h := create(t, core, member, "Read").ID
	refused("not shared")
	expect(t, core.ShareHabit(t.Context(), member, h, []int64{group}), nil)

	expect(t, nudge(outsider, member), domain.ErrNotFound)
	expect(t, nudge(owner, outsider), domain.ErrNotFound)
	expect(t, nudge(member, member), domain.ErrForbidden)
	if detail(t, core, member, group).Shared[0].CanNudge {
		t.Error("nobody can nudge themselves")
	}

	log(t, core, member, h, member.Today)
	refused("done")
	_, err := core.SetDay(t.Context(), member, h, member.Today, 0, false)
	expect(t, err, nil)
	expect(t, core.AddBreak(t.Context(), member, "", member.Today, ""), nil)
	refused("on a break")
	expect(t, core.EndBreak(t.Context(), member, breaksOf(t, core, member)[0].ID), nil)
	_, err = core.SetNudges(t.Context(), member, true)
	expect(t, err, nil)
	refused("turned off")
	_, err = core.SetNudges(t.Context(), member, false)
	expect(t, err, nil)

	if n := nudges(t, core, member); n != 0 {
		t.Fatalf("%d nudges", n)
	}
	if p := detail(t, core, owner, group).Shared[0]; !p.CanNudge || p.Nudged {
		t.Errorf("before: %+v", p)
	}
	expect(t, nudge(owner, member), nil)
	if p := detail(t, core, owner, group).Shared[0]; !p.CanNudge || !p.Nudged {
		t.Errorf("after: %+v", p)
	}

	// The news survives when both no longer share a group and nudges are off.
	_, err = core.SetNudges(t.Context(), member, true)
	expect(t, err, nil)
	expect(t, core.RemoveMember(t.Context(), member, group, member.UserID), nil)
	if n := nudges(t, core, member); n != 1 {
		t.Errorf("%d nudges after leaving", n)
	}
}

func TestOneNudgePerDay(t *testing.T) {
	core, owner, member, outsider, first := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, first, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	second, err := core.CreateGroup(t.Context(), owner, "Readers")
	expect(t, err, nil)
	for _, actor := range []app.Actor{member, outsider} {
		_, err = core.JoinGroup(t.Context(), actor, second.JoinToken)
		expect(t, err, nil)
	}
	expect(t, core.ShareHabit(t.Context(), member, create(t, core, member, "Read").ID, []int64{second.ID}), nil)

	var wg sync.WaitGroup
	for _, group := range []int64{first, second.ID, first, second.ID} {
		wg.Go(func() {
			if err := core.Nudge(t.Context(), owner, group, member.UserID); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	expect(t, core.Nudge(t.Context(), outsider, second.ID, member.UserID), nil) // someone else has their own
	if n := nudges(t, core, member); n != 2 {
		t.Errorf("%d nudges, want one from each person", n)
	}

	at := func(day string, want int) {
		t.Helper()
		expect(t, core.Nudge(t.Context(), on(owner, day), first, member.UserID), nil)
		if n := nudges(t, core, member); n != want {
			t.Errorf("%s: %d new nudges, want %d", day, n, want)
		}
	}
	at("2026-12-30", 0)
	at("2026-12-29", 0) // after flying west
}

func TestNudgesOnTheNextDayAndAfterDeletion(t *testing.T) {
	core, now := newApp(t)
	owner := register(t, core, "owner")
	expect(t, core.SetRegistrationMode(t.Context(), owner, domain.RegistrationOpen), nil)
	member := register(t, core, "member")
	g, err := core.CreateGroup(t.Context(), owner, "Runners")
	expect(t, err, nil)
	_, err = core.JoinGroup(t.Context(), member, g.JoinToken)
	expect(t, err, nil)
	expect(t, core.ShareHabit(t.Context(), owner, create(t, core, owner, "Read").ID, []int64{g.ID}), nil)

	for _, day := range []string{"2026-12-30", "2026-12-31"} {
		expect(t, core.Nudge(t.Context(), on(member, day), g.ID, owner.UserID), nil)
		if n := nudges(t, core, owner); n != 1 {
			t.Errorf("%s: %d new nudges", day, n)
		}
		*now = now.AddDate(0, 0, 1)
	}
	expect(t, core.DeleteOwnAccount(t.Context(), member, "password1"), nil)
	news, err := core.ReadNews(t.Context(), owner)
	expect(t, err, nil)
	if len(news) != 0 {
		t.Errorf("news %+v", news)
	}
}
