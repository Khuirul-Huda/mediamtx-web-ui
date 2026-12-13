package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// dropHooks removes every monitoring key from the fake's path config, as a MediaMTX restart does.
func dropHooks(t *testing.T, fake *hookRunningMTX, path string) {
	t.Helper()
	fields, err := decodeObject(fake.configs[path])
	if err != nil {
		t.Fatalf("decoding %s: %v", path, err)
	}
	for _, key := range monitor.ChannelHookKeys() {
		delete(fields, key)
	}
	fake.configs[path] = mustEncode(t, fields)
}

func TestReapplyRestoresMonitoringHooksThatMediaMTXLost(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))
	dropHooks(t, fake, "cam")

	report, err := s.ReapplyConfig(t.Context())

	if err != nil {
		t.Fatalf("ReapplyConfig: %v", err)
	}
	if report.MonitorKeys != len(monitor.ChannelHookKeys()) {
		t.Errorf("MonitorKeys = %d, want %d", report.MonitorKeys, len(monitor.ChannelHookKeys()))
	}
	if liveHook(t, fake, "cam", "runOnRead") == "" {
		t.Error("runOnRead was not restored")
	}
	again, err := s.ReapplyConfig(t.Context())
	if err != nil || again.Changed() {
		t.Errorf("second ReapplyConfig = %+v, %v; want no write", again, err)
	}
}

func TestReapplyAddsAMonitoredPathWithItsHooks(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))
	delete(fake.configs, "cam")

	report, err := s.ReapplyConfig(t.Context())

	if err != nil || report.PathsAdded != 1 {
		t.Fatalf("report = %+v, %v; want the path added", report, err)
	}
	if liveHook(t, fake, "cam", "runOnRead") == "" {
		t.Error("the re-added path has no monitoring hooks")
	}
}

func TestReapplyRestoresConnectionHooksWhenTheSwitchIsOn(t *testing.T) {
	fake := newExtendedFake()
	fake.global = json.RawMessage(`{"logLevel":"info"}`)
	s := newMonitoringServer(t, fake)
	serve(s.handleServerMonitoringPut, connectionsRequest(t, `{"connections":true}`))
	fake.global = json.RawMessage(`{"logLevel":"info"}`)

	report, err := s.ReapplyConfig(t.Context())

	if err != nil || report.MonitorKeys != 2 {
		t.Fatalf("report = %+v, %v; want the two connection hooks restored", report, err)
	}
	if !jsonHasKey(fake.global, "runOnConnect") || !jsonHasKey(fake.global, "runOnDisconnect") {
		t.Errorf("global = %s, want both connection hooks", fake.global)
	}
}

// jsonHasKey reports whether the object raw has a non-empty string at key.
func jsonHasKey(raw json.RawMessage, key string) bool {
	var fields map[string]string
	if err := json.Unmarshal(raw, &fields); err != nil {
		return false
	}
	return fields[key] != ""
}

// connectionsRequest builds a PUT of the server-wide monitoring switch as an administrator.
func connectionsRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	r := channelRequest(http.MethodPut, body, nil)
	return asPrincipal(r, store.RoleAdmin)
}
