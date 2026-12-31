package domain

import (
	"strings"
	"unicode/utf8"

	"habit-tracker/internal/domain/streak"
)

// ChallengeKind tells what the target of a challenge means.
type ChallengeKind string

const (
	ChallengeTogether ChallengeKind = "together" // the sum of what all participants logged
	ChallengeEveryone ChallengeKind = "everyone" // completed days of each participant
)

const (
	MaxChallenges       = 20 // per group, without those that have ended
	ShownChallenges     = 10 // of those that have ended
	maxChallengeDays    = 366
	maxChallengeTarget  = 1_000_000_000
	maxChallengeBacklog = 31 // days a challenge can start in the past
)

// Challenge is a goal of a group about one of its habits, called shared goal or challenge
// depending on its kind.
type Challenge struct {
	ID          int64
	HabitID     string
	Kind        ChallengeKind
	Name        string // empty = that of the habit
	From, Until string // both days are included
	Target      int
}

// Normalize trims and validates a challenge about a habit with the given rule. keptFrom is the
// first day it had before an edit, which can be long ago, or empty.
func (c *Challenge) Normalize(rule streak.Rule, keptFrom, today string) error {
	c.Name = strings.TrimSpace(c.Name)
	if !streak.ValidDay(c.From) || !streak.ValidDay(c.Until) || utf8.RuneCountInString(c.Name) > 60 ||
		c.From != keptFrom && c.From < streak.AddDays(today, -maxChallengeBacklog) ||
		c.From > streak.AddDays(today, 2*366) ||
		c.Until < max(c.From, today) || c.Until > streak.AddDays(c.From, maxChallengeDays-1) || c.Target < 1 {
		return ErrInvalid
	}
	var ok bool
	switch c.Kind {
	case ChallengeTogether:
		ok = !rule.Quit() && c.Target <= maxChallengeTarget
	case ChallengeEveryone:
		ok = c.Target <= maxChallengeDays && streak.AddDays(c.From, c.Target-1) <= c.Until
	}
	if !ok {
		return ErrInvalid
	}
	return nil
}

// EntrySum is what one participant logged for a habit in some time.
type EntrySum struct {
	UserID int64
	Count  int
	Done   int // days on which the target was reached
}
