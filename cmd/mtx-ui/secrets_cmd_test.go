package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	testCameraSource = "rtsp://cam:pw@192.0.2.8/live"
	rotateOldKeyByte = 0x11
	rotateNewKeyByte = 0x22
)

// openStoreWith opens the database in dataDir with box and closes it when the test ends.
func openStoreWith(t *testing.T, dataDir string, box *secretbox.Box) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(dataDir, dbFileName), box)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// seedCameraChannel creates one channel with testCameraSource, sealed under the key file at keyPath.
func seedCameraChannel(t *testing.T, dataDir, keyPath string) int64 {
	t.Helper()
	st := openStoreWith(t, dataDir, keyBox(t, settings{secretKeyFile: keyPath}))
	ch, err := st.CreateChannel(context.Background(), store.Channel{Name: "Cam", Path: "cam", Source: testCameraSource})
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	return ch.ID
}

// rotateFixture writes an old and a new key file and seeds a channel under the old key.
type rotateFixture struct {
	dataDir string
	oldKey  string
	newKey  string
	chID    int64
}

func newRotateFixture(t *testing.T) rotateFixture {
	t.Helper()
	f := rotateFixture{
		dataDir: t.TempDir(),
		oldKey:  writeTestFile(t, "old.key", encodeKeyStd(repeatedKey(rotateOldKeyByte))),
		newKey:  writeTestFile(t, "new.key", encodeKeyStd(repeatedKey(rotateNewKeyByte))),
	}
	f.chID = seedCameraChannel(t, f.dataDir, f.oldKey)
	return f
}

func (f rotateFixture) rotateArgs() []string {
	return []string{"secrets", "rotate", "--data", f.dataDir, "--secret-key-file", f.oldKey, "--new-key-file", f.newKey}
}

func TestSecretsRotateReSealsDatabaseUnderNewKey(t *testing.T) {
	f := newRotateFixture(t)
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), f.rotateArgs(), &stdout, &stderr)

	if code != exitOK {
		t.Fatalf("rotate exit = %d, stderr = %s; want 0", code, stderr.String())
	}
	st := openStoreWith(t, f.dataDir, keyBox(t, settings{secretKeyFile: f.newKey}))
	ch, err := st.ChannelByID(context.Background(), f.chID)
	if err != nil || ch.Source != testCameraSource {
		t.Fatalf("after rotate ChannelByID = (%+v, %v), want the original source", ch, err)
	}
}

func TestSecretsRotatePrintsWhatToChange(t *testing.T) {
	f := newRotateFixture(t)
	var stdout, stderr bytes.Buffer

	run(context.Background(), f.rotateArgs(), &stdout, &stderr)

	if !strings.Contains(stdout.String(), "--secret-key-file") || !strings.Contains(stdout.String(), "secret.key") {
		t.Fatalf("stdout = %q, want the instructions for the new key", stdout.String())
	}
}

func TestSecretsRotateLeavesOldKeyUnable(t *testing.T) {
	f := newRotateFixture(t)
	var stdout, stderr bytes.Buffer
	run(context.Background(), f.rotateArgs(), &stdout, &stderr)

	_, err := store.Open(context.Background(), filepath.Join(f.dataDir, dbFileName), keyBox(t, settings{secretKeyFile: f.oldKey}))

	if !errors.Is(err, store.ErrWrongKey) {
		t.Fatalf("Open with old key error = %v, want store.ErrWrongKey", err)
	}
}

func TestSecretsRotateRefusesWrongCurrentKeyAndChangesNothing(t *testing.T) {
	f := newRotateFixture(t)
	wrongCurrent := writeTestFile(t, "wrong.key", encodeKeyStd(repeatedKey(0x33)))
	args := []string{"secrets", "rotate", "--data", f.dataDir, "--secret-key-file", wrongCurrent, "--new-key-file", f.newKey}
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), args, &stdout, &stderr)

	if code != exitFailure {
		t.Fatalf("exit = %d, want %d for a wrong current key", code, exitFailure)
	}
	st := openStoreWith(t, f.dataDir, keyBox(t, settings{secretKeyFile: f.oldKey}))
	if _, err := st.ChannelByID(context.Background(), f.chID); err != nil {
		t.Fatalf("original key no longer opens the data after refused rotate: %v", err)
	}
}

func TestSecretsRotateRefusesMissingDatabaseWithoutCreatingOne(t *testing.T) {
	dataDir := t.TempDir()
	newKey := writeTestFile(t, "new.key", encodeKeyStd(repeatedKey(rotateNewKeyByte)))
	args := []string{"secrets", "rotate", "--data", dataDir, "--new-key-file", newKey}
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), args, &stdout, &stderr)

	if code != exitFailure {
		t.Fatalf("exit = %d, want %d when no database exists", code, exitFailure)
	}
	if _, err := os.Stat(filepath.Join(dataDir, dbFileName)); !os.IsNotExist(err) {
		t.Fatalf("rotate created a database (stat err %v)", err)
	}
}

func TestSecretsRotateRequiresNewKeyFile(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"secrets", "rotate", "--data", t.TempDir()}, &stdout, &stderr)

	if code != exitUsage {
		t.Fatalf("exit = %d, want %d without --new-key-file", code, exitUsage)
	}
}

func TestSecretsWithoutRotateIsUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"secrets", "frobnicate"}, &stdout, &stderr)

	if code != exitUsage {
		t.Fatalf("exit = %d, want %d for an unknown secrets command", code, exitUsage)
	}
}
