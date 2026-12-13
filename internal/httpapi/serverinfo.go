package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/promtext"
)

const (
	metricInboundBytes  = "paths_inbound_bytes"
	metricOutboundBytes = "paths_outbound_bytes"
	metricPaths         = "paths"
	metricReaders       = "paths_readers"
)

// serverInfo is the body of GET /server/info.
type serverInfo struct {
	MediaMTX mediaMTXInfo `json:"mediamtx"`
	MTXUI    mtxuiInfo    `json:"mtxui"`
	Metrics  metricsView  `json:"metrics"`
}

// mediaMTXInfo describes the MediaMTX instance.
type mediaMTXInfo struct {
	Version string    `json:"version"`
	Started time.Time `json:"started"`
}

// mtxuiInfo describes this binary.
type mtxuiInfo struct {
	Version string `json:"version"`
}

// metricsView is the metrics summary; when unavailable only available:false is sent.
type metricsView struct {
	Available bool `json:"available"`
	*metricsDetail
}

// metricsDetail is the summary of MediaMTX's Prometheus metrics.
type metricsDetail struct {
	InboundBytes  float64 `json:"inboundBytes"`
	OutboundBytes float64 `json:"outboundBytes"`
	Paths         int     `json:"paths"`
	Readers       float64 `json:"readers"`
}

// configPatchSpec describes one partial config PATCH: its audit action and the call that applies it.
type configPatchSpec struct {
	action string
	apply  func(ctx context.Context, patch json.RawMessage) error
}

// configPatch is a validated partial config body.
type configPatch struct {
	raw  json.RawMessage
	keys []string
}

// configList is the body of GET /server/config/paths, every item with its secrets masked.
type configList struct {
	Items []any `json:"items"`
}

// handleServerInfo answers GET /server/info with MediaMTX's version and a metrics summary.
func (s *Server) handleServerInfo(w http.ResponseWriter, r *http.Request) {
	info, err := s.cfg.MTX.Info(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, serverInfo{
		MediaMTX: mediaMTXInfo{Version: info.Version, Started: info.Started.UTC()},
		MTXUI:    mtxuiInfo{Version: s.cfg.Version},
		Metrics:  s.metricsSummary(r.Context()),
	})
}

// handleGlobalConfig answers GET /server/config/global with every secret masked.
func (s *Server) handleGlobalConfig(w http.ResponseWriter, r *http.Request) {
	raw, err := s.cfg.MTX.GlobalConfig(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeRedactedJSON(w, raw)
}

// handleGlobalConfigPatch answers PATCH /server/config/global.
func (s *Server) handleGlobalConfigPatch(w http.ResponseWriter, r *http.Request) {
	spec := configPatchSpec{action: "config.global", apply: s.cfg.MTX.PatchGlobalConfig}
	s.applyConfigPatch(w, r, spec)
}

// handlePathDefaults answers GET /server/config/path-defaults with every secret masked.
func (s *Server) handlePathDefaults(w http.ResponseWriter, r *http.Request) {
	raw, err := s.cfg.MTX.PathDefaults(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeRedactedJSON(w, raw)
}

// handlePathDefaultsPatch answers PATCH /server/config/path-defaults.
func (s *Server) handlePathDefaultsPatch(w http.ResponseWriter, r *http.Request) {
	spec := configPatchSpec{action: "config.pathdefaults", apply: s.cfg.MTX.PatchPathDefaults}
	s.applyConfigPatch(w, r, spec)
}

// handlePathConfigs answers GET /server/config/paths with every path config, secrets masked.
func (s *Server) handlePathConfigs(w http.ResponseWriter, r *http.Request) {
	raws, err := s.cfg.MTX.PathConfigs(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	items := make([]any, 0, len(raws))
	for _, raw := range raws {
		item, err := redactSecrets(raw)
		if err != nil {
			writeInvalidAnswer(w, err)
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, configList{Items: items})
}

// writeRedactedJSON answers a MediaMTX JSON value with every secret masked.
func writeRedactedJSON(w http.ResponseWriter, raw json.RawMessage) {
	body, err := redactSecrets(raw)
	if err != nil {
		writeInvalidAnswer(w, err)
		return
	}
	writeJSON(w, http.StatusOK, body)
}

// writeInvalidAnswer reports a MediaMTX answer that is not valid JSON.
func writeInvalidAnswer(w http.ResponseWriter, err error) {
	logf("config from MediaMTX: %v", err)
	writeError(w, http.StatusBadGateway, "MediaMTX answered with invalid JSON")
}

// applyConfigPatch validates a partial config body, forwards it and audits the key names.
func (s *Server) applyConfigPatch(w http.ResponseWriter, r *http.Request, spec configPatchSpec) {
	patch, err := readConfigPatch(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := checkPatchKeys(patch.keys); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := spec.apply(r.Context(), patch.raw); err != nil {
		writeMTXError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: spec.action, Outcome: "ok", Detail: patch.keys})
	w.WriteHeader(http.StatusNoContent)
}

// metricsSummary reads MediaMTX's metrics; a failure leaves the summary unavailable.
func (s *Server) metricsSummary(ctx context.Context) metricsView {
	body, err := s.cfg.MTX.Metrics(ctx)
	if err != nil {
		logf("MediaMTX metrics unavailable: %v", err)
		return metricsView{}
	}
	samples, err := promtext.Parse(bytes.NewReader(body))
	if err != nil {
		logf("MediaMTX metrics unreadable: %v", err)
		return metricsView{}
	}
	return metricsView{Available: true, metricsDetail: &metricsDetail{
		InboundBytes:  promtext.Sum(samples, metricInboundBytes),
		OutboundBytes: promtext.Sum(samples, metricOutboundBytes),
		Paths:         len(promtext.Filter(samples, metricPaths)),
		Readers:       promtext.Sum(samples, metricReaders),
	}}
}

// readConfigPatch reads a size-limited body that must be a JSON object and lists its keys sorted.
func readConfigPatch(w http.ResponseWriter, r *http.Request) (configPatch, error) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBody))
	if err != nil {
		return configPatch{}, errors.New("request body is too large or unreadable")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return configPatch{}, errors.New("body must be a JSON object")
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return configPatch{raw: body, keys: keys}, nil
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
