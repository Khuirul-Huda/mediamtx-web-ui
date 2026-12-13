package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// Stream tokens that the scripted auth service knows, with their owners.
var testStreamTokens = map[string]store.User{
	"vera-token": {Name: "vera", Role: store.RoleViewer},
	"olga-token": {Name: "olga", Role: store.RoleOperator},
	"root-token": {Name: "root", Role: store.RoleAdmin},
}

// scriptStreamTokens makes the auth fake resolve testStreamTokens and refuse the rest.
func scriptStreamTokens(env *testEnv) {
	env.auth.streamTokenUser = func(_ context.Context, token string) (store.User, error) {
		user, ok := testStreamTokens[token]
		if !ok {
			return store.User{}, auth.ErrBadToken
		}
		return user, nil
	}
}

// mtxAuthRequest sends a MediaMTX auth callback from loopback, the default allowed peer.
func mtxAuthRequest(t *testing.T, body map[string]any) *http.Request {
	t.Helper()
	r := unsafeRequest(t, http.MethodPost, "/api/v1/mtx/auth", body)
	r.Header.Del("X-MTXUI")
	r.Header.Del("Sec-Fetch-Site")
	r.RemoteAddr = "127.0.0.1:40000"
	return r
}

// mtxBody builds a MediaMTX auth body for one action on path/cam1.
func mtxBody(user, password, action string) map[string]any {
	return map[string]any{
		"user": user, "password": password, "token": "", "ip": "198.51.100.7",
		"action": action, "path": "cam1", "protocol": "rtsp", "id": "c-1", "query": "",
	}
}

