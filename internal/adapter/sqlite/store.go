// Package sqlite implements app.Store. It only stores and finds things; rules
// and access checks belong to the core.
package sqlite

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"runtime"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // database driver
)

//go:embed migrations/*.sql
var migrations embed.FS

// Store writes through one connection and reads through several, which SQLite
// allows at the same time.
type Store struct{ db, readers *sql.DB }

var _ app.Store = (*Store)(nil)

// Open opens the database and migrates it to the latest version.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := protect(path); err != nil {
		return nil, err
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn+"&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migrate(ctx, db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	readers, err := sql.Open("sqlite", dsn+"&_pragma=query_only(1)")
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	connections := max(4, runtime.GOMAXPROCS(0))
	readers.SetMaxOpenConns(connections)
	readers.SetMaxIdleConns(connections)
	return &Store{db, readers}, nil
}

// protect makes the database readable for its owner only, as it holds password
// hashes and the session key. SQLite gives its -wal and -shm files the same mode.
func protect(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	for _, name := range []string{path, path + "-wal", path + "-shm"} {
		if err := os.Chmod(name, 0o600); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.Warn("cannot restrict access to the database", "file", name, "error", err) // some volumes have no modes
		}
	}
	return nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, files)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}

// Close ends with the writer, which then moves the write-ahead log into the database file.
func (s *Store) Close() error { return errors.Join(s.readers.Close(), s.db.Close()) }

// SessionSecret returns the key that signs sessions, created on first use.
func (s *Store) SessionSecret(ctx context.Context) ([]byte, error) {
	secret, err := s.keep(ctx, "jwt_secret", rand.Text())
	return []byte(secret), err
}

// PushKey returns the private key that identifies this server to push services, created on first use.
func (s *Store) PushKey(ctx context.Context) ([]byte, error) {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	kept, err := s.keep(ctx, "push_key", hex.EncodeToString(key.Bytes()))
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(kept)
}

// keep returns the value of a setting, which is the given one if there is none yet.
func (s *Store) keep(ctx context.Context, key, value string) (kept string, err error) {
	if _, err = s.db.ExecContext(ctx, `INSERT OR IGNORE INTO settings VALUES (?, ?)`, key, value); err != nil {
		return
	}
	err = s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&kept)
	return
}

func (s *Store) InTx(ctx context.Context, work func(app.Tx) error) error {
	return inTx(ctx, s.db, work)
}

func (s *Store) InReadTx(ctx context.Context, work func(app.Tx) error) error {
	return inTx(ctx, s.readers, work)
}

func inTx(ctx context.Context, db *sql.DB, work func(app.Tx) error) error {
	sqlTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = sqlTx.Rollback() }() // does nothing after a commit
	if err := work(tx{ctx, sqlTx}); err != nil {
		return err
	}
	return sqlTx.Commit()
}

// tx implements app.Tx, spread over the files of this package.
type tx struct {
	ctx context.Context
	sql *sql.Tx
}

// exec runs a statement whose result does not matter.
func (t tx) exec(query string, args ...any) error {
	_, err := t.sql.ExecContext(t.ctx, query, args...)
	return err
}

func (t tx) insert(query string, args ...any) (int64, error) {
	res, err := t.sql.ExecContext(t.ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// get loads a single row and turns "no rows" into domain.ErrNotFound.
func get[T any](t tx, fields func(*T) []any, query string, args ...any) (item T, err error) {
	err = t.sql.QueryRowContext(t.ctx, query, args...).Scan(fields(&item)...)
	if errors.Is(err, sql.ErrNoRows) {
		err = domain.ErrNotFound
	}
	return
}

func list[T any](t tx, fields func(*T) []any, query string, args ...any) ([]T, error) {
	rows, err := t.sql.QueryContext(t.ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []T
	for rows.Next() {
		var item T
		if err := rows.Scan(fields(&item)...); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// column scans rows with a single value.
func column[T any](v *T) []any { return []any{v} }
