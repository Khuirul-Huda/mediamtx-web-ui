package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestRekeyResealsValuesUnderNewKey(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	id := createCameraChannel(t, s)
	if err := s.PutSecretSetting(ctx, testSecretKey, []byte(testSecretValue)); err != nil {
		t.Fatalf("PutSecretSetting: %v", err)
	}
	oldRaw := rawText(t, s, `SELECT source FROM channels WHERE id = ?`, id)

	if err := s.Rekey(ctx, otherBox(t)); err != nil {
		t.Fatalf("Rekey: %v", err)
	}
	mustClose(t, s)
	rotated, err := Open(ctx, path, otherBox(t))

	if err != nil {
		t.Fatalf("Open with new key: %v", err)
	}
	t.Cleanup(func() { _ = rotated.Close() })
	ch, err := rotated.ChannelByID(ctx, id)
	if err != nil {
		t.Fatalf("ChannelByID: %v", err)
	}
	secret, err := rotated.SecretSetting(ctx, testSecretKey)
	if err != nil {
		t.Fatalf("SecretSetting: %v", err)
	}
	if ch.Source != testCameraURL || string(secret) != testSecretValue {
		t.Fatalf("values after rekey = %q, %q; want the originals", ch.Source, secret)
	}
	if rawText(t, rotated, `SELECT source FROM channels WHERE id = ?`, id) == oldRaw {
		t.Fatal("rekey left the old ciphertext in place")
	}
}

func TestRekeyMakesOldKeyRefuseToOpen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.Rekey(ctx, otherBox(t)); err != nil {
		t.Fatalf("Rekey: %v", err)
	}
	mustClose(t, s)

	_, err = Open(ctx, path, testBox(t))

	if !errors.Is(err, ErrWrongKey) {
		t.Fatalf("Open with old key error = %v, want ErrWrongKey", err)
	}
}
