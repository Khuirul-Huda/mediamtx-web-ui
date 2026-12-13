package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// errNoHookMode reports monitoring that is on without the mode its hooks were built with.
var errNoHookMode = errors.New("monitoring is on but no hook mode is stored; turn monitoring off and on again")

// monitorRefusal is a monitoring request that mtx-ui refuses. The message is safe to show.
type monitorRefusal struct {
	status  int
	message string
}

// Error returns the message.
func (e monitorRefusal) Error() string { return e.message }

// writeMonitorError answers a refused monitoring request with its status, and any other failure as 500.
func writeMonitorError(w http.ResponseWriter, err error) {
	var refusal monitorRefusal
	if errors.As(err, &refusal) {
		writeError(w, refusal.status, refusal.message)
		return
	}
	writeFailure(w, err)
}

// monitorSetupFor returns the setup of mode, creating the hook key on first use.
func (s *Server) monitorSetupFor(ctx context.Context, mode monitor.Mode) (monitor.Setup, error) {
	key, err := s.hookKey(ctx)
	if err != nil {
		return monitor.Setup{}, err
	}
	return monitor.Setup{Mode: mode, HookBase: s.cfg.HookBaseURL, Key: key}, nil
}

// storedMode returns the hook mode the probe chose, or store.ErrNotFound before any probe succeeded.
func (s *Server) storedMode(ctx context.Context) (monitor.Mode, error) {
	raw, err := s.cfg.Store.Setting(ctx, settingMonitorMode)
	if err != nil {
		return "", wrapStoreError(err)
	}
	return monitor.Mode(raw), nil
}

// storeMode records the mode that the probe found working.
func (s *Server) storeMode(ctx context.Context, mode monitor.Mode) error {
	if err := s.cfg.Store.PutSetting(ctx, settingMonitorMode, []byte(mode)); err != nil {
		return wrapStoreError(err)
	}
	return nil
}

// channelHookCommands returns the channel hook commands for path in the stored mode.
func (s *Server) channelHookCommands(ctx context.Context, path string) (map[string]string, error) {
	mode, err := s.storedMode(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, errNoHookMode
	}
	if err != nil {
		return nil, err
	}
	setup, err := s.monitorSetupFor(ctx, mode)
	if err != nil {
		return nil, err
	}
	return monitor.ChannelHooks(setup, path), nil
}

// livePathFields returns the MediaMTX config of path as raw fields; mtx.ErrNotFound when it is missing.
func (s *Server) livePathFields(ctx context.Context, path string) (map[string]json.RawMessage, error) {
	raw, err := s.cfg.MTX.PathConfig(ctx, path)
	if err != nil {
		return nil, err
	}
	return decodeObject(raw)
}

// globalFields returns the global MediaMTX config as raw fields.
func (s *Server) globalFields(ctx context.Context) (map[string]json.RawMessage, error) {
	raw, err := s.cfg.MTX.GlobalConfig(ctx)
	if err != nil {
		return nil, err
	}
	return decodeObject(raw)
}

// liveText returns a config value as text: "" when it is missing or empty, and the raw form when it is not a string.
func liveText(raw json.RawMessage) string {
	if raw == nil {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return string(raw)
	}
	return text
}

// occupiedKeys returns, in order, the hook keys whose live value is neither empty nor our own command.
func occupiedKeys(live map[string]json.RawMessage, hooks map[string]string) []string {
	var occupied []string
	for _, key := range sortedHookKeys(hooks) {
		value := liveText(live[key])
		if value != "" && value != hooks[key] {
			occupied = append(occupied, key)
		}
	}
	return occupied
}

// occupiedError refuses monitoring that would replace a command mtx-ui does not own.
func occupiedError(keys []string) error {
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+" already runs another command; mtx-ui will not replace it")
	}
	return monitorRefusal{status: http.StatusConflict, message: strings.Join(lines, "; ")}
}

// pendingHooks returns the hook keys that are empty now, with their commands, which are the only keys to write.
func pendingHooks(live map[string]json.RawMessage, hooks map[string]string) map[string]json.RawMessage {
	pending := make(map[string]json.RawMessage)
	for key, command := range hooks {
		if liveText(live[key]) == "" {
			pending[key] = encodeScalar(command)
		}
	}
	return pending
}

// clearedHooks returns the same keys with empty values, which is how MediaMTX is told to drop them.
func clearedHooks(keys map[string]json.RawMessage) map[string]json.RawMessage {
	cleared := make(map[string]json.RawMessage, len(keys))
	for key := range keys {
		cleared[key] = encodeScalar("")
	}
	return cleared
}

// sortedHookKeys returns the keys of hooks in order.
func sortedHookKeys(hooks map[string]string) []string {
	return slices.Sorted(maps.Keys(hooks))
}

// ownedBy reports whether value is exactly one of the commands of key in any of the owned sets.
func ownedBy(key, value string, owned []map[string]string) bool {
	if value == "" {
		return false
	}
	for _, hooks := range owned {
		if hooks[key] == value {
			return true
		}
	}
	return false
}

// exactlyOurs returns the keys of candidates whose live value is exactly one of our commands, set to empty.
func exactlyOurs(live map[string]json.RawMessage, candidates []string, owned []map[string]string) map[string]json.RawMessage {
	restore := make(map[string]json.RawMessage)
	for _, key := range candidates {
		if ownedBy(key, liveText(live[key]), owned) {
			restore[key] = encodeScalar("")
		}
	}
	return restore
}

// patchPath writes the fields to a path config, when there are any.
func (s *Server) patchPath(ctx context.Context, path string, fields map[string]json.RawMessage) error {
	if len(fields) == 0 {
		return nil
	}
	body, err := encodeObject(fields)
	if err != nil {
		return err
	}
	return s.cfg.MTX.PatchPathConfig(ctx, path, body)
}

// patchGlobal writes the fields to the global config, when there are any, and waits for MediaMTX to reload.
func (s *Server) patchGlobal(ctx context.Context, fields map[string]json.RawMessage) error {
	if len(fields) == 0 {
		return nil
	}
	body, err := encodeObject(fields)
	if err != nil {
		return err
	}
	t := s.globalTarget()
	if err := t.patch(ctx, body); err != nil {
		return err
	}
	return s.afterConfigWrite(ctx, t)
}

// isNotFound reports whether err says the MediaMTX object is missing.
func isNotFound(err error) bool {
	return errors.Is(err, mtx.ErrNotFound)
}
