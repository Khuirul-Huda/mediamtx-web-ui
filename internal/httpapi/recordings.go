package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/spans"
)

// maxSpanWindow is the longest range one spans request may cover.
const maxSpanWindow = 31 * 24 * time.Hour

// recordingList is the body of GET /recordings.
type recordingList struct {
	Items []recordingView `json:"items"`
}

// recordingView is one recorded path with its file segments.
type recordingView struct {
	Name     string                 `json:"name"`
	Segments []recordingSegmentView `json:"segments"`
}

// recordingSegmentView is one recorded file; duration is in seconds.
type recordingSegmentView struct {
	Start    time.Time `json:"start"`
	Duration float64   `json:"duration"`
}

// spansAnswer is the body of GET /spans/{name}.
type spansAnswer struct {
	Tolerance float64    `json:"tolerance"`
	Spans     []spanView `json:"spans"`
}

// spanView is one continuous run of recorded segments; duration is in seconds.
type spanView struct {
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Duration float64   `json:"duration"`
	Segments int       `json:"segments"`
}

// spanWindow is the validated start and end of a spans request.
type spanWindow struct {
	start, end time.Time
}

// handleRecordings answers GET /recordings with every recorded path.
func (s *Server) handleRecordings(w http.ResponseWriter, r *http.Request) {
	recordings, err := s.cfg.MTX.Recordings(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	items := make([]recordingView, 0, len(recordings))
	for _, rec := range recordings {
		items = append(items, newRecordingView(rec))
	}
	writeJSON(w, http.StatusOK, recordingList{Items: items})
}

// handleSpans answers GET /spans/{name} with the continuous spans of a path inside a window.
func (s *Server) handleSpans(w http.ResponseWriter, r *http.Request) {
	window, err := parseSpanWindow(r.URL.Query())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := r.PathValue("name")
	segments, err := s.cfg.MTX.PlaybackList(r.Context(), mtx.Range{Path: name, Start: window.start, End: window.end})
	if err != nil {
		writeFailure(w, err)
		return
	}
	joined := spans.Join(toSpanSegments(segments), spans.DefaultTolerance)
	writeJSON(w, http.StatusOK, spansAnswer{Tolerance: spans.DefaultTolerance.Seconds(), Spans: newSpanViews(joined)})
}

// handleSegmentDelete answers DELETE /segments/{name}?start= by removing one recorded segment.
func (s *Server) handleSegmentDelete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	start, err := parseRFC3339Param(r.URL.Query(), "start")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.cfg.MTX.DeleteSegment(r.Context(), name, start); err != nil {
		writeMTXError(w, err)
		return
	}
	target := name + "@" + start.Format(time.RFC3339)
	s.audit(r, auditEvent{Action: "recording.delete", Target: target, Outcome: "ok"})
	w.WriteHeader(http.StatusNoContent)
}

// newRecordingView converts a MediaMTX recording, with durations in seconds.
func newRecordingView(rec mtx.Recording) recordingView {
	segments := make([]recordingSegmentView, 0, len(rec.Segments))
	for _, seg := range rec.Segments {
		segments = append(segments, recordingSegmentView{Start: seg.Start.UTC(), Duration: seg.Duration.Seconds()})
	}
	return recordingView{Name: rec.Name, Segments: segments}
}

// parseSpanWindow reads and checks the start and end query parameters of a spans request.
func parseSpanWindow(query url.Values) (spanWindow, error) {
	start, err := parseRFC3339Param(query, "start")
	if err != nil {
		return spanWindow{}, err
	}
	end, err := parseRFC3339Param(query, "end")
	if err != nil {
		return spanWindow{}, err
	}
	if !end.After(start) {
		return spanWindow{}, errors.New("end must be after start")
	}
	if end.Sub(start) > maxSpanWindow {
		return spanWindow{}, errors.New("range must be at most 31 days")
	}
	return spanWindow{start: start, end: end}, nil
}

// parseRFC3339Param reads one query parameter as an RFC 3339 time in UTC.
func parseRFC3339Param(query url.Values, key string) (time.Time, error) {
	value, err := time.Parse(time.RFC3339, query.Get(key))
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be an RFC 3339 time", key)
	}
	return value.UTC(), nil
}

// toSpanSegments converts MediaMTX segments into the input of the span joiner.
func toSpanSegments(segments []mtx.Segment) []spans.Segment {
	out := make([]spans.Segment, 0, len(segments))
	for _, seg := range segments {
		out = append(out, spans.Segment{Start: seg.Start, Duration: seg.Duration})
	}
	return out
}

// newSpanViews converts joined spans into their API form, with durations in seconds.
func newSpanViews(joined []spans.Span) []spanView {
	views := make([]spanView, 0, len(joined))
	for _, span := range joined {
		views = append(views, spanView{
			Start:    span.Start.UTC(),
			End:      span.End.UTC(),
			Duration: span.End.Sub(span.Start).Seconds(),
			Segments: span.Segments,
		})
	}
	return views
}
