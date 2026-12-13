package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// handleGlobalConfigPatch answers PATCH /server/config/global.
func (s *Server) handleGlobalConfigPatch(w http.ResponseWriter, r *http.Request) {
	s.applyConfigPatch(w, r, s.globalTarget())
}

// handlePathDefaultsPatch answers PATCH /server/config/path-defaults.
func (s *Server) handlePathDefaultsPatch(w http.ResponseWriter, r *http.Request) {
	s.applyConfigPatch(w, r, s.pathDefaultsTarget())
}

// applyConfigPatch forwards a partial config body, records the keys it changed in the overlay and audits their names.
func (s *Server) applyConfigPatch(w http.ResponseWriter, r *http.Request, t configTarget) {
	fields, err := readConfigPatch(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sent := dropMaskedEchoes(fields)
	if err := checkPatchKeys(sortedKeys(sent)); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(sent) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.sendConfigPatch(w, r, configWrite{target: t, sent: sent})
}

// configWrite is one partial config PATCH: the config object and the keys to send.
type configWrite struct {
	target configTarget
	sent   map[string]json.RawMessage
}

// sendConfigPatch reads the live values, sends the patch, records the overlay and waits out a reload.
func (s *Server) sendConfigPatch(w http.ResponseWriter, r *http.Request, write configWrite) {
	t, sent := write.target, write.sent
	live, err := t.read(r.Context())
	if err != nil {
		writeMTXError(w, err)
		return
	}
	liveFields, err := decodeObject(live)
	if err != nil {
		writeInvalidAnswer(w, err)
		return
	}
	body, err := encodeObject(sent)
	if err != nil {
		writeInvalidAnswer(w, err)
		return
	}
	if err := t.patch(r.Context(), body); err != nil {
		writeMTXError(w, err)
		return
	}
	if err := s.recordOverlay(r.Context(), t, sent, liveFields); err != nil {
		writeFailure(w, err)
		return
	}
	if err := s.afterConfigWrite(r.Context(), t); err != nil {
		writeMTXError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: t.action, Outcome: "ok", Detail: sortedKeys(sent)})
	w.WriteHeader(http.StatusNoContent)
}

// readConfigPatch reads a size-limited body that must be a JSON object of config keys.
func readConfigPatch(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, error) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBody))
	if err != nil {
		return nil, errors.New("request body is too large or unreadable")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return nil, errors.New("body must be a JSON object")
	}
	return fields, nil
}

// dropMaskedEchoes removes keys whose value is the masked form that GET answered. Sending it back would
// overwrite the real secret with the mask, so such a key is neither sent nor recorded.
func dropMaskedEchoes(fields map[string]json.RawMessage) map[string]json.RawMessage {
	kept := make(map[string]json.RawMessage, len(fields))
	for key, value := range fields {
		if string(value) != `"`+redactedPassword+`"` {
			kept[key] = value
		}
	}
	return kept
}

// checkPatchKeys refuses the first key that only mediamtx.yml may change.
func checkPatchKeys(keys []string) error {
	for _, key := range keys {
		if isYAMLOnlyKey(key) {
			return fmt.Errorf("%s can only be changed in mediamtx.yml", key)
		}
	}
	return nil
}

// isYAMLOnlyKey reports whether a config key controls authentication, the API or the path list.
func isYAMLOnlyKey(key string) bool {
	return strings.HasPrefix(key, "auth") || strings.HasPrefix(key, "api") || key == "pathDefaults" || key == "paths"
}
