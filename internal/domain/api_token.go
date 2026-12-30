package domain

import (
	"strings"
	"unicode/utf8"
)

// MaxAPITokens is how many API tokens one user can have.
const MaxAPITokens = 20

// APIToken lets another program use the public API for a user. The token itself is not stored.
type APIToken struct {
	ID        int64
	UserID    int64
	Name      string
	CanLog    bool  // otherwise it only reads
	CreatedAt int64 // Unix time
	LastUsed  int64 // Unix time, up to an hour behind; 0 = never
}

// Normalize trims and validates the name.
func (t *APIToken) Normalize() error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" || utf8.RuneCountInString(t.Name) > 50 {
		return ErrInvalid
	}
	return nil
}
