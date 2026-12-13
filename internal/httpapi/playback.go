package httpapi

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

const (
	maxPlaybackSeconds    = 24 * 60 * 60
	defaultPlaybackFormat = "fmp4"
	downloadStampLayout   = "20060102T150405Z"
	downloadExtension     = ".mp4"
)

// relayedPlaybackHeaders are the MediaMTX answer headers that a playback client needs.
var relayedPlaybackHeaders = []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"}

// playbackParams is a validated playback request.
type playbackParams struct {
	req      mtx.PlaybackRequest
	download bool
}

// handlePlayback answers GET /playback by relaying one recorded span from the MediaMTX playback server.
func (s *Server) handlePlayback(w http.ResponseWriter, r *http.Request) {
	params, err := parsePlaybackParams(r.URL.Query())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := s.cfg.MTX.OpenPlayback(r.Context(), params.req, r.Header)
	if err != nil {
		writeMTXError(w, err)
		return
	}
	defer resp.Body.Close()
	relayPlayback(w, resp, params)
}

// parsePlaybackParams checks the query of a playback request.
func parsePlaybackParams(query url.Values) (playbackParams, error) {
	path := query.Get("path")
	if path == "" {
		return playbackParams{}, errors.New("path is required")
	}
	start, err := parseRFC3339Param(query, "start")
	if err != nil {
		return playbackParams{}, err
	}
	duration, err := parsePlaybackDuration(query.Get("duration"))
	if err != nil {
		return playbackParams{}, err
	}
	format, err := parsePlaybackFormat(query.Get("format"))
	if err != nil {
		return playbackParams{}, err
	}
	req := mtx.PlaybackRequest{Path: path, Start: start, Duration: duration, Format: format}
	return playbackParams{req: req, download: query.Get("download") == "1"}, nil
}

// parsePlaybackDuration reads a duration in seconds that is above 0 and at most one day.
func parsePlaybackDuration(value string) (time.Duration, error) {
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || !(seconds > 0 && seconds <= maxPlaybackSeconds) {
		return 0, fmt.Errorf("duration must be a number of seconds above 0 and at most %d", maxPlaybackSeconds)
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

// parsePlaybackFormat returns the requested container format, fmp4 by default.
func parsePlaybackFormat(value string) (string, error) {
	switch value {
	case "":
		return defaultPlaybackFormat, nil
	case "fmp4", "mp4":
		return value, nil
	default:
		return "", errors.New("format must be fmp4 or mp4")
	}
}

// relayPlayback copies the MediaMTX status, headers and body to w.
func relayPlayback(w http.ResponseWriter, resp *http.Response, params playbackParams) {
	for _, name := range relayedPlaybackHeaders {
		if value := resp.Header.Get(name); value != "" {
			w.Header().Set(name, value)
		}
	}
	if params.download {
		w.Header().Set("Content-Disposition", downloadDisposition(params.req))
	}
	w.WriteHeader(resp.StatusCode)
	// A viewer that closes the stream mid-way is normal, so the copy error is not reported.
	_, _ = io.Copy(w, resp.Body)
}

// downloadDisposition names the file after the path and start, as an attachment.
func downloadDisposition(req mtx.PlaybackRequest) string {
	name := sanitizeFileName(req.Path) + "_" + req.Start.UTC().Format(downloadStampLayout)
	return fmt.Sprintf(`attachment; filename="%s%s"`, name, downloadExtension)
}

// sanitizeFileName replaces every character outside [A-Za-z0-9._-] with an underscore.
func sanitizeFileName(path string) string {
	return strings.Map(func(r rune) rune {
		if isFileNameRune(r) {
			return r
		}
		return '_'
	}, path)
}

// isFileNameRune reports whether r may appear unchanged in a download file name.
func isFileNameRune(r rune) bool {
	switch {
	case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		return true
	default:
		return r == '.' || r == '_' || r == '-'
	}
}
