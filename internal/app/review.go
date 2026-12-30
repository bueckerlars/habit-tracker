package app

import (
	"context"
	"slices"
	"strconv"
	"time"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// Review sums up one calendar year of a person. Except for Clean it leaves out habits to quit.
type Review struct {
	FirstYear   int                     // with anything to look back on
	ActiveDays  int                     // with something done
	Done        int                     // over all habits, at most once per habit and day
	Streak      *ReviewStreak           // nil if nothing was done
	Regular     *ReviewRate             // nil if no habit was expected often enough and done at least half of the time
	BestWeekday int                     // 0 = Monday; -1 if no weekday stands out
	BestMonth   int                     // 0 = January; -1 if no month stands out
	Clean       []ReviewClean           // habits to quit
	Days        map[string]streak.Share // over all habits; of the habits to quit if nothing else was done
}

type ReviewStreak struct {
	Habit  domain.Habit
	Length int
	Weekly bool // counted in weeks
}

type ReviewRate struct {
	Habit domain.Habit
	Rate  int // percent
}

type ReviewClean struct {
	Habit domain.Habit
	Days  int
}

// minExpected is how many days a habit must have been expected to be called regular.
const minExpected = 30

// Review looks back on one year of the actor.
func (a *App) Review(ctx context.Context, actor Actor, year int) (Review, error) {
	return view(ctx, a, func(tx Tx) (Review, error) {
		from, until, ok := calendarYear(actor, year)
		if !ok {
			return Review{}, domain.ErrNotFound
		}
		habits, err := trackedHabits(tx, actor, from, until)
		return reviewYear(habits, from, min(until, actor.Today), actor.Today), err
	})
}

// reviewYear computes a review without the database.
func reviewYear(habits []tracked, from, until, today string) Review {
	r := Review{BestWeekday: -1, BestMonth: -1}
	firstDay := today
	shares, quitShares := dayShares{}, dayShares{}
	var weekdays [7]int
	var months [12]int
	var bestShare float64
	var bestExpected, bestStreak int // in days
	for _, h := range habits {
		quit := h.rules[0].Quit()
		if quit {
			firstDay = min(firstDay, h.start)
		} else if h.firstEntry != "" { // without entries there is nothing to look back on
			firstDay = min(firstDay, h.firstEntry)
		}

		var done, expected, kept int
		for o := range h.outcomes(from, until, today) {
			if quit {
				quitShares.add(o)
				if o.Done {
					done++
				}
				continue
			}
			shares.add(o)
			if o.Counts && streak.RuleOn(h.rules, o.Day).Kind != "weekly" {
				expected++
				if o.Done {
					kept++
				}
			}
			if o.Done {
				done++
				date, _ := time.Parse(streak.DayFormat, o.Day)
				weekdays[(int(date.Weekday())+6)%7]++
				months[date.Month()-1]++
			}
		}
		if quit {
			if done > 0 {
				r.Clean = append(r.Clean, ReviewClean{h.Habit, done})
			}
			continue
		}
		r.Done += done
		if expected >= minExpected && 2*kept >= expected {
			share := float64(kept) / float64(expected)
			if share > bestShare || share == bestShare && expected > bestExpected {
				bestShare, bestExpected = share, expected
				r.Regular = &ReviewRate{h.Habit, int(100 * share)} // rounded down, so that 100 means always
			}
		}
		if done > 0 {
			s := ReviewStreak{h.Habit, longestIn(h, from, until), streak.RuleOn(h.rules, until).Kind == "weekly"}
			days := s.Length
			if s.Weekly {
				days *= 7
			}
			if days > bestStreak {
				bestStreak, r.Streak = days, &s
			}
		}
	}
	r.FirstYear, _ = strconv.Atoi(firstDay[:4])
	r.BestWeekday, r.BestMonth = standout(weekdays[:]), standout(months[:])
	for _, s := range shares {
		if s.Done > 0 {
			r.ActiveDays++
		}
	}
	r.Days = shares
	if r.ActiveDays == 0 {
		r.Days = quitShares
	}
	return r
}

// longestIn returns the longest streak within a range of days, as if nothing had been done outside of it.
func longestIn(h tracked, from, until string) int {
	return streak.Compute(h.rules, h.pauses, h.entries, max(h.start, from), until).Longest
}

// standout returns the index of the highest count, or -1 if two share it.
func standout(counts []int) int {
	highest := slices.Max(counts)
	i := slices.Index(counts, highest)
	if slices.Contains(counts[i+1:], highest) {
		return -1
	}
	return i
}
