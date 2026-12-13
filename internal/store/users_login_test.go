package store

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func TestSetUserRecordResetsFailedLoginsAndLock(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "erin")
	if _, err := s.AddFailedLogin(ctx, u.ID); err != nil {
		t.Fatalf("AddFailedLogin: %v", err)
	}
	if err := s.LockUser(ctx, u.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("LockUser: %v", err)
	}
	record := []byte("registration-record")

	// Act
	if err := s.SetUserRecord(ctx, u.ID, record); err != nil {
		t.Fatalf("SetUserRecord: %v", err)
	}
	got, err := s.UserByID(ctx, u.ID)

	// Assert
	if err != nil {
		t.Fatalf("UserByID: %v", err)
	}
	if !bytes.Equal(got.Record, record) {
		t.Errorf("Record = %q, want %q", got.Record, record)
	}
	if got.FailedLogins != 0 || !got.LockedUntil.IsZero() {
		t.Errorf("failures=%d locked=%v, want 0 and zero time", got.FailedLogins, got.LockedUntil)
	}
}

func TestAddFailedLoginCountsUpAndReturnsNewCount(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "frank")

	// Act and Assert
	for want := 1; want <= 3; want++ {
		got, err := s.AddFailedLogin(ctx, u.ID)
		if err != nil {
			t.Fatalf("AddFailedLogin #%d: %v", want, err)
		}
		if got != want {
			t.Errorf("AddFailedLogin #%d returned %d", want, got)
		}
	}
}

func TestAddFailedLoginMissingUserReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	_, err := s.AddFailedLogin(context.Background(), 404)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("AddFailedLogin error = %v, want ErrNotFound", err)
	}
}

func TestDeleteUserCascadesSessionsEnrollmentsAndStreamToken(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "gina")
	now := time.Now()
	mustCreateSession(t, s, u.ID, now)
	mustPutEnrollment(t, s, u.ID, now.Add(time.Hour))
	if err := s.ReplaceStreamToken(ctx, u.ID, []byte("stream-hash")); err != nil {
		t.Fatalf("ReplaceStreamToken: %v", err)
	}

	// Act
	if err := s.DeleteUser(ctx, u.ID); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}

	// Assert
	for _, table := range []string{"sessions", "enrollments", "stream_tokens"} {
		if n := countRows(t, s, table); n != 0 {
			t.Errorf("%s has %d rows after DeleteUser, want 0", table, n)
		}
	}
}

func TestDeleteUserMissingReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	err := s.DeleteUser(context.Background(), 404)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("DeleteUser error = %v, want ErrNotFound", err)
	}
}

func TestLockUserMissingUserReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	err := s.LockUser(context.Background(), 404, time.Now())

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("LockUser error = %v, want ErrNotFound", err)
	}
}

func mustSetRole(t *testing.T, s *Store, id int64, role Role) {
	t.Helper()
	if err := s.SetUserRole(context.Background(), id, role); err != nil {
		t.Fatalf("SetUserRole(%d): %v", id, err)
	}
}

func mustSetRecord(t *testing.T, s *Store, id int64) {
	t.Helper()
	if err := s.SetUserRecord(context.Background(), id, []byte("record")); err != nil {
		t.Fatalf("SetUserRecord(%d): %v", id, err)
	}
}

func mustDisable(t *testing.T, s *Store, id int64) {
	t.Helper()
	if err := s.DisableUser(context.Background(), id); err != nil {
		t.Fatalf("DisableUser(%d): %v", id, err)
	}
}

func TestResetFailedLoginsClearsLockedUntil(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "gina")
	if _, err := s.AddFailedLogin(ctx, u.ID); err != nil {
		t.Fatalf("AddFailedLogin: %v", err)
	}
	if err := s.LockUser(ctx, u.ID, time.Now().Add(-time.Minute)); err != nil {
		t.Fatalf("LockUser: %v", err)
	}

	// Act
	if err := s.ResetFailedLogins(ctx, u.ID); err != nil {
		t.Fatalf("ResetFailedLogins: %v", err)
	}
	got, err := s.UserByID(ctx, u.ID)

	// Assert
	if err != nil {
		t.Fatalf("UserByID: %v", err)
	}
	if got.FailedLogins != 0 || !got.LockedUntil.IsZero() {
		t.Errorf("failures=%d locked=%v, want 0 and zero time", got.FailedLogins, got.LockedUntil)
	}
}
