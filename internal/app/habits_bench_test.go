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
	for range 15 {
		p, err := core.CreateHabit(b.Context(), actor, daily(8))
		if err != nil {
			b.Fatal(err)
		}
		err = store.InTx(b.Context(), func(tx app.Tx) error {
			for i := range 3 * 365 {
				if err := tx.SetEntry(p.ID, u.ID, today.AddDate(0, 0, -i).Format(streak.DayFormat), i%8+1); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			b.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(b.Context())
	defer cancel()
	for b.Loop() {
		if habits, err := core.Habits(ctx, actor, false); err != nil || len(habits) != 15 {
			b.Fatal(fmt.Sprint(len(habits), err))
		}
	}
}
