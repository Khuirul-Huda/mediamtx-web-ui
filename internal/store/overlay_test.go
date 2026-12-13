package store

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// overlayFixture stores one entry for the global scope and returns the store.
func overlayFixture(t *testing.T, e OverlayEntry) *Store {
	t.Helper()
	s := openTestStore(t)
	if err := s.PutOverlay(context.Background(), e); err != nil {
		t.Fatalf("PutOverlay: %v", err)
	}
	return s
}

func TestPutOverlayKeepsFirstBaseAndUpdatesValue(t *testing.T) {
	s := overlayFixture(t, OverlayEntry{Scope: OverlayGlobal, Key: "logLevel", Value: []byte(`"debug"`), Base: []byte(`"info"`)})

	err := s.PutOverlay(context.Background(), OverlayEntry{Scope: OverlayGlobal, Key: "logLevel",
		Value: []byte(`"warn"`), Base: []byte(`"other"`)})

	if err != nil {
		t.Fatalf("second PutOverlay: %v", err)
	}
	got, err := s.OverlayEntry(context.Background(), OverlayGlobal, "", "logLevel")
	if err != nil {
		t.Fatalf("OverlayEntry: %v", err)
	}
	if string(got.Value) != `"warn"` || string(got.Base) != `"info"` {
		t.Errorf("entry = value %s base %s, want value \"warn\" and the first base \"info\"", got.Value, got.Base)
	}
}

func TestPutOverlayWithoutBaseStoresNullBase(t *testing.T) {
	s := overlayFixture(t, OverlayEntry{Scope: OverlayPath, Name: "cam", Key: "runOnInit", Value: []byte(`"echo hi"`)})

	got, err := s.OverlayEntry(context.Background(), OverlayPath, "cam", "runOnInit")

	if err != nil {
		t.Fatalf("OverlayEntry: %v", err)
	}
	if got.Base != nil {
		t.Errorf("base = %s, want nil for a path mtx-ui created", got.Base)
	}
}

func TestOverlayEntriesListsOnlyTheRequestedScopeAndName(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	for _, e := range []OverlayEntry{
		{Scope: OverlayGlobal, Key: "logLevel", Value: []byte(`"warn"`), Base: []byte(`"info"`)},
		{Scope: OverlayPathDefaults, Key: "record", Value: []byte(`true`), Base: []byte(`false`)},
		{Scope: OverlayPath, Name: "cam", Key: "runOnInit", Value: []byte(`"x"`)},
		{Scope: OverlayPath, Name: "other", Key: "runOnInit", Value: []byte(`"y"`)},
	} {
		if err := s.PutOverlay(ctx, e); err != nil {
			t.Fatalf("PutOverlay(%s/%s): %v", e.Scope, e.Key, err)
		}
	}

	global, err := s.OverlayEntries(ctx, OverlayGlobal, "")
	if err != nil {
		t.Fatalf("OverlayEntries: %v", err)
	}
	path, err := s.OverlayEntries(ctx, OverlayPath, "cam")
	if err != nil {
		t.Fatalf("OverlayEntries(path): %v", err)
	}

	if len(global) != 1 || global[0].Key != "logLevel" {
		t.Errorf("global entries = %+v, want only logLevel", global)
	}
	if len(path) != 1 || path[0].Key != "runOnInit" || path[0].Name != "cam" {
		t.Errorf("path entries = %+v, want only cam's runOnInit", path)
	}
}

func TestDeleteOverlayEntryMissingReturnsNotFound(t *testing.T) {
	s := openTestStore(t)

	err := s.DeleteOverlayEntry(context.Background(), OverlayGlobal, "", "logLevel")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("DeleteOverlayEntry error = %v, want ErrNotFound", err)
	}
}

func TestDeleteOverlayPathRemovesEveryKeyOfThatPathOnly(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	for _, e := range []OverlayEntry{
		{Scope: OverlayPath, Name: "cam", Key: "runOnInit", Value: []byte(`"x"`)},
		{Scope: OverlayPath, Name: "cam", Key: "runOnDemand", Value: []byte(`"y"`)},
		{Scope: OverlayPath, Name: "other", Key: "runOnInit", Value: []byte(`"z"`)},
	} {
		if err := s.PutOverlay(ctx, e); err != nil {
			t.Fatalf("PutOverlay: %v", err)
		}
	}

	if err := s.DeleteOverlayPath(ctx, "cam"); err != nil {
		t.Fatalf("DeleteOverlayPath: %v", err)
	}

	cam, _ := s.OverlayEntries(ctx, OverlayPath, "cam")
	other, _ := s.OverlayEntries(ctx, OverlayPath, "other")
	if len(cam) != 0 || len(other) != 1 {
		t.Errorf("cam = %d entries, other = %d entries, want 0 and 1", len(cam), len(other))
	}
}

func TestOverlayValuesAreSealedAtRest(t *testing.T) {
	const secret = "hunter2-command-secret"
	s := overlayFixture(t, OverlayEntry{Scope: OverlayPath, Name: "cam", Key: "runOnInit",
		Value: []byte(`"curl -u a:` + secret + ` http://x"`), Base: []byte(`""`)})

	var raw, rawBase []byte
	if err := s.db.QueryRow(`SELECT value, base FROM mtx_overlay WHERE key = 'runOnInit'`).Scan(&raw, &rawBase); err != nil {
		t.Fatalf("reading raw row: %v", err)
	}

	if strings.Contains(string(raw), secret) {
		t.Errorf("overlay value stored in plaintext: %q", raw)
	}
	got, err := s.OverlayEntry(context.Background(), OverlayPath, "cam", "runOnInit")
	if err != nil || !strings.Contains(string(got.Value), secret) {
		t.Errorf("reading sealed value back: value %q, err %v", got.Value, err)
	}
}

func TestOverlayEntryMissingReturnsNotFound(t *testing.T) {
	s := openTestStore(t)

	_, err := s.OverlayEntry(context.Background(), OverlayGlobal, "", "nope")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("OverlayEntry error = %v, want ErrNotFound", err)
	}
}
