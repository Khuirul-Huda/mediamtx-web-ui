package mtx

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestRecordingsConvertsSecondsAndNullDuration(t *testing.T) {
	// Arrange
	body := onePage(`{"name":"cam/front","segments":[
		{"start":"2026-01-02T03:04:05.123456789Z","duration":1.5},
		{"start":"2026-01-02T03:04:06Z","duration":null}]}`)
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodGet, "/v3/recordings/list")
		reply(w, http.StatusOK, body)
	})

	// Act
	recordings, err := c.Recordings(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Recordings: %v", err)
	}
	if len(recordings) != 1 || recordings[0].Name != "cam/front" || len(recordings[0].Segments) != 2 {
		t.Fatalf("recordings = %+v", recordings)
	}
	first := recordings[0].Segments[0]
	if want := time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.UTC); !first.Start.Equal(want) {
		t.Errorf("Start = %v, want %v", first.Start, want)
	}
	if first.Duration != 1500*time.Millisecond {
		t.Errorf("Duration = %v, want 1.5s", first.Duration)
	}
	if d := recordings[0].Segments[1].Duration; d != 0 {
		t.Errorf("null duration = %v, want 0", d)
	}
}

func TestDeleteSegmentSendsPathAndRFC3339NanoStart(t *testing.T) {
	// Arrange
	start := time.Date(2026, 1, 2, 3, 4, 5, 500000000, time.UTC)
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodDelete, "/v3/recordings/segments/delete")
		if got := r.URL.Query().Get("path"); got != "cam/front" {
			t.Errorf("path = %q, want cam/front", got)
		}
		if got := r.URL.Query().Get("start"); got != "2026-01-02T03:04:05.5Z" {
			t.Errorf("start = %q, want 2026-01-02T03:04:05.5Z", got)
		}
		reply(w, http.StatusOK, `{"status":"ok"}`)
	})

	// Act
	err := c.DeleteSegment(context.Background(), "cam/front", start)

	// Assert
	if err != nil {
		t.Fatalf("DeleteSegment: %v", err)
	}
}
