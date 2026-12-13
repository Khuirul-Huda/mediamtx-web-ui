package mtx

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

// protocolFake answers list endpoints from a map and 404s every other path the way MediaMTX does.
func protocolFake(lists map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, ok := lists[r.URL.EscapedPath()]
		if !ok {
			replyText(w, http.StatusNotFound, "404 page not found")
			return
		}
		reply(w, http.StatusOK, body)
	}
}

func TestClientsSkipsProtocolsThatAreDisabled(t *testing.T) {
	// Arrange
	c := newTestClient(t, protocolFake(map[string]string{
		"/v3/rtsp/sessions/list": onePage(`{"id":"s1","state":"read","path":"cam/front"}`),
	}))

	// Act
	conns, err := c.Clients(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Clients: %v", err)
	}
	if len(conns) != 1 || conns[0].Kind != KindRTSPSession || conns[0].ID != "s1" {
		t.Errorf("conns = %+v, want one rtsp-session s1", conns)
	}
}

func TestClientsNormalisesByteCountsPerProtocol(t *testing.T) {
	// Arrange
	c := newTestClient(t, protocolFake(map[string]string{
		"/v3/rtsp/sessions/list": onePage(`{"id":"rtsp-1","created":"2026-01-02T03:04:05Z",
			"remoteAddr":"10.0.0.1:554","state":"read","path":"cam/a","query":"q=1",
			"userAgent":"VLC","inboundBytes":100,"outboundBytes":200,"bytesReceived":1,"bytesSent":2}`),
		"/v3/webrtc/sessions/list": onePage(`{"id":"web-1","state":"read","path":"cam/b",
			"inboundBytes":300,"outboundBytes":400,"userAgent":"Chrome"}`),
		"/v3/srt/conns/list": onePage(`{"id":"srt-1","state":"publish","path":"cam/c",
			"bytesReceived":500,"bytesSent":600}`),
	}))

	// Act
	conns, err := c.Clients(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Clients: %v", err)
	}
	byID := make(map[string]Conn, len(conns))
	for _, conn := range conns {
		byID[conn.ID] = conn
	}
	rtsp := byID["rtsp-1"]
	if rtsp.InboundBytes != 100 || rtsp.OutboundBytes != 200 || rtsp.UserAgent != "VLC" || rtsp.Query != "q=1" {
		t.Errorf("rtsp = %+v", rtsp)
	}
	if want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC); !rtsp.Created.Equal(want) {
		t.Errorf("rtsp Created = %v, want %v", rtsp.Created, want)
	}
	web := byID["web-1"]
	if web.Kind != KindWebRTCSession || web.InboundBytes != 300 || web.OutboundBytes != 400 {
		t.Errorf("webrtc = %+v", web)
	}
	srt := byID["srt-1"]
	if srt.Kind != KindSRTConn || srt.InboundBytes != 500 || srt.OutboundBytes != 600 || srt.UserAgent != "" {
		t.Errorf("srt = %+v, want bytesReceived/bytesSent and no user agent", srt)
	}
}

func TestKickUnknownKindSendsNoRequest(t *testing.T) {
	// Arrange
	log := &requestLog{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		log.record(r)
		reply(w, http.StatusOK, `{"status":"ok"}`)
	})

	// Act
	err := c.Kick(context.Background(), ConnKind("bogus-conn"), "id-1")

	// Assert
	if !errors.Is(err, ErrUnknownKind) {
		t.Fatalf("Kick error = %v, want ErrUnknownKind", err)
	}
	if n := log.count(); n != 0 {
		t.Errorf("requests = %d, want 0", n)
	}
}

func TestKickPostsEscapedIDToKickEndpoint(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodPost, "/v3/webrtc/sessions/kick/a%2Fb")
		reply(w, http.StatusOK, `{"status":"ok"}`)
	})

	// Act
	err := c.Kick(context.Background(), KindWebRTCSession, "a/b")

	// Assert
	if err != nil {
		t.Fatalf("Kick: %v", err)
	}
}
