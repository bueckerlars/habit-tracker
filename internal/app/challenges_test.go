package app_test

import (
	"fmt"
	"strings"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func challenge(habitID string, kind domain.ChallengeKind, from, until string, target int) domain.Challenge {
	return domain.Challenge{HabitID: habitID, Kind: kind, From: from, Until: until, Target: target}
}

// groupHabit adds a habit that both take part in from the given day on.
func groupHabit(t *testing.T, core *app.App, owner, member app.Actor, groupID int64, day string, d domain.Details) string {
	t.Helper()
	h, err := core.CreateGroupHabit(t.Context(), on(owner, day), groupID, d)
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), on(member, day), h.ID, 0, ""), nil)
	return h.ID
}

func count(t *testing.T, core *app.App, actor app.Actor, id string, days map[string]int) {
	t.Helper()
	for day, n := range days {
		_, err := core.SetDay(t.Context(), actor, id, day, n, false)
		expect(t, err, nil)
	}
}

// people lists the days of each person, such as "owner 2, member 1".
func people(c app.ChallengeProgress) string {
	var out []string
	for _, p := range c.People {
		out = append(out, fmt.Sprint(p.User.Username, " ", p.Days))
	}
	return strings.Join(out, ", ")
}

func TestSharedGoal(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h := groupHabit(t, core, owner, member, id, "2026-12-01", daily(1000))
	expect(t, core.CreateChallenge(t.Context(), on(owner, "2026-12-20"), id, challenge(h, domain.ChallengeTogether, "2026-12-20", "2026-12-29", 5000)), nil)
	count(t, core, owner, h, map[string]int{"2026-12-19": 9999, "2026-12-20": 1500, "2026-12-29": 300, "2026-12-30": 9999})
	count(t, core, member, h, map[string]int{"2026-12-25": 2000})

	see := func(actor app.Actor, want string) {
		t.Helper()
		c := detail(t, core, actor, id).Challenges[0]
		if got := fmt.Sprint(c.Sum, c.Own, c.Contributors, len(c.People)); got != want {
			t.Errorf("sum, own part, contributors and people are %s, want %s", got, want)
		}
	}
	see(on(owner, "2026-12-19"), "0 0 0 0") // not begun yet
	see(on(owner, "2026-12-25"), "3500 1500 2 0")
	see(owner, "3800 1800 2 0")
	see(member, "3800 2000 2 0")

	// The entries follow whoever leaves, and come back with them.
	expect(t, core.LeaveHabit(t.Context(), member, h), nil)
	see(member, "1800 0 1 0")
	expect(t, core.RejoinHabit(t.Context(), member, h, archived(t, core, member)[0].ID, 0, ""), nil)
	see(member, "3800 2000 2 0")
}

func TestChallengeCountsCompletedDays(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	weekly := daily(2)
	weekly.Rule.Kind, weekly.Rule.Times = "weekly", 1
	h := groupHabit(t, core, owner, member, id, "2026-12-01", weekly)
	expect(t, core.CreateChallenge(t.Context(), on(owner, "2026-12-20"), id, challenge(h, domain.ChallengeEveryone, "2026-12-21", "2026-12-29", 3)), nil)
	count(t, core, owner, h, map[string]int{"2026-12-20": 2, "2026-12-21": 2, "2026-12-22": 1, "2026-12-23": 5, "2026-12-26": 2, "2026-12-27": 4, "2026-12-30": 9})
	count(t, core, member, h, map[string]int{"2026-12-21": 1})

	// Days before the change keep the old target.
	weekly.Rule.Target = 4
	expect(t, core.UpdateHabit(t.Context(), on(owner, "2026-12-25"), h, weekly), nil)

	_, err := core.JoinGroup(t.Context(), outsider, detail(t, core, owner, id).JoinToken)
	expect(t, err, nil)
	see := func(today, want string) {
		t.Helper()
		if got := people(detail(t, core, on(member, today), id).Challenges[0]); got != want {
			t.Errorf("on %s: %q, want %q", today, got, want)
		}
	}
	see("2026-12-20", "")
	see("2026-12-21", "owner 1, member 0")
	see("2026-12-30", "owner 3, member 0")

	// Whoever joins after the end is not part of it, whoever joins before counts from then on.
	expect(t, core.JoinHabit(t.Context(), outsider, h, 0, ""), nil)
	see("2026-12-30", "owner 3, member 0")
	expect(t, core.LeaveHabit(t.Context(), outsider, h), nil)
	expect(t, core.JoinHabit(t.Context(), on(outsider, "2026-12-28"), h, 0, ""), nil)
	count(t, core, outsider, h, map[string]int{"2026-12-28": 4})
	see("2026-12-30", "owner 3, member 0, outsider 1")

	expect(t, core.LeaveHabit(t.Context(), owner, h), nil)
	see("2026-12-30", "member 0, outsider 1")
	expect(t, core.RejoinHabit(t.Context(), owner, h, archived(t, core, owner)[0].ID, 0, ""), nil)
	see("2026-12-30", "owner 3, member 0, outsider 1")
}

