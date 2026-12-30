package app

import (
	"context"
	"fmt"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// Statistics are sums over all habits of a person, except those to quit.
type Statistics struct {
	Days     map[string]streak.Share // only days on which something counted
	Weekdays []streak.Share          // Monday first; only for the rolling year, nil with less than 4 weeks
	FirstDay string                  // of all habits, empty without any
	open     int                     // due today and not done yet
}

// Statistics covers a calendar year, or the rolling one if year is 0.
func (a *App) Statistics(ctx context.Context, actor Actor, year int) (Statistics, error) {
	from, until := streak.YearStart(actor.Today), actor.Today
	if year != 0 {
		from, until = fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-12-31", year)
		if !streak.ValidDay(from) || from < domain.FirstDay || from > actor.Today {
			return Statistics{}, domain.ErrInvalid
		}
	}
	return view(ctx, a, func(tx Tx) (Statistics, error) {
		s := Statistics{Days: map[string]streak.Share{}}
		habits, err := habitsWithArchive(tx, actor.UserID)
		if err != nil {
			return s, err
		}
		for _, h := range habits {
			if h.Rule.Quit() {
				continue
			}
			if err := s.add(tx, actor, h, from, until); err != nil {
				return s, err
			}
		}
		if year == 0 {
			s.Weekdays = streak.ByWeekday(s.Days) // what is still open is not a miss
		}
		if s.open > 0 {
			today := s.Days[actor.Today]
			today.Of += s.open
			s.Days[actor.Today] = today
		}
		return s, nil
	})
}

// add loads only the entries of the period, because all of many years would be slow.
func (s *Statistics) add(tx Tx, actor Actor, h domain.Habit, from, until string) error {
	p, err := tx.Participant(h.ID, actor.UserID)
	if err != nil {
		return err
	}
	start, err := tx.FirstEntry(h.ID, actor.UserID)
	if err != nil {
		return err
	}
	if start == "" || p.JoinedOn < start {
		start = p.JoinedOn
	}
	if s.FirstDay == "" || start < s.FirstDay {
		s.FirstDay = start
	}
	rules, err := tx.Rules(h.ID)
	if err != nil {
		return err
	}
	pauses, err := tx.Pauses(h.ID)
	if err != nil {
		return err
	}
	breaks, _, err := habitBreaks(tx, actor, h, p, pauses)
	if err != nil {
		return err
	}
	entries, err := tx.EntriesBetween(h.ID, actor.UserID, from, until)
	if err != nil {
		return err
	}
	for o := range streak.Outcomes(rules, append(pauses, breaks...), entries, start, from, until, actor.Today) {
		if o.Counts {
			s.Days[o.Day] = s.Days[o.Day].Add(o.Done)
		}
		if o.Open {
			s.open++
		}
	}
	return nil
}
