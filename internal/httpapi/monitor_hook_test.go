package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// recordingSink is a monitor.EventSink that keeps every event it receives.
type recordingSink struct{ events []monitor.Event }

// HandleMonitorEvent keeps e.
func (r *recordingSink) HandleMonitorEvent(_ context.Context, e monitor.Event) {
	r.events = append(r.events, e)
}

// hookRequest builds a POST to the hook route for event on path, with token and body.
func hookRequest(event, path, token, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/mtx/hook/"+event+"?path="+path, strings.NewReader(body))
	if token != "" {
		r.Header.Set(monitor.HeaderName, token)
	}
	return withPathValues(r, map[string]string{"event": event})
}

// serveHook sends a hook request to the receiver.
func serveHook(s *Server, r *http.Request) *httptest.ResponseRecorder {
	return serve(s.handleMonitorHook, r)
}

// monitoredChannel seeds a managed channel at path and turns its monitoring on.
func monitoredChannel(t *testing.T, s *Server, path string) store.Channel {
	t.Helper()
	ch := seedChannel(t, s, store.Channel{Name: path, Path: path, Source: "publisher", Managed: true})
	if err := s.cfg.Store.SetChannelMonitored(t.Context(), ch.ID, true); err != nil {
		t.Fatalf("monitoring %s: %v", path, err)
	}
	return ch
}

// hookKeyOf returns the hook key, creating it the way enabling monitoring does.
func hookKeyOf(t *testing.T, s *Server) []byte {
	t.Helper()
	key, err := s.hookKey(t.Context())
	if err != nil {
		t.Fatalf("hookKey: %v", err)
	}
	return key
}

func TestHookRejectsAnUnknownEventWith400(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	key := hookKeyOf(t, s)

	rec := serveHook(s, hookRequest("publish", "cam", monitor.Token(key, "cam"), ""))

	assertStatusContains(t, rec, http.StatusBadRequest, "unknown")
}

func TestHookRejectsAMissingTokenWith401(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	monitoredChannel(t, s, "cam")
	hookKeyOf(t, s)

	rec := serveHook(s, hookRequest("read", "cam", "", ""))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (body %s)", rec.Code, rec.Body.String())
	}
}

func TestHookRejectsTheTokenOfAnotherPathWith401(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	monitoredChannel(t, s, "cam")
	monitoredChannel(t, s, "other")
	key := hookKeyOf(t, s)

	rec := serveHook(s, hookRequest("read", "cam", monitor.Token(key, "other"), ""))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (body %s)", rec.Code, rec.Body.String())
	}
}

func TestHookForAPathThatIsNotMonitoredReturns404(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	seedChannel(t, s, store.Channel{Name: "Cam", Path: "cam", Source: "publisher", Managed: true})
	key := hookKeyOf(t, s)

	rec := serveHook(s, hookRequest("read", "cam", monitor.Token(key, "cam"), ""))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 (body %s)", rec.Code, rec.Body.String())
	}
}

func TestHookBodyOverFourKiBReturns413(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	monitoredChannel(t, s, "cam")
	key := hookKeyOf(t, s)
	big := `{"query":"` + strings.Repeat("x", maxHookBody) + `"}`

	rec := serveHook(s, hookRequest("read", "cam", monitor.Token(key, "cam"), big))

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
}

