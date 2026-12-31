package domain

import (
	"crypto/ecdh"
	"net/url"
	"time"
)

// MaxSubscriptions is on how many devices one person gets push notifications.
const MaxSubscriptions = 20

// Subscription is where a browser gets push notifications.
type Subscription struct {
	ID        int64
	SessionID string // of the device that switched them on
	Endpoint  string // whoever knows it and the keys can send something
	PublicKey []byte
	Auth      []byte
	Locale    string // language of the device
}

// Check reports whether a subscription from a browser can be used.
func (s Subscription) Check() error {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(s.Endpoint) > 2048 ||
		len(s.Auth) != 16 || len(s.Locale) > 35 {
		return ErrInvalid
	}
	if _, err := ecdh.P256().NewPublicKey(s.PublicKey); err != nil {
		return ErrInvalid
	}
	return nil
}

// Reminder belongs to one person's part in a habit.
type Reminder struct {
	HabitID string
	UserID  int64
	At      string // time of day
}

// ClockFormat is how times of day are stored and exchanged; such strings sort by time.
const ClockFormat = "15:04"

// CheckReminder accepts a time of day, or nothing for no reminder.
func CheckReminder(at string) error {
	if t, err := time.Parse(ClockFormat, at); at != "" && (err != nil || t.Format(ClockFormat) != at) {
		return ErrInvalid
	}
	return nil
}
