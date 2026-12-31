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
	HabitID string
	UserID  int64
	Day     string
}

// MaxChangeAge limits how late a change made offline can arrive.
const MaxChangeAge = 30 * 24 * time.Hour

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
	ParentID  int64  // the first comment of the thread, 0 for that one itself
	ReplyTo   Member // who got the answer, empty without one
	User      Member
	Likes     []Member // oldest first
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

// NormalizeNote trims and validates a private note. An empty one is valid and means no note.
func NormalizeNote(text string) (string, error) {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > 1000 {
		return "", ErrInvalid
	}
	return text, nil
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
	ID      int64 // rises with every upload, 0 without one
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

// NewsKind tells what happened.
type NewsKind string

const (
	NewsReaction NewsKind = "reaction" // to an entry of the reader
	NewsComment  NewsKind = "comment"  // on an entry of the reader
	NewsReply    NewsKind = "reply"    // to a comment of the reader
	NewsLike     NewsKind = "like"     // of a comment of the reader
	NewsNudge    NewsKind = "nudge"    // about open habits; without an entry
)

// News is something that someone else did with an entry or a comment of the reader, or a nudge.
type News struct {
	Kind                  NewsKind
	User                  Member
	Owner                 Member // whose entry it is, without the picture
	HabitID               string
	HabitName, HabitEmoji string
	HabitColor            string
	HabitArchived         bool
	Day                   string
	Text                  string // the emoji or the comment
	CreatedAt             time.Time
}
