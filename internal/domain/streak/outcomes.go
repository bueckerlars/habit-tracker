package streak

import (
	"iter"
	"time"
)

// Outcome tells how a day went, for statistics over many days or habits.
type Outcome struct {
	Day string
	// Counts reports whether something was expected or done. A weekly habit expects no
	// certain day, a pause nothing at all, and what is open today can still be done.
	Counts bool
	Done   bool // for a habit to quit: a finished day without a relapse
	Open   bool // due today and not done yet
	// Scheduled reports whether the schedule names this day, done or not. A weekly habit names none.
	Scheduled bool
}

// Outcomes goes through the days from one to another, both included, but not beyond the
// time in which the habit exists. rules, pauses, entries and start are those of Compute.
func Outcomes(rules []Rule, pauses []Pause, entries map[string]int, start, from, until, today string) iter.Seq[Outcome] {
	for d := range entries {
		start = min(start, d)
	}
	first, _ := time.Parse(DayFormat, max(start, from))
	last, _ := time.Parse(DayFormat, min(until, today))
	return func(yield func(Outcome) bool) {
		i := 0
		for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
			o := Outcome{Day: d.Format(DayFormat)}
			for i+1 < len(rules) && rules[i+1].From <= o.Day {
				i++
			}
			r, count, isPaused := rules[i], entries[o.Day], paused(pauses, o.Day)
			open := isPaused || o.Day == today
			weekday := (int(d.Weekday()) + 6) % 7
			o.Scheduled = r.Kind == "daily" || r.Kind == "weekdays" && r.Weekdays>>weekday&1 == 1
			switch {
			case r.Quit():
				o.Done = count == 0 && !open
				o.Counts = count > 0 || !open
			case count >= r.Target:
				o.Done, o.Counts = true, true
			default:
				due := o.Scheduled && !isPaused
				o.Counts, o.Open = due && !open, due && open
			}
			if !yield(o) {
				return
			}
		}
	}
}
