package store

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
)

const (
	testCameraURL   = "rtsp://cam:hunter2@192.0.2.5:554/live"
	testSecretKey   = "test.secret"
	testSecretValue = "notification-token-123"
)

// rawText reads one raw column value straight from SQLite, bypassing the store's decryption.
func rawText(t *testing.T, s *Store, query string, args ...any) string {
	t.Helper()
	var value []byte
	if err := s.db.QueryRow(query, args...).Scan(&value); err != nil {
		t.Fatalf("reading raw value: %v", err)
	}
	return string(value)
}

// createCameraChannel stores one channel whose source is testCameraURL and returns its id.
func createCameraChannel(t *testing.T, s *Store) int64 {
	t.Helper()
	ch, err := s.CreateChannel(context.Background(), Channel{
		Name: "Front door", Path: "front", Source: testCameraURL,
	})
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	return ch.ID
}

func TestChannelSourceIsNotPlaintextInDatabase(t *testing.T) {
	s := openTestStore(t)

	id := createCameraChannel(t, s)
	raw := rawText(t, s, `SELECT source FROM channels WHERE id = ?`, id)

	if !secretbox.IsSealed(raw) {
		t.Fatalf("raw source = %q, want a sealed value", raw)
	}
	if strings.Contains(raw, "hunter2") {
		t.Fatalf("raw source contains the password: %q", raw)
	}
}

func TestChannelSourceRoundTripsThroughCreateReadAndUpdate(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	id := createCameraChannel(t, s)

	byID, err := s.ChannelByID(ctx, id)
	if err != nil {
		t.Fatalf("ChannelByID: %v", err)
	}
	updated, err := s.UpdateChannel(ctx, Channel{ID: id, Name: "Front", Path: "front", Source: "rtsp://new/live"})
	if err != nil {
		t.Fatalf("UpdateChannel: %v", err)
	}
	reread, err := s.ChannelByID(ctx, id)
	if err != nil {
		t.Fatalf("ChannelByID after update: %v", err)
	}

	if byID.Source != testCameraURL {
		t.Errorf("ChannelByID source = %q, want %q", byID.Source, testCameraURL)
	}
	if updated.Source != "rtsp://new/live" || reread.Source != "rtsp://new/live" {
		t.Errorf("updated source = %q / %q, want the new URL", updated.Source, reread.Source)
	}
}

func TestListChannelsReturnsPlaintextSources(t *testing.T) {
	s := openTestStore(t)
	createCameraChannel(t, s)

	channels, err := s.ListChannels(context.Background())

	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	if len(channels) != 1 || channels[0].Source != testCameraURL {
		t.Fatalf("ListChannels = %+v, want one channel with the plaintext source", channels)
	}
}

func TestChannelSourceSealIsBoundToItsRow(t *testing.T) {
	s := openTestStore(t)
	first := createCameraChannel(t, s)
	second, err := s.CreateChannel(context.Background(), Channel{Name: "Back", Path: "back", Source: "rtsp://x/y"})
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	firstRaw := rawText(t, s, `SELECT source FROM channels WHERE id = ?`, first)

	// Copy the sealed source of one channel onto another row. It must not open there.
	if _, err := s.db.Exec(`UPDATE channels SET source = ? WHERE id = ?`, firstRaw, second.ID); err != nil {
		t.Fatalf("copying sealed value: %v", err)
	}
	_, err = s.ChannelByID(context.Background(), second.ID)

	if err == nil {
		t.Fatal("ChannelByID opened a sealed source moved to another row")
	}
}

func TestSecretSettingRoundTripsAndIsSealedAtRest(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	if err := s.PutSecretSetting(ctx, testSecretKey, []byte(testSecretValue)); err != nil {
		t.Fatalf("PutSecretSetting: %v", err)
	}
	got, err := s.SecretSetting(ctx, testSecretKey)
	raw := rawText(t, s, `SELECT value FROM settings WHERE key = ?`, testSecretKey)

	if err != nil {
		t.Fatalf("SecretSetting: %v", err)
	}
	if string(got) != testSecretValue {
		t.Fatalf("SecretSetting = %q, want %q", got, testSecretValue)
	}
	if !secretbox.IsSealed(raw) || strings.Contains(raw, testSecretValue) {
		t.Fatalf("raw setting = %q, want a sealed value without the plaintext", raw)
	}
}

