package mtx

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Recording is the list of recorded segments of one path.
type Recording struct {
	Name     string
	Segments []RecordingSegment
}

// RecordingSegment is one recorded file span of a path.
type RecordingSegment struct {
	Start    time.Time
	Duration time.Duration
}

// recordingWire is the JSON shape of one recording.
type recordingWire struct {
	Name     string        `json:"name"`
	Segments []segmentWire `json:"segments"`
}

// segmentWire is the JSON shape of a recorded segment; URL is only set by the playback server.
type segmentWire struct {
	Start    time.Time `json:"start"`
	Duration float64   `json:"duration"`
	URL      string    `json:"url"`
}

// Recordings returns every recorded path with its segments, across all pages.
func (c *Client) Recordings(ctx context.Context) ([]Recording, error) {
	wires, err := listAll[recordingWire](ctx, c, c.api("/v3/recordings/list"))
	if err != nil {
		return nil, fmt.Errorf("listing recordings: %w", err)
	}
	recordings := make([]Recording, 0, len(wires))
	for _, wire := range wires {
		recordings = append(recordings, wire.recording())
	}
	return recordings, nil
}

// recording converts the wire shape into a Recording.
func (w recordingWire) recording() Recording {
	segments := make([]RecordingSegment, 0, len(w.Segments))
	for _, s := range w.Segments {
		segments = append(segments, RecordingSegment{Start: s.Start, Duration: secondsToDuration(s.Duration)})
	}
	return Recording{Name: w.Name, Segments: segments}
}

// DeleteSegment removes the recorded segment of path that starts at start.
func (c *Client) DeleteSegment(ctx context.Context, name string, start time.Time) error {
	query := url.Values{}
	query.Set("path", name)
	query.Set("start", start.Format(time.RFC3339Nano))
	target := c.api("/v3/recordings/segments/delete") + "?" + query.Encode()
	if err := c.call(ctx, request{method: http.MethodDelete, target: target}, nil); err != nil {
		return fmt.Errorf("deleting segment of %s: %w", name, err)
	}
	return nil
}
