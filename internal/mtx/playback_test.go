package mtx

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

var playbackStart = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestPlaybackListReturnsEmptySliceOn404(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodGet, "/list")
		reply(w, http.StatusNotFound, `{"status":"error","error":"no recordings"}`)
	})
	rng := Range{Path: "cam/front", Start: playbackStart, End: playbackStart.Add(time.Hour)}

	// Act
	segments, err := c.PlaybackList(context.Background(), rng)

	// Assert
	if err != nil {
		t.Fatalf("PlaybackList: %v", err)
	}
	if segments == nil || len(segments) != 0 {
		t.Errorf("segments = %v, want empty non-nil slice", segments)
	}
}

func TestPlaybackListSendsRangeAndDecodesSegments(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("path") != "cam/front" || q.Get("start") == "" || q.Get("end") == "" {
			t.Errorf("query = %s, want path, start and end", r.URL.RawQuery)
		}
		reply(w, http.StatusOK, `[{"start":"2026-01-02T03:04:05.25Z","duration":2.5,"url":"/get?x=1"}]`)
	})
	rng := Range{Path: "cam/front", Start: playbackStart, End: playbackStart.Add(time.Hour)}

	// Act
	segments, err := c.PlaybackList(context.Background(), rng)

	// Assert
	if err != nil {
		t.Fatalf("PlaybackList: %v", err)
	}
	if len(segments) != 1 || segments[0].Duration != 2500*time.Millisecond || segments[0].URL != "/get?x=1" {
		t.Errorf("segments = %+v", segments)
	}
}

func TestOpenPlaybackForwardsOnlyRangeHeader(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodGet, "/get")
		if got := r.Header.Get("Range"); got != "bytes=0-" {
			t.Errorf("Range = %q, want bytes=0-", got)
		}
		if got := r.Header.Get("X-Other"); got != "" {
			t.Errorf("X-Other = %q, want not forwarded", got)
		}
		if got := r.URL.Query().Get("duration"); got != "2.5" {
			t.Errorf("duration = %q, want 2.5", got)
		}
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, "video")
	})
	req := PlaybackRequest{Path: "cam/front", Start: playbackStart, Duration: 2500 * time.Millisecond, Format: "fmp4"}
	header := http.Header{"Range": {"bytes=0-"}, "X-Other": {"secret"}}

	// Act
	resp, err := c.OpenPlayback(context.Background(), req, header)

	// Assert
	if err != nil {
		t.Fatalf("OpenPlayback: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusPartialContent || string(body) != "video" {
		t.Errorf("status = %d body = %q", resp.StatusCode, body)
	}
}

func TestOpenPlaybackRejectsUnknownFormatWithoutRequest(t *testing.T) {
	// Arrange
	log := &requestLog{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		log.record(r)
	})
	req := PlaybackRequest{Path: "cam/front", Start: playbackStart, Duration: time.Second, Format: "webm"}

	// Act
	_, err := c.OpenPlayback(context.Background(), req, nil)

	// Assert
	if !errors.Is(err, ErrBadFormat) {
		t.Fatalf("OpenPlayback error = %v, want ErrBadFormat", err)
	}
	if n := log.count(); n != 0 {
		t.Errorf("requests = %d, want 0", n)
	}
}
