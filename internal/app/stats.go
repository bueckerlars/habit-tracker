package app

import (
	"cmp"
	"context"
	"fmt"
	"iter"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// tracked is one habit of a person with everything that statistics about a period need.
type tracked struct {
	domain.Habit
	rules      []streak.Rule
	pauses     []streak.Pause // breaks included
	entries    map[string]int // only those of the period
	start      string         // the first day that counts
	firstEntry string         // empty without any
}

// trackedHabits loads all habits that the actor takes part in, also archived ones. It leaves
// out the entries of other times, because all of many years would be slow.
func trackedHabits(tx Tx, actor Actor, from, until string) ([]tracked, error) {
	habits, err := habitsWithArchive(tx, actor.UserID)
	if err != nil {
		return nil, err
	}
	var out []tracked
	for _, h := range habits {
		p, err := tx.Participant(h.ID, actor.UserID)
		if err != nil {
			return nil, err
		}
		first, err := tx.FirstEntry(h.ID, actor.UserID)
		if err != nil {
			return nil, err
		}
		rules, err := rulesOf(tx, h.ID, p)
		if err != nil {
			return nil, err
		}
		pauses, err := tx.Pauses(h.ID)
		if err != nil {
			return nil, err
		}
		breaks, _, err := habitBreaks(tx, actor, h, p, pauses)
		if err != nil {
			return nil, err
		}
		entries, err := tx.EntriesBetween(h.ID, actor.UserID, from, until)
		if err != nil {
			return nil, err
		}
		out = append(out, tracked{h, rules, append(pauses, breaks...), entries, min(p.JoinedOn, cmp.Or(first, p.JoinedOn)), first})
	}
	return out, nil
}

func (h tracked) outcomes(from, until, today string) iter.Seq[streak.Outcome] {
	return streak.Outcomes(h.rules, h.pauses, h.entries, h.start, from, until, today)
}

// dayShares counts per day over several habits what was done of what counted.
type dayShares map[string]streak.Share

// add counts what is still open today as well, or one habit done of many would fill the day.
func (s dayShares) add(o streak.Outcome) {
	if o.Counts || o.Open {
		s[o.Day] = s[o.Day].Add(o.Done)
	}
}

// Statistics are sums over all habits of a person, except those to quit.
type Statistics struct {
	Days     map[string]streak.Share // only days on which something counted
	Weekdays []streak.Share          // Monday first; only for the rolling year, nil with less than 4 weeks
	FirstDay string                  // of all habits, empty without any
}

// Statistics covers a calendar year, or the rolling one if year is 0.
func (a *App) Statistics(ctx context.Context, actor Actor, year int) (Statistics, error) {
	from, until := streak.YearStart(actor.Today), actor.Today
	if year != 0 {
		var ok bool
		if from, until, ok = calendarYear(actor, year); !ok {
			return Statistics{}, domain.ErrInvalid
		}
	}
	return view(ctx, a, func(tx Tx) (s Statistics, err error) {
		habits, err := trackedHabits(tx, actor, from, until)
		days, closed := dayShares{}, dayShares{} // what is still open is not a miss of this weekday
		for _, h := range habits {
			if h.Rule.Quit() {
				continue
			}
			if s.FirstDay == "" || h.start < s.FirstDay {
				s.FirstDay = h.start
			}
			for o := range h.outcomes(from, until, actor.Today) {
				days.add(o)
				if !o.Open {
					closed.add(o)
				}
			}
		}
		s.Days = days
		if year == 0 {
			s.Weekdays = streak.ByWeekday(closed)
		}
		return s, err
	})
}

// calendarYear returns the first and last day of a year in which something can have been logged.
func calendarYear(actor Actor, year int) (from, until string, ok bool) {
	from, until = fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-12-31", year)
	return from, until, streak.ValidDay(from) && from >= domain.FirstDay && from <= actor.Today
}
