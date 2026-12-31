package domain

import (
	"regexp"
	"time"
	"unicode/utf8"

	"habit-tracker/internal/domain/streak"
)

type User struct {
	ID           int64
	Username     string
	Description  string
	Avatar       string // identifies the picture, empty without one
	IsAdmin      bool
	Welcomed     bool // finished or skipped the guided start
	NudgesOff    bool // nobody can nudge them
	PasswordHash string
	TimeZone     string // IANA name, empty if unknown
	EndedDay     string // the last one that they ended before it was over, or empty
	TokenVersion int    // rises to end all sessions, for example with a new password
}

// Today returns the day that counts at the given time on their clock.
func (u User) Today(local time.Time) string {
	day := streak.Today(local)
	// During the day it can only be the same one after a flight to the west. Then it goes on.
	if local.Hour() < streak.DayEnds && day == u.EndedDay {
		return streak.AddDays(day, 1)
	}
	return day
}

// EndDay ends a day after midnight, before it is over by itself.
func (u *User) EndDay(day string, local time.Time) error {
	if local.Hour() >= streak.DayEnds || day != streak.Today(local) {
		return ErrWrongClock
	}
	u.EndedDay = day
	return nil
}

// SetPassword replaces the password and ends all sessions.
func (u *User) SetPassword(hash string) {
	u.PasswordHash = hash
	u.TokenVersion++
}

var validUsername = regexp.MustCompile(`^[A-Za-z0-9._-]{2,30}$`)

func CheckUsername(name string) error {
	if !validUsername.MatchString(name) {
		return ErrInvalidUsername
	}
	return nil
}

// CheckPassword limits passwords to 72 bytes because bcrypt refuses longer ones.
func CheckPassword(password string) error {
	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return ErrPasswordLength
	}
	return nil
}

// RegistrationMode says who may create an account.
type RegistrationMode string

const (
	RegistrationSetup  RegistrationMode = "setup" // until the first user exists, cannot be chosen
	RegistrationOpen   RegistrationMode = "open"
	RegistrationClosed RegistrationMode = "closed"
	RegistrationInvite RegistrationMode = "invite"
)

// Check reports whether an admin may choose the mode.
func (m RegistrationMode) Check() error {
	if m != RegistrationOpen && m != RegistrationClosed && m != RegistrationInvite {
		return ErrInvalid
	}
	return nil
}

// Invite allows one registration. Its token is only known to whoever holds the link.
type Invite struct {
	ID        int64
	ExpiresAt int64 // Unix time
}
