// Package streak computes streaks and statistics. It is pure: no database, no clock.
package streak

import (
	"math"
	"time"
)

// DayFormat is how days are stored and exchanged; such strings sort by date.
const DayFormat = "2006-01-02"

// ValidDay reports whether d is a real date in DayFormat.
func ValidDay(d string) bool {
	_, err := time.Parse(DayFormat, d)
	return err == nil
}

// AddDays returns the day n days after a valid day d.
func AddDays(d string, n int) string {
	t, _ := time.Parse(DayFormat, d)
	return t.AddDate(0, 0, n).Format(DayFormat)
}

// DayEnds is the hour at which a day ends: what is logged after midnight still belongs to the evening.
const DayEnds = 4

// Today returns the day that counts at the given time on someone's clock.
func Today(local time.Time) string {
	day := local.Format(DayFormat)
	if local.Hour() < DayEnds {
		return AddDays(day, -1)
	}
	return day
}

// Rule is a schedule and target in force from a given day.
type Rule struct {
	From     string
	Kind     string // daily, weekdays, weekly, quit
	Weekdays int    // bitmask, bit 0 = Monday
	Times    int    // per week, for weekly
	Target   int
}

// Quit reports whether the habit is something to stop: an entry is a relapse. All
// rules of a habit agree on that.
func (r Rule) Quit() bool { return r.Kind == "quit" }

// RuleOn returns the rule in force on a day. The first one also applies to all days before it.
func RuleOn(rules []Rule, day string) Rule {
	current := rules[0]
	for _, r := range rules[1:] {
		if r.From <= day {
			current = r
		}
	}
	return current
}

// Change returns the rules after switching to next on a given day. It replaces
// changes from the same day or later (today can go back when travelling west)
// and leaves no trace if next is what applied before.
func Change(rules []Rule, next Rule, day string) []Rule {
	next.From = day
	var out []Rule
	for _, r := range rules {
		if r.From < day {
			out = append(out, r)
		}
	}
	if len(out) > 0 {
		last := out[len(out)-1]
		last.From = day
		if last == next {
			return out
		}
	}
	return append(out, next)
}

// Pause covers [Start, End); an empty End means it is still running.
type Pause struct{ Start, End string }

// Covers reports whether day d lies in the pause.
func (p Pause) Covers(d string) bool { return d >= p.Start && (p.End == "" || d < p.End) }

type Day struct {
	Count int
	Level int // 1-4, 4 = target reached; 0 for a relapse
}

// Stats counts streaks in weeks if the current rule is weekly, otherwise in days.
type Stats struct {
	Current   int
	Longest   int
	Total     int
	Rate      int // percent, last 30 days; -1 if nothing was expected
	Due       bool
	Paused    bool // today lies in a pause
	WeekDone  int
	DoneToday bool
	Days      map[string]Day
	Since     string // first day that can be clean, only for a habit to quit

	Milestones     []Milestone // those that Longest covers, in the unit of the streaks
	NextMilestones []int       // the first ones that Longest does not cover
	MilestoneToday int         // the one that the current streak reached today, also if not for the first time; or 0
}

func paused(pauses []Pause, d string) bool {
	for _, p := range pauses {
		if p.Covers(d) {
			return true
		}
	}
	return false
}

