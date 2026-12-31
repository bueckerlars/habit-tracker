package streak

import (
	"slices"
	"testing"
)

func TestOwnTargets(t *testing.T) {
	rule := func(from string, target int) Rule { return Rule{From: from, Kind: "daily", Target: target} }
	group := []Rule{rule("2000-01-01", 10), rule("2026-12-10", 20), rule("2026-12-20", 30)}

	targets := ChangeTarget(nil, 0, "2026-12-01")
	if targets != nil {
		t.Errorf("following the group leaves %v", targets)
	}
	targets = ChangeTarget(targets, 5, "2026-12-05")
	targets = ChangeTarget(targets, 7, "2026-12-15")
	targets = ChangeTarget(targets, 5, "2026-12-15") // back on the same day
	targets = ChangeTarget(targets, 0, "2026-12-25")
	if want := []Target{{"2026-12-05", 5}, {"2026-12-25", 0}}; !slices.Equal(targets, want) {
		t.Errorf("targets %v, want %v", targets, want)
	}
	// What the group changes in the meantime is no change for this person.
	own := WithTargets(group, targets)
	if want := []Rule{rule("2000-01-01", 10), rule("2026-12-05", 5), rule("2026-12-25", 30)}; !slices.Equal(own, want) {
		t.Errorf("rules %v, want %v", own, want)
	}

	// Moved to another habit, each day before the move keeps its target.
	other := []Rule{rule("2000-01-01", 10), rule("2026-12-12", 5)}
	moved := WithTargets(other, KeepTargets(own, other, "2026-12-30"))
	for day := "2026-12-01"; day < "2026-12-30"; day = AddDays(day, 1) {
		if got, want := RuleOn(moved, day).Target, RuleOn(own, day).Target; got != want {
			t.Errorf("target on %s is %d, want %d", day, got, want)
		}
	}
	if got := RuleOn(moved, "2026-12-30").Target; got != 5 {
		t.Errorf("target after the move is %d", got)
	}
}
