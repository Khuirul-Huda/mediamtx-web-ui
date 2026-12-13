package httpapi

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// serverMonitoringView is the body of GET and PUT /server/monitoring.
type serverMonitoringView struct {
	Connections bool   `json:"connections"`
	Mode        string `json:"mode"`
}

// connectionsBody is the body of PUT /server/monitoring.
type connectionsBody struct {
	Connections *bool `json:"connections"`
}

// handleServerMonitoring answers GET /server/monitoring with the connections switch and the hook mode.
func (s *Server) handleServerMonitoring(w http.ResponseWriter, r *http.Request) {
	view, err := s.serverMonitoringState(r)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// serverMonitoringState reads the connections switch and the stored hook mode.
func (s *Server) serverMonitoringState(r *http.Request) (serverMonitoringView, error) {
	on, err := s.connectionsOn(r.Context(), "")
	if err != nil {
		return serverMonitoringView{}, err
	}
	mode, err := s.storedMode(r.Context())
	if err != nil && !isStoreNotFound(err) {
		return serverMonitoringView{}, err
	}
	return serverMonitoringView{Connections: on, Mode: string(mode)}, nil
}

// handleServerMonitoringPut answers PUT /server/monitoring: it turns the server-wide connection events on or off.
func (s *Server) handleServerMonitoringPut(w http.ResponseWriter, r *http.Request) {
	var body connectionsBody
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Connections == nil {
		writeError(w, http.StatusBadRequest, "connections must be true or false")
		return
	}
	var err error
	if *body.Connections {
		err = s.enableConnections(r.Context())
	} else {
		err = s.disableConnections(r.Context())
	}
	if err != nil {
		writeMonitorError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "server.monitoring", Target: "connections", Outcome: "ok",
		Detail: connectionsBody{Connections: body.Connections}})
	s.handleServerMonitoring(w, r)
}

// enableConnections probes, checks the two global keys, writes the connection hooks and stores the switch.
func (s *Server) enableConnections(ctx context.Context) error {
	s.monitorMu.Lock()
	defer s.monitorMu.Unlock()
	mode, err := s.chooseMode(ctx)
	if err != nil {
		return err
	}
	setup, err := s.monitorSetupFor(ctx, mode)
	if err != nil {
		return err
	}
	hooks := monitor.ConnectionHooks(setup)
	live, err := s.globalFields(ctx)
	if err != nil {
		return err
	}
	if occupied := occupiedKeys(live, hooks); len(occupied) > 0 {
		return occupiedError(occupied)
	}
	pending := pendingHooks(live, hooks)
	if err := s.patchGlobal(ctx, pending); err != nil {
		return err
	}
	if err := s.storeConnections(ctx, true); err != nil {
		_ = s.patchGlobal(ctx, clearedHooks(pending))
		return err
	}
	return nil
}

// disableConnections sets to empty only the global hooks that are exactly ours, then stores the switch as off.
func (s *Server) disableConnections(ctx context.Context) error {
	s.monitorMu.Lock()
	defer s.monitorMu.Unlock()
	owned, err := s.ownedConnectionHooks(ctx)
	if err != nil {
		return err
	}
	live, err := s.globalFields(ctx)
	if err != nil {
		return err
	}
	if err := s.patchGlobal(ctx, exactlyOurs(live, monitor.ConnectionHookKeys(), owned)); err != nil {
		return err
	}
	return s.storeConnections(ctx, false)
}

// ownedConnectionHooks returns the connection hooks in each mode, or nothing when no key exists yet.
func (s *Server) ownedConnectionHooks(ctx context.Context) ([]map[string]string, error) {
	key, err := s.existingHookKey(ctx)
	if isStoreNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	owned := make([]map[string]string, 0, len(probeModes()))
	for _, mode := range probeModes() {
		owned = append(owned, monitor.ConnectionHooks(monitor.Setup{Mode: mode, HookBase: s.cfg.HookBaseURL, Key: key}))
	}
	return owned, nil
}

// storeConnections records the connections switch.
func (s *Server) storeConnections(ctx context.Context, on bool) error {
	value, err := json.Marshal(on)
	if err != nil {
		return err
	}
	return wrapStoreError(s.cfg.Store.PutSetting(ctx, settingConnections, value))
}
