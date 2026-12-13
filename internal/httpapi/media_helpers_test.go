package httpapi

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// mediaTestKeyByte fills the fixed sealing key used by media tests.
const mediaTestKeyByte = 3

// fixedMediaTime is the instant every media test sees on its clock.
var fixedMediaTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// mediaFixedClock always answers fixedMediaTime.
type mediaFixedClock struct{}

// Now returns fixedMediaTime.
func (mediaFixedClock) Now() time.Time { return fixedMediaTime }

// newMediaServer builds a Server over a real store in a temp directory and fake.
func newMediaServer(t *testing.T, fake *mediaFakeMTX) *Server {
	t.Helper()
	box, err := secretbox.New(bytes.Repeat([]byte{mediaTestKeyByte}, 32))
	if err != nil {
		t.Fatalf("secretbox.New: %v", err)
	}
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "mtxui.db"), box)
	if err != nil {
		t.Fatalf("opening store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return &Server{cfg: Config{Store: st, MTX: fake, Clock: mediaFixedClock{}}}
}

// seedChannel inserts ch through the store and returns the stored row.
func seedChannel(t *testing.T, s *Server, ch store.Channel) store.Channel {
	t.Helper()
	created, err := s.cfg.Store.CreateChannel(t.Context(), ch)
	if err != nil {
		t.Fatalf("seeding channel %q: %v", ch.Name, err)
	}
	return created
}

// serve runs handler against r and returns the recorded answer.
func serve(handler http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler(rec, r)
	return rec
}

// withPathValues sets the named wildcard or plain path values on r.
func withPathValues(r *http.Request, values map[string]string) *http.Request {
	for name, value := range values {
		r.SetPathValue(name, value)
	}
	return r
}

// assertAnswer checks the status code and the trimmed body of rec.
func assertAnswer(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantBody string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, wantStatus, rec.Body.String())
	}
	if got := strings.TrimSpace(rec.Body.String()); got != wantBody {
		t.Fatalf("body = %s, want %s", got, wantBody)
	}
}

// assertStatusContains checks the status code and that the body mentions want.
func assertStatusContains(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, want string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, wantStatus, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("body %s does not mention %q", rec.Body.String(), want)
	}
}

// auditEntries returns every audit entry in the store, newest first.
func auditEntries(t *testing.T, s *Server) []store.AuditEntry {
	t.Helper()
	entries, err := s.cfg.Store.ListAudit(t.Context(), store.AuditQuery{})
	if err != nil {
		t.Fatalf("listing audit: %v", err)
	}
	return entries
}

// errBoom stands for any transport failure from MediaMTX.
var errBoom = errors.New("dial tcp 127.0.0.1:9997: connection refused")
