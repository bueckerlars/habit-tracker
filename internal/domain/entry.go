package domain

import "slices"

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
