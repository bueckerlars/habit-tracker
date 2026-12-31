package domain

import "habit-tracker/internal/domain/streak"

// MaxBreaks is how many breaks one person can have, because every page checks all of them.
const MaxBreaks = 200

// Break is a time in which nothing is due for one person.
type Break struct {
	ID      int64
	HabitID string // empty = all habits of the person
	streak.Pause
}

// NewBreak validates a break from its first to its last day. Without a last day it runs until it is ended.
func NewBreak(habitID string, from, until, today string) (Break, error) {
	b := Break{HabitID: habitID, Pause: streak.Pause{Start: from}}
	latest := streak.AddDays(today, 2*366)
	if !streak.ValidDay(from) || from < FirstDay || from > latest {
		return b, ErrInvalid
	}
	if until != "" {
		if !streak.ValidDay(until) || until < from || until > latest {
			return b, ErrInvalid
		}
		b.End = streak.AddDays(until, 1)
	}
	return b, nil
}
