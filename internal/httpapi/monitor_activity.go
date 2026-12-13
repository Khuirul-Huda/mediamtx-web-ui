package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// Activity page limits.
const (
	defaultActivityLimit   = 100
	maxActivityLimit       = 100
	maxActivitySubscribers = 64
	activitySubscriberBuf  = 16
	activityFramePrefix    = "event: activity\ndata: "
)

// activityView is one stored event in the API.
type activityView struct {
	ID      int64             `json:"id"`
	Path    string            `json:"path"`
	Event   string            `json:"event"`
	At      time.Time         `json:"at"`
	Details map[string]string `json:"details"`
}

// activityList is the body of GET /activity.
type activityList struct {
	Items []activityView `json:"items"`
}

// activityHub fans monitoring events out to the Activity live streams. Its zero value is ready to use.
type activityHub struct {
	mu          sync.Mutex
	subscribers map[chan monitor.Event]struct{}
}

// HandleMonitorEvent sends e to every stream. A stream that is behind misses the event rather than
// holding up the hook.
func (h *activityHub) HandleMonitorEvent(_ context.Context, e monitor.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subscribers {
		select {
		case ch <- e:
		default:
		}
	}
}

// subscribe registers a stream; it refuses when the hub is full.
func (h *activityHub) subscribe() (chan monitor.Event, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subscribers) >= maxActivitySubscribers {
		return nil, false
	}
	if h.subscribers == nil {
		h.subscribers = make(map[chan monitor.Event]struct{})
	}
	ch := make(chan monitor.Event, activitySubscriberBuf)
	h.subscribers[ch] = struct{}{}
	return ch, true
}

// unsubscribe removes a stream registered by subscribe.
func (h *activityHub) unsubscribe(ch chan monitor.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, ch)
}

// subscriberCount returns how many streams are open.
func (h *activityHub) subscriberCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subscribers)
}

// handleActivity answers GET /activity with one newest-first page of stored events.
func (s *Server) handleActivity(w http.ResponseWriter, r *http.Request) {
	q, err := activityQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	events, err := s.cfg.Store.ListMonitorEvents(r.Context(), q)
	if err != nil {
		writeStoreError(w, wrapStoreError(err))
		return
	}
	items := make([]activityView, 0, len(events))
	for _, e := range events {
		items = append(items, activityView{ID: e.ID, Path: e.Path, Event: e.Kind, At: e.At.UTC(), Details: e.Details})
	}
	writeJSON(w, http.StatusOK, activityList{Items: items})
}

// activityQuery reads the filters and the page of GET /activity.
func activityQuery(r *http.Request) (store.MonitorQuery, error) {
	values := r.URL.Query()
	q := store.MonitorQuery{Path: values.Get("path"), Kind: values.Get("event"), Limit: defaultActivityLimit}
	if q.Kind != "" && !monitor.IsKnownKind(q.Kind) {
		return store.MonitorQuery{}, fmt.Errorf("unknown event %q", q.Kind)
	}
	if raw := values.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxActivityLimit {
			return store.MonitorQuery{}, fmt.Errorf("limit must be from 1 to %d", maxActivityLimit)
		}
		q.Limit = n
	}
	if raw := values.Get("before"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 1 {
			return store.MonitorQuery{}, errors.New("before must be an event id")
		}
		q.BeforeID = id
	}
	return q, nil
}

// handleActivityStream streams the events of one path as they happen, until the client goes away.
func (s *Server) handleActivityStream(w http.ResponseWriter, r *http.Request) {
	changes, ok := s.activity.subscribe()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "too many activity streams")
		return
	}
	defer s.activity.unsubscribe(changes)
	path := r.URL.Query().Get("path")
	startEventStream(w)
	ping := time.NewTicker(eventPingInterval)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case e := <-changes:
			if e.Path != path {
				continue
			}
			if writeSSE(w, activityFrame(e)) != nil {
				return
			}
		case <-ping.C:
			if writeSSE(w, []byte(pingFrame)) != nil {
				return
			}
		}
	}
}

// activityFrame renders one event as a server-sent event.
func activityFrame(e monitor.Event) []byte {
	body, _ := json.Marshal(activityView{Path: e.Path, Event: string(e.Kind), At: e.At.UTC(), Details: e.Details})
	return []byte(activityFramePrefix + string(body) + "\n\n")
}
