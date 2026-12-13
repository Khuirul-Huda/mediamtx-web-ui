package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// fakeMTX implements MediaMTX with zero answers. The auth and admin-account
// routes never call MediaMTX; media tests script their own calls.
type fakeMTX struct{}

// Info returns no information.
func (*fakeMTX) Info(context.Context) (mtx.Info, error) { return mtx.Info{}, nil }

// Paths returns no paths.
func (*fakeMTX) Paths(context.Context) ([]mtx.Path, error) { return nil, nil }

// Path returns an empty path.
func (*fakeMTX) Path(context.Context, string) (mtx.Path, error) { return mtx.Path{}, nil }

// Recordings returns no recordings.
func (*fakeMTX) Recordings(context.Context) ([]mtx.Recording, error) { return nil, nil }

// DeleteSegment does nothing.
func (*fakeMTX) DeleteSegment(context.Context, string, time.Time) error { return nil }

// Clients returns no connections.
func (*fakeMTX) Clients(context.Context) ([]mtx.Conn, error) { return nil, nil }

// Kick does nothing.
func (*fakeMTX) Kick(context.Context, mtx.ConnKind, string) error { return nil }

// GlobalConfig returns no configuration.
func (*fakeMTX) GlobalConfig(context.Context) (json.RawMessage, error) { return nil, nil }

// PatchGlobalConfig does nothing.
func (*fakeMTX) PatchGlobalConfig(context.Context, json.RawMessage) error { return nil }

// PathDefaults returns no configuration.
func (*fakeMTX) PathDefaults(context.Context) (json.RawMessage, error) { return nil, nil }

// PatchPathDefaults does nothing.
func (*fakeMTX) PatchPathDefaults(context.Context, json.RawMessage) error { return nil }

// PathConfigs returns no path configurations.
func (*fakeMTX) PathConfigs(context.Context) ([]json.RawMessage, error) { return nil, nil }

// PathConfig returns no configuration.
func (*fakeMTX) PathConfig(context.Context, string) (json.RawMessage, error) { return nil, nil }

// AddPathConfig does nothing.
func (*fakeMTX) AddPathConfig(context.Context, string, json.RawMessage) error { return nil }

// PatchPathConfig does nothing.
func (*fakeMTX) PatchPathConfig(context.Context, string, json.RawMessage) error { return nil }

// DeletePathConfig does nothing.
func (*fakeMTX) DeletePathConfig(context.Context, string) error { return nil }

// PlaybackList returns no segments.
func (*fakeMTX) PlaybackList(context.Context, mtx.Range) ([]mtx.Segment, error) { return nil, nil }

// OpenPlayback returns no response.
func (*fakeMTX) OpenPlayback(context.Context, mtx.PlaybackRequest, http.Header) (*http.Response, error) {
	return nil, nil
}

// WHEP returns no response.
func (*fakeMTX) WHEP(context.Context, mtx.WHEPRequest) (*http.Response, error) { return nil, nil }

// Metrics returns no metrics.
func (*fakeMTX) Metrics(context.Context) ([]byte, error) { return nil, nil }
