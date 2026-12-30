package domain

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// EntryID identifies what a user logged for a habit on a day.
type EntryID struct {
	HabitID, UserID int64
	Day             string
}

var reactionEmojis = []string{"👏", "🔥", "💪", "❤️", "😂"}

// Reaction is an emoji someone left on an entry. Each person can use every emoji once.
type Reaction struct {
	User  Member
	Emoji string
}

func CheckReaction(emoji string) error {
	if !slices.Contains(reactionEmojis, emoji) {
		return ErrInvalid
	}
	return nil
}

// Comment is a plain text someone left on an entry.
type Comment struct {
	ID        int64
	User      Member
	Text      string
	CreatedAt time.Time
}

// Normalize trims and validates the text.
func (c *Comment) Normalize() error {
	c.Text = strings.TrimSpace(c.Text)
	if c.Text == "" || utf8.RuneCountInString(c.Text) > 500 {
		return ErrInvalid
	}
	return nil
}
