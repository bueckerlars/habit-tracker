package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"habit-tracker/internal/app"
)

func TestBackupCanBeRestored(t *testing.T) {
	path, folder := filepath.Join(t.TempDir(), "test.db"), t.TempDir()
	s := open(t, path)
	if err := s.InTx(t.Context(), addUser); err != nil {
		t.Fatal(err)
	}
	for _, leftover := range []string{unfinishedName, unfinishedName + "-journal"} {
		if err := os.WriteFile(filepath.Join(folder, leftover), []byte("half a database"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b, err := OpenBackups(path, folder)
	if err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(folder); err != nil || len(files) != 0 {
		t.Errorf("leftovers of a crash: %v, %v", files, err)
	}

	at := time.Date(2026, 12, 30, 3, 0, 0, 0, time.UTC)
	// An open write transaction neither delays the backup nor gets into it.
	err = s.InTx(t.Context(), func(tx app.Tx) error {
		if err := tx.DeleteUser(1); err != nil {
			return err
		}
		return b.Add(t.Context(), at)
	})
	if err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(folder, "habits-2026-12-30T0300Z.db")
	if info, err := os.Stat(backup); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, error %v", info, err)
	}
	if n := countUsers(t, open(t, backup)); n != 1 {
		t.Errorf("%d users in the backup", n)
	}

	// The app now runs on a backup in the folder, which then no longer counts as one.
	if times, err := (Backups{backup, folder}).Times(); err != nil || len(times) != 0 {
		t.Errorf("the running database could be removed: %v, %v", times, err)
	}
}

func TestStoppedBackupLeavesNothing(t *testing.T) {
	path, folder := filepath.Join(t.TempDir(), "test.db"), t.TempDir()
	s := open(t, path)
	if _, err := s.db.ExecContext(t.Context(), `CREATE TABLE big AS
		WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 3000) SELECT zeroblob(20000) FROM n`); err != nil {
		t.Fatal(err)
	}
	b, err := OpenBackups(path, folder)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { // stops it as soon as it has written something
		defer cancel()
		for ctx.Err() == nil {
			if info, err := os.Stat(b.unfinished()); err == nil && info.Size() > 0 {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	if err := b.Add(ctx, time.Now()); err == nil {
		t.Error("the backup was not stopped")
	}
	if files, err := os.ReadDir(folder); err != nil || len(files) != 0 {
		t.Errorf("left behind: %v, %v", files, err)
	}
}

func TestBackupFolderMustBeWritable(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenBackups("test.db", file); err == nil {
		t.Error("a file was accepted as folder")
	}
	readOnly := t.TempDir()
	if err := os.Chmod(readOnly, 0o500); err != nil { //nolint:gosec // a folder needs x
		t.Fatal(err)
	}
	if _, err := OpenBackups("test.db", readOnly); err == nil && os.Getuid() != 0 {
		t.Error("a read-only folder was accepted")
	}
}
