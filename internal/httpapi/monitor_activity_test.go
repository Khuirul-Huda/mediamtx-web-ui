package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

func TestActivityListReturnsOnlyThePathNewestFirst(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	for _, e := range []store.MonitorEvent{
		{Path: "cam", Kind: "online", At: fixedMediaTime},
		{Path: "cam", Kind: "read", At: fixedMediaTime, Details: map[string]string{"query": "x"}},
		{Path: "other", Kind: "read", At: fixedMediaTime},
	} {
		if _, err := s.cfg.Store.AppendMonitorEvent(t.Context(), e); err != nil {
			t.Fatalf("seeding event: %v", err)
		}
	}

	rec := serve(s.handleActivity, httptest.NewRequest(http.MethodGet, "/api/v1/activity?path=cam", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body %s)", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, `"path":"other"`) || strings.Index(body, `"read"`) > strings.Index(body, `"online"`) {
		t.Errorf("body = %s, want the two cam events, read first", body)
	}
}

func TestActivityListRejectsALimitAboveOneHundred(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})

	rec := serve(s.handleActivity, httptest.NewRequest(http.MethodGet, "/api/v1/activity?limit=101", nil))

	assertStatusContains(t, rec, http.StatusBadRequest, "limit")
}

func TestActivityStreamSendsOnlyTheEventsOfItsPath(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/activity/stream?path=cam", nil).WithContext(ctx)
	done := make(chan struct{})
	go func() {
		s.handleActivityStream(rec, req)
		close(done)
	}()
	waitFor(t, func() bool { return s.activity.subscriberCount() == 1 })

	s.activity.HandleMonitorEvent(ctx, monitor.Event{Path: "other", Kind: monitor.KindRead, At: fixedMediaTime})
	s.activity.HandleMonitorEvent(ctx, monitor.Event{Path: "cam", Kind: monitor.KindRead, At: fixedMediaTime,
		Details: map[string]string{"readerId": "7"}})
	waitFor(t, func() bool { return s.activity.pendingCount() == 0 })
	stop()
	<-done

	body := rec.Body.String()
	if strings.Contains(body, `"path":"other"`) || !strings.Contains(body, "event: activity") ||
		!strings.Contains(body, `"readerId":"7"`) {
		t.Errorf("stream = %q, want only the cam read as an activity frame", body)
	}
}

// waitFor polls cond for a short time and fails the test when it never holds.
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition did not hold in time")
}

// pendingCount returns how many events wait in stream buffers. Once it is 0, every stream has taken its events
// and writes each one before it looks at its context again.
func (h *activityHub) pendingCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for ch := range h.subscribers {
		n += len(ch)
	}
	return n
}
