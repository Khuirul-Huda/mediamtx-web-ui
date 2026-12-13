package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

const (
	adminName     = "admin"
	adminPassword = "correct horse battery staple"
	serviceUser   = "svc"
	servicePass   = "svc-pass"
)

// newFakeMediaMTX answers MediaMTX's path list with one live path.
func newFakeMediaMTX(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"pageCount":1,"itemCount":1,"items":[{"name":"cam","confName":"cam","available":true,"online":true,"tracks2":[{"codec":"H264"}]}]}`)
	}))
	t.Cleanup(server.Close)
	return server
}

// stackSettingsFor returns settings for an in-process stack that talks to mediamtx.
func stackSettingsFor(t *testing.T, mediamtx *httptest.Server) settings {
	t.Helper()
	return settings{
		dataDir:        t.TempDir(),
		mtxAPI:         mediamtx.URL,
		mtxPlayback:    mediamtx.URL,
		mtxWebRTC:      mediamtx.URL,
		mtxMetrics:     mediamtx.URL,
		mtxCreds:       mtx.Credentials{User: serviceUser, Pass: servicePass},
		authMode:       httpapi.AuthRequired,
		tlsSelfSigned:  true,
		callbackListen: freeLoopbackAddr(t),
	}
}

func TestFullStackSetupAndLogin(t *testing.T) {
	ctx := context.Background()
	mediamtx := newFakeMediaMTX(t)
	cfg := stackSettingsFor(t, mediamtx)
	st, err := newStack(ctx, cfg, keyBox(t, cfg))
	if err != nil {
		t.Fatalf("newStack: %v", err)
	}
	t.Cleanup(func() { _ = st.close() })
	server := httptest.NewTLSServer(st.api)
	t.Cleanup(server.Close)
	client := newAPIClient(t, server.URL, server.Client())
	token, err := st.auth.NewSetupToken(ctx)
	if err != nil {
		t.Fatalf("NewSetupToken: %v", err)
	}

	client.registerWithSetup(token, adminName, adminPassword)
	client.login(adminName, adminPassword)

	paths := client.mustCall(http.StatusOK, req(http.MethodGet, "/api/v1/paths", nil))
	if !strings.Contains(string(paths), `"cam"`) {
		t.Fatalf("GET /api/v1/paths = %s, want the cam path", paths)
	}
	client.mustCall(http.StatusOK, req(http.MethodGet, "/api/v1/users", nil))
	status, body := client.callWithoutCSRF(req(http.MethodPost, "/api/v1/channels", map[string]string{}))
	if status != http.StatusForbidden || !strings.Contains(string(body), "cross-origin") {
		t.Fatalf("POST without X-MTXUI = %d %s, want 403 cross-origin", status, body)
	}
	client.mustCall(http.StatusNoContent, req(http.MethodPost, "/api/v1/auth/logout", nil))
	client.mustCall(http.StatusUnauthorized, req(http.MethodGet, "/api/v1/me", nil))
}
