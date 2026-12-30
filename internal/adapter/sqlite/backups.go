package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"habit-tracker/internal/app"
)

const (
	backupName     = "habits-2006-01-02T1504Z.db" // sorts by time
	unfinishedName = "habits-unfinished.tmp"
)

// Backups implements app.Backups with one database file per backup in a folder.
type Backups struct{ database, folder string }

var _ app.Backups = Backups{}

// OpenBackups creates the folder if needed and fails if it is not writable.
func OpenBackups(database, folder string) (Backups, error) {
	b := Backups{database, folder}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return b, err
	}
	// This also removes what a crash left behind.
	if err := b.createUnfinished(); err != nil {
		return b, err
	}
	return b, b.removeUnfinished()
}

func (b Backups) unfinished() string { return filepath.Join(b.folder, unfinishedName) }

// removeUnfinished also removes the journal that SQLite writes next to the copy.
func (b Backups) removeUnfinished() error {
	for _, name := range []string{b.unfinished(), b.unfinished() + "-journal"} {
		if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// createUnfinished starts with an empty file, as SQLite would let everyone read the password hashes in it.
func (b Backups) createUnfinished() error {
	if err := b.removeUnfinished(); err != nil {
		return err
	}
	file, err := os.OpenFile(b.unfinished(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return file.Close()
}

// Times ignores all files that are not backups.
func (b Backups) Times() ([]time.Time, error) {
	files, err := os.ReadDir(b.folder)
	if err != nil {
		return nil, err
	}
	database, err := os.Stat(b.database)
	if err != nil {
		return nil, err
	}
	var times []time.Time
	for _, file := range files {
		at, err := time.Parse(backupName, file.Name())
		if err != nil || at.Format(backupName) != file.Name() || !file.Type().IsRegular() {
			continue
		}
		// Whoever runs the app on a backup right in the folder must not lose it.
		if info, err := file.Info(); err != nil || os.SameFile(info, database) {
			continue
		}
		times = append(times, at)
	}
	return times, nil
}

// Add gives the file its final name only once it is complete and on the disk.
func (b Backups) Add(ctx context.Context, at time.Time) (err error) {
	if err := b.createUnfinished(); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = b.removeUnfinished()
		}
	}()
	if err := b.copyDatabase(ctx); err != nil {
		return err
	}
	if err := syncFile(b.unfinished()); err != nil {
		return err
	}
	return os.Rename(b.unfinished(), filepath.Join(b.folder, at.UTC().Format(backupName)))
}

// copyDatabase only reads, so others can write meanwhile. It needs a connection of its own: the
// writer would block them, and query_only of the readers also forbids writing the copy.
func (b Backups) copyDatabase(ctx context.Context) (err error) {
	db, err := sql.Open("sqlite", "file:"+b.database+"?mode=rw&_pragma=busy_timeout(5000)") // rw does not create a missing file
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	_, err = db.ExecContext(ctx, `VACUUM INTO ?`, b.unfinished())
	return err
}

func syncFile(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return errors.Join(file.Sync(), file.Close())
}

func (b Backups) Remove(at time.Time) error {
	return os.Remove(filepath.Join(b.folder, at.UTC().Format(backupName)))
}