func TestChallengeToQuit(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h := groupHabit(t, core, owner, member, id, "2026-12-22", quitting())
	expect(t, core.CreateChallenge(t.Context(), owner, id, challenge(h, domain.ChallengeTogether, "2026-12-20", "2026-12-31", 5)), domain.ErrInvalid)
	expect(t, core.CreateChallenge(t.Context(), owner, id, challenge(h, domain.ChallengeEveryone, "2026-12-20", "2026-12-31", 5)), nil)
	log(t, core, member, h, "2026-12-23")
	see := func(today, want string) {
		t.Helper()
		if got := people(detail(t, core, on(owner, today), id).Challenges[0]); got != want {
			t.Errorf("on %s: %q, want %q", today, got, want)
		}
	}
	see("2026-12-22", "owner 0, member 0") // a day counts once it is over
	see("2026-12-30", "owner 8, member 7")

	// The time away counts neither way, and the archive freezes everything.
	expect(t, core.LeaveHabit(t.Context(), on(member, "2026-12-25"), h), nil)
	expect(t, core.RejoinHabit(t.Context(), on(member, "2026-12-28"), h, archived(t, core, member)[0].ID, 0, ""), nil)
	see("2026-12-30", "owner 8, member 4")
	expect(t, core.ArchiveHabit(t.Context(), owner, h), nil)
	see("2027-01-05", "owner 8, member 4")
}

