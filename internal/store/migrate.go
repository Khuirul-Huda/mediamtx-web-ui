package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

const (
	migrationDir       = "migrations"
	migrationNameSep   = "_"
	setUserVersionSQL  = "PRAGMA user_version = %d"
	readUserVersionSQL = "PRAGMA user_version"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// migration is one embedded schema step. Its version is its 1-based position.
type migration struct {
	version int
	name    string
	sql     string
}

// migrations is the ordered list of embedded schema steps. It is fixed at build
// time, so a malformed migration file fails at program start.
var migrations = mustParseMigrations(migrationFiles)

func mustParseMigrations(fsys fs.FS) []migration {
	out, err := parseMigrations(fsys)
	if err != nil {
		panic(err)
	}
	return out
}

func parseMigrations(fsys fs.FS) ([]migration, error) {
	entries, err := fs.ReadDir(fsys, migrationDir)
	if err != nil {
		return nil, fmt.Errorf("reading migrations: %w", err)
	}
	out := make([]migration, 0, len(entries))
	for i, e := range entries {
		m, err := loadMigration(fsys, e.Name())
		if err != nil {
			return nil, err
		}
		if m.version != i+1 {
			return nil, fmt.Errorf("migration %s is out of sequence", e.Name())
		}
		out = append(out, m)
	}
	return out, nil
}

func loadMigration(fsys fs.FS, name string) (migration, error) {
	prefix, _, found := strings.Cut(name, migrationNameSep)
	version, err := strconv.Atoi(prefix)
	if !found || err != nil {
		return migration{}, fmt.Errorf("migration %s must be named NNNN_name.sql", name)
	}
	body, err := fs.ReadFile(fsys, migrationDir+"/"+name)
	if err != nil {
		return migration{}, fmt.Errorf("reading migration %s: %w", name, err)
	}
	return migration{version: version, name: name, sql: string(body)}, nil
}

// migrate applies every migration newer than the database's user_version. It
// refuses a database whose user_version is newer than the binary knows.
func migrate(ctx context.Context, db *sql.DB) error {
	current, err := userVersion(ctx, db)
	if err != nil {
		return err
	}
	if current > len(migrations) {
		return fmt.Errorf("%w: database version %d, binary knows %d",
			ErrSchemaTooNew, current, len(migrations))
	}
	for _, m := range migrations[current:] {
		if err := applyMigration(ctx, db, m); err != nil {
			return err
		}
	}
	return nil
}

func userVersion(ctx context.Context, db *sql.DB) (int, error) {
	var v int
	if err := db.QueryRowContext(ctx, readUserVersionSQL).Scan(&v); err != nil {
		return 0, fmt.Errorf("reading schema version: %w", err)
	}
	return v, nil
}

// applyMigration runs one migration and its user_version bump in one transaction.
func applyMigration(ctx context.Context, db *sql.DB, m migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning migration %s: %w", m.name, err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("applying migration %s: %w", m.name, err)
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(setUserVersionSQL, m.version)); err != nil {
		return fmt.Errorf("recording migration %s: %w", m.name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing migration %s: %w", m.name, err)
	}
	return nil
}
