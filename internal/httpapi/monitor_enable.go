package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// Messages of monitoring refusals and of the probe.
const (
	probeFailedMessage = "MediaMTX could not reach mtx-ui at %s, or curl is not installed where MediaMTX runs"
	noPathMessage      = "MediaMTX has no path for this channel yet; wait a minute for mtx-ui to restore it, then try again"
	unmanagedMessage   = "monitoring needs a channel that mtx-ui manages: a source or a record"
)

// monitoringBody is the body of PUT /channels/{id}/monitoring.
type monitoringBody struct {
	Enabled *bool `json:"enabled"`
}

// monitoringAudit is what the audit log records about a monitoring switch.
type monitoringAudit struct {
	Enabled bool `json:"enabled"`
}

// handleChannelMonitoring answers PUT /channels/{id}/monitoring: it turns monitoring of one channel on or off.
func (s *Server) handleChannelMonitoring(w http.ResponseWriter, r *http.Request) {
	ch, err := s.channelFromRequest(r)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	var body monitoringBody
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Enabled == nil {
		writeError(w, http.StatusBadRequest, "enabled must be true or false")
		return
	}
	if *body.Enabled {
		err = s.enableChannelMonitoring(r.Context(), ch)
	} else {
		err = s.disableChannelMonitoring(r.Context(), ch)
	}
	if err != nil {
		writeMonitorError(w, err)
		return
	}
	s.answerMonitoredChannel(w, r, ch, *body.Enabled)
}

// answerMonitoredChannel audits a monitoring change and answers the channel as it is now.
func (s *Server) answerMonitoredChannel(w http.ResponseWriter, r *http.Request, ch store.Channel, enabled bool) {
	updated, err := s.cfg.Store.ChannelByID(r.Context(), ch.ID)
	if err != nil {
		writeChannelError(w, wrapStoreError(err))
		return
	}
	view, err := s.channelView(r.Context(), updated)
	if err != nil {
		writeFailure(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "channel.monitoring", Target: ch.Path, Outcome: "ok",
		Detail: monitoringAudit{Enabled: enabled}})
	writeJSON(w, http.StatusOK, view)
}

// enableChannelMonitoring probes MediaMTX, checks that no hook is occupied, then writes the channel hooks in
// one PATCH and marks the channel. Any failure before the mark leaves MediaMTX as it was.
func (s *Server) enableChannelMonitoring(ctx context.Context, ch store.Channel) error {
	s.monitorMu.Lock()
	defer s.monitorMu.Unlock()
	if !ch.Managed {
		return monitorRefusal{status: http.StatusBadRequest, message: unmanagedMessage}
	}
	if ch.Monitored {
		return nil
	}
	mode, err := s.chooseMode(ctx)
	if err != nil {
		return err
	}
	setup, err := s.monitorSetupFor(ctx, mode)
	if err != nil {
		return err
	}
	hooks := monitor.ChannelHooks(setup, ch.Path)
	live, err := s.livePathFields(ctx, ch.Path)
	if isNotFound(err) {
		return monitorRefusal{status: http.StatusConflict, message: noPathMessage}
	}
	if err != nil {
		return err
	}
	if err := s.checkChannelHooksFree(ctx, ch.Path, live, hooks); err != nil {
		return err
	}
	pending := pendingHooks(live, hooks)
	if err := s.patchPath(ctx, ch.Path, pending); err != nil {
		return err
	}
	if err := s.cfg.Store.SetChannelMonitored(ctx, ch.ID, true); err != nil {
		_ = s.patchPath(ctx, ch.Path, clearedHooks(pending))
		return wrapStoreError(err)
	}
	return nil
}

// checkChannelHooksFree refuses when a hook key holds another command, or when the channel's extra settings do.
func (s *Server) checkChannelHooksFree(ctx context.Context, path string, live map[string]json.RawMessage, hooks map[string]string) error {
	extras, err := s.loadExtras(ctx, path)
	if err != nil {
		return err
	}
	occupied := occupiedKeys(live, hooks)
	for _, key := range sortedHookKeys(hooks) {
		if _, inExtras := extras[key]; inExtras && !slices.Contains(occupied, key) {
			occupied = append(occupied, key)
		}
	}
	if len(occupied) > 0 {
		return occupiedError(occupied)
	}
	return nil
}

// disableChannelMonitoring sets to empty only the hooks whose live value is exactly one of ours, then unmarks the channel.
func (s *Server) disableChannelMonitoring(ctx context.Context, ch store.Channel) error {
	s.monitorMu.Lock()
	defer s.monitorMu.Unlock()
	if !ch.Monitored {
		return nil
	}
	owned, err := s.ownedChannelHooks(ctx, ch.Path)
	if err != nil {
		return err
	}
	live, err := s.livePathFields(ctx, ch.Path)
	if isNotFound(err) {
		live, err = map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return err
	}
	restore := exactlyOurs(live, monitor.ChannelHookKeys(), owned)
	if err := s.patchPath(ctx, ch.Path, restore); err != nil {
		return err
	}
	return wrapStoreError(s.cfg.Store.SetChannelMonitored(ctx, ch.ID, false))
}

// chooseMode probes MediaMTX with each mode in turn and stores the first that reaches mtx-ui.
func (s *Server) chooseMode(ctx context.Context) (monitor.Mode, error) {
	key, err := s.hookKey(ctx)
	if err != nil {
		return "", err
	}
	for _, mode := range probeModes() {
		ok, err := s.probeOnce(ctx, monitor.Setup{Mode: mode, HookBase: s.cfg.HookBaseURL, Key: key})
		if err != nil {
			return "", err
		}
		if ok {
			return mode, s.storeMode(ctx, mode)
		}
	}
	return "", monitorRefusal{status: http.StatusBadGateway,
		message: probeFailureMessage(s.cfg.HookBaseURL)}
}

// ownedChannelHooks returns the channel hooks of path in each mode, or nothing when no key exists yet.
func (s *Server) ownedChannelHooks(ctx context.Context, path string) ([]map[string]string, error) {
	key, err := s.existingHookKey(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	owned := make([]map[string]string, 0, len(probeModes()))
	for _, mode := range probeModes() {
		owned = append(owned, monitor.ChannelHooks(monitor.Setup{Mode: mode, HookBase: s.cfg.HookBaseURL, Key: key}, path))
	}
	return owned, nil
}

// checkMonitoredExtras refuses extra settings that set a key monitoring uses on a monitored channel.
func checkMonitoredExtras(ch store.Channel, extras extraSettings) error {
	if !ch.Monitored {
		return nil
	}
	for _, key := range sortedKeys(extras) {
		if monitor.IsChannelHookKey(key) {
			return monitorRefusal{status: http.StatusConflict, message: key + " is used by monitoring; turn monitoring off first"}
		}
	}
	return nil
}
