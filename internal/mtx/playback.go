package mtx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Segment is one recorded span that the playback server can stream.
type Segment struct {
	Start    time.Time
	Duration time.Duration
	URL      string
}

// Range selects the recordings of one path between two instants.
type Range struct {
	Path       string
	Start, End time.Time
}

// PlaybackRequest asks the playback server to stream one span of a path.
type PlaybackRequest struct {
	Path     string
	Start    time.Time
	Duration time.Duration
	Format   string
}

// PlaybackList lists the recorded segments in r. A path with nothing recorded in range gives an empty slice.
func (c *Client) PlaybackList(ctx context.Context, r Range) ([]Segment, error) {
	query := url.Values{}
	query.Set("path", r.Path)
	query.Set("start", r.Start.Format(time.RFC3339Nano))
	query.Set("end", r.End.Format(time.RFC3339Nano))
	var wires []segmentWire
	err := c.get(ctx, c.playbackURL("/list", query), &wires)
	if errors.Is(err, ErrNotFound) {
		return []Segment{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("listing playback segments of %s: %w", r.Path, err)
	}
	segments := make([]Segment, 0, len(wires))
	for _, w := range wires {
		segments = append(segments, Segment{Start: w.Start, Duration: secondsToDuration(w.Duration), URL: w.URL})
	}
	return segments, nil
}

// OpenPlayback starts streaming the requested span. Only the Range header of header is forwarded.
// The caller must close the body of the returned response.
func (c *Client) OpenPlayback(ctx context.Context, req PlaybackRequest, header http.Header) (*http.Response, error) {
	if !isPlaybackFormat(req.Format) {
		return nil, ErrBadFormat
	}
	query := url.Values{}
	query.Set("path", req.Path)
	query.Set("start", req.Start.Format(time.RFC3339Nano))
	query.Set("duration", strconv.FormatFloat(req.Duration.Seconds(), 'f', -1, 64))
	query.Set("format", req.Format)
	resp, err := c.send(ctx, request{
		method: http.MethodGet,
		target: c.playbackURL("/get", query),
		header: rangeOnly(header),
	})
	if err != nil {
		return nil, fmt.Errorf("opening playback of %s: %w", req.Path, err)
	}
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusPartialContent {
		return resp, nil
	}
	return nil, statusError(resp)
}

// playbackURL joins a playback endpoint with its query string.
func (c *Client) playbackURL(endpoint string, query url.Values) string {
	return c.endpoints.Playback + endpoint + "?" + query.Encode()
}

// isPlaybackFormat reports whether format is one the playback server streams.
func isPlaybackFormat(format string) bool {
	return format == "fmp4" || format == "mp4"
}

// rangeOnly copies the Range header, and nothing else, from header.
func rangeOnly(header http.Header) http.Header {
	forwarded := make(http.Header)
	if value := header.Get("Range"); value != "" {
		forwarded.Set("Range", value)
	}
	return forwarded
}
