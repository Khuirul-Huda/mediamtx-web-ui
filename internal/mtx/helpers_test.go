package mtx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// requestLog records the method and request URI of every request a fake server receives.
type requestLog struct {
	mu      sync.Mutex
	entries []string
}

func (l *requestLog) record(r *http.Request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, r.Method+" "+r.URL.RequestURI())
}

func (l *requestLog) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

func (l *requestLog) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.entries...)
}

// endpointsFor points all four MediaMTX endpoints at one base URL.
func endpointsFor(baseURL string) Endpoints {
	return Endpoints{API: baseURL, Playback: baseURL, WebRTC: baseURL, Metrics: baseURL}
}

// newTestClient starts a fake MediaMTX serving handler and returns a Client for it.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(endpointsFor(srv.URL), Credentials{}, srv.Client())
}

// reply writes a JSON response with the given status.
func reply(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// replyText writes a plain-text response, as MediaMTX does for a disabled server.
func replyText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// expectRoute reports a method or escaped path that differs from the expected one.
func expectRoute(t *testing.T, r *http.Request, method, escapedPath string) {
	t.Helper()
	if r.Method != method {
		t.Errorf("method = %s, want %s", r.Method, method)
	}
	if got := r.URL.EscapedPath(); got != escapedPath {
		t.Errorf("escaped path = %s, want %s", got, escapedPath)
	}
}

// onePage wraps items in the MediaMTX list envelope as a single page.
func onePage(items string) string {
	return `{"itemCount":1,"pageCount":1,"items":[` + items + `]}`
}
