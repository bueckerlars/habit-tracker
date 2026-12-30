package app_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"habit-tracker/internal/adapter/sqlite"
	"habit-tracker/internal/app"
)

func filesIn(t *testing.T, folder string) (names []string) {
	t.Helper()
	files, err := os.ReadDir(folder)
	expect(t, err, nil)
	for _, file := range files {
		names = append(names, file.Name())
	}
	return
}

// The clock of synctest starts on 2000-01-01 at midnight UTC.
func TestDailyBackups(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path, folder := filepath.Join(t.TempDir(), "test.db"), filepath.Join(t.TempDir(), "new", "backups")
		store, err := sqlite.Open(t.Context(), path)
		expect(t, err, nil)
		defer func() { _ = store.Close() }()
		backups, err := sqlite.OpenBackups(path, folder)
		expect(t, err, nil)
		// Similar names, and a backup from a clock that was wrong.
		others := []string{"habits-2000-01-01T0000Z.db.bak", "habits-1999-1-1T0000Z.db", "habits-1999-13-01T0000Z.db", "habits-2050-01-01T0000Z.db", "habits.db", "notes.txt"}
		for _, name := range others {
			expect(t, os.WriteFile(filepath.Join(folder, name), nil, 0o600), nil)
		}
		check := func(when string, want ...string) {
			t.Helper()
			synctest.Wait()
			want = append(want, others...)
			slices.Sort(want)
			if got := filesIn(t, folder); !slices.Equal(got, want) {
				t.Errorf("%s: got %v, want %v", when, got, want)
			}
		}
		start := func() (stop func()) {
			ctx, cancel := context.WithCancel(t.Context())
			go app.WatchBackups(ctx, backups, 2)
			return func() { cancel(); synctest.Wait() }
		}

		stop := start()
		check("first start", "habits-2000-01-01T0000Z.db")
		time.Sleep(10*time.Hour + 30*time.Minute)
		stop()
		stop = start()
		check("restart", "habits-2000-01-01T0000Z.db")
		time.Sleep(14 * time.Hour)
		check("next day", "habits-2000-01-01T0000Z.db", "habits-2000-01-02T0030Z.db")
		time.Sleep(24 * time.Hour)
		check("third day", "habits-2000-01-02T0030Z.db", "habits-2000-01-03T0030Z.db")

		// A failed backup removes nothing, stops nothing and is repeated.
		expect(t, os.Rename(path, path+".away"), nil)
		time.Sleep(25 * time.Hour)
		check("failure", "habits-2000-01-02T0030Z.db", "habits-2000-01-03T0030Z.db")
		expect(t, os.Rename(path+".away", path), nil)
		time.Sleep(time.Hour)
		check("after a failure", "habits-2000-01-03T0030Z.db", "habits-2000-01-04T0230Z.db")
		stop()

		time.Sleep(72 * time.Hour)
		stop = start()
		check("start after a long time", "habits-2000-01-04T0230Z.db", "habits-2000-01-07T0230Z.db")
		stop()
	})
}
