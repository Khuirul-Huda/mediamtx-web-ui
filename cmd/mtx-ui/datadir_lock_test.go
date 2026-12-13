package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// refusedServeDeadline bounds a serve run that should refuse at once, so a missing lock fails instead of hanging.
const refusedServeDeadline = 10 * time.Second

// holdDataDir locks dir for the rest of the test, as a running server would.
func holdDataDir(t *testing.T, dir string) {
	t.Helper()
	lock, err := lockDataDir(dir)
	if err != nil {
		t.Fatalf("lockDataDir: %v", err)
	}
	t.Cleanup(func() { _ = lock.release() })
}

func TestLockDataDirRefusesSecondHolder(t *testing.T) {
	dir := t.TempDir()
	holdDataDir(t, dir)

	_, err := lockDataDir(dir)

	if !errors.Is(err, errDataDirInUse) {
		t.Fatalf("second lockDataDir error = %v, want errDataDirInUse", err)
	}
}

func TestLockDataDirIsFreeAgainAfterRelease(t *testing.T) {
	dir := t.TempDir()
	first, err := lockDataDir(dir)
	if err != nil {
		t.Fatalf("first lockDataDir: %v", err)
	}
	if err := first.release(); err != nil {
		t.Fatalf("release: %v", err)
	}

	second, err := lockDataDir(dir)

	if err != nil {
		t.Fatalf("lockDataDir after release: %v", err)
	}
	_ = second.release()
}

func TestSecretsRotateRefusesWhileDataDirIsInUse(t *testing.T) {
	f := newRotateFixture(t)
	holdDataDir(t, f.dataDir)
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), f.rotateArgs(), &stdout, &stderr)

	if code != exitFailure {
		t.Fatalf("exit = %d, want %d while the data directory is in use", code, exitFailure)
	}
	if !strings.Contains(stderr.String(), "stop it first") {
		t.Fatalf("stderr = %q, want advice to stop the running server", stderr.String())
	}
	st := openStoreWith(t, f.dataDir, keyBox(t, settings{secretKeyFile: f.oldKey}))
	if _, err := st.ChannelByID(context.Background(), f.chID); err != nil {
		t.Fatalf("old key no longer opens the data after refused rotate: %v", err)
	}
}

func TestServeRefusesWhileDataDirIsInUse(t *testing.T) {
	dir := t.TempDir()
	holdDataDir(t, dir)
	args := []string{"--listen", freeLoopbackAddr(t), "--callback-listen", freeLoopbackAddr(t),
		"--data", dir, "--mtx-api", "http://127.0.0.1:1"}
	ctx, cancel := context.WithTimeout(context.Background(), refusedServeDeadline)
	defer cancel()
	var stdout bytes.Buffer
	var stderr lockedBuffer

	code := run(ctx, args, &stdout, &stderr)

	if code != exitFailure {
		t.Fatalf("exit = %d, want %d while the data directory is in use", code, exitFailure)
	}
	if !strings.Contains(stderr.String(), "in use") {
		t.Fatalf("stderr = %q, want it to say the data directory is in use", stderr.String())
	}
}
