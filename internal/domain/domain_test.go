package domain

import (
	"errors"
	"strings"
	"testing"

	"habit-tracker/internal/domain/streak"
)

func TestDetailsLimits(t *testing.T) {
	tests := []struct {
		name  string
		edit  func(*Details)
		valid bool
	}{
		{"unchanged", func(*Details) {}, true},
		{"name counts characters, not bytes", func(d *Details) { d.Name = strings.Repeat("ü", 60) }, true},
		{"name too long", func(d *Details) { d.Name = strings.Repeat("ü", 61) }, false},
		{"name only spaces", func(d *Details) { d.Name = " \t " }, false},
		{"name exactly full after trimming", func(d *Details) { d.Name = " " + strings.Repeat("x", 60) + " " }, true},
		{"description full", func(d *Details) { d.Description = strings.Repeat("ß", 500) }, true},
		{"description too long", func(d *Details) { d.Description = strings.Repeat("ß", 501) }, false},
		{"emoji of several code points", func(d *Details) { d.Emoji = "👩🏽‍👩🏽‍👧🏽‍👦🏽" }, true},
		{"no emoji", func(d *Details) { d.Emoji = "" }, false},
		{"unknown color", func(d *Details) { d.Color = "Green" }, false},
		{"target 0", func(d *Details) { d.Rule.Target = 0 }, false},
		{"target 100000", func(d *Details) { d.Rule.Target = 100_000 }, true},
		{"target 100001", func(d *Details) { d.Rule.Target = 100_001 }, false},
		{"unit of 12 characters", func(d *Details) { d.Unit = " Übungssätze! " }, true},
		{"unit of 13 characters", func(d *Details) { d.Unit = "Übungssätze!!" }, false},
		{"step 100000", func(d *Details) { d.Step = 100_000 }, true},
		{"step 100001", func(d *Details) { d.Step = 100_001 }, false},
		{"step -1", func(d *Details) { d.Step = -1 }, false},
		{"3 amounts", func(d *Details) { d.Amounts = []int{1, 330, 100_000} }, true},
		{"4 amounts", func(d *Details) { d.Amounts = []int{1, 2, 3, 4} }, false},
		{"amount 0", func(d *Details) { d.Amounts = []int{330, 0} }, false},
		{"amount 100001", func(d *Details) { d.Amounts = []int{100_001} }, false},
		{"unknown schedule", func(d *Details) { d.Rule.Kind = "monthly" }, false},
		{"no weekday", func(d *Details) { d.Rule = streak.Rule{Kind: "weekdays", Target: 1} }, false},
		{"all weekdays", func(d *Details) { d.Rule = streak.Rule{Kind: "weekdays", Weekdays: 127, Target: 1} }, true},
		{"an eighth weekday", func(d *Details) { d.Rule = streak.Rule{Kind: "weekdays", Weekdays: 128, Target: 1} }, false},
		{"0 times per week", func(d *Details) { d.Rule = streak.Rule{Kind: "weekly", Target: 1} }, false},
		{"7 times per week", func(d *Details) { d.Rule = streak.Rule{Kind: "weekly", Times: 7, Target: 1} }, true},
		{"8 times per week", func(d *Details) { d.Rule = streak.Rule{Kind: "weekly", Times: 8, Target: 1} }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Details{Name: "Run", Emoji: "🏃", Color: "green", Rule: streak.Rule{Kind: "daily", Target: 1}}
			tt.edit(&d)
			if err := d.Normalize(); (err == nil) != tt.valid {
				t.Errorf("error %v, want valid %v", err, tt.valid)
			}
		})
	}
}

func TestStepOfOlderFiles(t *testing.T) {
	d := Details{Name: "Run", Emoji: "🏃", Color: "green", Rule: streak.Rule{Kind: "daily", Target: 1}}
	if err := d.Normalize(); err != nil || d.Step != 1 {
		t.Errorf("step %d, %v", d.Step, err)
	}
}

func TestNormalizeClearsUnusedRuleFields(t *testing.T) {
	for kind, want := range map[string]streak.Rule{
		"daily":    {Kind: "daily", Target: 1},
		"weekdays": {Kind: "weekdays", Weekdays: 3, Target: 1},
		"weekly":   {Kind: "weekly", Times: 2, Target: 1},
	} {
		d := Details{Name: "Run", Emoji: "🏃", Color: "green", Rule: streak.Rule{Kind: kind, Weekdays: 3, Times: 2, Target: 1}}
		if err := d.Normalize(); err != nil || d.Rule != want {
			t.Errorf("%s: rule %+v, error %v", kind, d.Rule, err)
		}
	}
}

