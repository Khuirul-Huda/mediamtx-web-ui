package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func mustPutEnrollment(t *testing.T, s *Store, userID int64, expires time.Time) []byte {
	t.Helper()
	hash := newCredentialID(t)
	e := Enrollment{TokenHash: hash, UserID: userID, ExpiresAt: expires}
	if err := s.PutEnrollment(context.Background(), e); err != nil {
		t.Fatalf("PutEnrollment: %v", err)
	}
	return hash
}

func TestConsumeEnrollmentSucceedsOnceThenNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "enr-a")
	now := time.Now()
	hash := mustPutEnrollment(t, s, u.ID, now.Add(time.Hour))

	// Act
	got, err := s.ConsumeEnrollment(ctx, hash, now)
	_, secondErr := s.ConsumeEnrollment(ctx, hash, now)

	// Assert
	if err != nil {
		t.Fatalf("first ConsumeEnrollment: %v", err)
	}
	if got.UserID != u.ID {
		t.Errorf("UserID = %d, want %d", got.UserID, u.ID)
	}
	if !errors.Is(secondErr, ErrNotFound) {
		t.Errorf("second ConsumeEnrollment error = %v, want ErrNotFound", secondErr)
	}
}

func TestConsumeEnrollmentExpiredReturnsNotFoundAndDeletesRow(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "enr-b")
	now := time.Now()
	hash := mustPutEnrollment(t, s, u.ID, now.Add(-time.Minute))

	// Act
	_, err := s.ConsumeEnrollment(ctx, hash, now)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ConsumeEnrollment error = %v, want ErrNotFound", err)
	}
	if n := countRows(t, s, "enrollments"); n != 0 {
		t.Errorf("enrollments rows = %d, want 0", n)
	}
}

func TestPeekEnrollmentDoesNotDeleteRow(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "enr-c")
	now := time.Now()
	hash := mustPutEnrollment(t, s, u.ID, now.Add(time.Hour))

	// Act
	_, err := s.PeekEnrollment(ctx, hash, now)

	// Assert
	if err != nil {
		t.Fatalf("PeekEnrollment: %v", err)
	}
	if _, err := s.ConsumeEnrollment(ctx, hash, now); err != nil {
		t.Errorf("ConsumeEnrollment after Peek: %v", err)
	}
}

func TestPeekEnrollmentExpiredReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "enr-d")
	now := time.Now()
	hash := mustPutEnrollment(t, s, u.ID, now.Add(-time.Second))

	// Act
	_, err := s.PeekEnrollment(ctx, hash, now)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("PeekEnrollment error = %v, want ErrNotFound", err)
	}
}

func TestPutEnrollmentReplacesExistingEnrollmentOfUser(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "enr-e")
	now := time.Now()
	oldHash := mustPutEnrollment(t, s, u.ID, now.Add(time.Hour))
	newHash := mustPutEnrollment(t, s, u.ID, now.Add(2*time.Hour))

	// Act
	_, oldErr := s.PeekEnrollment(ctx, oldHash, now)
	_, newErr := s.PeekEnrollment(ctx, newHash, now)

	// Assert
	if !errors.Is(oldErr, ErrNotFound) {
		t.Errorf("old enrollment still valid: %v", oldErr)
	}
	if newErr != nil {
		t.Errorf("new enrollment not found: %v", newErr)
	}
	if n := countRows(t, s, "enrollments"); n != 1 {
		t.Errorf("enrollments rows = %d, want 1", n)
	}
}

func TestPutEnrollmentForMissingUserReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	e := Enrollment{TokenHash: newCredentialID(t), UserID: 404, ExpiresAt: time.Now().Add(time.Hour)}

	// Act
	err := s.PutEnrollment(context.Background(), e)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("PutEnrollment error = %v, want ErrNotFound", err)
	}
}
