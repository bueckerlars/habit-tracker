package domain

import (
	"testing"
	"time"
)

func TestToday(t *testing.T) {
	for _, tt := range []struct{ now, ended, want string }{
		{"2026-12-31 23:59", "", "2026-12-31"},
		{"2027-01-01 00:00", "", "2026-12-31"},
		{"2027-01-01 03:59", "", "2026-12-31"},
		{"2027-01-01 04:00", "", "2027-01-01"},
		{"2027-01-01 01:00", "2026-12-31", "2027-01-01"},
		{"2027-01-01 01:00", "2026-12-30", "2026-12-31"}, // ended the night before
		{"2027-01-01 04:00", "2026-12-31", "2027-01-01"},
		{"2026-12-31 19:00", "2026-12-31", "2026-12-31"}, // flew west after ending it
	} {
		now, _ := time.Parse("2006-01-02 15:04", tt.now)
		if got := (User{EndedDay: tt.ended}).Today(now); got != tt.want {
			t.Errorf("%s after ending %q: %s, want %s", tt.now, tt.ended, got, tt.want)
		}
	}
}

func TestEndDay(t *testing.T) {
	for _, tt := range []struct {
		now, day string
		ok       bool
	}{
		{"2027-01-01 00:00", "2026-12-31", true},
		{"2027-01-01 03:59", "2026-12-31", true},
		{"2027-01-01 04:00", "2026-12-31", false},
		{"2026-12-31 23:59", "2026-12-31", false},
		{"2027-01-01 01:00", "2027-01-01", false},
		{"2027-01-01 01:00", "2026-12-30", false},
		{"2027-01-01 01:00", "", false},
	} {
		now, _ := time.Parse("2006-01-02 15:04", tt.now)
		var u User
		if err := u.EndDay(tt.day, now); (err == nil) != tt.ok || tt.ok != (u.EndedDay == tt.day && tt.day != "") {
			t.Errorf("%s at %s: error %v, ended %q", tt.day, tt.now, err, u.EndedDay)
		}
	}
}
