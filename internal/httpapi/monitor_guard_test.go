package httpapi

import (
	"net/http"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// updateRequest builds a PATCH of channel id as an administrator.
func updateRequest(t *testing.T, id int64, body string) *http.Request {
	t.Helper()
	r := channelRequest(http.MethodPatch, body, map[string]string{"id": itoa(id)})
	return asPrincipal(r, store.RoleAdmin)
}

func TestUpdateSettingAMonitoringKeyOnAMonitoredChannelReturns409(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))
	before := liveHook(t, fake, "cam", "runOnRead")

	rec := serve(s.handleChannelUpdate, updateRequest(t, ch.ID, `{"extra":{"runOnRead":"mine"}}`))

	assertStatusContains(t, rec, http.StatusConflict, "runOnRead is used by monitoring; turn monitoring off first")
	if liveHook(t, fake, "cam", "runOnRead") != before {
		t.Error("the refused update changed the monitoring hook")
	}
}

func TestMovingAMonitoredChannelMovesItsHooksToTheNewPath(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	rec := serve(s.handleChannelUpdate, updateRequest(t, ch.ID, `{"path":"front"}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("move status = %d (body %s)", rec.Code, rec.Body.String())
	}
	if got, want := liveHook(t, fake, "front", "runOnRead"), monitorCommand(t, s, "front", monitor.KindRead, monitor.ModeExtended); got != want {
		t.Errorf("new path runOnRead = %q, want the command for front", got)
	}
	if got := keysOfConfigs(fake); len(got) != 1 || got[0] != "front" {
		t.Errorf("configs = %v, want only front", got)
	}
	if !channelMonitoredInStore(t, s, ch.ID) {
		t.Error("moving the channel turned monitoring off")
	}
}

func TestMakingAMonitoredChannelUnmanagedTurnsMonitoringOff(t *testing.T) {
	fake := newExtendedFake()
	s := newMonitoringServer(t, fake)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher"}`)
	serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, "true"))

	rec := serve(s.handleChannelUpdate, updateRequest(t, ch.ID, `{"source":""}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d (body %s)", rec.Code, rec.Body.String())
	}
	if channelMonitoredInStore(t, s, ch.ID) {
		t.Error("an unmanaged channel is still monitored")
	}
	if len(keysOfConfigs(fake)) != 0 {
		t.Errorf("configs = %v, want the path removed", keysOfConfigs(fake))
	}
}
