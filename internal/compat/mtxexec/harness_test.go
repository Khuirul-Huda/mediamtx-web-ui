package mtxexec

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// binaryEnv names the environment variable that holds the MediaMTX binary path.
const binaryEnv = "MTXUI_MEDIAMTX_BIN"

const (
	hookWait   = 10 * time.Second // a hook or a path change that should be quick
	mediaWait  = 15 * time.Second // a publisher or reader coming or going
	longWait   = 20 * time.Second // on-demand and restart cases
	settleWait = 2 * time.Second  // time left to pass so that an unwanted event would show
)

const (
	readyTimeout = 15 * time.Second
	pollInterval = 50 * time.Millisecond
	stopTimeout  = 10 * time.Second
	logTailBytes = 4000
)

// record is one hook invocation as written by the hookrec helper.
type record struct {
	Argv []string          `json:"argv"`
	Env  map[string]string `json:"env"`
}

// fixture is a temp directory holding the hook recorder binary and its log file.
type fixture struct {
	dir     string
	helper  string
	logFile string
}

// newFixture builds the hook recorder into a temp directory and returns the fixture.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	dir := t.TempDir()
	helper := filepath.Join(dir, "hookrec")
	build := exec.Command("go", "build", "-o", helper, "./testdata/hookrec")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building hook recorder: %v\n%s", err, out)
	}
	return &fixture{dir: dir, helper: helper, logFile: filepath.Join(dir, "hooks.jsonl")}
}

// hook returns a hook command line that runs the recorder with words as its arguments.
// MediaMTX splits it into words itself; nothing here is a shell.
func (f *fixture) hook(words ...string) string {
	return strings.Join(append([]string{f.helper, f.logFile}, words...), " ")
}

// records returns every hook invocation logged so far, in order.
func (f *fixture) records(t *testing.T) []record {
	t.Helper()
	file, err := os.Open(f.logFile)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var out []record
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var rec record
		if err := json.Unmarshal(scanner.Bytes(), &rec); err != nil {
			t.Fatalf("decoding hook record %q: %v", scanner.Text(), err)
		}
		out = append(out, rec)
	}
	return out
}

// argvs returns the argv of each record, with the events' first word as element 0.
func argvs(records []record) [][]string {
	out := make([][]string, 0, len(records))
	for _, rec := range records {
		out = append(out, rec.Argv)
	}
	return out
}

// requireBinary skips the test unless MTXUI_MEDIAMTX_BIN names an existing file.
func requireBinary(t *testing.T) string {
	t.Helper()
	binary := os.Getenv(binaryEnv)
	if binary == "" {
		t.Skipf("set %s to a MediaMTX binary to run these tests", binaryEnv)
	}
	return binary
}

// requireFFmpeg skips the test when ffmpeg is not on PATH.
func requireFFmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is needed to publish and read test streams")
	}
}

// publisher starts an ffmpeg test-pattern publisher for url. It runs until stop is called or
// the test ends.
func publisher(t *testing.T, url string) (stop func()) {
	t.Helper()
	requireFFmpeg(t)
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-re",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=25",
		"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p",
		"-f", "rtsp", "-rtsp_transport", "tcp", url)
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("starting ffmpeg publisher: %v", err)
	}
	t.Cleanup(func() { cancel(); _ = cmd.Wait() })
	return cancel
}

// readFor reads url with ffmpeg for d and reports whether ffmpeg could open the stream.
func readFor(t *testing.T, url string, d time.Duration) bool {
	t.Helper()
	requireFFmpeg(t)
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-rtsp_transport", "tcp",
		"-i", url, "-t", fmt.Sprint(d.Seconds()), "-f", "null", "-")
	return cmd.Run() == nil
}

// waitFor polls cond until it is true or timeout passes, then fails the test with msg.
func waitFor(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(pollInterval)
	}
	t.Fatalf("%s within %s", msg, timeout)
}

// httpStatus returns the status code of a GET, or 0 when the request fails.
func httpStatus(url string) int {
	resp, err := http.Get(url)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// writeFile writes content to path with owner-only permissions.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// yamlQuote quotes a hook command for YAML as a single-quoted scalar, so $ and " pass through
// unchanged and a single quote is doubled.
func yamlQuote(command string) string {
	return "'" + strings.ReplaceAll(command, "'", "''") + "'"
}

// eventsInOrder reports whether the events appear in records in the given order, not necessarily
// adjacent. The first word of each record's argv is its event name.
func eventsInOrder(records []record, events ...string) bool {
	next := 0
	for _, rec := range records {
		if next < len(events) && len(rec.Argv) > 0 && rec.Argv[0] == events[next] {
			next++
		}
	}
	return next == len(events)
}

// countEvent returns how many records have the given event name as their first word.
func countEvent(records []record, event string) int {
	n := 0
	for _, rec := range records {
		if len(rec.Argv) > 0 && rec.Argv[0] == event {
			n++
		}
	}
	return n
}

// clientFor returns an mtx client for the control API of srv.
func clientFor(srv *server) *mtx.Client {
	endpoints := mtx.Endpoints{API: srv.api, Playback: srv.api, WebRTC: srv.api, Metrics: srv.api}
	return mtx.New(endpoints, mtx.Credentials{}, &http.Client{Timeout: 10 * time.Second})
}

// pathOnline reports whether MediaMTX currently lists the path as online.
func pathOnline(t *testing.T, client *mtx.Client, name string) bool {
	t.Helper()
	p, err := client.Path(context.Background(), name)
	if err != nil {
		return false
	}
	return p.Online
}

// waitOnline waits until the path is online, failing the test after timeout.
func waitOnline(t *testing.T, client *mtx.Client, name string, timeout time.Duration) {
	t.Helper()
	waitFor(t, timeout, func() bool { return pathOnline(t, client, name) }, name+" did not come online")
}