func TestCheckEntry(t *testing.T) {
	personal := Habit{}
	group := Habit{Group: &HabitGroup{ID: 1}}
	p := Participant{JoinedOn: "2026-12-20"}
	tests := []struct {
		name  string
		habit Habit
		day   string
		count int
		want  error
	}{
		{"today", personal, "2026-12-30", 1, nil},
		{"tomorrow", personal, "2026-12-31", 1, ErrInvalid},
		{"before a personal habit existed", personal, "2026-12-19", 1, nil},
		{"first allowed day", personal, "2000-01-01", 1, nil},
		{"too long ago", personal, "1999-12-31", 1, ErrInvalid},
		{"leap day", personal, "2024-02-29", 1, nil},
		{"no leap year", personal, "2026-02-29", 1, ErrInvalid},
		{"day without leading zero", personal, "2026-12-1", 1, ErrInvalid},
		{"clearing a day", personal, "2026-12-30", 0, nil},
		{"negative count", personal, "2026-12-30", -1, ErrInvalid},
		{"highest count", personal, "2026-12-30", 100_000, nil},
		{"count too high", personal, "2026-12-30", 100_001, ErrInvalid},
		{"archived", Habit{Archived: true}, "2026-12-30", 1, ErrForbidden},
		{"group habit on the first day", group, "2026-12-20", 1, nil},
		{"group habit before joining", group, "2026-12-19", 1, ErrBeforeJoining},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.habit.CheckEntry(p, tt.day, "2026-12-30", tt.count); !errors.Is(err, tt.want) {
				t.Errorf("error %v, want %v", err, tt.want)
			}
		})
	}
}

func TestCredentials(t *testing.T) {
	for name, valid := range map[string]bool{
		"ab": true, "a": false, strings.Repeat("a", 30): true, strings.Repeat("a", 31): false,
		"a.b-c_1": true, "jörg": false, "with space": false, "name\n": false, "": false,
	} {
		if err := CheckUsername(name); (err == nil) != valid {
			t.Errorf("username %q: %v", name, err)
		}
	}
	for password, valid := range map[string]bool{
		"1234567": false, "12345678": true,
		"üüüüüüü": false, "üüüüüüüü": true, // characters, not bytes
		strings.Repeat("a", 72): true, strings.Repeat("a", 73): false,
		strings.Repeat("ü", 36): true, strings.Repeat("ü", 37): false, // bcrypt's limit is in bytes
	} {
		if err := CheckPassword(password); (err == nil) != valid {
			t.Errorf("password %q: %v", password, err)
		}
	}
}

func TestChallengeLimits(t *testing.T) {
	const today = "2026-12-30"
	daily, quit := streak.Rule{Kind: "daily", Target: 1}, streak.Rule{Kind: "quit", Target: 1}
	tests := []struct {
		name  string
		c     Challenge
		rule  streak.Rule
		kept  string
		valid bool
	}{
		{"every day of the period", Challenge{Kind: "everyone", From: today, Until: "2027-01-28", Target: 30}, daily, "", true},
		{"more days than the period has", Challenge{Kind: "everyone", From: today, Until: "2027-01-28", Target: 31}, daily, "", false},
		{"a huge number of days", Challenge{Kind: "everyone", From: today, Until: "2027-01-28", Target: 1 << 60}, daily, "", false},
		{"366 days", Challenge{Kind: "together", From: today, Until: "2027-12-30", Target: 1}, daily, "", true},
		{"367 days", Challenge{Kind: "together", From: today, Until: "2027-12-31", Target: 1}, daily, "", false},
		{"31 days ago", Challenge{Kind: "together", From: "2026-11-29", Until: today, Target: 1}, daily, "", true},
		{"32 days ago", Challenge{Kind: "together", From: "2026-11-28", Until: today, Target: 1}, daily, "", false},
		{"32 days ago, but not new", Challenge{Kind: "together", From: "2026-11-28", Until: today, Target: 1}, daily, "2026-11-28", true},
		{"ended yesterday", Challenge{Kind: "together", From: "2026-12-01", Until: "2026-12-29", Target: 1}, daily, "", false},
		{"ends before it starts", Challenge{Kind: "together", From: "2027-01-02", Until: "2027-01-01", Target: 1}, daily, "", false},
		{"no real day", Challenge{Kind: "together", From: today, Until: "2027-02-30", Target: 1}, daily, "", false},
		{"in a far future", Challenge{Kind: "together", From: "9999-12-30", Until: "9999-12-31", Target: 1}, daily, "", false},
		{"no target", Challenge{Kind: "together", From: today, Until: today}, daily, "", false},
		{"highest sum", Challenge{Kind: "together", From: today, Until: today, Target: 1_000_000_000}, daily, "", true},
		{"beyond the highest sum", Challenge{Kind: "together", From: today, Until: today, Target: 1_000_000_001}, daily, "", false},
		{"unknown kind", Challenge{Kind: "race", From: today, Until: today, Target: 1}, daily, "", false},
		{"sum of relapses", Challenge{Kind: "together", From: today, Until: today, Target: 1}, quit, "", false},
		{"clean days", Challenge{Kind: "everyone", From: today, Until: today, Target: 1}, quit, "", true},
		{"name full after trimming", Challenge{Kind: "together", Name: " " + strings.Repeat("ü", 60), From: today, Until: today, Target: 1}, daily, "", true},
		{"name too long", Challenge{Kind: "together", Name: strings.Repeat("ü", 61), From: today, Until: today, Target: 1}, daily, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.c.Normalize(tt.rule, tt.kept, today); (err == nil) != tt.valid {
				t.Errorf("error %v, want valid %v", err, tt.valid)
			}
		})
	}
}
