package store

import (
	"context"
	"fmt"
	"time"
)

// Session is a signed-in browser session. IDHash is the SHA-256 of the cookie token.
type Session struct {
	IDHash          []byte
	UserID          int64
	CreatedAt       time.Time
	LastSeenAt      time.Time
	AuthenticatedAt time.Time
	ExpiresAt       time.Time
	IP              string
	UserAgent       string
}

const sessionColumns = `id_hash, user_id, created_at, last_seen_at, authenticated_at, expires_at, ip, user_agent`

const (
	insertSessionSQL      = `INSERT INTO sessions (` + sessionColumns + `) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	selectSessionSQL      = `SELECT ` + sessionColumns + ` FROM sessions WHERE id_hash = ?`
	touchSessionSQL       = `UPDATE sessions SET last_seen_at = ? WHERE id_hash = ?`
	deleteSessionSQL      = `DELETE FROM sessions WHERE id_hash = ?`
	deleteUserSessionsSQL = `DELETE FROM sessions WHERE user_id = ?`
	deleteExpiredSQL      = `DELETE FROM sessions WHERE expires_at <= ?`
)

// CreateSession stores a new session.
func (s *Store) CreateSession(ctx context.Context, sess Session) error {
	_, err := s.db.ExecContext(ctx, insertSessionSQL,
		sess.IDHash, sess.UserID,
		toMillis(sess.CreatedAt), toMillis(sess.LastSeenAt),
		toMillis(sess.AuthenticatedAt), toMillis(sess.ExpiresAt),
		sess.IP, sess.UserAgent)
	if err != nil {
		return fmt.Errorf("creating session: %w", mapUnique(err))
	}
	return nil
}

// SessionByHash returns the session with the given token hash, or ErrNotFound.
func (s *Store) SessionByHash(ctx context.Context, hash []byte) (Session, error) {
	sess, err := scanSession(s.db.QueryRowContext(ctx, selectSessionSQL, hash))
	if err != nil {
		return Session{}, fmt.Errorf("querying session: %w", notFound(err))
	}
	return sess, nil
}

// TouchSession records activity on a session at the given time.
func (s *Store) TouchSession(ctx context.Context, hash []byte, at time.Time) error {
	if err := s.execOne(ctx, touchSessionSQL, toMillis(at), hash); err != nil {
		return fmt.Errorf("touching session: %w", err)
	}
	return nil
}

// DeleteSession removes one session. A missing session is not an error, so sign-out stays idempotent.
func (s *Store) DeleteSession(ctx context.Context, hash []byte) error {
	if _, err := s.db.ExecContext(ctx, deleteSessionSQL, hash); err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}
	return nil
}

// DeleteUserSessions removes every session of a user. Zero sessions is not an error.
func (s *Store) DeleteUserSessions(ctx context.Context, userID int64) error {
	if _, err := s.db.ExecContext(ctx, deleteUserSessionsSQL, userID); err != nil {
		return fmt.Errorf("deleting user sessions: %w", err)
	}
	return nil
}

// DeleteExpiredSessions removes sessions that expired at or before now and
// returns how many were removed.
func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, deleteExpiredSQL, toMillis(now))
	if err != nil {
		return 0, fmt.Errorf("deleting expired sessions: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("reading affected rows: %w", err)
	}
	return n, nil
}

func scanSession(row rowScanner) (Session, error) {
	var (
		sess                                          Session
		createdMs, lastSeenMs, authenticatedMs, expMs int64
	)
	err := row.Scan(&sess.IDHash, &sess.UserID, &createdMs, &lastSeenMs,
		&authenticatedMs, &expMs, &sess.IP, &sess.UserAgent)
	if err != nil {
		return Session{}, err
	}
	sess.CreatedAt = fromMillis(createdMs)
	sess.LastSeenAt = fromMillis(lastSeenMs)
	sess.AuthenticatedAt = fromMillis(authenticatedMs)
	sess.ExpiresAt = fromMillis(expMs)
	return sess, nil
}
