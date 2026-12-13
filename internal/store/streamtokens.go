package store

import (
	"context"
	"fmt"
)

const (
	// replaceStreamTokenSQL inserts the token for an existing user, or swaps it
	// in when the user already has one. The WHERE clause yields no row for a missing user.
	replaceStreamTokenSQL = `INSERT INTO stream_tokens (user_id, token_hash)
		SELECT id, ? FROM users WHERE id = ?
		ON CONFLICT (user_id) DO UPDATE SET token_hash = excluded.token_hash`
	selectStreamTokenUserSQL = `SELECT ` + userColumns + ` FROM users
		WHERE disabled = 0 AND id = (SELECT user_id FROM stream_tokens WHERE token_hash = ?)`
	deleteStreamTokenSQL = `DELETE FROM stream_tokens WHERE user_id = ?`
)

// ReplaceStreamToken gives the user a new stream token hash, replacing any earlier
// one. It returns ErrNotFound when the user does not exist.
func (s *Store) ReplaceStreamToken(ctx context.Context, userID int64, hash []byte) error {
	if err := s.execOne(ctx, replaceStreamTokenSQL, hash, userID); err != nil {
		return fmt.Errorf("replacing stream token: %w", err)
	}
	return nil
}

// StreamTokenUser returns the enabled user that owns the stream token hash. It
// returns ErrNotFound for an unknown token or a disabled user.
func (s *Store) StreamTokenUser(ctx context.Context, hash []byte) (User, error) {
	return s.queryUser(ctx, selectStreamTokenUserSQL, hash)
}

// DeleteStreamToken removes the user's stream token. It returns ErrNotFound when the user has none.
func (s *Store) DeleteStreamToken(ctx context.Context, userID int64) error {
	if err := s.execOne(ctx, deleteStreamTokenSQL, userID); err != nil {
		return fmt.Errorf("deleting stream token: %w", err)
	}
	return nil
}
