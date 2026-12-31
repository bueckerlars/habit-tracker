package app_test

import (
	"slices"
	"testing"

	"habit-tracker/internal/domain"
)

func water() domain.Details {
	d := daily(3000)
	d.Unit, d.Step, d.Amounts = "ml", 250, []int{500}
	return d
}

func TestOwnTargetInAGroup(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	h := groupHabit(t, core, owner, member, id, "2026-12-20", water())
	days := map[string]int{"2026-12-20": 2000, "2026-12-21": 2000, "2026-12-22": 2000, "2026-12-23": 2000}
	count(t, core, owner, h, days)
	count(t, core, member, h, days)
	expect(t, core.CreateChallenge(t.Context(), on(owner, "2026-12-20"), id, challenge(h, domain.ChallengeEveryone, "2026-12-20", "2026-12-30", 5)), nil)

	expect(t, core.SetOwn(t.Context(), on(member, "2026-12-22"), h, 2000, 100, nil, "ml"), nil)
	p := get(t, core, on(member, "2026-12-23"), h)
	if p.Total != 2 || p.Current != 2 || !p.DoneToday || p.Days["2026-12-21"].Level == 4 {
		t.Errorf("the target counts from its day on: %+v", p.Stats)
	}
	if d := p.Personal(); d.Rule.Target != 2000 || d.Step != 100 || len(d.Amounts) != 0 || p.Rule.Target != 3000 || p.Step != 250 {
		t.Errorf("own values %+v, those of the group %+v", d, p.Details)
	}
	if p := get(t, core, on(owner, "2026-12-23"), h); p.Total != 0 || p.Personal().Rule.Target != 3000 {
		t.Errorf("the owner has %+v", p.Stats)
	}
	if n := statistics(t, core, member, 2026).Days["2026-12-22"].Done; n != 1 {
		t.Errorf("%d done in the statistics", n)
	}

	// The others see the target but not the amounts, and the challenge counts by it.
	d := detail(t, core, owner, id)
	if got := people(d.Challenges[0]); got != "owner 0, member 2" {
		t.Errorf("challenge: %s", got)
	}
	seen := d.Habits[0].Participants[1].Habit
	if seen.Personal().Rule.Target != 2000 || seen.Own.Step != 0 || seen.Personal().Step != 250 {
		t.Errorf("the owner sees %+v", seen.Own)
	}
	if mine := detail(t, core, member, id).Habits[0].Participants[0].Habit; mine.Own.Any() {
		t.Errorf("my values show for the owner: %+v", mine.Own)
	}
	if !d.Habits[0].SomeOwn || detail(t, core, member, id).Habits[0].SomeOwn {
		t.Error("only the owner has to know that someone has own values")
	}

	// Sorting the list or changing the habit of the group does not touch them, not even if they become the same.
	expect(t, core.ReorderHabits(t.Context(), member, []string{h}), nil)
	same := water()
	same.Rule.Target = 2000
	expect(t, core.UpdateHabit(t.Context(), on(owner, "2026-12-24"), h, same), nil)
	expect(t, core.SetOwn(t.Context(), on(member, "2026-12-24"), h, 2000, 100, nil, "ml"), nil)
	expect(t, core.UpdateHabit(t.Context(), on(owner, "2026-12-25"), h, water()), nil)
	if d := get(t, core, member, h).Personal(); d.Rule.Target != 2000 || d.Step != 100 {
		t.Errorf("own values became %+v", d)
	}
	// Entering those of the group means following it.
	expect(t, core.SetOwn(t.Context(), member, h, 3000, 250, []int{500}, "ml"), nil)
	if get(t, core, member, h).Own.Any() {
		t.Error("still own values")
	}

	for _, wrong := range []struct {
		target, step int
		amounts      []int
	}{{-1, 0, nil}, {domain.MaxCount + 1, 0, nil}, {0, -1, nil}, {0, 0, []int{5}}, {0, 1, []int{0}}, {0, 1, []int{1, 2, 3, 4}}} {
		expect(t, core.SetOwn(t.Context(), member, h, wrong.target, wrong.step, wrong.amounts, "ml"), domain.ErrInvalid)
	}
	expect(t, core.SetOwn(t.Context(), outsider, h, 5, 0, nil, "ml"), domain.ErrNotFound)
	expect(t, core.SetOwn(t.Context(), member, create(t, core, member, "Alone").ID, 5, 0, nil, ""), domain.ErrForbidden)
	expect(t, core.LeaveHabit(t.Context(), member, h), nil)
	expect(t, core.SetOwn(t.Context(), member, h, 5, 0, nil, "ml"), domain.ErrForbidden)
	expect(t, core.ArchiveHabit(t.Context(), owner, h), nil)
	expect(t, core.SetOwn(t.Context(), owner, h, 5, 0, nil, "ml"), domain.ErrForbidden)
}

