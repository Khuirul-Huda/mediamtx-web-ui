package httpapi

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

func TestClientsListReturnsEmptyArrayWhenNoConnections(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})

	rec := serve(s.handleClients, httptest.NewRequest(http.MethodGet, "/api/v1/clients", nil))

	assertAnswer(t, rec, http.StatusOK, `{"items":[]}`)
}

func TestClientsListMapsConnectionFields(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	fake := &mediaFakeMTX{clients: []mtx.Conn{{
		Kind: mtx.KindRTSPSession, ID: "abc", Created: created, RemoteAddr: "10.0.0.2:5000",
		State: "read", Path: "cam1", Query: "x=1", UserAgent: "ffmpeg", InboundBytes: 10, OutboundBytes: 20,
	}}}
	s := newMediaServer(t, fake)

	rec := serve(s.handleClients, httptest.NewRequest(http.MethodGet, "/api/v1/clients", nil))

	assertAnswer(t, rec, http.StatusOK, `{"items":[{"kind":"rtsp-session","id":"abc",`+
		`"created":"2026-01-02T03:00:00Z","remoteAddr":"10.0.0.2:5000","state":"read","path":"cam1",`+
		`"query":"x=1","userAgent":"ffmpeg","inboundBytes":10,"outboundBytes":20}]}`)
}

func TestKickRejectsUnknownKindWith400(t *testing.T) {
	fake := &mediaFakeMTX{kickErr: mtx.ErrUnknownKind}
	s := newMediaServer(t, fake)
	req := withPathValues(httptest.NewRequest(http.MethodPost, "/api/v1/clients/x/1/kick", nil),
		map[string]string{"kind": "x", "id": "1"})

	rec := serve(s.handleKick, req)

	assertStatusContains(t, rec, http.StatusBadRequest, "unknown")
}

func TestKickEndsConnectionAndAuditsIt(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	req := withPathValues(httptest.NewRequest(http.MethodPost, "/api/v1/clients/rtsp-session/abc/kick", nil),
		map[string]string{"kind": "rtsp-session", "id": "abc"})

	rec := serve(s.handleKick, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if !reflect.DeepEqual(fake.kicked, []string{"rtsp-session/abc"}) {
		t.Fatalf("kicked = %v, want rtsp-session/abc", fake.kicked)
	}
	entries := auditEntries(t, s)
	if len(entries) != 1 || !strings.HasPrefix(entries[0].Action, "client.kick") || entries[0].Target != "rtsp-session/abc" {
		t.Errorf("audit = %+v, want client.kick for rtsp-session/abc", entries)
	}
}
