package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// seedUser creates a user in dataDir the way the server would, then closes the store.
func seedUser(t *testing.T, dataDir string, account seed) {
	t.Helper()
	ctx := context.Background()
	st, authSvc, err := openAuth(ctx, dataAccess{dir: dataDir, box: keyBox(t, settings{dataDir: dataDir})})
	if err != nil {
		t.Fatalf("openAuth: %v", err)
	}
	defer st.Close()
	if _, _, err := authSvc.CreateUser(ctx, account.name, account.role); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
}

// seed describes a user to create in a test data directory.
type seed struct {
	name string
	role store.Role
}

func TestUsersResetPrintsEnrollmentLinkForKnownUser(t *testing.T) {
	dataDir := t.TempDir()
	seedUser(t, dataDir, seed{name: "alice", role: store.RoleViewer})
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"users", "reset", "--data", dataDir, "Alice"}, &stdout, &stderr)

	if code != exitOK {
		t.Fatalf("exit code = %d, stderr = %s; want 0", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Enrollment link (valid 24 h): /#/enroll?token=") {
		t.Fatalf("stdout = %q, want the enrollment link", stdout.String())
	}
	if !strings.Contains(stdout.String(), "Prefix it with this server's address") {
		t.Fatalf("stdout = %q, want the prefix hint", stdout.String())
	}
}

func TestUsersResetFailsForUnknownUser(t *testing.T) {
	dataDir := t.TempDir()
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"users", "reset", "--data", dataDir, "bob"}, &stdout, &stderr)

	if code != exitFailure {
		t.Fatalf("exit code = %d, want %d", code, exitFailure)
	}
	if !strings.Contains(stderr.String(), `no user named "bob"`) {
		t.Fatalf("stderr = %q, want the unknown-user message", stderr.String())
	}
}

func TestUsersResetRequiresExactlyOneName(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"users", "reset", "--data", t.TempDir()}, &stdout, &stderr)

	if code != exitUsage {
		t.Fatalf("exit code = %d, want %d", code, exitUsage)
	}
}
