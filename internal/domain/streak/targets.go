package streak

import "slices"

// Target is what one person wants to reach on each day from a given one on, instead of
// the target of the rules. 0 = that of the rules again.
type Target struct {
	From   string `json:"from"`
	Target int    `json:"target"`
}

// CurrentTarget returns the latest of someone's own targets, or 0 if that of the rules applies.
func CurrentTarget(targets []Target) int {
	if len(targets) == 0 {
		return 0
	}
	return targets[len(targets)-1].Target
}

// ChangeTarget is Change for own targets.
func ChangeTarget(targets []Target, next int, day string) []Target {
	var out []Target
	for _, t := range targets {
		if t.From < day {
			out = append(out, t)
		}
	}
	if CurrentTarget(out) != next {
		out = append(out, Target{day, next})
	}
	return out
}

// WithTargets returns the rules that apply to a person with own targets.
func WithTargets(rules []Rule, targets []Target) []Rule {
	if len(targets) == 0 {
		return rules
	}
	days := make([]string, 0, len(rules)+len(targets))
	for _, r := range rules {
		days = append(days, r.From)
	}
	for _, t := range targets {
		days = append(days, t.From)
	}
	slices.Sort(days)
	var out []Rule
	own := 0
	for _, day := range slices.Compact(days) {
		if len(targets) > 0 && targets[0].From == day {
			own, targets = targets[0].Target, targets[1:]
		}
		r := RuleOn(rules, day)
		r.From = day
		if own > 0 {
			r.Target = own
		}
		if len(out) > 0 {
			last := out[len(out)-1]
			last.From = day
			if last == r { // not a change for this person, so it must not count as one
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// KeepTargets returns own targets for the rules of another habit, with which the days
// before until are still measured by those of the habit they come from.
func KeepTargets(from, to []Rule, until string) []Target {
	var days []string
	for _, r := range slices.Concat(from, to) {
		if r.From < until {
			days = append(days, r.From)
		}
	}
	slices.Sort(days)
	var out []Target
	for _, day := range slices.Compact(days) {
		target := RuleOn(from, day).Target
		if target == RuleOn(to, day).Target {
			target = 0
		}
		out = ChangeTarget(out, target, day)
	}
	return ChangeTarget(out, 0, until)
}
