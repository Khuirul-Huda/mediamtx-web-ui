package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// okHandler answers 200 with no body; it proves a request got past the middleware.
func okHandler(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

func TestAPIAnswersAreNotCacheable(t *testing.T) {
	env := newTestServer(t)

	rec := env.serve(getRequest("/api/v1/health"))

	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
}

func TestSecurityHeadersAreSetOnEveryResponse(t *testing.T) {
	cases := []struct {
		header, want string
	}{
		{"Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; font-src 'self'; worker-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'"},
		{"X-Content-Type-Options", "nosniff"},
		{"Referrer-Policy", "no-referrer"},
		{"Cross-Origin-Opener-Policy", "same-origin"},
		{"Cross-Origin-Resource-Policy", "same-origin"},
		{"Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), interest-cohort=()"},
		{"X-Frame-Options", "DENY"},
	}
	env := newTestServer(t)

	for _, tc := range cases {
		t.Run(tc.header, func(t *testing.T) {
			rec := env.serve(getRequest("/"))
			if got := rec.Header().Get(tc.header); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.header, got, tc.want)
			}
		})
	}
}

func TestStrictTransportSecurityIsSetOnlyWithTLS(t *testing.T) {
	const hsts = "max-age=63072000; includeSubDomains"
	cases := []struct {
		name string
		opts []testOption
		want string
	}{
		{"plain HTTP has no HSTS", nil, ""},
		{"TLS listener sends HSTS", []testOption{withTLS()}, hsts},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t, tc.opts...)

			rec := env.serve(getRequest("/"))

			if got := rec.Header().Get("Strict-Transport-Security"); got != tc.want {
				t.Fatalf("Strict-Transport-Security = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUnsafeRequestWithoutHeaderIsRefusedAsCrossOrigin(t *testing.T) {
	env := newTestServer(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)

	rec := env.serve(r)

	assertJSONError(t, rec, http.StatusForbidden, "cross-origin request refused")
}

func TestUnsafeRequestFromCrossSiteIsRefused(t *testing.T) {
	env := newTestServer(t)
	r := unsafeRequest(t, http.MethodPost, "/api/v1/auth/logout", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")

	rec := env.serve(r)

	assertJSONError(t, rec, http.StatusForbidden, "cross-origin request refused")
}

func TestUnsafeRequestFromSameOriginWithHeaderIsAllowed(t *testing.T) {
	env := newTestServer(t)

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/logout", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}

func TestSafeRequestNeedsNoHeader(t *testing.T) {
	env := newTestServer(t)

	rec := env.serve(getRequest("/api/v1/health"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestRequireRoleAnswersByPrincipalRole(t *testing.T) {
	cases := []struct {
		name       string
		principal  *auth.Principal
		need       store.Role
		wantStatus int
		wantError  string
	}{
		{"no principal is asked to sign in", nil, store.RoleViewer, http.StatusUnauthorized, "sign in required"},
		{"viewer below operator is refused", &auth.Principal{Name: "v", Role: store.RoleViewer}, store.RoleOperator, http.StatusForbidden, "your role cannot do this"},
		{"operator meets operator", &auth.Principal{Name: "o", Role: store.RoleOperator}, store.RoleOperator, http.StatusOK, ""},
		{"admin meets viewer", &auth.Principal{Name: "a", Role: store.RoleAdmin}, store.RoleViewer, http.StatusOK, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			guarded := env.server.requireRole(tc.need, okHandler)
			r := getRequest("/guarded")
			if tc.principal != nil {
				r = r.WithContext(withPrincipal(context.Background(), *tc.principal))
			}

			rec := httptest.NewRecorder()
			guarded(rec, r)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantError != "" {
				assertJSONError(t, rec, tc.wantStatus, tc.wantError)
			}
		})
	}
}

func TestAdminRouteRefusesViewerSession(t *testing.T) {
	env := newTestServer(t)
	env.auth.authenticate = func(context.Context, string) (auth.Principal, store.Session, error) {
		return auth.Principal{UserID: 2, Name: "vera", Role: store.RoleViewer}, store.Session{}, nil
	}

	rec := env.serve(withSessionCookie(getRequest("/api/v1/users")))

	assertJSONError(t, rec, http.StatusForbidden, "your role cannot do this")
}

func TestAuthDisabledTreatsEveryRequestAsLocalAdmin(t *testing.T) {
	env := newTestServer(t, withAuthDisabled())
	env.store.listUsers = func(context.Context) ([]store.User, error) { return nil, nil }

	rec := env.serve(getRequest("/api/v1/users"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 with auth disabled", rec.Code)
	}
}

func TestPublicRouteGetsPrincipalWhenValidCookieIsPresent(t *testing.T) {
	env := newTestServer(t)
	env.auth.authenticate = func(_ context.Context, token string) (auth.Principal, store.Session, error) {
		if token != testSessionTok {
			return auth.Principal{}, store.Session{}, auth.ErrSessionInvalid
		}
		return auth.Principal{UserID: 1, Name: "alice", Role: store.RoleAdmin}, store.Session{}, nil
	}

	rec := env.serve(withSessionCookie(getRequest("/api/v1/auth/state")))

	var body struct {
		User *struct {
			Name string `json:"name"`
		} `json:"user"`
	}
	decodeBody(t, rec, &body)
	if body.User == nil || body.User.Name != "alice" {
		t.Fatalf("user = %+v, want alice from the session cookie", body.User)
	}
}

func TestUnknownAPIPathAnswersJSONNotFound(t *testing.T) {
	env := newTestServer(t)

	rec := env.serve(getRequest("/api/v1/no-such-thing"))

	assertJSONError(t, rec, http.StatusNotFound, "not found")
}

// assertJSONError checks the status, the JSON content type and the error message of rec.
func assertJSONError(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
	var body map[string]string
	decodeBody(t, rec, &body)
	if body["error"] != message {
		t.Fatalf("error = %q, want %q", body["error"], message)
	}
}