func TestWhoMayChangeChallenges(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	h := groupHabit(t, core, owner, member, id, "2026-12-01", daily(1))
	other := groupHabit(t, core, owner, member, id, "2026-12-01", daily(1))
	personal := create(t, core, owner, "Mine").ID
	c := challenge(h, domain.ChallengeEveryone, "2026-12-30", "2027-01-08", 5)
	add := func(actor app.Actor, c domain.Challenge) error {
		return core.CreateChallenge(t.Context(), actor, id, c)
	}
	expect(t, add(member, c), domain.ErrForbidden)
	expect(t, add(outsider, c), domain.ErrNotFound)
	expect(t, add(owner, challenge(personal, c.Kind, c.From, c.Until, 5)), domain.ErrNotFound)
	expect(t, add(owner, c), nil)
	c = detail(t, core, member, id).Challenges[0].Challenge

	expect(t, core.UpdateChallenge(t.Context(), member, id, c), domain.ErrForbidden)
	expect(t, core.UpdateChallenge(t.Context(), outsider, id, c), domain.ErrNotFound)
	expect(t, core.DeleteChallenge(t.Context(), member, id, c.ID), domain.ErrForbidden)
	expect(t, core.DeleteChallenge(t.Context(), outsider, id, c.ID), domain.ErrNotFound)
	foreign, err := core.CreateGroup(t.Context(), owner, "Another")
	expect(t, err, nil)
	expect(t, core.UpdateChallenge(t.Context(), owner, foreign.ID, c), domain.ErrNotFound)
	expect(t, core.DeleteChallenge(t.Context(), owner, foreign.ID, c.ID), domain.ErrNotFound)

	edit := func(today string, change func(*domain.Challenge)) error {
		next := c
		change(&next)
		return core.UpdateChallenge(t.Context(), on(owner, today), id, next)
	}
	switched := func(n *domain.Challenge) { n.HabitID, n.Kind, n.Target = other, domain.ChallengeTogether, 500 }
	expect(t, edit("2026-12-30", switched), domain.ErrInvalid) // it has started
	expect(t, edit("2026-12-29", switched), nil)
	expect(t, edit("2026-12-29", func(n *domain.Challenge) { n.Name, n.Until, n.Target = " Winter ", "2027-02-28", 40 }), nil)
	c = detail(t, core, member, id).Challenges[0].Challenge
	if c.Name != "Winter" || c.HabitID != h || c.Until != "2027-02-28" || c.Target != 40 {
		t.Errorf("after the edit: %+v", c)
	}
	// A start of long ago can stay, but not move.
	expect(t, edit("2027-02-20", func(n *domain.Challenge) { n.Target = 45 }), nil)
	expect(t, edit("2027-02-20", func(n *domain.Challenge) { n.From = "2026-12-31" }), domain.ErrInvalid)
	expect(t, edit("2027-03-01", func(n *domain.Challenge) { n.Until = "2027-03-05" }), domain.ErrForbidden) // it has ended

	// In the archive it can only be deleted.
	expect(t, core.ArchiveHabit(t.Context(), owner, h), nil)
	expect(t, edit("2026-12-30", func(*domain.Challenge) {}), domain.ErrForbidden)
	expect(t, add(owner, challenge(h, domain.ChallengeEveryone, "2026-12-30", "2027-01-08", 5)), domain.ErrForbidden)
	expect(t, core.DeleteChallenge(t.Context(), owner, id, c.ID), nil)
	expect(t, core.DeleteChallenge(t.Context(), owner, id, c.ID), domain.ErrNotFound)

	// It goes with its habit.
	expect(t, add(owner, challenge(other, domain.ChallengeTogether, "2026-12-30", "2027-01-08", 5)), nil)
	expect(t, core.ArchiveHabit(t.Context(), owner, other), nil)
	expect(t, core.DeleteHabit(t.Context(), owner, other), nil)
	if left := detail(t, core, owner, id).Challenges; len(left) != 0 {
		t.Errorf("left: %+v", left)
	}
}

func TestChallengeLimitsAndOrder(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h := groupHabit(t, core, owner, member, id, "2026-12-01", daily(1))
	add := func(today, name, from, until string) error {
		c := challenge(h, domain.ChallengeTogether, from, until, 1)
		c.Name = name
		return core.CreateChallenge(t.Context(), on(owner, today), id, c)
	}
	for i := range 12 {
		day := streak.AddDays("2026-12-01", i)
		expect(t, add(day, fmt.Sprint("past", i), day, day), nil)
	}
	expect(t, add("2026-12-30", "later", "2027-01-05", "2027-01-06"), nil)
	expect(t, add("2026-12-30", "soon", "2026-12-31", "2027-03-01"), nil)
	expect(t, add("2026-12-30", "long", "2026-12-01", "2027-01-31"), nil)
	expect(t, add("2026-12-30", "short", "2026-12-30", "2026-12-30"), nil)
	var got []string
	for _, c := range detail(t, core, member, id).Challenges {
		got = append(got, c.Name)
	}
	if want := "short long soon later past11 past10 past9 past8 past7 past6 past5 past4 past3 past2"; strings.Join(got, " ") != want {
		t.Errorf("order %v, want %s", got, want)
	}
	for range domain.MaxChallenges - 4 {
		expect(t, add("2026-12-30", "", "2026-12-30", "2026-12-31"), nil)
	}
	expect(t, add("2026-12-30", "", "2026-12-30", "2026-12-31"), domain.ErrTooManyChallenges)
	expect(t, add("2026-12-31", "", "2026-12-31", "2026-12-31"), nil) // "short" has ended
}
