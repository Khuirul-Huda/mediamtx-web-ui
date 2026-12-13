package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

func TestHealthReportsVersion(t *testing.T) {
	env := newTestServer(t)

	rec := env.serve(getRequest("/api/v1/health"))

	var body map[string]string
	decodeBody(t, rec, &body)
	if body["status"] != "ok" || body["version"] != testVersion {
		t.Fatalf("health = %v, want status ok and version %s", body, testVersion)
	}
}

func TestAuthStateReportsSetupAndSignedInUser(t *testing.T) {
	cases := []struct {
		name          string
		setupRequired bool
		signedIn      bool
		wantUser      bool
	}{
		{"fresh install asks for setup", true, false, false},
		{"signed in user is named", false, true, true},
		{"anonymous visitor has no user", false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			env.auth.setupRequired = func(context.Context) (bool, error) { return tc.setupRequired, nil }
			env.auth.authenticate = func(context.Context, string) (auth.Principal, store.Session, error) {
				if !tc.signedIn {
					return auth.Principal{}, store.Session{}, auth.ErrSessionInvalid
				}
				return auth.Principal{UserID: 1, Name: "alice", Role: store.RoleAdmin}, store.Session{}, nil
			}
			r := withSessionCookie(getRequest("/api/v1/auth/state"))

			rec := env.serve(r)

			var body struct {
				AuthEnabled   bool `json:"authEnabled"`
				SetupRequired bool `json:"setupRequired"`
				User          *struct {
					Name string `json:"name"`
					Role string `json:"role"`
				} `json:"user"`
			}
			decodeBody(t, rec, &body)
			if !body.AuthEnabled || body.SetupRequired != tc.setupRequired {
				t.Fatalf("state = %+v, want authEnabled and setupRequired %v", body, tc.setupRequired)
			}
			if (body.User != nil) != tc.wantUser {
				t.Fatalf("user = %+v, want present=%v", body.User, tc.wantUser)
			}
		})
	}
}

func TestLoginStartDecodesBase64AndNormalizesUsername(t *testing.T) {
	env := newTestServer(t)
	var gotName string
	var gotKE1 []byte
	env.auth.startLogin = func(_ context.Context, username string, ke1 []byte) (auth.LoginStart, error) {
		gotName, gotKE1 = username, ke1
		return auth.LoginStart{FlowID: "flow-1", KE2: []byte("ke2-bytes")}, nil
	}
	body := map[string]string{"username": "  Alice ", "ke1": b64("ke1-bytes")}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/login/start", body))

	var answer map[string]string
	decodeBody(t, rec, &answer)
	if gotName != "alice" || string(gotKE1) != "ke1-bytes" {
		t.Fatalf("service got name %q ke1 %q, want alice and ke1-bytes", gotName, gotKE1)
	}
	if answer["flowId"] != "flow-1" || answer["ke2"] != b64("ke2-bytes") {
		t.Fatalf("answer = %v, want flowId flow-1 and base64url ke2", answer)
	}
}

func TestLoginStartRejectsBadInput(t *testing.T) {
	cases := []struct {
		name    string
		body    map[string]string
		wantErr string
	}{
		{"ke1 is not base64url", map[string]string{"username": "alice", "ke1": "!!!"}, "ke1 must be base64url"},
		{"username has a space", map[string]string{"username": "al ice", "ke1": b64("x")}, usernameRuleMessage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			env.auth.startLogin = func(context.Context, string, []byte) (auth.LoginStart, error) {
				return auth.LoginStart{}, auth.ErrBadUsername
			}

			rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/login/start", tc.body))

			assertJSONError(t, rec, http.StatusBadRequest, tc.wantErr)
		})
	}
}

