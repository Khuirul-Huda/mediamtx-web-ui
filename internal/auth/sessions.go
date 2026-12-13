package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	sessionIdleTimeout = time.Hour
	sessionLifetime    = 12 * time.Hour
	// sessionTouchInterval limits how often a request writes last_seen_at.
	sessionTouchInterval = time.Minute
)

// openSession stores a new session for user and returns the token that names it.
func (s *Service) openSession(ctx context.Context, user store.User, client ClientInfo, now time.Time) (Login, error) {
	token, err := newToken()
	if err != nil {
		return Login{}, err
	}
	expires := now.Add(sessionLifetime)
	sess := store.Session{
		IDHash:          hashToken(token),
		UserID:          user.ID,
		CreatedAt:       now,
		LastSeenAt:      now,
		AuthenticatedAt: now,
		ExpiresAt:       expires,
		IP:              client.IP,
		UserAgent:       client.UserAgent,
	}
	if err := s.store.CreateSession(ctx, sess); err != nil {
		return Login{}, fmt.Errorf("creating session: %w", err)
	}
	return Login{Principal: principalOf(user), Token: token, ExpiresAt: expires}, nil
}

// Authenticate returns the principal and session for token and records activity.
// It returns ErrSessionInvalid for an unknown, expired or idle session, or one whose user is disabled.
func (s *Service) Authenticate(ctx context.Context, token string) (Principal, store.Session, error) {
	now := s.clock.Now()
	sess, err := s.store.SessionByHash(ctx, hashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return Principal{}, store.Session{}, ErrSessionInvalid
	}
	if err != nil {
		return Principal{}, store.Session{}, fmt.Errorf("loading session: %w", err)
	}
	if !isSessionLive(sess, now) {
		return Principal{}, store.Session{}, ErrSessionInvalid
	}
	user, err := s.store.UserByID(ctx, sess.UserID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && user.Disabled) {
		return Principal{}, store.Session{}, ErrSessionInvalid
	}
	if err != nil {
		return Principal{}, store.Session{}, fmt.Errorf("loading session user: %w", err)
	}
	if err := s.touchSession(ctx, &sess, now); err != nil {
		return Principal{}, store.Session{}, err
	}
	return principalOf(user), sess, nil
}

// isSessionLive reports whether a session is inside both its idle window and its absolute lifetime.
func isSessionLive(sess store.Session, now time.Time) bool {
	if !now.Before(sess.ExpiresAt) {
		return false
	}
	return now.Sub(sess.LastSeenAt) < sessionIdleTimeout
}

// touchSession writes last_seen_at when the stored value is older than sessionTouchInterval.
func (s *Service) touchSession(ctx context.Context, sess *store.Session, now time.Time) error {
	if now.Sub(sess.LastSeenAt) < sessionTouchInterval {
		return nil
	}
	if err := s.store.TouchSession(ctx, sess.IDHash, now); err != nil {
		return fmt.Errorf("touching session: %w", err)
	}
	sess.LastSeenAt = now
	return nil
}

// Logout ends the session for token. Ending an unknown session is not an error.
func (s *Service) Logout(ctx context.Context, token string) error {
	if err := s.store.DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("ending session: %w", err)
	}
	return nil
}

// LogoutUser ends every session of the user.
func (s *Service) LogoutUser(ctx context.Context, userID int64) error {
	if err := s.store.DeleteUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("ending user sessions: %w", err)
	}
	return nil
}

// Sweep deletes expired sessions and expired pending flows.
func (s *Service) Sweep(ctx context.Context) error {
	now := s.clock.Now()
	if _, err := s.store.DeleteExpiredSessions(ctx, now); err != nil {
		return fmt.Errorf("sweeping sessions: %w", err)
	}
	s.flows.sweep(now)
	return nil
}
