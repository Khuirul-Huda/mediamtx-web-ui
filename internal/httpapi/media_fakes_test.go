package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
)

// mediaFakeMTX is a hand-written MediaMTX. Methods a test does not set up
// panic through the nil embedded interface, which flags the missing setup.
type mediaFakeMTX struct {
	MediaMTX

	paths    []mtx.Path
	pathsErr error
	pathErr  error

	recordings    []mtx.Recording
	recordingsErr error

	segments    []mtx.Segment
	playbackErr error
	lastRange   mtx.Range
	deleteErr   error
	deleted     []string

	clients    []mtx.Conn
	clientsErr error
	kickErr    error
	kicked     []string

	info       mtx.Info
	infoErr    error
	metrics    []byte
	metricsErr error

	global         json.RawMessage
	globalErr      error
	globalPatches  []json.RawMessage
	defaults       json.RawMessage
	defaultPatches []json.RawMessage
	configList     []json.RawMessage

	// configs holds the path configs MediaMTX currently has, keyed by name.
	configs map[string]json.RawMessage
	// configCalls records config writes as "add:<name>", "patch:<name>" or "delete:<name>".
	configCalls []string
	// configPatchBodies records the body of every path config PATCH, in order.
	configPatchBodies []string

	playbackResp   *http.Response
	playbackReq    mtx.PlaybackRequest
	playbackHeader http.Header

	whepResp *http.Response
	whepErr  error
	whepReq  mtx.WHEPRequest
	whepBody []byte
}

// Paths answers the configured paths or pathsErr.
func (f *mediaFakeMTX) Paths(context.Context) ([]mtx.Path, error) {
	return f.paths, f.pathsErr
}

// Path answers pathErr, or the path with the given name, or mtx.ErrNotFound.
func (f *mediaFakeMTX) Path(_ context.Context, name string) (mtx.Path, error) {
	if f.pathErr != nil {
		return mtx.Path{}, f.pathErr
	}
	for _, p := range f.paths {
		if p.Name == name {
			return p, nil
		}
	}
	return mtx.Path{}, mtx.ErrNotFound
}

// Recordings answers the configured recordings.
func (f *mediaFakeMTX) Recordings(context.Context) ([]mtx.Recording, error) {
	return f.recordings, f.recordingsErr
}

// PlaybackList records the range and answers the configured segments.
func (f *mediaFakeMTX) PlaybackList(_ context.Context, r mtx.Range) ([]mtx.Segment, error) {
	f.lastRange = r
	return f.segments, f.playbackErr
}

// DeleteSegment records "name@start" unless deleteErr is set.
func (f *mediaFakeMTX) DeleteSegment(_ context.Context, name string, start time.Time) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deleted = append(f.deleted, name+"@"+start.UTC().Format(time.RFC3339))
	return nil
}

// Clients answers the configured connections.
func (f *mediaFakeMTX) Clients(context.Context) ([]mtx.Conn, error) {
	return f.clients, f.clientsErr
}

// Kick records "kind/id" unless kickErr is set.
func (f *mediaFakeMTX) Kick(_ context.Context, kind mtx.ConnKind, id string) error {
	if f.kickErr != nil {
		return f.kickErr
	}
	f.kicked = append(f.kicked, string(kind)+"/"+id)
	return nil
}

// Info answers the configured info.
func (f *mediaFakeMTX) Info(context.Context) (mtx.Info, error) {
	return f.info, f.infoErr
}

// Metrics answers the configured exposition body.
func (f *mediaFakeMTX) Metrics(context.Context) ([]byte, error) {
	return f.metrics, f.metricsErr
}

// GlobalConfig answers the configured global config.
func (f *mediaFakeMTX) GlobalConfig(context.Context) (json.RawMessage, error) {
	return f.global, f.globalErr
}

// PatchGlobalConfig records the patch and merges its keys into the global config.
func (f *mediaFakeMTX) PatchGlobalConfig(_ context.Context, patch json.RawMessage) error {
	f.globalPatches = append(f.globalPatches, patch)
	f.global = mergeJSONObject(f.global, patch)
	return nil
}