func TestLoginFinishSetsSessionCookieWithAllAttributes(t *testing.T) {
	env := newTestServer(t)
	expires := testEpoch.Add(12 * time.Hour)
	env.auth.finishLogin = func(context.Context, string, []byte, auth.ClientInfo) (auth.Login, error) {
		return auth.Login{
			Principal: auth.Principal{UserID: 1, Name: "alice", Role: store.RoleAdmin},
			Token:     "fresh-session-token",
			ExpiresAt: expires,
		}, nil
	}
	body := map[string]string{"flowId": "flow-9", "ke3": b64("ke3")}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/login/finish", body))

	cookie := cookieNamed(rec, testCookieName)
	if cookie == nil {
		t.Fatalf("no %s cookie set", testCookieName)
	}
	if cookie.Value != "fresh-session-token" || cookie.Path != "/" || !cookie.HttpOnly || !cookie.Secure {
		t.Fatalf("cookie = %+v, want the token with Path=/, HttpOnly and Secure", cookie)
	}
	if cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("SameSite = %v, want Strict", cookie.SameSite)
	}
	if !cookie.Expires.Equal(expires.Truncate(time.Second)) {
		t.Fatalf("Expires = %v, want %v", cookie.Expires, expires)
	}
	var answer struct {
		User struct {
			Name string `json:"name"`
			Role string `json:"role"`
		} `json:"user"`
	}
	decodeBody(t, rec, &answer)
	if answer.User.Name != "alice" || answer.User.Role != "admin" {
		t.Fatalf("answer user = %+v, want alice as admin", answer.User)
	}
}

func TestLoginFinishFailureAnswers401AndAuditsDenial(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"wrong password", auth.ErrInvalidCredentials},
		{"unknown or expired flow", auth.ErrUnknownFlow},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			env.auth.finishLogin = func(context.Context, string, []byte, auth.ClientInfo) (auth.Login, error) {
				return auth.Login{}, tc.err
			}
			body := map[string]string{"flowId": "flow-2", "ke3": b64("ke3")}

			rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/login/finish", body))

			assertJSONError(t, rec, http.StatusUnauthorized, "invalid username or password")
			if cookieNamed(rec, testCookieName) != nil {
				t.Fatal("a cookie was set for a failed sign-in")
			}
			audits := env.store.auditEntries()
			if len(audits) != 1 || audits[0].Action != "auth.login" || audits[0].Outcome != "denied" {
				t.Fatalf("audit = %+v, want one auth.login denied", audits)
			}
		})
	}
}

func TestLoginFinishBusyAnswers503(t *testing.T) {
	env := newTestServer(t)
	env.auth.finishLogin = func(context.Context, string, []byte, auth.ClientInfo) (auth.Login, error) {
		return auth.Login{}, auth.ErrBusy
	}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/login/finish", map[string]string{
		"flowId": "f", "ke3": b64("x"),
	}))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestUnexpectedErrorAnswers500WithoutDetail(t *testing.T) {
	env := newTestServer(t)
	env.auth.finishLogin = func(context.Context, string, []byte, auth.ClientInfo) (auth.Login, error) {
		return auth.Login{}, errors.New("disk on fire at /var/lib/secret")
	}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/login/finish", map[string]string{
		"flowId": "f", "ke3": b64("x"),
	}))

	assertJSONError(t, rec, http.StatusInternalServerError, "internal error")
	if strings.Contains(rec.Body.String(), "disk") {
		t.Fatalf("internal detail leaked into the answer: %s", rec.Body.String())
	}
}

func TestLogoutEndsSessionClearsCookieAndAudits(t *testing.T) {
	env := newTestServer(t)
	var loggedOut string
	env.auth.logout = func(_ context.Context, token string) error {
		loggedOut = token
		return nil
	}
	env.auth.authenticate = func(context.Context, string) (auth.Principal, store.Session, error) {
		return auth.Principal{UserID: 1, Name: "alice", Role: store.RoleViewer}, store.Session{}, nil
	}

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/auth/logout", nil)))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if loggedOut != testSessionTok {
		t.Fatal("logout did not end the session named by the cookie")
	}
	if !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("Set-Cookie = %q, want the cookie cleared with Max-Age=0", rec.Header().Get("Set-Cookie"))
	}
	if audits := env.store.auditEntries(); len(audits) != 1 || audits[0].Action != "auth.logout" {
		t.Fatalf("audit = %+v, want one auth.logout", audits)
	}
}
