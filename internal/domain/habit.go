package domain

import (
	"slices"
	"strings"
	"unicode/utf8"

	"habit-tracker/internal/domain/streak"
)

var colors = []string{"green", "blue", "purple", "pink", "red", "orange", "yellow", "teal"}

// MaxHabits is how many habits one person can create, so that nobody slows down the server.
const MaxHabits = 200

// Limits for imported habits, because every page goes through all of them.
const (
	MaxRules  = 1000
	MaxPauses = 200
)

// FirstDay is the earliest day that can be logged.
const FirstDay = "2000-01-01"

// MaxCount is the highest count that can be logged for one day.
const MaxCount = 100_000

// Details is the part of a habit that can be edited.
type Details struct {
	Name, Description, Emoji, Color string
	Rule                            streak.Rule
}

// Normalize trims and validates the details and clears rule fields that the schedule does not use.
func (d *Details) Normalize() error {
	d.Name, d.Description, d.Emoji = strings.TrimSpace(d.Name), strings.TrimSpace(d.Description), strings.TrimSpace(d.Emoji)
	r := &d.Rule
	ok := d.Name != "" && utf8.RuneCountInString(d.Name) <= 60 &&
		utf8.RuneCountInString(d.Description) <= 500 &&
		d.Emoji != "" && utf8.RuneCountInString(d.Emoji) <= 16 &&
		slices.Contains(colors, d.Color) &&
		r.Target >= 1 && r.Target <= 1000
	switch r.Kind {
	case "daily":
		r.Weekdays, r.Times = 0, 0
	case "weekdays":
		r.Times = 0
		ok = ok && r.Weekdays >= 1 && r.Weekdays <= 127
	case "weekly":
		r.Weekdays = 0
		ok = ok && r.Times >= 1 && r.Times <= 7
	default:
		ok = false
	}
	if !ok {
		return ErrInvalid
	}
	return nil
}

type Habit struct {
	ID int64
	Details
	Archived bool
	Group    *HabitGroup // nil = personal
	OriginID int64       // the group habit that a personal one was copied from, if any
}

// HabitGroup is what a group habit knows about its group.
type HabitGroup struct {
	ID      int64
	Name    string
	OwnerID int64
}

func (h Habit) InGroup(groupID int64) bool { return h.Group != nil && h.Group.ID == groupID }

// Participant is someone who tracks a habit. A personal habit has exactly one.
type Participant struct {
	UserID   int64
	JoinedOn string
	Position int // in the participant's own list
}

// CheckEntry reports whether p may log count for a day.
func (h Habit) CheckEntry(p Participant, day, today string, count int) error {
	switch {
	case !streak.ValidDay(day) || day > today || day < FirstDay || count < 0 || count > MaxCount:
		return ErrInvalid
	case h.Archived:
		return ErrForbidden
	case h.Group != nil && day < p.JoinedOn:
		return ErrBeforeJoining
	}
	return nil
}
