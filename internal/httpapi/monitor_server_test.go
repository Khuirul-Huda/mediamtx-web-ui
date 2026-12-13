package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

func TestConnectionsSwitchOnSetsTheGlobalHooksAndStoresTheSwitch(t *testing.T) {
	fake := newExtendedFake()
	fake.global = json.RawMessage(`{"logLevel":"info"}`)
	s := newMonitoringServer(t, fake)

	rec := serve(s.handleServerMonitoringPut, connectionsRequest(t, `{"connections":true}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body %s)", rec.Code, rec.Body.String())
	}
	want := monitor.Command(monitor.Setup{Mode: monitor.ModeExtended, HookBase: testHookBase, Key: hookKeyOf(t, s)},
		monitor.KindConnect, "")
	var global map[string]string
	_ = json.Unmarshal(fake.global, &global)
	if global["runOnConnect"] != want {
		t.Errorf("runOnConnect = %q, want the connect command", global["runOnConnect"])
	}
	if storedSetting(t, s, settingConnections) != "true" {
		t.Error("connections switch not stored")
	}
}

func TestConnectionsSwitchOffRemovesOnlyOurGlobalHooks(t *testing.T) {
	fake := newExtendedFake()
	fake.global = json.RawMessage(`{"logLevel":"info"}`)
	s := newMonitoringServer(t, fake)
	serve(s.handleServerMonitoringPut, connectionsRequest(t, `{"connections":true}`))
	fields := map[string]string{}
	_ = json.Unmarshal(fake.global, &fields)
	fields["runOnDisconnect"] = "user-script"
	fake.global, _ = json.Marshal(fields)

	rec := serve(s.handleServerMonitoringPut, connectionsRequest(t, `{"connections":false}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body %s)", rec.Code, rec.Body.String())
	}
	var global map[string]string
	_ = json.Unmarshal(fake.global, &global)
	if global["runOnConnect"] != "" || global["runOnDisconnect"] != "user-script" {
		t.Errorf("global = %v, want our connect hook removed and the user's disconnect kept", global)
	}
	if storedSetting(t, s, settingConnections) != "false" {
		t.Error("connections switch not stored as off")
	}
}

func TestConnectionsSwitchOnRefusesAnOccupiedGlobalHookWith409(t *testing.T) {
	fake := newExtendedFake()
	fake.global = json.RawMessage(`{"runOnConnect":"my-script"}`)
	s := newMonitoringServer(t, fake)

	rec := serve(s.handleServerMonitoringPut, connectionsRequest(t, `{"connections":true}`))

	assertStatusContains(t, rec, http.StatusConflict, "runOnConnect already runs another command; mtx-ui will not replace it")
	if strings.Contains(string(fake.global), "curl") || storedSetting(t, s, settingConnections) == "true" {
		t.Error("the refused switch changed MediaMTX or the stored switch")
	}
}

func TestServerMonitoringStateReportsTheSwitchAndMode(t *testing.T) {
	fake := newExtendedFake()
	fake.global = json.RawMessage(`{}`)
	s := newMonitoringServer(t, fake)
	serve(s.handleServerMonitoringPut, connectionsRequest(t, `{"connections":true}`))

	rec := serve(s.handleServerMonitoring, asPrincipal(channelRequest(http.MethodGet, "", nil), store.RoleAdmin))

	assertAnswer(t, rec, http.StatusOK, `{"connections":true,"mode":"extended"}`)
}