func TestMTXAuthDecisionTable(t *testing.T) {
	cases := []struct {
		name       string
		body       map[string]any
		wantStatus int
	}{
		{"service credentials allow read", mtxBody("mtx-service", testServicePass, "read"), http.StatusOK},
		{"service credentials allow api", mtxBody("mtx-service", testServicePass, "api"), http.StatusOK},
		{"service user with wrong password is denied", mtxBody("mtx-service", "nope", "read"), http.StatusUnauthorized},
		{"viewer token may read", mtxBody("vera", "vera-token", "read"), http.StatusOK},
		{"viewer token may play back", mtxBody("vera", "vera-token", "playback"), http.StatusOK},
		{"viewer token may not publish", mtxBody("vera", "vera-token", "publish"), http.StatusUnauthorized},
		{"operator token may publish", mtxBody("olga", "olga-token", "publish"), http.StatusOK},
		{"admin token may publish", mtxBody("root", "root-token", "publish"), http.StatusOK},
		{"admin token may not use the API", mtxBody("root", "root-token", "api"), http.StatusUnauthorized},
		{"admin token may not use metrics", mtxBody("root", "root-token", "metrics"), http.StatusUnauthorized},
		{"admin token may not use pprof", mtxBody("root", "root-token", "pprof"), http.StatusUnauthorized},
		{"unknown action is denied", mtxBody("vera", "vera-token", "delete"), http.StatusUnauthorized},
		{"unknown token is denied", mtxBody("vera", "guessed", "read"), http.StatusUnauthorized},
		{"token of another user is denied", mtxBody("olga", "vera-token", "read"), http.StatusUnauthorized},
		{"token in the token field is used when password is empty",
			map[string]any{"user": "vera", "password": "", "token": "vera-token", "action": "read"}, http.StatusOK},
		{"empty user accepts any valid token owner",
			map[string]any{"user": "", "password": "olga-token", "action": "publish"}, http.StatusOK},
		{"lenient decoding ignores fields MediaMTX adds",
			map[string]any{"user": "mtx-service", "password": testServicePass, "action": "read", "newField": 1}, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			scriptStreamTokens(env)

			rec := serveCallbackListener(env, mtxAuthRequest(t, tc.body))

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestMTXAuthWithoutConfiguredServiceCredentialsNeverAllowsEmptyLogin(t *testing.T) {
	env := newTestServer(t, func(c *Config) { c.ServiceCredentials = mtx.Credentials{} })
	scriptStreamTokens(env)

	rec := serveCallbackListener(env, mtxAuthRequest(t, mtxBody("", "", "read")))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("empty credentials status = %d, want 401", rec.Code)
	}
}

func TestMTXAuthRejectsMalformedBody(t *testing.T) {
	env := newTestServer(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/mtx/auth", strings.NewReader("{not json"))
	r.RemoteAddr = "127.0.0.1:40000"

	rec := serveCallbackListener(env, r)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestMTXDenialAuditIsThrottledPerUserAndIP(t *testing.T) {
	env := newTestServer(t)
	scriptStreamTokens(env)
	deny := func(user string) {
		serveCallbackListener(env, mtxAuthRequest(t, mtxBody(user, "wrong", "read")))
	}

	deny("ghost")
	deny("ghost")
	deny("ghost")
	env.clock.advance(time.Minute)
	deny("ghost")
	deny("spirit")

	audits := env.store.auditEntries()
	if len(audits) != 3 {
		t.Fatalf("audit entries = %d, want 3 (ghost once, ghost after a minute, spirit once)", len(audits))
	}
	for _, entry := range audits {
		if entry.Action != "stream.denied" || entry.Target != "cam1" || entry.Outcome != "denied" {
			t.Fatalf("audit entry = %+v, want stream.denied for cam1", entry)
		}
	}
}

func TestMTXDenialAuditDetailHasNoPassword(t *testing.T) {
	env := newTestServer(t)
	scriptStreamTokens(env)

	serveCallbackListener(env, mtxAuthRequest(t, mtxBody("ghost", "hunter2-secret", "read")))

	audits := env.store.auditEntries()
	if len(audits) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(audits))
	}
	detail := audits[0].Detail
	if strings.Contains(detail, "hunter2") {
		t.Fatalf("audit detail carries the password: %s", detail)
	}
	for _, want := range []string{`"action":"read"`, `"protocol":"rtsp"`, `"user":"ghost"`} {
		if !strings.Contains(detail, want) {
			t.Fatalf("audit detail %s lacks %s", detail, want)
		}
	}
}

func TestCallbackRefusesNonLoopbackPeerByDefault(t *testing.T) {
	cases := []struct {
		name       string
		remoteAddr string
		forwarded  string
		wantStatus int
	}{
		{"remote peer is refused", "203.0.113.5:9000", "", http.StatusForbidden},
		{"forged X-Forwarded-For does not help a remote peer", "203.0.113.5:9000", "127.0.0.1", http.StatusForbidden},
		{"IPv4 loopback is allowed", "127.0.0.1:9000", "", http.StatusOK},
		{"IPv6 loopback is allowed", "[::1]:9000", "", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			scriptStreamTokens(env)
			r := mtxAuthRequest(t, mtxBody("mtx-service", testServicePass, "read"))
			r.RemoteAddr = tc.remoteAddr
			if tc.forwarded != "" {
				r.Header.Set("X-Forwarded-For", tc.forwarded)
			}

			rec := serveCallbackListener(env, r)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", got)
			}
		})
	}
}

func TestCallbackAllowsConfiguredNetworksOnly(t *testing.T) {
	env := newTestServer(t, withCallbackFrom(netip.MustParsePrefix("10.0.0.0/8")))
	scriptStreamTokens(env)
	inside := mtxAuthRequest(t, mtxBody("mtx-service", testServicePass, "read"))
	inside.RemoteAddr = "10.4.5.6:9000"
	outside := mtxAuthRequest(t, mtxBody("mtx-service", testServicePass, "read"))

	gotInside := serveCallbackListener(env, inside).Code
	gotOutside := serveCallbackListener(env, outside).Code

	if gotInside != http.StatusOK || gotOutside != http.StatusForbidden {
		t.Fatalf("inside %d outside %d, want 200 and 403 (loopback is not in the list)", gotInside, gotOutside)
	}
}
