package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
)

const (
	secretKeyFileName = "secret.key"
	secretKeyLen      = 32
	dataDirMode       = 0o700
	secretKeyFileMode = 0o600
)

// errKeySourcesConflict means the key was given both as a file and in the environment.
var errKeySourcesConflict = errors.New("give the secret key once: --secret-key-file or MTXUI_SECRET_KEY, not both")

// keyFromDataDir reports whether no key is configured, so the key lives in <data>/secret.key.
func (s settings) keyFromDataDir() bool {
	return s.secretKeyFile == "" && s.secretKeyInline == ""
}

// openSecretBox returns the sealing box for the configured key. On first run without a configured
// key it creates <data>/secret.key.
func openSecretBox(cfg settings) (*secretbox.Box, error) {
	if cfg.keyFromDataDir() {
		if err := ensureDataDirKey(cfg.dataDir); err != nil {
			return nil, err
		}
	}
	return loadSecretBox(cfg)
}

// loadSecretBox returns the sealing box for the configured key without creating anything.
func loadSecretBox(cfg settings) (*secretbox.Box, error) {
	switch {
	case cfg.secretKeyFile != "" && cfg.secretKeyInline != "":
		return nil, errKeySourcesConflict
	case cfg.secretKeyFile != "":
		return readKeyFileBox(cfg.secretKeyFile)
	case cfg.secretKeyInline != "":
		return boxFromEncodedKey(cfg.secretKeyInline)
	default:
		return readKeyFileBox(filepath.Join(cfg.dataDir, secretKeyFileName))
	}
}

// ensureDataDirKey creates <data>/secret.key with a random key when it does not exist yet.
func ensureDataDirKey(dataDir string) error {
	path := filepath.Join(dataDir, secretKeyFileName)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := os.MkdirAll(dataDir, dataDirMode); err != nil {
		return fmt.Errorf("creating data directory: %w", err)
	}
	raw := make([]byte, secretKeyLen)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Errorf("generating secret key: %w", err)
	}
	return writeNewKeyFile(path, base64.StdEncoding.EncodeToString(raw))
}

// writeNewKeyFile creates path owner-only and fails if it already exists, so no key is overwritten.
func writeNewKeyFile(path, encoded string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, secretKeyFileMode)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("creating secret key file: %w", err)
	}
	if _, err := f.WriteString(encoded + "\n"); err != nil {
		_ = f.Close()
		return fmt.Errorf("writing secret key file: %w", err)
	}
	return f.Close()
}

// readKeyFileBox loads the key in path after refusing a file that other users can read.
func readKeyFileBox(path string) (*secretbox.Box, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("reading secret key file: %w", err)
	}
	if err := refuseSharedKeyFile(path, info); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading secret key file: %w", err)
	}
	return boxFromEncodedKey(string(data))
}

// boxFromEncodedKey decodes a base64 key (standard or URL alphabet, surrounding whitespace ignored).
func boxFromEncodedKey(encoded string) (*secretbox.Box, error) {
	text := strings.TrimSpace(encoded)
	raw, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		raw, err = base64.URLEncoding.DecodeString(text)
	}
	if err != nil {
		return nil, fmt.Errorf("secret key is not base64: %w", err)
	}
	box, err := secretbox.New(raw)
	if err != nil {
		return nil, fmt.Errorf("secret key: %w", err)
	}
	return box, nil
}
