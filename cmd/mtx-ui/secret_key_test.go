package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
)

const (
	testSealPlain  = "rtsp://cam:pw@192.0.2.5/live"
	testSealAAD    = "mtx-ui|test|test|1"
	ownerOnlyMode  = 0o600
	groupReadMode  = 0o640
	shortKeyB64    = "AAAA"
	testKeyStdText = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
)

// keyBox returns the box for a key file or environment value, failing the test on error.
func keyBox(t *testing.T, cfg settings) *secretbox.Box {
	t.Helper()
	box, err := openSecretBox(cfg)
	if err != nil {
		t.Fatalf("openSecretBox: %v", err)
	}
	return box
}

// sealedWith seals testSealPlain with box.
func sealedWith(t *testing.T, box *secretbox.Box) string {
	t.Helper()
	sealed, err := box.Seal([]byte(testSealPlain), testSealAAD)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	return sealed
}

func TestDataDirKeyIsCreatedOwnerOnlyAndReused(t *testing.T) {
	dataDir := t.TempDir()
	cfg := settings{dataDir: dataDir}

	first := keyBox(t, cfg)
	second := keyBox(t, cfg)

	info, err := os.Stat(filepath.Join(dataDir, secretKeyFileName))
	if err != nil {
		t.Fatalf("stat secret.key: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != ownerOnlyMode {
		t.Fatalf("secret.key mode = %o, want 600", info.Mode().Perm())
	}
	if _, err := second.Open(sealedWith(t, first), testSealAAD); err != nil {
		t.Fatalf("second load does not open values sealed with the first: %v", err)
	}
}

func TestSecretKeyFileReplacesDataDirKey(t *testing.T) {
	dataDir := t.TempDir()
	keyPath := writeTestFile(t, "key", testKeyStdText)

	keyBox(t, settings{dataDir: dataDir, secretKeyFile: keyPath})

	if _, err := os.Stat(filepath.Join(dataDir, secretKeyFileName)); !os.IsNotExist(err) {
		t.Fatalf("secret.key was created although a key file was given (stat err %v)", err)
	}
}

func TestEnvironmentKeyIsUsedWhenNoFileIsGiven(t *testing.T) {
	dataDir := t.TempDir()
	cfg := settings{dataDir: dataDir, secretKeyInline: testKeyStdText}

	box := keyBox(t, cfg)
	fromFile := keyBox(t, settings{dataDir: t.TempDir(), secretKeyFile: writeTestFile(t, "k", testKeyStdText)})

	if _, err := fromFile.Open(sealedWith(t, box), testSealAAD); err != nil {
		t.Fatalf("environment key does not match the same key in a file: %v", err)
	}
}

func TestKeyFileWithOtherUsersAccessIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not enforced on Windows")
	}
	keyPath := writeTestFile(t, "key", testKeyStdText)
	if err := os.Chmod(keyPath, groupReadMode); err != nil {
		t.Fatalf("Chmod: %v", err)
	}

	_, err := openSecretBox(settings{secretKeyFile: keyPath})

	if err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Fatalf("openSecretBox error = %v, want a one-line reason naming chmod 600", err)
	}
}

func TestKeyThatDecodesToOtherThan32BytesIsRefused(t *testing.T) {
	cases := map[string]string{"too short": shortKeyB64, "not base64": "%%%not-base64%%%"}
	for name, value := range cases {
		_, err := openSecretBox(settings{secretKeyInline: value})

		if err == nil {
			t.Errorf("%s key was accepted", name)
		}
	}
}

func TestKeyGivenAsFileAndEnvironmentIsRefused(t *testing.T) {
	keyPath := writeTestFile(t, "key", testKeyStdText)

	_, err := openSecretBox(settings{secretKeyFile: keyPath, secretKeyInline: testKeyStdText})

	if !errors.Is(err, errKeySourcesConflict) {
		t.Fatalf("openSecretBox error = %v, want errKeySourcesConflict", err)
	}
}

func TestKeyAcceptsURLAlphabetBase64(t *testing.T) {
	standard := repeatedKey(0xfb)
	urlText := encodeKeyURL(standard)
	box := keyBox(t, settings{secretKeyInline: urlText})
	reference := keyBox(t, settings{secretKeyInline: encodeKeyStd(standard)})

	if _, err := reference.Open(sealedWith(t, box), testSealAAD); err != nil {
		t.Fatalf("URL-alphabet key does not match the standard encoding of the same bytes: %v", err)
	}
}

func TestKeyFileTrimsSurroundingWhitespace(t *testing.T) {
	keyPath := writeTestFile(t, "key", "\n  "+testKeyStdText+"\n\n")

	box := keyBox(t, settings{secretKeyFile: keyPath})
	reference := keyBox(t, settings{secretKeyInline: testKeyStdText})

	if _, err := reference.Open(sealedWith(t, box), testSealAAD); err != nil {
		t.Fatalf("key file with whitespace did not load the same key: %v", err)
	}
}

// repeatedKey returns a 32-byte key of one repeated byte. 0xfb encodes to + and / in standard base64.
func repeatedKey(fill byte) []byte {
	return bytes.Repeat([]byte{fill}, secretKeyLen)
}

func encodeKeyStd(raw []byte) string { return base64.StdEncoding.EncodeToString(raw) }

func encodeKeyURL(raw []byte) string { return base64.URLEncoding.EncodeToString(raw) }
