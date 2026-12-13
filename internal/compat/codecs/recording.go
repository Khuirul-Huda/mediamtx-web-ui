//go:build codecmatrix

package codecs

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// recordFormat is one MediaMTX recordFormat and the file extension it writes.
type recordFormat struct {
	name string
	ext  string
}

var (
	formatFMP4   = recordFormat{name: "fmp4", ext: ".mp4"}
	formatMPEGTS = recordFormat{name: "mpegts", ext: ".ts"}
)

const (
	recordTimeout = 15 * time.Second
	recordPoll    = 200 * time.Millisecond
	segmentSlack  = time.Second
)

// recordingInfo is the segment list MediaMTX reports for one path.
type recordingInfo struct {
	Segments []recordedSpan
}

// recordedSpan is one recorded segment as the recordings API reports it.
type recordedSpan struct {
	Start    time.Time `json:"start"`
	Duration float64   `json:"duration"`
}

// recordingWire is the JSON answer of GET /v3/recordings/get/{name}.
type recordingWire struct {
	Name     string         `json:"name"`
	Segments []recordedSpan `json:"segments"`
}

// record waits until MediaMTX reports segments for name, then checks the files on disk. It returns the
// segments and the outcome of the recording stage.
func (h harness) record(name string, format recordFormat) (recordingInfo, outcome) {
	info, err := h.waitForSegments(name)
	if err != nil {
		return recordingInfo{}, failed(h.withRecorderReason(name, err))
	}
	files := h.countFiles(name, format.ext)
	if files == 0 {
		h.t.Errorf("%s: API reports %d segments but no %s file is on disk", name, len(info.Segments), format.ext)
		return info, failed("segments reported but no file on disk")
	}
	return info, passed(fmt.Sprintf("%d segments, %d files", len(info.Segments), files))
}

// withRecorderReason appends the MediaMTX recorder message for name to err, when the server logged one.
func (h harness) withRecorderReason(name string, err error) string {
	logBytes, readErr := os.ReadFile(filepath.Join(h.srv.dir, serverLogName))
	if readErr != nil {
		return err.Error()
	}
	message := recorderMessage(string(logBytes), name)
	if message == "" {
		return err.Error()
	}
	return err.Error() + "; MediaMTX: " + message
}

// waitForSegments polls the recordings API until name has at least one segment or recordTimeout passes.
func (h harness) waitForSegments(name string) (recordingInfo, error) {
	deadline := time.Now().Add(recordTimeout)
	for {
		info, err := h.getRecording(name)
		if err != nil {
			return recordingInfo{}, err
		}
		if len(info.Segments) > 0 {
			return info, nil
		}
		if time.Now().After(deadline) {
			return recordingInfo{}, fmt.Errorf("no segments recorded within %s", recordTimeout)
		}
		time.Sleep(recordPoll)
	}
}

// getRecording fetches the segments of one path from GET /v3/recordings/get/{name}.
func (h harness) getRecording(name string) (recordingInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.srv.endpoints.API+"/v3/recordings/get/"+escapeName(name), nil)
	if err != nil {
		return recordingInfo{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return recordingInfo{}, fmt.Errorf("getting recording %s: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return recordingInfo{}, fmt.Errorf("getting recording %s: status %d", name, resp.StatusCode)
	}
	var wire recordingWire
	if err := json.NewDecoder(resp.Body).Decode(&wire); err != nil {
		return recordingInfo{}, fmt.Errorf("decoding recording %s: %w", name, err)
	}
	return recordingInfo{Segments: wire.Segments}, nil
}

// escapeName escapes each segment of a path name and keeps the slashes between them.
func escapeName(name string) string {
	parts := strings.Split(name, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

// countFiles counts the recorded files of name with the given extension under the server's recordings folder.
func (h harness) countFiles(name, ext string) int {
	root := filepath.Join(h.srv.dir, "recordings", filepath.FromSlash(name))
	count := 0
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ext) {
			count++
		}
		return nil
	})
	return count
}

// spanOf returns the instant of the first segment and the end of the last, padded by segmentSlack.
func spanOf(info recordingInfo) (time.Time, time.Time) {
	first := info.Segments[0]
	last := info.Segments[len(info.Segments)-1]
	end := last.Start.Add(time.Duration(last.Duration * float64(time.Second)))
	return first.Start.Add(-segmentSlack), end.Add(segmentSlack)
}
