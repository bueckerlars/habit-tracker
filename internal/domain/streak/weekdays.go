package streak

import (
	"iter"
	"time"
)

// Share is how much of what counted was done.
type Share struct{ Done, Of int }

// Add counts one outcome.
func (s Share) Add(done bool) Share {
	s.Of++
	if done {
		s.Done++
	}
	return s
}

// YearStart returns the first day of the rolling year grid: a Monday 52 weeks before this week.
func YearStart(today string) string { return AddDays(today, -52*7-weekday(today)) }

// weekday returns 0 for a Monday.
func weekday(day string) int {
	t, _ := time.Parse(DayFormat, day)
	return (int(t.Weekday()) + 6) % 7
}

// ByWeekday sums up days, Monday first. It returns nil if they span less than 4 weeks.
func ByWeekday(days map[string]Share) []Share {
	var first, last string
	sums := make([]Share, 7)
	for day, s := range days {
		if first == "" || day < first {
			first = day
		}
		last = max(last, day)
		sum := &sums[weekday(day)]
		sum.Done += s.Done
		sum.Of += s.Of
	}
	if first == "" || AddDays(first, 27) > last {
		return nil
	}
	return sums
}

// HabitByWeekday is ByWeekday for one habit with its current rule. No weekday is expected
// of a weekly habit and a relapse has no share, so for these each one is compared to the
// sum of all seven: the days done or, for a habit to quit, the relapses. nil without any.
func HabitByWeekday(rule Rule, outcomes iter.Seq[Outcome]) []Share {
	days := map[string]Share{}
	for o := range outcomes {
		if o.Counts {
			days[o.Day] = Share{}.Add(o.Done != rule.Quit())
		}
	}
	sums := ByWeekday(days)
	if rule.Kind != "weekly" && !rule.Quit() {
		return sums
	}
	total := 0
	for _, s := range sums {
		total += s.Done
	}
	if total == 0 {
		return nil
	}
	for i := range sums {
		sums[i].Of = total
	}
	return sums
}
