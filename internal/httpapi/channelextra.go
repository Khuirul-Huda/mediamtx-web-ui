package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

const (
	keySource        = "source"
	keyRecord        = "record"
	runOnPrefix      = "runOn"
	keyRecordPath    = "recordPath"
	kindNull         = "null"
	messageRunOnRole = "only an admin can set runOn commands or recordPath, which run programs or write files on the server"
)

// extraSettings are the MediaMTX path settings a managed channel holds beyond source and record, by key.
type extraSettings map[string]json.RawMessage

// extraCheck is what a channel write must satisfy before MediaMTX is touched.
type extraCheck struct {
	channel  store.Channel
	stored   extraSettings
	next     extraSettings
	defaults map[string]json.RawMessage
}

// invalidSettingError is a request the client must fix; the message is safe to show.
type invalidSettingError struct{ message string }

// Error returns the message.
func (e invalidSettingError) Error() string { return e.message }

// errRunOnNeedsAdmin refuses a new or changed runOn command or recordPath from a role below admin.
var errRunOnNeedsAdmin = errors.New(messageRunOnRole)

// checkExtras validates the extras of a channel write: managed only, known keys, matching types and
// an admin for any new or changed setting that acts on the server itself.
func checkExtras(r *http.Request, c extraCheck) error {
	if len(c.next) == 0 {
		return nil
	}
	if !c.channel.Managed {
		return invalidSettingError{"extra MediaMTX settings need a managed channel (a source or record)"}
	}
	if err := validateExtras(c.defaults, c.next); err != nil {
		return err
	}
	if !changesAdminSetting(c.stored, c.next) {
		return nil
	}
	if p, ok := principalFrom(r.Context()); ok && auth.Allows(p.Role, store.RoleAdmin) {
		return nil
	}
	return errRunOnNeedsAdmin
}

// validateExtras checks that each key is a path setting with the type of its path-defaults value.
func validateExtras(defaults map[string]json.RawMessage, extras extraSettings) error {
	for _, key := range sortedKeys(extras) {
		if err := validateExtra(defaults, key, extras[key]); err != nil {
			return err
		}
	}
	return nil
}

// validateExtra checks one key. Name, source and record have their own channel fields, so they are not extras.
func validateExtra(defaults map[string]json.RawMessage, key string, value json.RawMessage) error {
	def, known := defaults[key]
	if !known || key == "name" || key == keySource || key == keyRecord {
		return invalidSettingError{fmt.Sprintf("unknown MediaMTX path setting %q", key)}
	}
	want := jsonKind(def)
	if want == kindNull || want == jsonKind(value) {
		return nil
	}
	return invalidSettingError{fmt.Sprintf("MediaMTX setting %q must be %s", key, describeKind(want))}
}

// jsonKind names the JSON type of a raw value: null, string, number, boolean, array or object.
func jsonKind(raw json.RawMessage) string {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return kindNull
	}
	switch value.(type) {
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return kindNull
	}
}

// describeKind phrases a JSON type for an error message.
func describeKind(kind string) string {
	switch kind {
	case "string":
		return "text"
	case "number":
		return "a number"
	case "boolean":
		return "true or false"
	case "array":
		return "a list"
	default:
		return "an object"
	}
}

// changesAdminSetting reports whether any admin-only setting is new or differs from its stored value.
func changesAdminSetting(stored, next extraSettings) bool {
	for key, value := range next {
		if isAdminOnlySetting(key) && !sameJSON(stored[key], value) {
			return true
		}
	}
	return false
}

// isAdminOnlySetting reports whether a path setting runs programs (runOn…) or picks where files are written.
func isAdminOnlySetting(key string) bool {
	return strings.HasPrefix(key, runOnPrefix) || key == keyRecordPath
}

// loadExtras returns the extra settings stored for a channel path.
func (s *Server) loadExtras(ctx context.Context, path string) (extraSettings, error) {
	entries, err := s.cfg.Store.OverlayEntries(ctx, store.OverlayPath, path)
	if err != nil {
		return nil, wrapStoreError(err)
	}
	extras := make(extraSettings, len(entries))
	for _, e := range entries {
		extras[e.Key] = e.Value
	}
	return extras, nil
}

// saveExtras replaces the extra settings stored for a channel path with extras.
func (s *Server) saveExtras(ctx context.Context, path string, extras extraSettings) error {
	if err := s.cfg.Store.DeleteOverlayPath(ctx, path); err != nil {
		return wrapStoreError(err)
	}
	for _, key := range sortedKeys(extras) {
		entry := store.OverlayEntry{Scope: store.OverlayPath, Name: path, Key: key, Value: extras[key]}
		if err := s.cfg.Store.PutOverlay(ctx, entry); err != nil {
			return wrapStoreError(err)
		}
	}
	return nil
}

// extraView returns extras as the API shows them, with secrets masked.
func extraView(extras extraSettings) (map[string]any, error) {
	view := make(map[string]any, len(extras))
	for key, raw := range extras {
		value, err := maskedValue(key, raw)
		if err != nil {
			return nil, err
		}
		view[key] = value
	}
	return view, nil
}

// sortedKeys returns the keys of a settings map in order.
func sortedKeys(extras map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(extras))
	for key := range extras {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// restoredDefaults returns the settings to send for a channel update: next, plus the path-default value of
// every key the channel held before and no longer holds, so that MediaMTX drops the old value.
func restoredDefaults(stored, next extraSettings, defaults map[string]json.RawMessage) extraSettings {
	out := make(extraSettings, len(next))
	for key, value := range next {
		out[key] = value
	}
	for key := range stored {
		if _, kept := next[key]; kept {
			continue
		}
		if def, ok := defaults[key]; ok {
			out[key] = def
		}
	}
	return out
}
