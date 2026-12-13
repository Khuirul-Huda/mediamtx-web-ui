package store

import (
	"context"
	"errors"
	"testing"
)

func TestStreamTokenUserReturnsOwnerOfToken(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "stream-a")
	hash := []byte("hash-a")
	if err := s.ReplaceStreamToken(ctx, u.ID, hash); err != nil {
		t.Fatalf("ReplaceStreamToken: %v", err)
	}

	// Act
	got, err := s.StreamTokenUser(ctx, hash)

	// Assert
	if err != nil {
		t.Fatalf("StreamTokenUser: %v", err)
	}
	if got.ID != u.ID {
		t.Errorf("StreamTokenUser id = %d, want %d", got.ID, u.ID)
	}
}

func TestStreamTokenUserForDisabledUserReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "stream-b")
	hash := []byte("hash-b")
	if err := s.ReplaceStreamToken(ctx, u.ID, hash); err != nil {
		t.Fatalf("ReplaceStreamToken: %v", err)
	}
	mustDisable(t, s, u.ID)

	// Act
	_, err := s.StreamTokenUser(ctx, hash)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("StreamTokenUser error = %v, want ErrNotFound", err)
	}
}

func TestReplaceStreamTokenKeepsOneTokenPerUser(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "stream-c")
	oldHash := []byte("old-hash")
	newHash := []byte("new-hash")
	if err := s.ReplaceStreamToken(ctx, u.ID, oldHash); err != nil {
		t.Fatalf("first ReplaceStreamToken: %v", err)
	}

	// Act
	if err := s.ReplaceStreamToken(ctx, u.ID, newHash); err != nil {
		t.Fatalf("second ReplaceStreamToken: %v", err)
	}

	// Assert
	if _, err := s.StreamTokenUser(ctx, oldHash); !errors.Is(err, ErrNotFound) {
		t.Errorf("old token still valid: %v", err)
	}
	if _, err := s.StreamTokenUser(ctx, newHash); err != nil {
		t.Errorf("new token not valid: %v", err)
	}
	if n := countRows(t, s, "stream_tokens"); n != 1 {
		t.Errorf("stream_tokens rows = %d, want 1", n)
	}
}

func TestReplaceStreamTokenForMissingUserReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	err := s.ReplaceStreamToken(context.Background(), 404, []byte("h"))

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ReplaceStreamToken error = %v, want ErrNotFound", err)
	}
}

func TestDeleteStreamTokenMissingReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	err := s.DeleteStreamToken(context.Background(), 404)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("DeleteStreamToken error = %v, want ErrNotFound", err)
	}
}
