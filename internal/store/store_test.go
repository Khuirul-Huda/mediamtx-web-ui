package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	testOwnerOnlyFile = 0o600
	testOwnerOnlyDir  = 0o700
	testWideFile      = 0o644
)

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %q: %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("mode of %q = %o, want %o", path, got, want)
	}
}

func TestOpenCreatesMissingFileAndParentWithOwnerOnlyModes(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "nested", "mtx.db")

	// Act
	s, err := Open(context.Background(), path, testBox(t))

	// Assert
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	assertMode(t, path, testOwnerOnlyFile)
	assertMode(t, filepath.Dir(path), testOwnerOnlyDir)
}

func TestOpenRepairsGroupAndOtherBitsOnExistingFile(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "mtx.db")
	if err := os.WriteFile(path, nil, testWideFile); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chmod(path, testWideFile); err != nil {
		t.Fatalf("Chmod: %v", err)
	}

	// Act
	s, err := Open(context.Background(), path, testBox(t))

	// Assert
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	assertMode(t, path, testOwnerOnlyFile)
}

func TestReopenUpToDateDatabaseKeepsSchemaVersion(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "mtx.db")
	first, err := Open(context.Background(), path, testBox(t))
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Act
	second, err := Open(context.Background(), path, testBox(t))

	// Assert
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })
	if v := schemaVersion(t, second); v != len(migrations) {
		t.Errorf("user_version = %d, want %d", v, len(migrations))
	}
}

func TestOpenRefusesDatabaseWithNewerUserVersion(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(context.Background(), path, testBox(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatalf("setting user_version: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Act
	_, err = Open(context.Background(), path, testBox(t))

	// Assert
	if !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("Open error = %v, want ErrSchemaTooNew", err)
	}
}

func TestLockUserRoundTripKeepsMillisecondsInUTC(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	u := createTestUser(t, s, "alice")
	until := time.Date(2031, 2, 3, 4, 5, 6, 789123456, time.FixedZone("UTC+7", 7*3600))

	// Act
	if err := s.LockUser(context.Background(), u.ID, until); err != nil {
		t.Fatalf("LockUser: %v", err)
	}
	got, err := s.UserByID(context.Background(), u.ID)

	// Assert
	if err != nil {
		t.Fatalf("UserByID: %v", err)
	}
	want := until.Truncate(time.Millisecond)
	if !got.LockedUntil.Equal(want) {
		t.Errorf("LockedUntil = %v, want %v", got.LockedUntil, want)
	}
	if got.LockedUntil.Location() != time.UTC {
		t.Errorf("LockedUntil location = %v, want UTC", got.LockedUntil.Location())
	}
}

func TestNullableTimeZeroIsStoredAsNull(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	u := createTestUser(t, s, "bob")

	// Act
	got, err := s.UserByID(context.Background(), u.ID)

	// Assert
	if err != nil {
		t.Fatalf("UserByID: %v", err)
	}
	if !got.LockedUntil.IsZero() {
		t.Errorf("LockedUntil = %v, want zero time", got.LockedUntil)
	}
}

func schemaVersion(t *testing.T, s *Store) int {
	t.Helper()
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatalf("reading user_version: %v", err)
	}
	return v
}
