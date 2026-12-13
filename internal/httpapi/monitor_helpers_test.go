package httpapi

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"sort"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// openMonitorStore opens a fresh store in a temp directory for a monitoring test.
func openMonitorStore(t *testing.T) *store.Store {
	t.Helper()
	box, err := secretbox.New(bytes.Repeat([]byte{mediaTestKeyByte}, 32))
	if err != nil {
		t.Fatalf("secretbox.New: %v", err)
	}
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "mtxui.db"), box)
	if err != nil {
		t.Fatalf("opening store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// monitorCommand returns the command the server writes for kind on path in mode.
func monitorCommand(t *testing.T, s *Server, path string, kind monitor.Kind, mode monitor.Mode) string {
	t.Helper()
	key := hookKeyOf(t, s)
	return monitor.Command(monitor.Setup{Mode: mode, HookBase: testHookBase, Key: key}, kind, path)
}

// storedSetting returns a plain setting as text, or "" when it is not stored.
func storedSetting(t *testing.T, s *Server, key string) string {
	t.Helper()
	raw, err := s.cfg.Store.Setting(t.Context(), key)
	if err != nil {
		return ""
	}
	return string(raw)
}

// channelMonitoredInStore reports the monitored flag of the channel with id.
func channelMonitoredInStore(t *testing.T, s *Server, id int64) bool {
	t.Helper()
	ch, err := s.cfg.Store.ChannelByID(t.Context(), id)
	if err != nil {
		t.Fatalf("ChannelByID: %v", err)
	}
	return ch.Monitored
}

// keysOfConfigs returns the names of the path configs the fake holds, sorted.
func keysOfConfigs(f *hookRunningMTX) []string {
	names := make([]string, 0, len(f.configs))
	for name := range f.configs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// mustEncode encodes fields as one JSON object.
func mustEncode(t *testing.T, fields map[string]json.RawMessage) json.RawMessage {
	t.Helper()
	raw, err := encodeObject(fields)
	if err != nil {
		t.Fatalf("encoding: %v", err)
	}
	return raw
}
