package store

import (
	"context"
	"fmt"
	"time"
)

// Enrollment is a one-time token that lets a user register an OPAQUE credential.
// TokenHash is the SHA-256 of the token; the token itself is never stored.
type Enrollment struct {
	TokenHash []byte
	UserID    int64
	ExpiresAt time.Time
}

const (
	putEnrollmentSQL = `INSERT INTO enrollments (user_id, token_hash, expires_at)
		SELECT id, ?, ? FROM users WHERE id = ?
		ON CONFLICT (user_id) DO UPDATE SET
			token_hash = excluded.token_hash, expires_at = excluded.expires_at`
	consumeEnrollmentSQL = `DELETE FROM enrollments WHERE token_hash = ?
		RETURNING user_id, token_hash, expires_at`
	peekEnrollmentSQL = `SELECT user_id, token_hash, expires_at FROM enrollments WHERE token_hash = ?`
)

// PutEnrollment stores an enrollment, replacing any earlier one for the same user.
// It returns ErrNotFound when the user does not exist.
func (s *Store) PutEnrollment(ctx context.Context, e Enrollment) error {
	err := s.execOne(ctx, putEnrollmentSQL, e.TokenHash, toMillis(e.ExpiresAt), e.UserID)
	if err != nil {
		return fmt.Errorf("storing enrollment: %w", err)
	}
	return nil
}

// ConsumeEnrollment deletes and returns the enrollment in one statement. It returns
// ErrNotFound when the token is unknown or expired; an expired row is deleted too.
func (s *Store) ConsumeEnrollment(ctx context.Context, hash []byte, now time.Time) (Enrollment, error) {
	e, err := scanEnrollment(s.db.QueryRowContext(ctx, consumeEnrollmentSQL, hash))
	if err != nil {
		return Enrollment{}, fmt.Errorf("consuming enrollment: %w", notFound(err))
	}
	return liveEnrollment(e, now)
}

// PeekEnrollment returns the enrollment without deleting it. It returns
// ErrNotFound when the token is unknown or expired.
func (s *Store) PeekEnrollment(ctx context.Context, hash []byte, now time.Time) (Enrollment, error) {
	e, err := scanEnrollment(s.db.QueryRowContext(ctx, peekEnrollmentSQL, hash))
	if err != nil {
		return Enrollment{}, fmt.Errorf("reading enrollment: %w", notFound(err))
	}
	return liveEnrollment(e, now)
}

// liveEnrollment returns ErrNotFound for an enrollment whose expiry is not after now.
func liveEnrollment(e Enrollment, now time.Time) (Enrollment, error) {
	if !e.ExpiresAt.After(now) {
		return Enrollment{}, ErrNotFound
	}
	return e, nil
}

func scanEnrollment(row rowScanner) (Enrollment, error) {
	var (
		e     Enrollment
		expMs int64
	)
	if err := row.Scan(&e.UserID, &e.TokenHash, &expMs); err != nil {
		return Enrollment{}, err
	}
	e.ExpiresAt = fromMillis(expMs)
	return e, nil
}
