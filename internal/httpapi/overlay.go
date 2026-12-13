package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// Timing of the wait for MediaMTX to answer again after a global config change reloads it.
const (
	apiReloadTimeout  = 10 * time.Second
	apiReloadInterval = 200 * time.Millisecond
)

// configTarget is one MediaMTX config object that mtx-ui patches: the global or the path-defaults config.
type configTarget struct {
	scope   string
	action  string
	restore string
	read    func(context.Context) (json.RawMessage, error)
	patch   func(context.Context, json.RawMessage) error
	reloads bool // a global PATCH reloads MediaMTX, so its API is unreachable for a moment
}

// overlayView is one changed setting in the API, with secrets masked.
type overlayView struct {
	Scope string `json:"scope"`
	Name  string `json:"name"`
	Key   string `json:"key"`
	Value any    `json:"value"`
	Base  any    `json:"base"`
}

// overlayList is the body of GET /server/config/overlay.
type overlayList struct {
	Items []overlayView `json:"items"`
}

// globalTarget is the global MediaMTX config.
func (s *Server) globalTarget() configTarget {
	return configTarget{
		scope:   store.OverlayGlobal,
		action:  "config.global",
		restore: "config.global.restore",
		read:    s.cfg.MTX.GlobalConfig,
		patch:   s.cfg.MTX.PatchGlobalConfig,
		reloads: true,
	}
}

// pathDefaultsTarget is the path-defaults MediaMTX config.
func (s *Server) pathDefaultsTarget() configTarget {
	return configTarget{
		scope:   store.OverlayPathDefaults,
		action:  "config.pathdefaults",
		restore: "config.pathdefaults.restore",
		read:    s.cfg.MTX.PathDefaults,
		patch:   s.cfg.MTX.PatchPathDefaults,
	}
}

// handleGlobalConfigRestore answers DELETE /server/config/global/{key}.
func (s *Server) handleGlobalConfigRestore(w http.ResponseWriter, r *http.Request) {
	s.restoreConfigKey(w, r, s.globalTarget())
}

// handlePathDefaultsRestore answers DELETE /server/config/path-defaults/{key}.
func (s *Server) handlePathDefaultsRestore(w http.ResponseWriter, r *http.Request) {
	s.restoreConfigKey(w, r, s.pathDefaultsTarget())
}

// handleOverlay answers GET /server/config/overlay with every global and path-defaults setting mtx-ui changed.
func (s *Server) handleOverlay(w http.ResponseWriter, r *http.Request) {
	items := []overlayView{}
	for _, scope := range []string{store.OverlayGlobal, store.OverlayPathDefaults} {
		entries, err := s.cfg.Store.OverlayEntries(r.Context(), scope, "")
		if err != nil {
			writeStoreError(w, err)
			return
		}
		for _, e := range entries {
			view, err := newOverlayView(e)
			if err != nil {
				writeStoreError(w, err)
				return
			}
			items = append(items, view)
		}
	}
	writeJSON(w, http.StatusOK, overlayList{Items: items})
}

// newOverlayView converts a stored entry into its API form with secrets masked.
func newOverlayView(e store.OverlayEntry) (overlayView, error) {
	value, err := maskedValue(e.Key, e.Value)
	if err != nil {
		return overlayView{}, err
	}
	base, err := maskedValue(e.Key, e.Base)
	if err != nil {
		return overlayView{}, err
	}
	return overlayView{Scope: e.Scope, Name: e.Name, Key: e.Key, Value: value, Base: base}, nil
}

// maskedValue decodes a JSON value for the API and masks it when its key is secret.
func maskedValue(key string, raw json.RawMessage) (any, error) {
	if raw == nil {
		return nil, nil
	}
	value, err := redactSecrets(raw)
	if err != nil {
		return nil, err
	}
	if masked, ok := maskSecretValue(key, value); ok {
		return masked, nil
	}
	return value, nil
}

// restoreConfigKey sets a changed key back to the value it had before mtx-ui changed it.
func (s *Server) restoreConfigKey(w http.ResponseWriter, r *http.Request, t configTarget) {
	key := r.PathValue("key")
	entry, err := s.cfg.Store.OverlayEntry(r.Context(), t.scope, "", key)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "mtx-ui has not changed this setting")
		return
	}
	if err != nil {
		writeStoreError(w, wrapStoreError(err))
		return
	}
	body, err := encodeObject(map[string]json.RawMessage{key: entry.Base})
	if err != nil {
		writeInvalidAnswer(w, err)
		return
	}
	if err := t.patch(r.Context(), body); err != nil {
		writeMTXError(w, err)
		return
	}
	if err := s.afterConfigWrite(r.Context(), t); err != nil {
		writeMTXError(w, err)
		return
	}
	if err := s.cfg.Store.DeleteOverlayEntry(r.Context(), t.scope, "", key); err != nil {
		writeStoreError(w, wrapStoreError(err))
		return
	}
	s.audit(r, auditEvent{Action: t.restore, Target: key, Outcome: "ok"})
	w.WriteHeader(http.StatusNoContent)
}

// afterConfigWrite waits for MediaMTX to answer again when the write reloaded it.
func (s *Server) afterConfigWrite(ctx context.Context, t configTarget) error {
	if !t.reloads {
		return nil
	}
	return waitForAPI(ctx, t.read)
}

// waitForAPI polls read until MediaMTX answers after a reload, for at most apiReloadTimeout.
func waitForAPI(ctx context.Context, read func(context.Context) (json.RawMessage, error)) error {
	deadline := time.Now().Add(apiReloadTimeout)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(apiReloadInterval):
		}
		_, err := read(ctx)
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("MediaMTX did not answer within %s after a reload: %w", apiReloadTimeout, err)
		}
	}
}

// recordOverlay stores each key mtx-ui just sent to MediaMTX, with the value it had before.
func (s *Server) recordOverlay(ctx context.Context, t configTarget, sent, live map[string]json.RawMessage) error {
	for _, key := range sortedKeys(sent) {
		base, ok := live[key]
		if !ok {
			base = json.RawMessage("null")
		}
		entry := store.OverlayEntry{Scope: t.scope, Key: key, Value: sent[key], Base: base}
		if err := s.cfg.Store.PutOverlay(ctx, entry); err != nil {
			return wrapStoreError(err)
		}
	}
	return nil
}
