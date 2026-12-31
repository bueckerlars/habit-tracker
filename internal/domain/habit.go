package domain

import (
	"cmp"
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

// MaxCount is the highest count that can be logged for one day, and the highest target.
const MaxCount = 100_000

// MaxAmounts is how many amounts a habit can offer besides its step.
const MaxAmounts = 3

// Details is the part of a habit that can be edited.
type Details struct {
	Name, Description, Emoji, Color string
	Unit                            string // of the counts, such as ml, or empty
	Step                            int    // how much one tap adds, and the first amount to choose with a unit
	Amounts                         []int  // further ones to choose from
	Rule                            streak.Rule
}

// Normalize trims and validates the details and clears rule fields that the schedule does not use.
func (d *Details) Normalize() error {
	d.Name, d.Description, d.Emoji = strings.TrimSpace(d.Name), strings.TrimSpace(d.Description), strings.TrimSpace(d.Emoji)
	d.Unit = strings.TrimSpace(d.Unit)
	d.Step = cmp.Or(d.Step, 1) // missing in files from before 0.7
	r := &d.Rule
	if r.Quit() {
		d.Unit, d.Step, d.Amounts = "", 1, nil
	}
	ok := d.Name != "" && utf8.RuneCountInString(d.Name) <= 60 &&
		utf8.RuneCountInString(d.Description) <= 500 &&
		d.Emoji != "" && utf8.RuneCountInString(d.Emoji) <= 16 &&
		slices.Contains(colors, d.Color) &&
		utf8.RuneCountInString(d.Unit) <= 12 &&
		d.Step >= 1 && d.Step <= MaxCount &&
		len(d.Amounts) <= MaxAmounts &&
		!slices.ContainsFunc(d.Amounts, func(n int) bool { return n < 1 || n > MaxCount }) &&
		r.Target >= 1 && r.Target <= MaxCount
	switch r.Kind {
	case "daily":
		r.Weekdays, r.Times = 0, 0
	case "weekdays":
		r.Times = 0
		ok = ok && r.Weekdays >= 1 && r.Weekdays <= 127
	case "weekly":
		r.Weekdays = 0
		ok = ok && r.Times >= 1 && r.Times <= 7
	case "quit":
		r.Weekdays, r.Times, r.Target = 0, 0, 1
	default:
		ok = false
	}
	if !ok {
		return ErrInvalid
	}
	return nil
}

type Habit struct {
	ID string
	Details
	Archived bool
	Group    *HabitGroup // nil = personal
	OriginID string      // the group habit that a personal one was copied from, if any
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
	Place    Place
}

// Place is how a participant sorts a habit into their own list. Nobody else sees it.
type Place struct {
	TimeOfDay string // empty = any time
	Category  string
}

// Normalize trims and validates the place.
func (p *Place) Normalize() error {
	p.Category = strings.TrimSpace(p.Category)
	if !slices.Contains([]string{"", "morning", "midday", "evening"}, p.TimeOfDay) || utf8.RuneCountInString(p.Category) > 30 {
		return ErrInvalid
	}
	return nil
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