// PathDefaults answers the configured path defaults.
func (f *mediaFakeMTX) PathDefaults(context.Context) (json.RawMessage, error) {
	return f.defaults, nil
}

// PatchPathDefaults records the patch and merges its keys into the path defaults.
func (f *mediaFakeMTX) PatchPathDefaults(_ context.Context, patch json.RawMessage) error {
	f.defaultPatches = append(f.defaultPatches, patch)
	f.defaults = mergeJSONObject(f.defaults, patch)
	return nil
}

// PathConfigs answers the configured path configs.
func (f *mediaFakeMTX) PathConfigs(context.Context) ([]json.RawMessage, error) {
	return f.configList, nil
}

// PathConfig answers the stored config of name, or mtx.ErrNotFound.
func (f *mediaFakeMTX) PathConfig(_ context.Context, name string) (json.RawMessage, error) {
	conf, ok := f.configs[name]
	if !ok {
		return nil, mtx.ErrNotFound
	}
	return conf, nil
}

// AddPathConfig stores conf; it answers 400 path already exists when name is present.
func (f *mediaFakeMTX) AddPathConfig(_ context.Context, name string, conf json.RawMessage) error {
	if _, ok := f.configs[name]; ok {
		return mtx.APIError{Status: http.StatusBadRequest, Message: "path already exists"}
	}
	f.store(name, conf)
	f.configCalls = append(f.configCalls, "add:"+name)
	return nil
}

// PatchPathConfig merges the keys of patch into the config of name, which must exist.
func (f *mediaFakeMTX) PatchPathConfig(_ context.Context, name string, patch json.RawMessage) error {
	if _, ok := f.configs[name]; !ok {
		return mtx.ErrNotFound
	}
	f.store(name, mergeJSONObject(f.configs[name], patch))
	f.configCalls = append(f.configCalls, "patch:"+name)
	f.configPatchBodies = append(f.configPatchBodies, string(patch))
	return nil
}

// DeletePathConfig removes the config of name, or answers mtx.ErrNotFound.
func (f *mediaFakeMTX) DeletePathConfig(_ context.Context, name string) error {
	if _, ok := f.configs[name]; !ok {
		return mtx.ErrNotFound
	}
	delete(f.configs, name)
	f.configCalls = append(f.configCalls, "delete:"+name)
	return nil
}

// OpenPlayback records the request and header and answers playbackResp or playbackErr.
func (f *mediaFakeMTX) OpenPlayback(_ context.Context, req mtx.PlaybackRequest, header http.Header) (*http.Response, error) {
	f.playbackReq = req
	f.playbackHeader = header
	if f.playbackErr != nil {
		return nil, f.playbackErr
	}
	return f.playbackResp, nil
}

// WHEP records the request, reads its body and answers whepResp or whepErr.
func (f *mediaFakeMTX) WHEP(_ context.Context, req mtx.WHEPRequest) (*http.Response, error) {
	f.whepReq = req
	if req.Body != nil {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		f.whepBody = body
	}
	if f.whepErr != nil {
		return nil, f.whepErr
	}
	return f.whepResp, nil
}

// store keeps conf as the config of name.
func (f *mediaFakeMTX) store(name string, conf json.RawMessage) {
	if f.configs == nil {
		f.configs = make(map[string]json.RawMessage)
	}
	f.configs[name] = conf
}

// mergeJSONObject returns base with the keys of patch set, as MediaMTX merges a PATCH into a config.
func mergeJSONObject(base, patch json.RawMessage) json.RawMessage {
	merged := map[string]json.RawMessage{}
	_ = json.Unmarshal(base, &merged)
	fields := map[string]json.RawMessage{}
	_ = json.Unmarshal(patch, &fields)
	for key, value := range fields {
		merged[key] = value
	}
	out, _ := json.Marshal(merged)
	return out
}
