//go:build codecmatrix

package codecs

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// playbackFormats are the two playback formats the matrix fetches and probes.
var playbackFormats = []string{"fmp4", "mp4"}

const (
	fragmentedBoxType = "ftyp"
	boxTypeOffset     = 4
	boxTypeEnd        = 8
	probeTimeout      = 30 * time.Second
)

// playback lists the recorded span of name, fetches it in each playback format, and probes the bodies with
// ffprobe. A stage that contradicts an earlier successful one is also reported as a test error.
func (h harness) playback(name string, info recordingInfo, tracks []string) outcome {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	from, to := spanOf(info)
	list, err := h.srv.client.PlaybackList(ctx, mtx.Range{Path: name, Start: from, End: to})
	if err != nil {
		return failed("playback list: " + err.Error())
	}
	if len(list) == 0 {
		h.t.Errorf("%s: segments are recorded but playback lists no span", name)
		return failed("playback list is empty")
	}
	first, last := list[0], list[len(list)-1]
	spanEnd := last.Start.Add(last.Duration)
	details := []string{fmt.Sprintf("%d span(s)", len(list))}
	for _, format := range playbackFormats {
		req := mtx.PlaybackRequest{Path: name, Start: first.Start, Duration: spanEnd.Sub(first.Start), Format: format}
		detail, err := h.playbackFormat(req, tracks)
		if err != nil {
			return failed(fmt.Sprintf("%s: %v", format, err))
		}
		details = append(details, detail)
	}
	return passed(strings.Join(details, ", "))
}

// playbackFormat fetches one format of the span, checks the MP4 box, and probes the codecs against tracks.
func (h harness) playbackFormat(req mtx.PlaybackRequest, tracks []string) (string, error) {
	body, err := h.fetchPlayback(req)
	if err != nil {
		h.t.Errorf("%s: playback get %s: %v", req.Path, req.Format, err)
		return "", err
	}
	if !isMP4Box(body) {
		h.t.Errorf("%s: playback %s body does not start with an ftyp box (%d bytes)", req.Path, req.Format, len(body))
		return "", fmt.Errorf("body lacks ftyp box")
	}
	probed, err := h.probeCodecs(req, body)
	if err != nil {
		return "", err
	}
	if !tracksMatchProbe(tracks, probed) {
		return "", fmt.Errorf("codecs %v do not match MediaMTX tracks %v", probed, tracks)
	}
	return req.Format + " ok", nil
}

// fetchPlayback opens the requested span and reads the whole body.
func (h harness) fetchPlayback(req mtx.PlaybackRequest) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	resp, err := h.srv.client.OpenPlayback(ctx, req, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// isMP4Box reports whether body begins with an MP4 ftyp box.
func isMP4Box(body []byte) bool {
	return len(body) >= boxTypeEnd && string(body[boxTypeOffset:boxTypeEnd]) == fragmentedBoxType
}

// probeCodecs writes body to a file in the test's temp directory and returns the codec_name of each stream.
func (h harness) probeCodecs(req mtx.PlaybackRequest, body []byte) ([]string, error) {
	file := filepath.Join(h.t.TempDir(), strings.ReplaceAll(req.Path, "/", "_")+"."+req.Format+".mp4")
	if err := os.WriteFile(file, body, configFileMode); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "stream=codec_name",
		"-of", "default=noprint_wrappers=1:nokey=1", file).Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe %s: %w", req.Format, err)
	}
	return strings.Fields(string(out)), nil
}
