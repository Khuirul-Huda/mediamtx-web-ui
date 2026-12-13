package httpapi

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeSnapshot is a snapshot source a test changes between polls.
type fakeSnapshot struct {
	body []byte
	err  error
}

// snapshot answers the current body or error.
func (f *fakeSnapshot) snapshot(context.Context) ([]byte, error) {
	return f.body, f.err
}

// signalled reports whether ch holds a notification, consuming it.
func signalled(ch chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestEventHubPollNotifiesOnlyWhenSnapshotChanges(t *testing.T) {
	source := &fakeSnapshot{body: []byte(`{"items":[]}`)}
	hub := newEventHub(source.snapshot)
	ch, ok := hub.subscribe()
	if !ok {
		t.Fatal("subscribe refused the first subscriber")
	}

	hub.poll(t.Context())
	firstPoll := signalled(ch)
	hub.poll(t.Context())
	unchangedPoll := signalled(ch)
	source.body = []byte(`{"items":[{"name":"cam1"}]}`)
	hub.poll(t.Context())
	changedPoll := signalled(ch)

	if !firstPoll {
		t.Error("first poll did not notify")
	}
	if unchangedPoll {
		t.Error("unchanged poll notified")
	}
	if !changedPoll {
		t.Error("changed poll did not notify")
	}
}

func TestEventHubNotifiesWhenMediaMTXBecomesUnreachableAndRecovers(t *testing.T) {
	source := &fakeSnapshot{body: []byte(`{"items":[]}`)}
	hub := newEventHub(source.snapshot)
	ch, _ := hub.subscribe()
	hub.poll(t.Context())
	signalled(ch)

	source.err = errBoom
	hub.poll(t.Context())
	failed := signalled(ch)
	state, known := hub.current()
	source.err = nil
	hub.poll(t.Context())
	recovered := signalled(ch)

	if !failed || !known || !state.failed {
		t.Errorf("failure not notified or not current: notified %v, state %+v", failed, state)
	}
	if !recovered {
		t.Error("recovery did not notify")
	}
}

func TestEventHubRefusesSubscriberBeyondLimit(t *testing.T) {
	hub := newEventHub((&fakeSnapshot{}).snapshot)
	for i := range maxEventSubscribers {
		if _, ok := hub.subscribe(); !ok {
			t.Fatalf("subscriber %d refused, want accepted", i+1)
		}
	}

	_, ok := hub.subscribe()

	if ok {
		t.Fatal("subscriber beyond the limit accepted")
	}
}

func TestEventsEndpointRefuses257thSubscriberWith503(t *testing.T) {
	hub := newEventHub((&fakeSnapshot{}).snapshot)
	for range maxEventSubscribers {
		hub.subscribe()
	}
	s := &Server{cfg: Config{Clock: mediaFixedClock{}}, events: hub}

	rec := serve(s.handleEvents, httptest.NewRequest(http.MethodGet, "/api/v1/events", nil))

	assertAnswer(t, rec, http.StatusServiceUnavailable, `{"error":"too many event subscribers"}`)
}

func TestEventsStreamSendsSnapshotFirstThenEachChange(t *testing.T) {
	source := &fakeSnapshot{body: []byte(`{"items":[]}`)}
	hub := newEventHub(source.snapshot)
	hub.poll(t.Context())
	s := &Server{cfg: Config{Clock: mediaFixedClock{}}, events: hub}
	server := httptest.NewServer(http.HandlerFunc(s.handleEvents))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("opening stream: %v", err)
	}
	defer resp.Body.Close()
	lines := bufio.NewReader(resp.Body)

	first := readEventBlock(t, lines)
	source.body = []byte(`{"items":[{"name":"cam1"}]}`)
	hub.poll(t.Context())
	second := readEventBlock(t, lines)

	if first != "event: paths\ndata: {\"items\":[]}\n\n" {
		t.Errorf("first block = %q, want the snapshot", first)
	}
	if second != "event: paths\ndata: {\"items\":[{\"name\":\"cam1\"}]}\n\n" {
		t.Errorf("second block = %q, want the changed snapshot", second)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
}

func TestEventsStreamSendsErrorEventWhenMediaMTXIsDown(t *testing.T) {
	hub := newEventHub((&fakeSnapshot{err: errBoom}).snapshot)
	hub.poll(t.Context())
	s := &Server{cfg: Config{Clock: mediaFixedClock{}}, events: hub}
	server := httptest.NewServer(http.HandlerFunc(s.handleEvents))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("opening stream: %v", err)
	}
	defer resp.Body.Close()
	block := readEventBlock(t, bufio.NewReader(resp.Body))

	want := "event: error\ndata: {\"error\":\"MediaMTX is not reachable\"}\n\n"
	if block != want {
		t.Errorf("block = %q, want %q", block, want)
	}
}

// readEventBlock reads one blank-line terminated SSE block, failing the test on timeout.
func readEventBlock(t *testing.T, lines *bufio.Reader) string {
	t.Helper()
	type result struct {
		block string
		err   error
	}
	done := make(chan result, 1)
	go func() {
		var b strings.Builder
		for {
			line, err := lines.ReadString('\n')
			if err != nil {
				done <- result{err: err}
				return
			}
			b.WriteString(line)
			if line == "\n" {
				done <- result{block: b.String()}
				return
			}
		}
	}()
	select {
	case r := <-done:
		if r.err != nil && !errors.Is(r.err, context.Canceled) {
			t.Fatalf("reading event: %v", r.err)
		}
		return r.block
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for an event")
		return ""
	}
}
