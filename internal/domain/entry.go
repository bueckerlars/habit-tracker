package domain

import (
	"bytes"
	"image/jpeg"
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

// Limits so that nobody fills the disk or slows down the pages of others.
const (
	MaxComments = 500  // per entry
	MaxPhotos   = 5000 // per user
)

// MaxPhotoBytes is the size of the largest photo.
const MaxPhotoBytes = 1 << 20

const maxPhotoSide = 1600

// Photo is the picture of an entry, without the image itself.
type Photo struct {
	ID      int64 // rises with every upload; only filled in the feed
	Entry   EntryID
	Version string // identifies the current image and is empty without one
}

// CheckPhoto accepts JPEG pictures of a limited size. The browser shrinks and converts them before.
func CheckPhoto(image []byte) error {
	config, err := jpeg.DecodeConfig(bytes.NewReader(image))
	if err != nil || len(image) > MaxPhotoBytes || max(config.Width, config.Height) > maxPhotoSide {
		return ErrInvalidImage
	}
	return nil
}

// News is a reaction or a comment that someone left on an entry of another user.
type News struct {
	User                  Member
	HabitID               int64
	HabitName, HabitEmoji string
	HabitColor            string
	HabitArchived         bool
	Day                   string
	Reaction, Comment     string // one of them is empty
	CreatedAt             time.Time
}
