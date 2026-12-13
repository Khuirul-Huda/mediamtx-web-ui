package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

const (
	testVersion     = "test-1.0"
	testServiceUser = "mtx-service"
	testServicePass = "service-secret"
	testSessionTok  = "session-token-for-tests"
	testCookieName  = "__Host-mtxui_session"
)

// testEpoch is the start of every fake clock.
var testEpoch = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

// fakeClock is a Clock that only moves when a test advances it.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

// Now returns the fake time.
func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// advance moves the fake time forward by d.
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// testEnv bundles a Server with the fakes behind it so tests can script and inspect them.
type testEnv struct {
	server *Server
	auth   *fakeAuth
	store  *fakeStore
	mtx    *fakeMTX
	clock  *fakeClock
}

// testOption changes the Config before the server is built.
type testOption func(*Config)

// withAuthDisabled runs the server in --auth=off mode.
func withAuthDisabled() testOption {
	return func(c *Config) { c.Mode = AuthDisabled }
}

// withTLS makes the server behave as if it serves HTTPS.
func withTLS() testOption {
	return func(c *Config) { c.TLS = true }
}

// withAssets replaces the web UI files.
func withAssets(assets fs.FS) testOption {
	return func(c *Config) { c.Assets = assets }
}

// withCallbackFrom sets the networks allowed to call /mtx/auth.
func withCallbackFrom(prefixes ...netip.Prefix) testOption {
	return func(c *Config) { c.AuthCallbackFrom = prefixes }
}

// withTrustedProxies sets the proxies whose X-Forwarded-For is believed.
func withTrustedProxies(prefixes ...netip.Prefix) testOption {
	return func(c *Config) { c.TrustedProxies = prefixes }
}

// newTestServer builds a Server on fakes. Sign-in is required unless an option says otherwise.
func newTestServer(t *testing.T, opts ...testOption) *testEnv {
	t.Helper()
	env := &testEnv{auth: &fakeAuth{}, store: newFakeStore(), mtx: &fakeMTX{}, clock: &fakeClock{now: testEpoch}}
	cfg := Config{
		Auth:               env.auth,
		Store:              env.store,
		MTX:                env.mtx,
		Assets:             testAssets(),
		Clock:              env.clock,
		Version:            testVersion,
		Mode:               AuthRequired,
		ServiceCredentials: mtxCredentials(),
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	srv, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	env.server = srv
	return env
}

// serve sends r through the full handler chain and records the answer.
func (e *testEnv) serve(r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.server.ServeHTTP(rec, r)
	return rec
}

// testAssets is a small web UI with an index page, one script and one font.
func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"index.html":     {Data: []byte("<!doctype html><title>mtx-ui</title>")},
		"js/app.js":      {Data: bytes.Repeat([]byte("console.log('mtx-ui');\n"), 40)},
		"fonts/ui.woff2": {Data: []byte("woff2-bytes")},
	}
}

// getRequest builds a plain GET request for target.
func getRequest(target string) *http.Request {
	return httptest.NewRequest(http.MethodGet, target, nil)
}

// unsafeRequest builds a POST, PATCH or DELETE that passes the CSRF checks.
// A nil body sends no body; any other value is sent as JSON.
func unsafeRequest(t *testing.T, method, target string, body any) *http.Request {
	t.Helper()
	r := httptest.NewRequest(method, target, bodyReader(t, body))
	r.Header.Set("X-MTXUI", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

// bodyReader marshals body as JSON, or returns an empty reader when body is nil.
func bodyReader(t *testing.T, body any) *bytes.Reader {
	t.Helper()
	if body == nil {
		return bytes.NewReader(nil)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	return bytes.NewReader(raw)
}

// withSessionCookie attaches the test session cookie to r.
func withSessionCookie(r *http.Request) *http.Request {
	r.AddCookie(&http.Cookie{Name: testCookieName, Value: testSessionTok})
	return r
}

// decodeBody unmarshals the recorded answer into v and fails the test on bad JSON.
func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("response is not JSON (%q): %v", rec.Body.String(), err)
	}
}

// cookieNamed returns the Set-Cookie header with the given name, or nil.
func cookieNamed(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// b64 encodes raw bytes the way the browser sends OPAQUE messages.
func b64(raw string) string { return base64.RawURLEncoding.EncodeToString([]byte(raw)) }

// mtxCredentials returns the service credential used in tests.
func mtxCredentials() mtx.Credentials {
	return mtx.Credentials{User: testServiceUser, Pass: testServicePass}
}
