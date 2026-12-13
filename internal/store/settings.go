package store

import (
	"context"
	"fmt"
)

const (
	selectSettingSQL = `SELECT value FROM settings WHERE key = ?`
	upsertSettingSQL = `INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`
)

// Setting returns the stored value for key, or ErrNotFound.
func (s *Store) Setting(ctx context.Context, key string) ([]byte, error) {
	var value []byte
	if err := s.db.QueryRowContext(ctx, selectSettingSQL, key).Scan(&value); err != nil {
		return nil, fmt.Errorf("reading setting %q: %w", key, notFound(err))
	}
	return value, nil
}

// PutSetting stores value under key, replacing any earlier value.
func (s *Store) PutSetting(ctx context.Context, key string, value []byte) error {
	if _, err := s.db.ExecContext(ctx, upsertSettingSQL, key, value); err != nil {
		return fmt.Errorf("writing setting %q: %w", key, err)
	}
	return nil
}
