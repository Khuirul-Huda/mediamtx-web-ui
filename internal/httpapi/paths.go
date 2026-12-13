package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// errNoSuchPath reports a path that neither MediaMTX nor a channel knows.
var errNoSuchPath = errors.New("no such path")

// pathView is one path in the API, with the channel that owns it.
type pathView struct {
	Name          string          `json:"name"`
	ConfName      string          `json:"confName"`
	Source        *mtx.PathSource `json:"source"`
	Available     bool            `json:"available"`
	Online        bool            `json:"online"`
	OnlineTime    *time.Time      `json:"onlineTime"`
	Recording     bool            `json:"recording"`
	Tracks        []mtx.PathTrack `json:"tracks"`
	ReaderCount   int             `json:"readerCount"`
	InboundBytes  uint64          `json:"inboundBytes"`
	OutboundBytes uint64          `json:"outboundBytes"`
	Channel       *channelView    `json:"channel"`
}

// pathList is the body of GET /paths.
type pathList struct {
	Items []pathView `json:"items"`
}

// handlePaths answers GET /paths with every MediaMTX path and every offline channel.
func (s *Server) handlePaths(w http.ResponseWriter, r *http.Request) {
	views, err := s.pathViews(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pathList{Items: views})
}

// handlePath answers GET /paths/{name} with one path, or an offline view of a channel's path.
func (s *Server) handlePath(w http.ResponseWriter, r *http.Request) {
	view, err := s.pathByName(r.Context(), r.PathValue("name"))
	if errors.Is(err, errNoSuchPath) {
		writeError(w, http.StatusNotFound, "path not found")
		return
	}
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// pathViews merges MediaMTX's paths with the channels, sorted by name.
func (s *Server) pathViews(ctx context.Context) ([]pathView, error) {
	paths, err := s.cfg.MTX.Paths(ctx)
	if err != nil {
		return nil, err
	}
	channels, err := s.channelsByPath(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]pathView, 0, len(paths)+len(channels))
	known := make(map[string]bool, len(paths))
	for _, p := range paths {
		known[p.Name] = true
		views = append(views, newPathView(p, channels[p.Name]))
	}
	for path, ch := range channels {
		if !known[path] {
			views = append(views, offlinePathView(path, ch))
		}
	}
	slices.SortFunc(views, comparePathNames)
	return views, nil
}

// pathByName returns one path, or an offline view when only a channel has it.
func (s *Server) pathByName(ctx context.Context, name string) (pathView, error) {
	channels, err := s.channelsByPath(ctx)
	if err != nil {
		return pathView{}, err
	}
	ch := channels[name]
	p, err := s.cfg.MTX.Path(ctx, name)
	switch {
	case err == nil:
		return newPathView(p, ch), nil
	case !errors.Is(err, mtx.ErrNotFound):
		return pathView{}, err
	case ch != nil:
		return offlinePathView(name, ch), nil
	default:
		return pathView{}, errNoSuchPath
	}
}

// channelsByPath returns every channel keyed by its MediaMTX path.
func (s *Server) channelsByPath(ctx context.Context) (map[string]*channelView, error) {
	channels, err := s.cfg.Store.ListChannels(ctx)
	if err != nil {
		return nil, wrapStoreError(err)
	}
	byPath := make(map[string]*channelView, len(channels))
	for _, ch := range channels {
		view := newChannelView(ch)
		byPath[ch.Path] = &view
	}
	return byPath, nil
}

// newPathView converts a MediaMTX path, attaching the channel that owns it (nil when none).
func newPathView(p mtx.Path, ch *channelView) pathView {
	return pathView{
		Name:          p.Name,
		ConfName:      p.ConfName,
		Source:        p.Source,
		Available:     p.Available,
		Online:        p.Online,
		OnlineTime:    p.OnlineTime,
		Recording:     p.Recording,
		Tracks:        nonNilTracks(p.Tracks),
		ReaderCount:   p.ReaderCount,
		InboundBytes:  p.InboundBytes,
		OutboundBytes: p.OutboundBytes,
		Channel:       ch,
	}
}

// offlinePathView describes a channel whose path MediaMTX does not run.
func offlinePathView(path string, ch *channelView) pathView {
	return pathView{Name: path, ConfName: path, Tracks: []mtx.PathTrack{}, Channel: ch}
}

// nonNilTracks returns tracks, or an empty slice so that JSON carries [] and not null.
func nonNilTracks(tracks []mtx.PathTrack) []mtx.PathTrack {
	if tracks == nil {
		return []mtx.PathTrack{}
	}
	return tracks
}

// comparePathNames orders path views by name.
func comparePathNames(a, b pathView) int {
	return strings.Compare(a.Name, b.Name)
}
