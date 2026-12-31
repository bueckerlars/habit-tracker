package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pressly/goose/v3"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func addUser(tx app.Tx) error {
	_, err := tx.AddUser(domain.User{Username: "anna", PasswordHash: "x", TokenVersion: 1})
	return err
}

func countUsers(t *testing.T, s *Store) (n int) {
	t.Helper()
	if err := s.db.QueryRowContext(t.Context(), `SELECT count(*) FROM users`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return
}

func TestReopeningKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	s := open(t, path)
	secret, err := s.SessionSecret(t.Context())
	if err != nil || len(secret) < 16 {
		t.Fatalf("secret %q, error %v", secret, err)
	}
	if err := s.InTx(t.Context(), addUser); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	// Copying the file is a valid backup only if nothing is left in the write-ahead log.
	if _, err := os.Stat(path + "-wal"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("write-ahead log still exists: %v", err)
	}

	s = open(t, path)
	again, err := s.SessionSecret(t.Context())
	if err != nil || !bytes.Equal(secret, again) {
		t.Error("a new secret after a restart would sign everyone out")
	}
	if countUsers(t, s) != 1 {
		t.Error("user is gone")
	}
}

func TestFailedWorkIsRolledBack(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "test.db"))
	failure := errors.New("later step failed")
	err := s.InTx(t.Context(), func(tx app.Tx) error {
		if err := addUser(tx); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) || countUsers(t, s) != 0 {
		t.Errorf("error %v, users %d", err, countUsers(t, s))
	}
}

func TestDatabaseRejectsBrokenReferences(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "test.db"))
	err := s.InTx(t.Context(), func(tx app.Tx) error { return tx.SetEntry("missing", 1, "2026-12-30", 1) })
	if err == nil {
		t.Error("foreign keys are off")
	}
}

// Every migration must be reversible.
func TestMigrationsDownAndUp(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestAccountsFromBeforeTheGuidedStartSkipIt(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "test.db"))
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, s.db, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), 10); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(t.Context(), `INSERT INTO users (username, password_hash) VALUES ('old', 'x')`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	err = s.InTx(t.Context(), func(tx app.Tx) error {
		if err := addUser(tx); err != nil {
			return err
		}
		users, err := tx.AllUsers()
		if err == nil && (!users[0].Welcomed || users[1].Welcomed) {
			t.Errorf("got %+v", users)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestQuitMigrationKeepsRules(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "test.db"))
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, s.db, files)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string) {
		t.Helper()
		if _, err := s.db.ExecContext(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	want := func(want string) {
		t.Helper()
		var got string
		err := s.db.QueryRowContext(t.Context(), `SELECT group_concat(concat_ws(' ', h.name, r.effective_from, r.kind, r.weekdays, r.times, r.target), ', ' ORDER BY h.name, r.effective_from)
			FROM habit_rules r JOIN habits h ON h.id = r.habit_id`).Scan(&got)
		if err != nil || got != want {
			t.Errorf("rules %q, want %q, error %v", got, want, err)
		}
		var broken int
		if err := s.db.QueryRowContext(t.Context(), `SELECT count(*) FROM pragma_foreign_key_check`).Scan(&broken); err != nil || broken != 0 {
			t.Errorf("%d broken references, error %v", broken, err)
		}
	}
	if _, err := provider.DownTo(t.Context(), 19); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO habits (id, name, description, emoji, color) VALUES (1, 'Run', '', 'x', 'green'), (2, 'Smoking', '', 'x', 'teal')`)
	exec(`INSERT INTO habit_rules VALUES (1, '2000-01-01', 'weekdays', 5, 0, 2), (1, '2026-12-01', 'weekly', 0, 3, 1)`)
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO habit_rules SELECT id, '2000-01-01', 'quit', 0, 0, 1 FROM habits WHERE name = 'Smoking'`)
	run := "Run 2000-01-01 weekdays 5 0 2, Run 2026-12-01 weekly 0 3 1"
	want(run + ", Smoking 2000-01-01 quit 0 0 1")
	if _, err := provider.DownTo(t.Context(), 19); err != nil {
		t.Fatal(err)
	}
	want(run + ", Smoking 2000-01-01 daily 0 0 1")
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	exec(`DELETE FROM habits WHERE name = 'Smoking'`) // takes its rules along
	want(run)
}

func TestDatabaseIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	if err := os.WriteFile(path, nil, 0o644); err != nil { // as created by version 0.1.0
		t.Fatal(err)
	}
	s := open(t, path)
	if err := s.InTx(t.Context(), addUser); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{path, path + "-wal", path + "-shm"} {
		if info, err := os.Stat(name); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v, %v", name, info, err)
		}
	}
}

// Loading a page must neither wait for a slow change nor be able to change anything.
func TestReadingBesidesWriting(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "test.db"))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	count := func() (n int) {
		err := s.InReadTx(ctx, func(tx app.Tx) error {
			users, err := tx.AllUsers()
			n = len(users)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	err := s.InTx(ctx, func(tx app.Tx) error {
		if err := addUser(tx); err != nil {
			return err
		}
		if n := count(); n != 0 {
			t.Errorf("%d users visible before the commit", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Errorf("%d users after the commit", n)
	}
	if err := s.InReadTx(ctx, addUser); err == nil {
		t.Error("a read transaction changed the database")
	}
}

func TestCancelledRequestsStop(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "test.db"))
	ctx, cancel := context.WithCancel(t.Context())
	err := s.InTx(ctx, func(tx app.Tx) error {
		if err := addUser(tx); err != nil {
			return err
		}
		cancel()
		return nil
	})
	if err == nil || countUsers(t, s) != 0 {
		t.Errorf("error %v, %d users", err, countUsers(t, s))
	}
}
