package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/promtext"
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

// handlePathDefaults answers GET /server/config/path-defaults with every secret masked.
func (s *Server) handlePathDefaults(w http.ResponseWriter, r *http.Request) {
	raw, err := s.cfg.MTX.PathDefaults(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeRedactedJSON(w, raw)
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
