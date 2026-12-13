package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

func TestRecordingsListReturnsSegmentDurationsInSeconds(t *testing.T) {
	start := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	fake := &mediaFakeMTX{recordings: []mtx.Recording{{
		Name:     "cam1",
		Segments: []mtx.RecordingSegment{{Start: start, Duration: 2500 * time.Millisecond}},
	}}}
	s := newMediaServer(t, fake)

	rec := serve(s.handleRecordings, httptest.NewRequest(http.MethodGet, "/api/v1/recordings", nil))

	assertAnswer(t, rec, http.StatusOK,
		`{"items":[{"name":"cam1","segments":[{"start":"2026-01-02T03:00:00Z","duration":2.5}]}]}`)
}

func TestSpansRejectsInvalidWindows(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		wantText string
	}{
		{name: "missing start", query: "end=2026-01-02T04:00:00Z", wantText: "start"},
		{name: "start not RFC 3339", query: "start=yesterday&end=2026-01-02T04:00:00Z", wantText: "start"},
		{name: "missing end", query: "start=2026-01-02T03:00:00Z", wantText: "end"},
		{name: "end before start", query: "start=2026-01-02T03:00:00Z&end=2026-01-02T02:00:00Z", wantText: "end"},
		{name: "end equal to start", query: "start=2026-01-02T03:00:00Z&end=2026-01-02T03:00:00Z", wantText: "end"},
		{name: "range over 31 days", query: "start=2026-01-01T00:00:00Z&end=2026-02-02T00:00:01Z", wantText: "31 days"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newMediaServer(t, &mediaFakeMTX{})
			req := withPathValues(httptest.NewRequest(http.MethodGet, "/api/v1/spans/cam1?"+tt.query, nil),
				map[string]string{"name": "cam1"})

			rec := serve(s.handleSpans, req)

			assertStatusContains(t, rec, http.StatusBadRequest, tt.wantText)
		})
	}
}

func TestSpansJoinsSegmentsWithinToleranceAndQueriesTheRange(t *testing.T) {
	base := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	fake := &mediaFakeMTX{segments: []mtx.Segment{
		{Start: base, Duration: 10 * time.Second},
		{Start: base.Add(10*time.Second + 500*time.Millisecond), Duration: 5 * time.Second},
		{Start: base.Add(time.Minute), Duration: 5 * time.Second},
	}}
	s := newMediaServer(t, fake)
	query := url.Values{"start": {"2026-01-02T03:00:00Z"}, "end": {"2026-01-02T04:00:00Z"}}
	req := withPathValues(httptest.NewRequest(http.MethodGet, "/api/v1/spans/cam1?"+query.Encode(), nil),
		map[string]string{"name": "cam1"})

	rec := serve(s.handleSpans, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.lastRange.Path != "cam1" || !fake.lastRange.End.Equal(base.Add(time.Hour)) {
		t.Errorf("range sent = %+v, want cam1 until 04:00", fake.lastRange)
	}
	var got spansAnswer
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding answer: %v", err)
	}
	if got.Tolerance != 1 || len(got.Spans) != 2 {
		t.Fatalf("got tolerance %v and %d spans, want 1 and 2", got.Tolerance, len(got.Spans))
	}
	if got.Spans[0].Duration != 15.5 || got.Spans[0].Segments != 2 {
		t.Errorf("first span = %+v, want 15.5 seconds in 2 segments", got.Spans[0])
	}
	if got.Spans[1].Duration != 5 || got.Spans[1].Segments != 1 {
		t.Errorf("second span = %+v, want 5 seconds in 1 segment", got.Spans[1])
	}
}

func TestSegmentDeleteRemovesSegmentAndAuditsIt(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	req := withPathValues(httptest.NewRequest(http.MethodDelete,
		"/api/v1/segments/cam1?start=2026-01-02T03:00:00Z", nil), map[string]string{"name": "cam1"})

	rec := serve(s.handleSegmentDelete, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if len(fake.deleted) != 1 || fake.deleted[0] != "cam1@2026-01-02T03:00:00Z" {
		t.Fatalf("deleted = %v, want cam1 at 03:00", fake.deleted)
	}
	entries := auditEntries(t, s)
	if len(entries) != 1 || entries[0].Action != "recording.delete" || entries[0].Target != "cam1@2026-01-02T03:00:00Z" {
		t.Fatalf("audit = %+v, want one recording.delete for cam1@03:00", entries)
	}
}

func TestSegmentDeleteRejectsMissingStart(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	req := withPathValues(httptest.NewRequest(http.MethodDelete, "/api/v1/segments/cam1", nil),
		map[string]string{"name": "cam1"})

	rec := serve(s.handleSegmentDelete, req)

	assertStatusContains(t, rec, http.StatusBadRequest, "start")
}
