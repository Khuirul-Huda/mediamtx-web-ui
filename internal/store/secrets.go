package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
)

const (
	// ServerKeyMaterialSetting holds the OPAQUE server keys. It is sealed at rest.
	ServerKeyMaterialSetting = "opaque.server_key_material"

	keyCheckSetting   = "secretbox.check"
	keyCheckPlaintext = "mtx-ui key check"
	channelsTable     = "channels"
	settingsTable     = "settings"
	sourceColumn      = "source"
	valueColumn       = "value"
)

// ErrWrongKey means the secret key does not open this database's sealed values.
var ErrWrongKey = errors.New("the secret key does not match this database")

// sqlRunner is satisfied by *sql.DB and *sql.Tx, so secret work can run in one transaction.
type sqlRunner interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// SecretSetting returns the decrypted value for key, or ErrNotFound.
func (s *Store) SecretSetting(ctx context.Context, key string) ([]byte, error) {
	raw, err := s.Setting(ctx, key)
	if err != nil {
		return nil, err
	}
	plaintext, err := s.box.Open(string(raw), settingAAD(key))
	if err != nil {
		return nil, fmt.Errorf("opening setting %q: %w", key, err)
	}
	return plaintext, nil
}

// PutSecretSetting stores value under key, sealed with the store's key.
func (s *Store) PutSecretSetting(ctx context.Context, key string, value []byte) error {
	sealed, err := s.box.Seal(value, settingAAD(key))
	if err != nil {
		return fmt.Errorf("sealing setting %q: %w", key, err)
	}
	return s.PutSetting(ctx, key, []byte(sealed))
}

// Rekey re-seals every sealed value and the key check under next, in one transaction.
// On success the store uses next from then on. The store must not be serving requests.
func (s *Store) Rekey(ctx context.Context, next *secretbox.Box) error {
	if next == nil {
		return ErrNoSecretBox
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning rekey: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := rekeyChannelSources(ctx, tx, s.box, next); err != nil {
		return err
	}
	if err := rekeySettings(ctx, tx, s.box, next); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing rekey: %w", err)
	}
	s.box = next
	return nil
}

// secureAtRest verifies box against the stored key check, writes the check when the
// database has none, and seals every plaintext secret. It runs in one transaction.
func secureAtRest(ctx context.Context, db *sql.DB, box *secretbox.Box) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning secret migration: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := verifyOrWriteKeyCheck(ctx, tx, box); err != nil {
		return err
	}
	if err := sealPlainChannelSources(ctx, tx, box); err != nil {
		return err
	}
	if err := sealPlainSettings(ctx, tx, box); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing secret migration: %w", err)
	}
	return nil
}

// verifyOrWriteKeyCheck writes the sealed key check on first use and refuses a box that does not open it.
func verifyOrWriteKeyCheck(ctx context.Context, r sqlRunner, box *secretbox.Box) error {
	raw, err := settingValue(ctx, r, keyCheckSetting)
	if errors.Is(err, ErrNotFound) {
		return writeKeyCheckIfSealedDataOpens(ctx, r, box)
	}
	if err != nil {
		return err
	}
	if _, err := box.Open(string(raw), settingAAD(keyCheckSetting)); err != nil {
		return ErrWrongKey
	}
	return nil
}

// writeKeyCheckIfSealedDataOpens writes the key check, but only after box opens the
// sealed values already stored, so a lost check row cannot let a wrong key in.
func writeKeyCheckIfSealedDataOpens(ctx context.Context, r sqlRunner, box *secretbox.Box) error {
	if err := openOneSealedValue(ctx, r, box); err != nil {
		return err
	}
	return writeSealedSetting(ctx, sealWriter{run: r, box: box}, keyCheckSetting, []byte(keyCheckPlaintext))
}

// sealPlainChannelSources seals every channel source that is still plaintext.
func sealPlainChannelSources(ctx context.Context, r sqlRunner, box *secretbox.Box) error {
	rows, err := r.QueryContext(ctx, selectChannelSourcesSQL)
	if err != nil {
		return fmt.Errorf("listing channel sources: %w", err)
	}
	sources, err := collectRows(rows, scanChannelSource)
	if err != nil {
		return err
	}
	for _, src := range sources {
		if secretbox.IsSealed(src.text) {
			continue
		}
		if err := writeChannelSource(ctx, sealWriter{run: r, box: box}, src.id, src.text); err != nil {
			return err
		}
	}
	return nil
}

// sealPlainSettings seals the secret settings that still hold plaintext.
func sealPlainSettings(ctx context.Context, r sqlRunner, box *secretbox.Box) error {
	err := sealSetting(ctx, r, box, ServerKeyMaterialSetting)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// sealSetting seals the stored value of key when it is plaintext. A missing key is ErrNotFound.
func sealSetting(ctx context.Context, r sqlRunner, box *secretbox.Box, key string) error {
	raw, err := settingValue(ctx, r, key)
	if err != nil {
		return err
	}
	if secretbox.IsSealed(string(raw)) {
		return nil
	}
	return writeSealedSetting(ctx, sealWriter{run: r, box: box}, key, raw)
}
