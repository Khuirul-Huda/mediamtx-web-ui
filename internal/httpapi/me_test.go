package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// signedInAs makes the fake auth service accept the test cookie as a session of p.
func signedInAs(env *testEnv, p auth.Principal, sess store.Session) {
	env.auth.authenticate = func(context.Context, string) (auth.Principal, store.Session, error) {
		return p, sess, nil
	}
}

// freshSession is a session that signed in just now.
func freshSession(now time.Time) store.Session {
	return store.Session{AuthenticatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(12 * time.Hour)}
}

func TestMeReturnsNameAndRole(t *testing.T) {
	env := newTestServer(t)
	signedInAs(env, auth.Principal{UserID: 1, Name: "alice", Role: store.RoleOperator}, freshSession(testEpoch))

	rec := env.serve(withSessionCookie(getRequest("/api/v1/me")))

	var body map[string]any
	decodeBody(t, rec, &body)
	if body["name"] != "alice" || body["role"] != "operator" {
		t.Fatalf("me = %v, want name alice and role operator", body)
	}
	if _, present := body["streamToken"]; present {
		t.Fatalf("me = %v, want no streamToken field", body)
	}
}

func TestPasswordStartRequiresSignInWithinTenMinutes(t *testing.T) {
	cases := []struct {
		name       string
		authedAt   time.Duration // how long before now the session last signed in
		wantStatus int
	}{
		{"sign-in nine minutes ago is recent enough", 9 * time.Minute, http.StatusOK},
		{"sign-in eleven minutes ago is too old", 11 * time.Minute, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			signedInAs(env, auth.Principal{UserID: 1, Name: "alice", Role: store.RoleViewer},
				freshSession(testEpoch.Add(-tc.authedAt)))
			env.auth.startPassword = func(context.Context, auth.Principal, []byte) (auth.RegistrationStart, error) {
				return auth.RegistrationStart{FlowID: "pw-1", Response: []byte("r")}, nil
			}
			body := map[string]string{"request": b64("req")}

			rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/me/password/start", body)))

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusUnauthorized {
				assertJSONError(t, rec, http.StatusUnauthorized, "sign in again to change your password")
			}
		})
	}
}

func TestPasswordRoutesAreRefusedWhenSignInIsOff(t *testing.T) {
	const message = "sign-in is turned off on this server"
	cases := []struct {
		name, path string
		body       map[string]string
	}{
		{"start", "/api/v1/me/password/start", map[string]string{"request": b64("r")}},
		{"finish", "/api/v1/me/password/finish", map[string]string{"flowId": "f", "record": b64("r")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t, withAuthDisabled())
			env.auth.startPassword = func(context.Context, auth.Principal, []byte) (auth.RegistrationStart, error) {
				t.Error("password change reached the service with sign-in off")
				return auth.RegistrationStart{}, nil
			}
			env.auth.finishRegistration = func(context.Context, string, []byte) (auth.Principal, error) {
				t.Error("password finish reached the service with sign-in off")
				return auth.Principal{}, nil
			}

			rec := env.serve(unsafeRequest(t, http.MethodPost, tc.path, tc.body))

			assertJSONError(t, rec, http.StatusBadRequest, message)
		})
	}
}

func TestPasswordFinishEndsSessionsClearsCookieAndAudits(t *testing.T) {
	env := newTestServer(t)
	signedInAs(env, auth.Principal{UserID: 1, Name: "alice", Role: store.RoleViewer}, freshSession(testEpoch))
	env.auth.finishRegistration = func(context.Context, string, []byte) (auth.Principal, error) {
		return auth.Principal{UserID: 1, Name: "alice", Role: store.RoleViewer}, nil
	}
	body := map[string]string{"flowId": "pw-1", "record": b64("rec")}

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/me/password/finish", body)))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("Set-Cookie = %q, want the caller's own cookie cleared", rec.Header().Get("Set-Cookie"))
	}
	if audits := env.store.auditEntries(); len(audits) != 1 || audits[0].Action != "auth.password" {
		t.Fatalf("audit = %+v, want one auth.password", audits)
	}
}

func TestStreamTokenIsReturnedOnceAndRotationIsAudited(t *testing.T) {
	const token = "rotated-stream-token"
	env := newTestServer(t)
	signedInAs(env, auth.Principal{UserID: 1, Name: "alice", Role: store.RoleViewer}, freshSession(testEpoch))
	env.auth.rotateStreamToken = func(_ context.Context, userID int64) (string, error) {
		if userID != 1 {
			return "", store.ErrNotFound
		}
		return token, nil
	}

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/me/stream-token", nil)))

	var body map[string]string
	decodeBody(t, rec, &body)
	if body["token"] != token {
		t.Fatalf("token = %q, want the rotated token", body["token"])
	}
	audits := env.store.auditEntries()
	if len(audits) != 1 || audits[0].Action != "streamtoken.rotate" || audits[0].Target != "alice" {
		t.Fatalf("audit = %+v, want one streamtoken.rotate for alice", audits)
	}
	if strings.Contains(audits[0].Detail, token) {
		t.Fatal("the stream token reached the audit log")
	}
}
