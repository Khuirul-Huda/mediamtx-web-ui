package main

import (
	"bytes"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

func TestPruneMonitorKeepsOnlyTheLastThirtyDays(t *testing.T) {
	st := openRetentionStore(t)
	old := time.Now().Add(-(monitorRetention + time.Hour))
	recent := time.Now().Add(-time.Hour)
	if _, err := st.AppendMonitorEvent(t.Context(), store.MonitorEvent{Path: "cam", Kind: "read", At: old}); err != nil {
		t.Fatalf("seeding old event: %v", err)
	}
	keptID, err := st.AppendMonitorEvent(t.Context(), store.MonitorEvent{Path: "cam", Kind: "read", At: recent})
	if err != nil {
		t.Fatalf("seeding recent event: %v", err)
	}

	pruneMonitor(t.Context(), st, slog.New(slog.NewTextHandler(io.Discard, nil)))

	left, err := st.ListMonitorEvents(t.Context(), store.MonitorQuery{Limit: 10})
	if err != nil || len(left) != 1 || left[0].ID != keptID {
		t.Errorf("left = %+v, %v; want only the recent event %d", left, err, keptID)
	}
}

// openRetentionStore opens a fresh store for the retention test.
func openRetentionStore(t *testing.T) *store.Store {
	t.Helper()
	box, err := secretbox.New(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatalf("secretbox.New: %v", err)
	}
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "mtx-ui.db"), box)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}