func TestSecretSettingMissingKeyReturnsNotFound(t *testing.T) {
	_, err := openTestStore(t).SecretSetting(context.Background(), "absent")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("SecretSetting error = %v, want ErrNotFound", err)
	}
}

func TestOpenSealsExistingPlaintextRowsAndKeepsThemReadable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	id := createCameraChannel(t, s)
	mustExec(t, s, `UPDATE channels SET source = ? WHERE id = ?`, testCameraURL, id)
	if err := s.PutSetting(ctx, ServerKeyMaterialSetting, []byte("server-keys-plain")); err != nil {
		t.Fatalf("PutSetting: %v", err)
	}
	mustClose(t, s)

	reopened, err := Open(ctx, path, testBox(t))

	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	raw := rawText(t, reopened, `SELECT source FROM channels WHERE id = ?`, id)
	ch, err := reopened.ChannelByID(ctx, id)
	if err != nil {
		t.Fatalf("ChannelByID: %v", err)
	}
	keys, err := reopened.SecretSetting(ctx, ServerKeyMaterialSetting)
	if err != nil {
		t.Fatalf("SecretSetting: %v", err)
	}
	if !secretbox.IsSealed(raw) || ch.Source != testCameraURL {
		t.Errorf("after migration raw = %q, source = %q; want sealed raw and plaintext source", raw, ch.Source)
	}
	if string(keys) != "server-keys-plain" {
		t.Errorf("server key material after migration = %q, want the original bytes", keys)
	}
}

func TestOpenMigrationIsIdempotent(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mtx.db")
	first, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	id := createCameraChannel(t, first)
	before := rawText(t, first, `SELECT source FROM channels WHERE id = ?`, id)
	mustClose(t, first)

	second, err := Open(ctx, path, testBox(t))

	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })
	after := rawText(t, second, `SELECT source FROM channels WHERE id = ?`, id)
	if after != before {
		t.Fatalf("reopen rewrote a sealed value: %q became %q", before, after)
	}
}

func TestOpenWithWrongKeyRefusesToOpen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("Open with right key: %v", err)
	}
	createCameraChannel(t, s)
	mustClose(t, s)

	wrong, err := Open(ctx, path, otherBox(t))

	if !errors.Is(err, ErrWrongKey) {
		if wrong != nil {
			_ = wrong.Close()
		}
		t.Fatalf("Open with wrong key error = %v, want ErrWrongKey", err)
	}
}

func TestOpenWithWrongKeyLeavesSealedDataUnchanged(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mtx.db")
	s, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	id := createCameraChannel(t, s)
	before := rawText(t, s, `SELECT source FROM channels WHERE id = ?`, id)
	mustClose(t, s)

	_, _ = Open(ctx, path, otherBox(t))
	again, err := Open(ctx, path, testBox(t))
	if err != nil {
		t.Fatalf("Open with right key after refusal: %v", err)
	}
	t.Cleanup(func() { _ = again.Close() })

	if after := rawText(t, again, `SELECT source FROM channels WHERE id = ?`, id); after != before {
		t.Fatalf("wrong-key open changed the sealed source")
	}
}

func TestOpenWritesSealedKeyCheckOnFirstUse(t *testing.T) {
	s := openTestStore(t)

	raw := rawText(t, s, `SELECT value FROM settings WHERE key = ?`, keyCheckSetting)

	if !secretbox.IsSealed(raw) {
		t.Fatalf("key check = %q, want a sealed value", raw)
	}
}

// mustExec runs one statement and fails the test on error.
func mustExec(t *testing.T, s *Store, query string, args ...any) {
	t.Helper()
	if _, err := s.db.Exec(query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

// mustClose closes the store and fails the test on error.
func mustClose(t *testing.T, s *Store) {
	t.Helper()
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