func TestHookBodyThatIsNotJSONReturns400(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	monitoredChannel(t, s, "cam")
	key := hookKeyOf(t, s)

	rec := serveHook(s, hookRequest("read", "cam", monitor.Token(key, "cam"), "{not json"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestHookWithAnEmptyBodyIsStoredWithoutDetails(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	monitoredChannel(t, s, "cam")
	key := hookKeyOf(t, s)

	rec := serveHook(s, hookRequest("online", "cam", monitor.Token(key, "cam"), ""))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	events := storedMonitorEvents(t, s, "cam")
	if len(events) != 1 || events[0].Kind != "online" || len(events[0].Details) != 0 {
		t.Errorf("stored = %+v, want one online event without details", events)
	}
}

func TestHookStoresTheEventWithItsDetailsAndPublishesIt(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	monitoredChannel(t, s, "cam")
	key := hookKeyOf(t, s)
	sink := &recordingSink{}
	s.cfg.EventSinks = []monitor.EventSink{sink}
	body := `{"readerType":"rtspSession","readerId":"42","query":"a=b"}`

	rec := serveHook(s, hookRequest("read", "cam", monitor.Token(key, "cam"), body))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	events := storedMonitorEvents(t, s, "cam")
	if len(events) != 1 || events[0].Details["readerId"] != "42" {
		t.Fatalf("stored = %+v, want the read with its details", events)
	}
	if len(sink.events) != 1 || sink.events[0].Kind != monitor.KindRead || sink.events[0].Path != "cam" {
		t.Fatalf("sink got %+v, want the read on cam", sink.events)
	}
	if !sink.events[0].At.Equal(fixedMediaTime) {
		t.Errorf("event time = %v, want the server clock %v", sink.events[0].At, fixedMediaTime)
	}
}

func TestConnectionEventIsRefusedUntilTheConnectionsSwitchIsOn(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	key := hookKeyOf(t, s)
	token := monitor.Token(key, "")

	off := serveHook(s, hookRequest("connect", "", token, `{"connType":"rtspConn","connId":"1"}`))
	setConnectionsSwitch(t, s, true)
	on := serveHook(s, hookRequest("connect", "", token, `{"connType":"rtspConn","connId":"1"}`))

	if off.Code != http.StatusNotFound {
		t.Errorf("with the switch off status = %d, want 404", off.Code)
	}
	if on.Code != http.StatusNoContent {
		t.Errorf("with the switch on status = %d, want 204 (body %s)", on.Code, on.Body.String())
	}
}

func TestProbeIsAcceptedOnlyWhileTheProbeWaitsForIt(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	key := hookKeyOf(t, s)
	const probePath = "mtxui-probe-0a1b2c3d"
	token := monitor.Token(key, probePath)

	before := serveHook(s, hookRequest("probe", probePath, token, ""))
	arrived := s.probes.expect(probePath)
	during := serveHook(s, hookRequest("probe", probePath, token, ""))

	if before.Code != http.StatusNotFound {
		t.Errorf("unexpected probe status = %d, want 404", before.Code)
	}
	if during.Code != http.StatusNoContent {
		t.Errorf("expected probe status = %d, want 204", during.Code)
	}
	select {
	case <-arrived:
	default:
		t.Error("the waiting probe was not signalled")
	}
	if n := len(storedMonitorEvents(t, s, probePath)); n != 0 {
		t.Errorf("probe stored %d events, want none", n)
	}
}

func TestRefusedHookIsAuditedOncePerPath(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	monitoredChannel(t, s, "cam")
	hookKeyOf(t, s)

	serveHook(s, hookRequest("read", "cam", "wrong", ""))
	serveHook(s, hookRequest("read", "cam", "wrong", ""))

	if n := countAudit(t, s, monitorDeniedAction); n != 1 {
		t.Errorf("audit entries = %d, want 1 for the refused path", n)
	}
}

// storedMonitorEvents returns the stored events of path, newest first.
func storedMonitorEvents(t *testing.T, s *Server, path string) []store.MonitorEvent {
	t.Helper()
	events, err := s.cfg.Store.ListMonitorEvents(t.Context(), store.MonitorQuery{Path: path, Limit: 100})
	if err != nil {
		t.Fatalf("listing monitor events: %v", err)
	}
	return events
}

// countAudit returns how many audit entries have action.
func countAudit(t *testing.T, s *Server, action string) int {
	t.Helper()
	n := 0
	for _, e := range auditEntries(t, s) {
		if e.Action == action {
			n++
		}
	}
	return n
}

// setConnectionsSwitch stores the server-wide connections switch directly, as an admin would.
func setConnectionsSwitch(t *testing.T, s *Server, on bool) {
	t.Helper()
	value := []byte("false")
	if on {
		value = []byte("true")
	}
	if err := s.cfg.Store.PutSetting(t.Context(), settingConnections, value); err != nil {
		t.Fatalf("storing connections switch: %v", err)
	}
}
