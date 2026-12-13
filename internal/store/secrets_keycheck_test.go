package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

// sealedStoreWithoutKeyCheck makes a database that holds a sealed channel source
// but has lost its key-check row, and returns its path.
func sealedStoreWithoutKeyCheck(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(context.Background(), path, testBox(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	createCameraChannel(t, s)
	mustExec(t, s, `DELETE FROM settings WHERE key = ?`, keyCheckSetting)
	mustClose(t, s)
	return path
}

func TestOpenWithoutKeyCheckRefusesKeyThatCannotOpenSealedData(t *testing.T) {
	path := sealedStoreWithoutKeyCheck(t)

	wrong, err := Open(context.Background(), path, otherBox(t))

	if !errors.Is(err, ErrWrongKey) {
		if wrong != nil {
			_ = wrong.Close()
		}
		t.Fatalf("Open with wrong key and no key check: error = %v, want ErrWrongKey", err)
	}
}

func TestOpenWithoutKeyCheckAcceptsRightKeyAndRestoresCheck(t *testing.T) {
	path := sealedStoreWithoutKeyCheck(t)

	s, err := Open(context.Background(), path, testBox(t))
	if err != nil {
		t.Fatalf("Open with right key and no key check: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	if raw := rawText(t, s, `SELECT value FROM settings WHERE key = ?`, keyCheckSetting); raw == "" {
		t.Fatalf("key check was not written back")
	}
}

func TestOpenWithoutKeyCheckRefusesWrongKeyWhenOnlyASettingIsSealed(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.PutSecretSetting(ctx, testSecretKey, []byte(testSecretValue)); err != nil {
		t.Fatalf("PutSecretSetting: %v", err)
	}
	mustExec(t, s, `DELETE FROM settings WHERE key = ?`, keyCheckSetting)
	mustClose(t, s)

	wrong, err := Open(ctx, path, otherBox(t))

	if !errors.Is(err, ErrWrongKey) {
		if wrong != nil {
			_ = wrong.Close()
		}
		t.Fatalf("Open with wrong key, only a sealed setting: error = %v, want ErrWrongKey", err)
	}
}
