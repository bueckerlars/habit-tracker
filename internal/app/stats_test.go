package app_test

import (
	"maps"
	"slices"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func statistics(t *testing.T, core *app.App, actor app.Actor, year int) app.Statistics {
	t.Helper()
	s, err := core.Statistics(t.Context(), actor, year)
	expect(t, err, nil)
	return s
}

func TestStatistics(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	if s := statistics(t, core, actor, 0); s.FirstDay != "" || len(s.Days) != 0 || s.Weekdays != nil {
		t.Errorf("without habits: %+v", s)
	}
	early := on(actor, "2026-12-24")
	run := create(t, core, early, "Run").ID
	old := create(t, core, early, "Old").ID
	weekly := daily(1)
	weekly.Rule = streak.Rule{Kind: "weekly", Times: 2, Target: 1}
	gym, err := core.CreateHabit(t.Context(), early, weekly)
	expect(t, err, nil)
	smoking, err := core.CreateHabit(t.Context(), early, quitting())
	expect(t, err, nil)

	log(t, core, actor, run, "2026-12-24", "2026-12-26", "2026-12-30")
	log(t, core, actor, old, "2026-12-24")
	log(t, core, actor, gym.ID, "2026-12-24", "2026-12-28")
	log(t, core, actor, smoking.ID, "2026-12-27")
	expect(t, core.ArchiveHabit(t.Context(), on(actor, "2026-12-26"), old), nil)
	expect(t, core.AddBreak(t.Context(), actor, "", "2026-12-26", "2026-12-27"), nil)

	s := statistics(t, core, actor, 0)
	want := map[string]streak.Share{
		"2026-12-24": {Done: 3, Of: 3},
		"2026-12-25": {Done: 0, Of: 2},
		"2026-12-26": {Done: 1, Of: 1}, // on a break, but done
		"2026-12-28": {Done: 1, Of: 2},
		"2026-12-29": {Done: 0, Of: 1},
		"2026-12-30": {Done: 1, Of: 1},
	}
	if !maps.Equal(s.Days, want) || s.FirstDay != "2026-12-24" || s.Weekdays != nil {
		t.Errorf("got %+v, want %v", s, want)
	}

	// An entry in an earlier year makes the habit start there.
	log(t, core, actor, run, "2024-12-30")
	s = statistics(t, core, actor, 2024)
	if want := map[string]streak.Share{"2024-12-30": {Done: 1, Of: 1}, "2024-12-31": {Of: 1}}; !maps.Equal(s.Days, want) || s.FirstDay != "2024-12-30" || s.Weekdays != nil {
		t.Errorf("2024: got %+v, want %v", s, want)
	}
	if s = statistics(t, core, actor, 2025); len(s.Days) != 365 || s.Days["2025-06-01"] != (streak.Share{Of: 1}) {
		t.Errorf("2025: %d days", len(s.Days))
	}
	if s = statistics(t, core, actor, 2023); len(s.Days) != 0 {
		t.Errorf("2023: %v", s.Days)
	}
	// 52 weeks and 2 days: Mondays and Tuesdays have one more, Wednesday has today. Two days are on the break.
	s = statistics(t, core, actor, 0)
	if want := []streak.Share{{Done: 1, Of: 54}, {Of: 53}, {Done: 1, Of: 53}, {Done: 3, Of: 54}, {Of: 53}, {Done: 1, Of: 52}, {Of: 51}}; !slices.Equal(s.Weekdays, want) {
		t.Errorf("weekdays %v, want %v", s.Weekdays, want)
	}
	for _, year := range []int{-1, 1999, 2027, 12345} {
		_, err := core.Statistics(t.Context(), actor, year)
		expect(t, err, domain.ErrInvalid)
	}
}

func TestStatisticsAreOnlyAboutMe(t *testing.T) {
	core, owner, member, outsider, id := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), on(owner, "2026-11-01"), id, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), on(member, "2026-12-28"), h.ID, 0, ""), nil)
	log(t, core, member, h.ID, "2026-12-29")

	if s := statistics(t, core, member, 0); !maps.Equal(s.Days, map[string]streak.Share{"2026-12-28": {Of: 1}, "2026-12-29": {Done: 1, Of: 1}, "2026-12-30": {Of: 1}}) { // today is still open
		t.Errorf("member: %v", s.Days)
	}
	if s := statistics(t, core, outsider, 0); len(s.Days) != 0 {
		t.Errorf("outsider: %v", s.Days)
	}
	if get(t, core, owner, h.ID).Weekdays == nil {
		t.Error("the owner must see their own weekdays")
	}
	mp, err := core.MemberHabit(t.Context(), member, id, h.ID, owner.UserID)
	expect(t, err, nil)
	if mp.Habit.Weekdays != nil {
		t.Error("nobody sees the statistics of others")
	}
}
