package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

const testHookBase = "http://127.0.0.1:9180"

// newMonitoringServer builds a Server with a real store and a fake that runs hooks, and wires the callbacks.
func newMonitoringServer(t *testing.T, fake *hookRunningMTX) *Server {
	t.Helper()
	st := openMonitorStore(t)
	s, err := New(Config{Store: st, MTX: fake, Clock: mediaFixedClock{}, Assets: testAssets(),
		Mode: AuthDisabled, HookBaseURL: testHookBase})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	fake.callbacks = s.CallbackHandler()
	return s
}

// newExtendedFake returns a fake whose curl supports --variable.
func newExtendedFake() *hookRunningMTX {
	return &hookRunningMTX{mediaFakeMTX: &mediaFakeMTX{configs: map[string]json.RawMessage{}}, extended: true,
		vars: map[string]string{}}
}

// enableRequest builds PUT /channels/{id}/monitoring with enabled.
func enableRequest(t *testing.T, s *Server, id int64, enabled string) *http.Request {
	t.Helper()
	body := `{"enabled":` + enabled + `}`
	r := channelRequest(http.MethodPut, body, nil)
	return withPathValues(asPrincipal(r, store.RoleOperator), map[string]string{"id": itoa(id)})
}

// liveHook returns the string value of key in the fake's config for path, or "".
func liveHook(t *testing.T, fake *hookRunningMTX, path, key string) string {
	t.Helper()
	fields, err := decodeObject(fake.configs[path])
	if err != nil {
		t.Fatalf("decoding config of %s: %v", path, err)
	}
	var value string
	_ = json.Unmarshal(fields[key], &value)
	return value
}

func TestEnableMonitoringProbesInExtendedModeAndSetsEveryChannelHook(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body %s)", rec.Code, rec.Body.String())
	}
	if got := liveHook(t, fake, "cam", "runOnRead"); got != monitorCommand(t, s, "cam", monitor.KindRead, monitor.ModeExtended) {
		t.Errorf("runOnRead = %q, want the extended read command", got)
	}
	if got := storedSetting(t, s, settingMonitorMode); got != "extended" {
		t.Errorf("mode = %q, want extended", got)
	}
	if got := keysOfConfigs(fake); len(got) != 1 || got[0] != "cam" {
		t.Errorf("configs = %v, want only cam (the probe path is deleted)", got)
	}
	if !channelMonitoredInStore(t, s, ch.ID) {
		t.Error("channel is not marked monitored")
	}
}

func TestEnableMonitoringFallsBackToBasicWhenExtendedFails(t *testing.T) {
	fake := newExtendedFake()
	fake.extended = false
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body %s)", rec.Code, rec.Body.String())
	}
	if got := storedSetting(t, s, settingMonitorMode); got != "basic" {
		t.Errorf("mode = %q, want basic", got)
	}
	if got := liveHook(t, fake, "cam", "runOnRead"); strings.Contains(got, "--variable") || got == "" {
		t.Errorf("runOnRead = %q, want the basic command", got)
	}
}

func TestEnableMonitoringFailsWithAClearReasonWhenNoProbeArrives(t *testing.T) {
	fake := &hookRunningMTX{mediaFakeMTX: &mediaFakeMTX{configs: map[string]json.RawMessage{}}}
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	fake.callbacks = nil // MediaMTX cannot reach the listener, so no hook arrives

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	assertStatusContains(t, rec, http.StatusBadGateway,
		"MediaMTX could not reach mtx-ui at "+testHookBase+", or curl is not installed where MediaMTX runs")
	if channelMonitoredInStore(t, s, ch.ID) || liveHook(t, fake, "cam", "runOnRead") != "" {
		t.Error("a failed enable changed monitoring or MediaMTX")
	}
	if got := keysOfConfigs(fake); len(got) != 1 {
		t.Errorf("configs = %v, want the probe path removed", got)
	}
}

func TestEnableMonitoringRefusesAnOccupiedHookAndChangesNothing(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	fake.configs["cam"] = json.RawMessage(`{"source":"publisher","runOnRead":"my-own-script"}`)

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	assertStatusContains(t, rec, http.StatusConflict,
		"runOnRead already runs another command; mtx-ui will not replace it")
	if channelMonitoredInStore(t, s, ch.ID) || liveHook(t, fake, "cam", "runOnAvailable") != "" {
		t.Error("an occupied hook still changed MediaMTX or monitoring")
	}
	if liveHook(t, fake, "cam", "runOnRead") != "my-own-script" {
		t.Error("the occupied hook was replaced")
	}
}

func TestEnableMonitoringTwiceChangesNothingTheSecondTime(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))
	before := len(fake.configCalls)

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	if rec.Code != http.StatusOK {
		t.Fatalf("second enable status = %d (body %s)", rec.Code, rec.Body.String())
	}
	for _, call := range fake.configCalls[before:] {
		if strings.HasPrefix(call, "patch:cam") {
			t.Errorf("second enable patched cam: %v", fake.configCalls[before:])
		}
	}
}

func TestEnableMonitoringIsRefusedForAnUnmanagedChannel(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := seedChannel(t, s, store.Channel{Name: "Plain", Path: "plain"})

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	assertStatusContains(t, rec, http.StatusBadRequest, "mtx-ui manages")
}

func TestEnableMonitoringWithoutAMediaMTXPathReturns409(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := seedChannel(t, s, store.Channel{Name: "Cam", Path: "cam", Source: "publisher", Managed: true})

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	assertStatusContains(t, rec, http.StatusConflict, "MediaMTX has no path")
}

func TestDisableMonitoringRemovesOnlyTheHooksThatAreExactlyOurs(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))
	fields, _ := decodeObject(fake.configs["cam"])
	fields["runOnOffline"] = json.RawMessage(`"user-script"`)
	fake.configs["cam"] = mustEncode(t, fields)

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "false"))

	if rec.Code != http.StatusOK {
		t.Fatalf("disable status = %d (body %s)", rec.Code, rec.Body.String())
	}
	if got := liveHook(t, fake, "cam", "runOnRead"); got != "" {
		t.Errorf("runOnRead = %q, want it removed", got)
	}
	if got := liveHook(t, fake, "cam", "runOnOffline"); got != "user-script" {
		t.Errorf("runOnOffline = %q, want the user's command left alone", got)
	}
	if channelMonitoredInStore(t, s, ch.ID) {
		t.Error("channel still marked monitored")
	}
}

func TestDisableMonitoringOnAnUnmonitoredChannelChangesNothing(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)

	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "false"))

	if rec.Code != http.StatusOK || len(fake.configCalls) != 1 {
		t.Errorf("status %d, config calls %v; want 200 and only the add", rec.Code, fake.configCalls)
	}
}