func TestNewUnitEndsOwnValues(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h := groupHabit(t, core, owner, member, id, "2026-12-20", water())
	expect(t, core.SetOwn(t.Context(), on(member, "2026-12-20"), h, 2000, 100, nil, "ml"), nil)
	count(t, core, member, h, map[string]int{"2026-12-29": 2000, "2026-12-30": 2000})
	liters := water()
	liters.Unit, liters.Rule.Target, liters.Step, liters.Amounts = "l", 3, 1, nil
	expect(t, core.UpdateHabit(t.Context(), owner, h, liters), nil)
	p := get(t, core, member, h)
	if d := p.Personal(); d.Rule.Target != 3 || d.Step != 1 {
		t.Errorf("the values are %+v", d)
	}
	if p.Days["2026-12-29"].Level != 4 {
		t.Error("the past day lost its target")
	}
	// From a page that was loaded before.
	expect(t, core.SetOwn(t.Context(), member, h, 2000, 0, nil, "ml"), domain.ErrUnitChanged)
	expect(t, core.LeaveHabit(t.Context(), member, h), nil)
	expect(t, core.JoinHabit(t.Context(), member, h, 2000, "ml"), domain.ErrUnitChanged)
	expect(t, core.JoinHabit(t.Context(), member, h, 2, "l"), nil)
}

func TestOwnTargetWhenLeavingAndJoining(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	created, err := core.CreateGroupHabit(t.Context(), on(owner, "2026-12-20"), id, water())
	expect(t, err, nil)
	h := created.ID
	expect(t, core.JoinHabit(t.Context(), on(member, "2026-12-20"), h, domain.MaxCount+1, "ml"), domain.ErrInvalid)
	expect(t, core.JoinHabit(t.Context(), on(member, "2026-12-20"), h, 2000, "ml"), nil)
	expect(t, core.SetOwn(t.Context(), on(member, "2026-12-22"), h, 1000, 100, []int{200}, "ml"), nil)
	count(t, core, member, h, map[string]int{"2026-12-20": 2000, "2026-12-21": 1000, "2026-12-22": 1000, "2026-12-23": 1000})
	before := get(t, core, on(member, "2026-12-23"), h)

	// The export and the copy have the own values.
	data := export(t, core, member).Habits[0]
	if data.Rule.Target != 1000 || data.Step != 100 || len(data.Rules) != 3 || data.Rules[1].Target != 2000 {
		t.Errorf("exported %+v with %v", data.Details, data.Rules)
	}
	expect(t, core.LeaveHabit(t.Context(), on(member, "2026-12-24"), h), nil)
	kept := archived(t, core, member)[0]
	if kept.Rule.Target != 1000 || kept.Step != 100 || !slices.Equal(kept.Amounts, []int{200}) || kept.Own.Any() || kept.Total != before.Total || kept.Longest != before.Longest {
		t.Errorf("the copy has %+v and %+v", kept.Details, kept.Stats)
	}

	// Back again, past days keep their target and the chosen one counts from today.
	if previous := detail(t, core, member, id).Habits[0].Previous; len(previous) != 1 || previous[0].Differs {
		t.Errorf("offered %+v", previous)
	}
	expect(t, core.RejoinHabit(t.Context(), member, h, kept.ID, 1500, "ml"), nil)
	after := get(t, core, member, h)
	if after.Total != before.Total || after.Current != before.Current || after.Personal().Rule.Target != 1500 || after.Personal().Step != 250 {
		t.Errorf("%+v became %+v, own values %+v", before.Stats, after.Stats, after.Own)
	}
	p, err := core.AddToDay(t.Context(), member, h, "", nil)
	expect(t, err, nil)
	if p.Days[member.Today].Count != 250 {
		t.Errorf("one step adds %d", p.Days[member.Today].Count)
	}
}

func TestReturningToAnotherUnit(t *testing.T) {
	core, owner, member, _, id := newGroup(t)
	h := groupHabit(t, core, owner, member, id, "2026-12-20", water())
	expect(t, core.SetOwn(t.Context(), on(member, "2026-12-20"), h, 5, 0, nil, "ml"), nil)
	count(t, core, member, h, map[string]int{"2026-12-20": 5})
	expect(t, core.LeaveHabit(t.Context(), member, h), nil)
	liters := water()
	liters.Unit = "l"
	expect(t, core.UpdateHabit(t.Context(), owner, h, liters), nil)
	expect(t, core.RejoinHabit(t.Context(), member, h, archived(t, core, member)[0].ID, 0, "ml"), nil)
	if p := get(t, core, member, h); p.Total != 0 || len(p.Own.Targets) != 0 {
		t.Errorf("past days count by a target in another unit: %+v", p.Own)
	}
}
