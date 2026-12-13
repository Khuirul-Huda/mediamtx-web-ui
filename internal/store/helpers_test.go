package store

import (
	"context"
	"crypto/rand"
	"fmt"
	"path/filepath"
	"testing"
)

const testCredentialIDLen = 32

// openTestStore opens a fresh database in a temporary directory and closes it
// when the test ends.
func openTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// newCredentialID returns 32 random bytes for use as an OPAQUE credential id.
func newCredentialID(t *testing.T) []byte {
	t.Helper()
	b := make([]byte, testCredentialIDLen)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	return b
}

// createTestUser inserts a viewer with a fresh credential id.
func createTestUser(t *testing.T, s *Store, name string) User {
	t.Helper()
	u, err := s.CreateUser(context.Background(), NewUser{
		Name:         name,
		Role:         RoleViewer,
		CredentialID: newCredentialID(t),
	})
	if err != nil {
		t.Fatalf("CreateUser(%q): %v", name, err)
	}
	return u
}

// countRows returns the number of rows in a table. The table name must be a
// fixed identifier from the test code.
func countRows(t *testing.T, s *Store, table string) int {
	t.Helper()
	var n int
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", table)
	if err := s.db.QueryRow(query).Scan(&n); err != nil {
		t.Fatalf("counting %s: %v", table, err)
	}
	return n
}
