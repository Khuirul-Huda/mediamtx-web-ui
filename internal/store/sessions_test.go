package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

const (
	testSessionTTL     = 12 * time.Hour
	testSessionIP      = "192.0.2.7"
	testSessionUAAgent = "test-agent/1.0"
)

func newTestSession(userID int64, hash []byte, now time.Time) Session {
	return Session{
		IDHash:          hash,
		UserID:          userID,
		CreatedAt:       now,
		LastSeenAt:      now,
		AuthenticatedAt: now,
		ExpiresAt:       now.Add(testSessionTTL),
		IP:              testSessionIP,
		UserAgent:       testSessionUAAgent,
	}
}

func mustCreateSession(t *testing.T, s *Store, userID int64, now time.Time) []byte {
	t.Helper()
	hash := newCredentialID(t)
	if err := s.CreateSession(context.Background(), newTestSession(userID, hash, now)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return hash
}

func TestSessionByHashReturnsStoredSession(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	u := createTestUser(t, s, "sess-a")
	now := time.Now().UTC().Truncate(time.Millisecond)
	hash := mustCreateSession(t, s, u.ID, now)

	// Act
	got, err := s.SessionByHash(context.Background(), hash)

	// Assert
	if err != nil {
		t.Fatalf("SessionByHash: %v", err)
	}
	if got.UserID != u.ID || got.IP != testSessionIP || got.UserAgent != testSessionUAAgent {
		t.Errorf("session fields = %+v", got)
	}
	if !got.ExpiresAt.Equal(now.Add(testSessionTTL)) || !got.AuthenticatedAt.Equal(now) {
		t.Errorf("times not round-tripped: %+v", got)
	}
}

func TestSessionByHashMissingReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	_, err := s.SessionByHash(context.Background(), []byte("unknown"))

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("SessionByHash error = %v, want ErrNotFound", err)
	}
}

func TestTouchSessionUpdatesLastSeen(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	u := createTestUser(t, s, "sess-b")
	now := time.Now().UTC().Truncate(time.Millisecond)
	hash := mustCreateSession(t, s, u.ID, now)
	later := now.Add(time.Minute)

	// Act
	if err := s.TouchSession(context.Background(), hash, later); err != nil {
		t.Fatalf("TouchSession: %v", err)
	}
	got, err := s.SessionByHash(context.Background(), hash)

	// Assert
	if err != nil {
		t.Fatalf("SessionByHash: %v", err)
	}
	if !got.LastSeenAt.Equal(later) {
		t.Errorf("LastSeenAt = %v, want %v", got.LastSeenAt, later)
	}
}

func TestDeleteSessionRemovesOnlyThatSession(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "sess-c")
	now := time.Now()
	keep := mustCreateSession(t, s, u.ID, now)
	drop := mustCreateSession(t, s, u.ID, now)

	// Act
	if err := s.DeleteSession(ctx, drop); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}

	// Assert
	if _, err := s.SessionByHash(ctx, drop); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleted session still found: %v", err)
	}
	if _, err := s.SessionByHash(ctx, keep); err != nil {
		t.Errorf("other session lost: %v", err)
	}
}

func TestDeleteUserSessionsRemovesAllSessionsOfThatUser(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	first := createTestUser(t, s, "sess-d")
	second := createTestUser(t, s, "sess-e")
	now := time.Now()
	mustCreateSession(t, s, first.ID, now)
	mustCreateSession(t, s, first.ID, now)
	mustCreateSession(t, s, second.ID, now)

	// Act
	if err := s.DeleteUserSessions(ctx, first.ID); err != nil {
		t.Fatalf("DeleteUserSessions: %v", err)
	}

	// Assert
	if n := countRows(t, s, "sessions"); n != 1 {
		t.Errorf("sessions left = %d, want 1", n)
	}
}

func TestDeleteExpiredSessionsRemovesOnlyExpiredAndCountsThem(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "sess-f")
	now := time.Now().UTC()
	mustCreateSession(t, s, u.ID, now.Add(-2*testSessionTTL))
	mustCreateSession(t, s, u.ID, now.Add(-2*testSessionTTL))
	live := mustCreateSession(t, s, u.ID, now)

	// Act
	n, err := s.DeleteExpiredSessions(ctx, now)

	// Assert
	if err != nil {
		t.Fatalf("DeleteExpiredSessions: %v", err)
	}
	if n != 2 {
		t.Errorf("deleted = %d, want 2", n)
	}
	if _, err := s.SessionByHash(ctx, live); err != nil {
		t.Errorf("live session lost: %v", err)
	}
}
