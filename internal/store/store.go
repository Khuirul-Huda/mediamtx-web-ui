// Package store persists mtx-ui state (users, sessions, enrollments, channels,
// the audit log, settings and stream tokens) in a single SQLite database.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
)

const (
	driverName          = "sqlite"
	databaseFileMode    = 0o600
	databaseDirMode     = 0o700
	groupOtherPermBits  = 0o077
	busyTimeoutMillis   = 5000
	uniqueViolationText = "UNIQUE constraint failed"
)

// ErrNotFound means no row matched the request.
var ErrNotFound = errors.New("store: not found")

// ErrConflict means a unique constraint was violated.
var ErrConflict = errors.New("store: conflict")

// ErrSchemaTooNew means the database was written by a newer binary.
var ErrSchemaTooNew = errors.New("store: database schema is newer than this binary")

// ErrNoSecretBox means Open was called without the key that seals secrets.
var ErrNoSecretBox = errors.New("store: a secret box is required")

// Store is a handle to the mtx-ui SQLite database. It is safe for concurrent use.
type Store struct {
	db  *sql.DB
	box *secretbox.Box
}

// rowScanner is satisfied by both *sql.Row and *sql.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

// Open creates the database file and its parent directory if needed, restricts
// the file to its owner, applies pending migrations, checks box against the database,
// seals any plaintext secret and returns a Store. It fails with ErrWrongKey when box
// does not open the values already stored.
func Open(ctx context.Context, path string, box *secretbox.Box) (*Store, error) {
	if box == nil {
		return nil, ErrNoSecretBox
	}
	if err := prepareDatabaseFile(path); err != nil {
		return nil, err
	}
	db, err := sql.Open(driverName, dsn(path))
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := secureAtRest(ctx, db, box); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db, box: box}, nil
}

// Close releases the database handle.
func (s *Store) Close() error {
	return s.db.Close()
}

// dsn builds the modernc.org/sqlite connection string. BEGIN IMMEDIATE avoids
// lock-upgrade busy errors inside transactions.
func dsn(path string) string {
	return fmt.Sprintf(
		"file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"+
			"&_pragma=busy_timeout(%d)&_pragma=synchronous(NORMAL)&_txlock=immediate",
		path, busyTimeoutMillis)
}

// prepareDatabaseFile creates the parent directory and the file when missing,
// and removes group and other permission bits from an existing file.
func prepareDatabaseFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), databaseDirMode); err != nil {
		return fmt.Errorf("creating database directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, databaseFileMode)
	if err != nil {
		return fmt.Errorf("creating database file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("closing database file: %w", err)
	}
	return restrictFileMode(path)
}

func restrictFileMode(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspecting database file: %w", err)
	}
	if info.Mode().Perm()&groupOtherPermBits == 0 {
		return nil
	}
	if err := os.Chmod(path, databaseFileMode); err != nil {
		return fmt.Errorf("restricting database file mode: %w", err)
	}
	return nil
}

// execOne runs a statement that must change exactly one row. It returns
// ErrNotFound when no row changed and maps unique violations to ErrConflict.
func (s *Store) execOne(ctx context.Context, query string, args ...any) error {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return mapUnique(err)
	}
	return requireRows(res)
}

func requireRows(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("reading affected rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// mapUnique converts a SQLite unique-constraint failure into ErrConflict and
// leaves every other error unchanged.
func mapUnique(err error) error {
	if err != nil && strings.Contains(err.Error(), uniqueViolationText) {
		return ErrConflict
	}
	return err
}

// notFound converts sql.ErrNoRows into ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// collectRows reads every row with scan, closes rows and reports iteration errors.
func collectRows[T any](rows *sql.Rows, scan func(rowScanner) (T, error)) ([]T, error) {
	defer rows.Close()
	var out []T
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning row: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating rows: %w", err)
	}
	return out, nil
}

// toMillis converts a time to Unix milliseconds for a NOT NULL column.
func toMillis(t time.Time) int64 {
	return t.UnixMilli()
}

// fromMillis converts Unix milliseconds back to a UTC time.
func fromMillis(ms int64) time.Time {
	return time.UnixMilli(ms).UTC()
}

// nullMillis converts a time to a value for a nullable column; the zero time is NULL.
func nullMillis(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UnixMilli()
}

// fromNullMillis converts a nullable column back to a time; NULL is the zero time.
func fromNullMillis(v sql.NullInt64) time.Time {
	if !v.Valid {
		return time.Time{}
	}
	return fromMillis(v.Int64)
}

// nullableBlob maps a nil slice to NULL.
func nullableBlob(b []byte) any {
	if b == nil {
		return nil
	}
	return b
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
