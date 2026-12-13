package mtxapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// allKinds lists every connection kind that the client knows how to list and kick.
var allKinds = []mtx.ConnKind{
	mtx.KindRTSPSession, mtx.KindRTSPSSession, mtx.KindRTMPConn, mtx.KindRTMPSConn,
	mtx.KindSRTConn, mtx.KindWebRTCSession, mtx.KindHLSSession, mtx.KindMoQSession,
}

// TestClientsListsTheRTSPAndRTMPPublishersOnTheirPaths proves that Clients returns one entry per
// connected publisher, with the kind of its protocol and the path it publishes to.
func TestClientsListsTheRTSPAndRTMPPublishersOnTheirPaths(t *testing.T) {
	srv := startServer(t, "")
	publishRTSP(t, srv, "cam/rtsp")
	publishRTMP(t, srv, "cam/rtmp")
	waitOnline(t, srv, "cam/rtsp")
	waitOnline(t, srv, "cam/rtmp")

	conns, err := srv.client().Clients(requestContext(t))

	mustNoError(t, err)
	if !hasConn(conns, mtx.KindRTSPSession, "cam/rtsp") {
		t.Fatalf("no rtsp-session on cam/rtsp in %+v", conns)
	}
	if !hasConn(conns, mtx.KindRTMPConn, "cam/rtmp") {
		t.Fatalf("no rtmp-conn on cam/rtmp in %+v", conns)
	}
}

// hasConn reports whether conns holds a connection of kind on path.
func hasConn(conns []mtx.Conn, kind mtx.ConnKind, path string) bool {
	for _, c := range conns {
		if c.Kind == kind && c.Path == path {
			return true
		}
	}
	return false
}

// TestKickEndpointExistsForEveryConnectionKind proves that each kick route is served. An invalid
// id gets a 400 from MediaMTX; a route that does not exist would answer 404 with no JSON body and
// the client would report ErrNotFound instead.
func TestKickEndpointExistsForEveryConnectionKind(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	for _, kind := range allKinds {
		t.Run(string(kind), func(t *testing.T) {
			err := client.Kick(requestContext(t), kind, "x")
			if status := apiStatus(err); status != http.StatusBadRequest {
				t.Fatalf("kick %s status = %d (error %v), want 400 from an existing route", kind, status, err)
			}
		})
	}
}

// TestKickDisconnectsARealPublisher proves that kicking a connection ends that publisher, and its
// path goes offline, for the RTSP and RTMP protocols.
func TestKickDisconnectsARealPublisher(t *testing.T) {
	cases := []struct {
		name    string
		kind    mtx.ConnKind
		publish func(*testing.T, *server, string) *streamer
	}{
		{"rtsp", mtx.KindRTSPSession, publishRTSP},
		{"rtmp", mtx.KindRTMPConn, publishRTMP},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := startServer(t, "")
			path := "cam/kick-" + tc.name
			tc.publish(t, srv, path)
			waitOnline(t, srv, path)
			id := connIDOn(t, srv, tc.kind, path)

			mustNoError(t, srv.client().Kick(requestContext(t), tc.kind, id))

			waitFor(t, hookWait, func() bool { return !pathIsOnline(srv, path) }, path+" stayed online after kick")
		})
	}
}

// connIDOn returns the id of the connection of kind on path, failing the test if there is none.
func connIDOn(t *testing.T, srv *server, kind mtx.ConnKind, path string) string {
	t.Helper()
	conns, err := srv.client().Clients(requestContext(t))
	mustNoError(t, err)
	for _, c := range conns {
		if c.Kind == kind && c.Path == path {
			return c.ID
		}
	}
	t.Fatalf("no %s connection on %s", kind, path)
	return ""
}

// pathIsOnline reports whether the path is online now, false when it is unknown.
func pathIsOnline(srv *server, path string) bool {
	p, err := srv.client().Path(context.Background(), path)
	return err == nil && p.Online
}

// TestConnectionListRoutesAnswerForEveryEnabledProtocol proves that the list route of each
// protocol that is enabled in the configuration is served, by requesting it directly.
func TestConnectionListRoutesAnswerForEveryEnabledProtocol(t *testing.T) {
	srv := startServer(t, "")
	routes := []string{
		"/v3/rtsp/sessions/list", "/v3/rtsps/sessions/list", "/v3/rtmp/conns/list",
		"/v3/rtmps/conns/list", "/v3/srt/conns/list", "/v3/webrtc/sessions/list",
		"/v3/hls/sessions/list", "/v3/moq/sessions/list",
	}
	for _, route := range routes {
		t.Run(route, func(t *testing.T) {
			if status := httpStatus(srv.api() + route); status != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", route, status)
			}
		})
	}
}
