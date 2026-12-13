package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

const (
	eventPollInterval   = 2 * time.Second
	eventPollTimeout    = 5 * time.Second
	eventPingInterval   = 25 * time.Second
	maxEventSubscribers = 256
	pingFrame           = ": ping\n\n"
	errorEventData      = `{"error":"` + mtxUnreachableMessage + `"}`
)

// snapshotFunc returns the JSON body of the current path list.
type snapshotFunc func(ctx context.Context) ([]byte, error)

// eventState is the outcome of one poll: the snapshot, or failed when MediaMTX could not be asked.
type eventState struct {
	data   []byte
	failed bool
}

// same reports whether two poll outcomes would send the same event.
func (a eventState) same(b eventState) bool {
	return a.failed == b.failed && bytes.Equal(a.data, b.data)
}

// eventHub polls MediaMTX for the path list and wakes every subscriber when it changes.
type eventHub struct {
	snapshot    snapshotFunc
	mu          sync.Mutex
	known       bool
	state       eventState
	subscribers map[chan struct{}]struct{}
}

// newEventHub returns a hub that takes its snapshots from snapshot.
func newEventHub(snapshot snapshotFunc) *eventHub {
	return &eventHub{snapshot: snapshot, subscribers: make(map[chan struct{}]struct{})}
}

// run polls every eventPollInterval until ctx ends.
func (h *eventHub) run(ctx context.Context) {
	ticker := time.NewTicker(eventPollInterval)
	defer ticker.Stop()
	for {
		h.poll(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// poll takes one snapshot, bounded by eventPollTimeout, and publishes the outcome.
func (h *eventHub) poll(ctx context.Context) {
	pollCtx, cancel := context.WithTimeout(ctx, eventPollTimeout)
	defer cancel()
	body, err := h.snapshot(pollCtx)
	if err != nil {
		h.publish(eventState{failed: true}, err)
		return
	}
	h.publish(eventState{data: body}, nil)
}

// publish stores next and notifies every subscriber when it differs from the previous outcome.
func (h *eventHub) publish(next eventState, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.known && h.state.same(next) {
		return
	}
	if next.failed && (!h.known || !h.state.failed) {
		logf("event stream: MediaMTX paths unreachable: %v", err)
	}
	h.known = true
	h.state = next
	for ch := range h.subscribers {
		notify(ch)
	}
}

// current returns the last outcome and whether any poll has finished yet.
func (h *eventHub) current() (eventState, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state, h.known
}

// subscribe registers a channel for change notifications; it refuses when the hub is full.
func (h *eventHub) subscribe() (chan struct{}, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subscribers) >= maxEventSubscribers {
		return nil, false
	}
	ch := make(chan struct{}, 1)
	h.subscribers[ch] = struct{}{}
	return ch, true
}

// unsubscribe removes a channel registered by subscribe.
func (h *eventHub) unsubscribe(ch chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, ch)
}

// notify wakes ch without blocking; a pending wake-up already covers this change.
func notify(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// handleEvents streams the path list as server-sent events until the client goes away.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	changes, ok := s.events.subscribe()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "too many event subscribers")
		return
	}
	defer s.events.unsubscribe(changes)
	startEventStream(w)
	if state, known := s.events.current(); known {
		if writeSSE(w, eventFrame(state)) != nil {
			return
		}
	}
	s.streamEvents(w, r, changes)
}

// streamEvents writes each change and a ping every eventPingInterval until the request ends.
func (s *Server) streamEvents(w http.ResponseWriter, r *http.Request, changes <-chan struct{}) {
	ping := time.NewTicker(eventPingInterval)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-changes:
			state, _ := s.events.current()
			if writeSSE(w, eventFrame(state)) != nil {
				return
			}
		case <-ping.C:
			if writeSSE(w, []byte(pingFrame)) != nil {
				return
			}
		}
	}
}

// startEventStream sets the headers of an event stream and clears the server's write deadline.
func startEventStream(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	// Servers without write deadlines answer with an error that is safe to ignore.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
}

// writeSSE writes one frame and flushes it to the client.
func writeSSE(w http.ResponseWriter, frame []byte) error {
	if _, err := w.Write(frame); err != nil {
		return err
	}
	return http.NewResponseController(w).Flush()
}

// eventFrame renders a poll outcome as a paths event or, when MediaMTX is down, an error event.
func eventFrame(state eventState) []byte {
	if state.failed {
		return []byte("event: error\ndata: " + errorEventData + "\n\n")
	}
	var frame bytes.Buffer
	frame.WriteString("event: paths\ndata: ")
	frame.Write(state.data)
	frame.WriteString("\n\n")
	return frame.Bytes()
}

// pathsSnapshot returns the JSON body of the path list that the event stream sends.
func (s *Server) pathsSnapshot(ctx context.Context) ([]byte, error) {
	views, err := s.pathViews(ctx)
	if err != nil {
		return nil, err
	}
	return json.Marshal(pathList{Items: views})
}