// Compute walks every day from the first one up to today. rules must be
// non-empty and sorted; the first also applies to all days before it.
func Compute(rules []Rule, pauses []Pause, entries map[string]int, start, today string) Stats {
	s := Stats{Days: make(map[string]Day, len(entries))}
	start = min(start, today) // after travelling west, today can be before the start
	for d := range entries {
		start = min(start, d)
	}
	if rules[0].Quit() {
		return computeQuit(pauses, entries, start, today)
	}
	first, _ := time.Parse(DayFormat, start)
	last, _ := time.Parse(DayFormat, today)
	windowStart := last.AddDate(0, 0, -29)

	// Runs are counted in both units so they survive a switch between them.
	runDays, runWeeks := newRun(dayMilestones), newRun(weekMilestones)
	weekCounted := false // this week is already part of runWeeks
	extend := func(days int, dayReached, weekReached time.Time) {
		runDays.extend(days, dayReached)
		if !weekCounted {
			runWeeks.extend(1, weekReached)
			weekCounted = true
		}
	}
	reset := func() { runDays.length, runWeeks.length, weekCounted = 0, 0, false }

	var weekDone, segmentDone int // segment = the part of the week under a weekly rule
	var lastDone, metOn time.Time // in the segment; metOn = the day that reached the weekly goal
	var expected, achieved float64
	// The segment's share of the weekly goal inside the 30 days, with and without paused days.
	var segmentShare, segmentExpected float64
	wholeWeek := false // the week ran under one rule without pauses, so it can break the streak
	i := 0
	var date []byte // reused, because a string for each day of many years would be slow
	for d := first; !d.After(last); d = d.Add(24 * time.Hour) {
		date = d.AppendFormat(date[:0], DayFormat)
		isToday := d.Equal(last)
		weekday := (int(d.Weekday()) + 6) % 7
		if weekday == 0 {
			weekDone, segmentDone, segmentShare, segmentExpected, weekCounted, wholeWeek = 0, 0, 0, 0, false, true
		}
		for i+1 < len(rules) && rules[i+1].From <= string(date) {
			i++
			if weekday != 0 {
				wholeWeek = false
			}
		}
		r := rules[i]
		isPaused := len(pauses) > 0 && paused(pauses, string(date))
		if isPaused {
			wholeWeek = false
		}
		count := entries[string(date)]
		done := count >= r.Target
		if count > 0 {
			level := 4
			if !done {
				level = (count*3 + r.Target - 1) / r.Target
			}
			s.Days[string(date)] = Day{count, level}
		}
		if done {
			s.Total++
			weekDone++
		}

		inWindow := !d.Before(windowStart)
		scheduled := r.Kind == "daily" || r.Kind == "weekdays" && r.Weekdays>>weekday&1 == 1
		if r.Kind == "weekly" {
			if done {
				segmentDone++
				lastDone = d
			}
			if weekDone < r.Times {
				metOn = time.Time{} // also if the goal was raised after it was met
			} else if metOn.IsZero() {
				metOn = d
			}
			if inWindow {
				segmentShare += float64(r.Times) / 7
				if !isPaused {
					segmentExpected += float64(r.Times) / 7
				}
			}
			changesTomorrow := i+1 < len(rules) && rules[i+1].Kind != "weekly" &&
				rules[i+1].From == d.AddDate(0, 0, 1).Format(DayFormat)
			if weekday == 6 || isToday || changesTomorrow {
				met := weekDone >= r.Times
				if met {
					extend(segmentDone, lastDone, metOn)
				} else if weekday == 6 && !isToday && wholeWeek {
					reset()
				}
				if met || !isToday { // an open week does not lower the rate
					got := segmentShare * min(1, float64(weekDone)/float64(r.Times))
					achieved += got
					expected += max(got, segmentExpected) // a pause lowers what is expected, never what was done
				}
				segmentDone, segmentShare, segmentExpected = 0, 0, 0 // another weekly part can follow in the same week
				metOn = time.Time{}
			}
		} else if scheduled {
			if done {
				extend(1, d, d)
			} else if !isToday && !isPaused {
				reset()
			}
			if inWindow && (done || !isToday && !isPaused) {
				expected++
				if done {
					achieved++
				}
			}
		}

		if isToday {
			s.DoneToday = done
			s.WeekDone = weekDone
			s.Due = scheduled
			if r.Kind == "weekly" {
				before := weekDone
				if done {
					before--
				}
				s.Due = before < r.Times
			}
			s.Paused = isPaused
			s.Due = s.Due && !isPaused
		}
	}

	if rules[i].Kind == "weekly" {
		runWeeks.addTo(&s, last)
	} else {
		runDays.addTo(&s, last)
	}
	s.Rate = -1
	if expected > 0 {
		s.Rate = int(math.Round(100 * achieved / expected))
	}
	return s
}

// computeQuit counts clean days, which are those without an entry. A day counts once it
// is over, paused days count neither way, and a relapse always does. Nothing is ever due.
func computeQuit(pauses []Pause, entries map[string]int, start, today string) Stats {
	s := Stats{Days: make(map[string]Day, len(entries)), Since: start, Rate: -1}
	first, _ := time.Parse(DayFormat, start)
	last, _ := time.Parse(DayFormat, today)
	windowStart := last.AddDate(0, 0, -29)
	run := newRun(dayMilestones)
	var clean, relapses int // in the last 30 days
	var date []byte         // reused as in Compute
	for d := first; !d.After(last); d = d.Add(24 * time.Hour) {
		date = d.AppendFormat(date[:0], DayFormat)
		inWindow := !d.Before(windowStart) && d.Before(last)
		if count := entries[string(date)]; count > 0 {
			s.Days[string(date)] = Day{Count: count}
			run.length = 0
			if inWindow {
				relapses++
			}
		} else if d.Before(last) && !paused(pauses, string(date)) {
			run.extend(1, d.Add(24*time.Hour)) // the day counts once it is over
			s.Total++
			if inWindow {
				clean++
			}
		}
	}
	run.addTo(&s, last)
	if clean+relapses > 0 {
		s.Rate = int(math.Round(100 * float64(clean) / float64(clean+relapses)))
	}
	return s
}
