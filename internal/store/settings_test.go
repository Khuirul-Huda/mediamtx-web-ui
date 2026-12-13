package store

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestSettingMissingKeyReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	_, err := s.Setting(context.Background(), "absent")

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Setting error = %v, want ErrNotFound", err)
	}
}

func TestPutSettingInsertsThenUpserts(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	const key = "theme"

	// Act
	if err := s.PutSetting(ctx, key, []byte("light")); err != nil {
		t.Fatalf("PutSetting first: %v", err)
	}
	if err := s.PutSetting(ctx, key, []byte("dark")); err != nil {
		t.Fatalf("PutSetting second: %v", err)
	}
	got, err := s.Setting(ctx, key)

	// Assert
	if err != nil {
		t.Fatalf("Setting: %v", err)
	}
	if !bytes.Equal(got, []byte("dark")) {
		t.Errorf("Setting = %q, want %q", got, "dark")
	}
}
