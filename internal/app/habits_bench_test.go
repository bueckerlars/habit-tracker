package app_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"habit-tracker/internal/adapter/bcrypt"
	"habit-tracker/internal/adapter/sqlite"
	"habit-tracker/internal/app"
	"habit-tracker/internal/domain/streak"
)

// The Today page of someone who has tracked 15 habits for 3 years.
func BenchmarkHabits(b *testing.B) {
	core, actor := tracked(b, 15, 3)
	ctx, cancel := context.WithCancel(b.Context())
	defer cancel()
	for b.Loop() {
		if habits, err := core.Habits(ctx, actor, false); err != nil || len(habits) != 15 {
			b.Fatal(fmt.Sprint(len(habits), err))
		}
	}
}

// The statistics of someone with as many habits as possible for 10 years, and breaks.
func BenchmarkStatistics(b *testing.B) {
	core, actor := tracked(b, 200, 10)
	for i := range 50 {
		day := streak.AddDays(actor.Today, -70*i-10)
		if err := core.AddBreak(b.Context(), actor, 0, day, streak.AddDays(day, 6)); err != nil {
			b.Fatal(err)
		}
	}
	for _, year := range []int{0, 2020} {
		b.Run(fmt.Sprint(year), func(b *testing.B) {
			for b.Loop() {
				if s, err := core.Statistics(b.Context(), actor, year); err != nil || len(s.Days) < 300 {
					b.Fatal(len(s.Days), err)
				}
			}
		})
	}
}

// tracked returns someone with daily habits that have an entry on every day.
func tracked(b *testing.B, habits, years int) (*app.App, app.Actor) {
	b.Helper()
	store, err := sqlite.Open(b.Context(), filepath.Join(b.TempDir(), "test.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = store.Close() })
	today := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	core, err := app.New(store, bcrypt.Hasher{Cost: 4}, nil, nil, func() time.Time { return today })
	if err != nil {
		b.Fatal(err)
	}
	u, err := core.Register(b.Context(), "client", "admin", "password1", "")
	if err != nil {
		b.Fatal(err)
	}
	actor := app.Actor{UserID: u.ID, Today: today.Format(streak.DayFormat)}
	entries := map[string]int{}
	for i := range years * 365 {
		entries[streak.AddDays(actor.Today, -i)] = i%8 + 1
	}
	for range habits {
		p, err := core.CreateHabit(b.Context(), actor, daily(8))
		if err != nil {
			b.Fatal(err)
		}
		if err := store.InTx(b.Context(), func(tx app.Tx) error { return tx.AddEntries(p.ID, u.ID, entries) }); err != nil {
			b.Fatal(err)
		}
	}
	return core, actor
}
