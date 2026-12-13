package mtxapi

import (
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
)

// recordingYAML turns on recording for every path in 2 s segments, into dir.
func recordingYAML(dir string) string {
	return "pathDefaults:\n  record: yes\n  recordPath: '" + filepath.Join(dir, "rec", "%path", "%Y-%m-%d_%H-%M-%S-%f") +
		"'\n  recordSegmentDuration: 2s\npaths:\n  all_others:\n"
}

// TestRecordingsListGetPlaybackAndDeleteWorkTogether proves that a recorded path is listed with
// its segments, that the playback server lists and streams those segments, and that deleting a
// segment removes it from the list.
func TestRecordingsListGetPlaybackAndDeleteWorkTogether(t *testing.T) {
	dir := t.TempDir()
	srv := startServerWith(t, dir, newAddresses(t), recordingYAML(dir))
	const path = "cam/rec"
	stop := publishRTSP(t, srv, path)
	waitOnline(t, srv, path)
	time.Sleep(6 * time.Second)
	stop.stop()
	client := srv.client()
	ctx := requestContext(t)

	segments := waitForSegments(t, srv, path, 2)
	first := segments[0]
	playback, err := client.PlaybackList(ctx, mtx.Range{Path: path, Start: first.Start, End: first.Start.Add(time.Minute)})
	mustNoError(t, err)
	if len(playback) == 0 {
		t.Fatal("playback lists no segments for a recorded span")
	}
	assertPlaybackStreams(t, srv, path, first.Start)

	mustNoError(t, client.DeleteSegment(ctx, path, first.Start))
	assertOnlySegmentDeleted(t, segments, recordedSegments(t, srv, path))
}

// assertOnlySegmentDeleted checks that the first segment of before is gone and every other one is still listed.
// MediaMTX may close one more segment after before was read, so after is not compared by length.
func assertOnlySegmentDeleted(t *testing.T, before, after []mtx.RecordingSegment) {
	t.Helper()
	listed := make(map[time.Time]bool, len(after))
	for _, seg := range after {
		listed[seg.Start.UTC()] = true
	}
	if listed[before[0].Start.UTC()] {
		t.Fatalf("deleted segment %s is still listed", before[0].Start)
	}
	for _, seg := range before[1:] {
		if !listed[seg.Start.UTC()] {
			t.Fatalf("segment %s was removed with the deleted one", seg.Start)
		}
	}
}

// waitForSegments waits until path has at least n recorded segments, and returns them.
func waitForSegments(t *testing.T, srv *server, path string, n int) []mtx.RecordingSegment {
	t.Helper()
	var segments []mtx.RecordingSegment
	waitFor(t, longWait, func() bool {
		segments = recordedSegments(t, srv, path)
		return len(segments) >= n
	}, path+" did not record enough segments")
	return segments
}

// recordedSegments returns the segments recorded for path, or none when nothing is recorded.
func recordedSegments(t *testing.T, srv *server, path string) []mtx.RecordingSegment {
	t.Helper()
	recordings, err := srv.client().Recordings(requestContext(t))
	mustNoError(t, err)
	for _, r := range recordings {
		if r.Name == path {
			return r.Segments
		}
	}
	return nil
}

// assertPlaybackStreams opens playback of one segment and checks that bytes come back.
func assertPlaybackStreams(t *testing.T, srv *server, path string, start time.Time) {
	t.Helper()
	req := mtx.PlaybackRequest{Path: path, Start: start, Duration: 2 * time.Second, Format: "fmp4"}
	resp, err := srv.client().OpenPlayback(requestContext(t), req, http.Header{})
	mustNoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	mustNoError(t, err)
	if len(body) == 0 {
		t.Fatal("playback returned no bytes")
	}
}
