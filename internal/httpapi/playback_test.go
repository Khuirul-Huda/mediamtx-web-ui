package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// playbackQuery builds the playback query string for path, start and duration.
func playbackQuery(path, start, duration string) string {
	query := url.Values{"path": {path}, "start": {start}, "duration": {duration}}
	return query.Encode()
}

func partialContentAnswer() *http.Response {
	header := http.Header{}
	header.Set("Content-Type", "video/mp4")
	header.Set("Content-Length", "5")
	header.Set("Content-Range", "bytes 0-4/100")
	header.Set("Accept-Ranges", "bytes")
	header.Set("X-Upstream-Secret", "not relayed")
	return &http.Response{
		StatusCode: http.StatusPartialContent,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader("hello")),
	}
}

func TestPlaybackRelaysPartialContentWithRangeHeaders(t *testing.T) {
	fake := &mediaFakeMTX{playbackResp: partialContentAnswer()}
	s := newMediaServer(t, fake)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/playback?"+playbackQuery("cam1", "2026-01-02T03:00:00Z", "60"), nil)
	req.Header.Set("Range", "bytes=0-4")

	rec := serve(s.handlePlayback, req)

	assertAnswer(t, rec, http.StatusPartialContent, "hello")
	if got := rec.Header().Get("Content-Range"); got != "bytes 0-4/100" {
		t.Errorf("Content-Range = %q, want bytes 0-4/100", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "video/mp4" {
		t.Errorf("Content-Type = %q, want video/mp4", got)
	}
	if rec.Header().Get("X-Upstream-Secret") != "" {
		t.Errorf("unexpected upstream header relayed")
	}
	if got := fake.playbackHeader.Get("Range"); got != "bytes=0-4" {
		t.Errorf("Range forwarded = %q, want bytes=0-4", got)
	}
}

func TestPlaybackPassesTheRequestedSpanAndDefaultsToFMP4(t *testing.T) {
	fake := &mediaFakeMTX{playbackResp: partialContentAnswer()}
	s := newMediaServer(t, fake)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/playback?"+playbackQuery("cam1", "2026-01-02T03:00:00Z", "90.5"), nil)

	serve(s.handlePlayback, req)

	want := mtx.PlaybackRequest{
		Path:     "cam1",
		Start:    time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC),
		Duration: 90500 * time.Millisecond,
		Format:   "fmp4",
	}
	if fake.playbackReq != want {
		t.Errorf("playback request = %+v, want %+v", fake.playbackReq, want)
	}
}

func TestPlaybackDownloadSetsAttachmentFilenameFromPathAndStart(t *testing.T) {
	fake := &mediaFakeMTX{playbackResp: partialContentAnswer()}
	s := newMediaServer(t, fake)
	query := playbackQuery("front/cam 1", "2026-01-02T03:04:05Z", "60") + "&download=1&format=mp4"
	req := httptest.NewRequest(http.MethodGet, "/api/v1/playback?"+query, nil)

	rec := serve(s.handlePlayback, req)

	want := `attachment; filename="front_cam_1_20260102T030405Z.mp4"`
	if got := rec.Header().Get("Content-Disposition"); got != want {
		t.Fatalf("Content-Disposition = %q, want %q", got, want)
	}
	if fake.playbackReq.Format != "mp4" {
		t.Errorf("format sent = %q, want mp4", fake.playbackReq.Format)
	}
}

func TestPlaybackRejectsBadParameters(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		wantText string
	}{
		{name: "missing path", query: "start=2026-01-02T03:00:00Z&duration=60", wantText: "path"},
		{name: "start not RFC 3339", query: "path=cam1&start=later&duration=60", wantText: "start"},
		{name: "zero duration", query: playbackQuery("cam1", "2026-01-02T03:00:00Z", "0"), wantText: "duration"},
		{name: "duration over one day", query: playbackQuery("cam1", "2026-01-02T03:00:00Z", "86401"), wantText: "duration"},
		{name: "duration not a number", query: playbackQuery("cam1", "2026-01-02T03:00:00Z", "long"), wantText: "duration"},
		{name: "unknown format", query: playbackQuery("cam1", "2026-01-02T03:00:00Z", "60") + "&format=avi", wantText: "format"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &mediaFakeMTX{playbackResp: partialContentAnswer()}
			s := newMediaServer(t, fake)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/playback?"+tt.query, nil)

			rec := serve(s.handlePlayback, req)

			assertStatusContains(t, rec, http.StatusBadRequest, tt.wantText)
		})
	}
}

func TestPlaybackAnswers502WhenMediaMTXFails(t *testing.T) {
	fake := &mediaFakeMTX{playbackErr: mtx.APIError{Status: 500, Message: "no recording"}}
	s := newMediaServer(t, fake)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/playback?"+playbackQuery("cam1", "2026-01-02T03:00:00Z", "60"), nil)

	rec := serve(s.handlePlayback, req)

	assertAnswer(t, rec, http.StatusBadGateway, `{"error":"MediaMTX answered: no recording"}`)
}
