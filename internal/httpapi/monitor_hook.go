package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// isStoreNotFound reports whether err says a stored value is missing.
func isStoreNotFound(err error) bool {
	return errors.Is(err, store.ErrNotFound)
}

// Monitoring settings and limits.
const (
	maxHookBody         = 4 << 10
	hookKeyBytes        = 32
	settingHookKey      = "monitor.hook_key"
	settingMonitorMode  = "monitor.mode"
	settingConnections  = "monitor.connections"
	monitorDeniedAction = "monitor.denied"
	hookRejectedMessage = "hook token rejected"
)

// errHookKeyLength reports a stored hook key of the wrong size.
var errHookKeyLength = errors.New("stored monitoring hook key has the wrong length")

// handleMonitorHook answers MediaMTX's monitoring hooks. It stores the event and passes it to every sink.
func (s *Server) handleMonitorHook(w http.ResponseWriter, r *http.Request) {
	kind := monitor.Kind(r.PathValue("event"))
	if !monitor.IsKnownKind(string(kind)) {
		writeError(w, http.StatusBadRequest, "unknown monitoring event")
		return
	}
	path := r.URL.Query().Get("path")
	authorized, err := s.hookAuthorized(r, path)
	if err != nil {
		writeFailure(w, err)
		return
	}
	if !authorized {
		s.refuseHook(w, r, path)
		return
	}
	if kind == monitor.KindProbe {
		s.answerProbe(w, path)
		return
	}
	s.recordHook(w, r, monitor.Event{Path: path, Kind: kind, At: s.cfg.Clock.Now()})
}

// recordHook stores an authorized hook event for a monitored path and answers 204.
func (s *Server) recordHook(w http.ResponseWriter, r *http.Request, ev monitor.Event) {
	monitored, err := s.hookMonitored(r.Context(), ev.Kind, ev.Path)
	if err != nil {
		writeFailure(w, err)
		return
	}
	if !monitored {
		writeError(w, http.StatusNotFound, "monitoring is not on for this path")
		return
	}
	details, ok := readHookDetails(w, r)
	if !ok {
		return
	}
	ev.Details = details
	if err := s.recordMonitorEvent(r.Context(), ev); err != nil {
		writeFailure(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// hookAuthorized reports whether the request carries the token of path. It is false when no key exists yet.
func (s *Server) hookAuthorized(r *http.Request, path string) (bool, error) {
	key, err := s.existingHookKey(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return monitor.VerifyToken(key, path, r.Header.Get(monitor.HeaderName)), nil
}

// refuseHook answers 401 and audits the refusal once per path and minute.
func (s *Server) refuseHook(w http.ResponseWriter, r *http.Request, path string) {
	if s.denials.allow(denialKey{user: monitorDeniedAction + ":" + path}, s.cfg.Clock.Now()) {
		s.audit(r, auditEvent{Action: monitorDeniedAction, Target: path, Outcome: "denied"})
	}
	writeError(w, http.StatusUnauthorized, hookRejectedMessage)
}

// hookMonitored reports whether a hook of kind on path is wanted: a monitored channel, or the connections switch.
func (s *Server) hookMonitored(ctx context.Context, kind monitor.Kind, path string) (bool, error) {
	if monitor.IsConnectionKind(kind) {
		return s.connectionsOn(ctx, path)
	}
	ch, err := s.cfg.Store.ChannelByPath(ctx, path)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, wrapStoreError(err)
	}
	return ch.Monitored, nil
}

// connectionsOn reports whether the server-wide switch is on for a connection hook, which has no path.
func (s *Server) connectionsOn(ctx context.Context, path string) (bool, error) {
	if path != "" {
		return false, nil
	}
	raw, err := s.cfg.Store.Setting(ctx, settingConnections)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, wrapStoreError(err)
	}
	return bytes.Equal(raw, []byte("true")), nil
}

// readHookDetails reads the JSON body of a hook. It answers 413 or 400 itself and reports false then.
func readHookDetails(w http.ResponseWriter, r *http.Request) (map[string]string, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxHookBody))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "hook body is larger than 4 KiB")
		return nil, false
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "reading hook body failed")
		return nil, false
	}
	details, err := decodeHookDetails(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "hook body must be a JSON object of text values")
		return nil, false
	}
	return details, true
}

// decodeHookDetails reads a hook body. An empty body has no details.
func decodeHookDetails(body []byte) (map[string]string, error) {
	details := map[string]string{}
	if len(bytes.TrimSpace(body)) == 0 {
		return details, nil
	}
	if err := json.Unmarshal(body, &details); err != nil {
		return nil, fmt.Errorf("decoding hook body: %w", err)
	}
	return details, nil
}

// recordMonitorEvent stores ev and passes it to every sink.
func (s *Server) recordMonitorEvent(ctx context.Context, ev monitor.Event) error {
	_, err := s.cfg.Store.AppendMonitorEvent(ctx, store.MonitorEvent{
		Path: ev.Path, Kind: string(ev.Kind), At: ev.At, Details: ev.Details,
	})
	if err != nil {
		return wrapStoreError(err)
	}
	for _, sink := range s.sinks() {
		sink.HandleMonitorEvent(ctx, ev)
	}
	return nil
}

// sinks returns the configured sinks followed by the Activity page's live stream.
func (s *Server) sinks() []monitor.EventSink {
	out := append([]monitor.EventSink(nil), s.cfg.EventSinks...)
	return append(out, &s.activity)
}

// hookKey returns the key that seals the hook tokens, creating it on first use.
func (s *Server) hookKey(ctx context.Context) ([]byte, error) {
	s.keyMu.Lock()
	defer s.keyMu.Unlock()
	key, err := s.existingHookKey(ctx)
	if err == nil || !errors.Is(err, store.ErrNotFound) {
		return key, err
	}
	key = make([]byte, hookKeyBytes)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("creating monitoring hook key: %w", err)
	}
	if err := s.cfg.Store.PutSecretSetting(ctx, settingHookKey, key); err != nil {
		return nil, wrapStoreError(err)
	}
	return key, nil
}

// existingHookKey returns the stored hook key, or store.ErrNotFound when none exists yet.
func (s *Server) existingHookKey(ctx context.Context) ([]byte, error) {
	key, err := s.cfg.Store.SecretSetting(ctx, settingHookKey)
	if err != nil {
		return nil, wrapStoreError(err)
	}
	if len(key) != hookKeyBytes {
		return nil, errHookKeyLength
	}
	return key, nil
}
