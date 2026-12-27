package httpapi

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtxtest"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

const (
	monitorWait      = 20 * time.Second
	monitorPoll      = 100 * time.Millisecond
	monitorTestPath  = "cam"
	monitorChannelOn = "true"
)

// TestRealMonitoringStoresEveryChannelEventThroughCurlHooks runs a real MediaMTX, turns monitoring on for a
// channel, publishes and reads it with ffmpeg, stops both, and checks that every channel event reached the store
// through the curl hooks, with the reader's details. It skips unless MTXUI_MEDIAMTX_BIN names a MediaMTX binary.
func TestRealMonitoringStoresEveryChannelEventThroughCurlHooks(t *testing.T) {
	binary := os.Getenv(mtxtest.BinaryEnv)
	if binary == "" {
		t.Skipf("set %s to a MediaMTX binary to run this test", mtxtest.BinaryEnv)
	}
	requireTestFFmpeg(t)
	mediaAPI := mtxtest.FreeTCPAddr(t)
	rtsp := mtxtest.FreeTCPAddr(t)
	config := writeMonitorConfig(t, mediaAPI, rtsp)
	startRealMediaMTX(t, binary, config, mediaAPI)
	s, hookBase := realMonitoringServer(t, mediaAPI)
	ch := createAdminChannel(t, s, `{"name":"Cam","path":"`+monitorTestPath+`","source":"publisher"}`)
	rec := serve(s.handleChannelMonitoring, enableRequest(t, s, ch.ID, monitorChannelOn))
	if rec.Code != http.StatusOK {
		t.Fatalf("enable status = %d (body %s)", rec.Code, rec.Body.String())
	}
	if got := storedSetting(t, s, settingMonitorMode); got != string(monitor.ModeExtended) {
		t.Fatalf("probe chose mode %q, want extended with this MediaMTX (hook base %s)", got, hookBase)
	}

	stopPublisher := realPublisher(t, "rtsp://"+rtsp+"/"+monitorTestPath)
	waitForKinds(t, s, monitor.KindAvailable, monitor.KindOnline)
	readerDone := realReader(t, "rtsp://"+rtsp+"/"+monitorTestPath)
	waitForKinds(t, s, monitor.KindRead)
	readerDone()
	waitForKinds(t, s, monitor.KindUnread)
	stopPublisher()
	waitForKinds(t, s, monitor.KindOffline, monitor.KindUnavailable)

	assertReaderDetails(t, s)
}

// writeMonitorConfig writes a mediamtx.yml with RTSP on rtsp and the API on mediaAPI, and no paths.
func writeMonitorConfig(t *testing.T, mediaAPI, rtsp string) string {
	t.Helper()
	config := fmt.Sprintf("logLevel: info\napi: yes\napiAddress: %s\nrtsp: yes\nrtspAddress: %s\nrtmp: no\nhls: no\n"+
		"webrtc: no\nsrt: no\nmoq: no\nplayback: no\nmetrics: no\npprof: no\n", mediaAPI, rtsp)
	path := filepath.Join(t.TempDir(), "mediamtx.yml")
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatalf("writing config: %v", err)
	}
	return path
}

// realMonitoringServer builds a full Server over the real MediaMTX and serves its callbacks on a loopback
// listener, which MediaMTX's hooks reach through the returned base URL.
func realMonitoringServer(t *testing.T, mediaAPI string) (*Server, string) {
	t.Helper()
	box, err := secretbox.New(bytes.Repeat([]byte{mediaTestKeyByte}, 32))
	if err != nil {
		t.Fatalf("secretbox.New: %v", err)
	}
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "mtxui.db"), box)
	if err != nil {
		t.Fatalf("opening store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	var s *Server
	callbacks := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.CallbackHandler().ServeHTTP(w, r)
	}))
	base := "http://" + callbacks.Listener.Addr().String()
	client := mtx.New(mtx.Endpoints{API: "http://" + mediaAPI}, mtx.Credentials{}, nil)
	s, err = New(Config{Store: st, MTX: client, Clock: mediaFixedClock{}, Assets: testAssets(),
		Mode: AuthDisabled, HookBaseURL: base})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	callbacks.Start()
	t.Cleanup(callbacks.Close)
	return s, base
}

// requireTestFFmpeg skips the test when ffmpeg is not installed.
func requireTestFFmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is needed to publish and read the test stream")
	}
}

// realPublisher publishes a test pattern to url until the returned stop is called or the test ends.
func realPublisher(t *testing.T, url string) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-re",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=25",
		"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p",
		"-f", "rtsp", "-rtsp_transport", "tcp", url)
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("starting publisher: %v", err)
	}
	t.Cleanup(func() { cancel(); _ = cmd.Wait() })
	return cancel
}

// realReader reads url with ffmpeg until the returned stop is called or the test ends.
func realReader(t *testing.T, url string) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-rtsp_transport", "tcp",
		"-i", url, "-f", "null", "-")
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("starting reader: %v", err)
	}
	t.Cleanup(func() { cancel(); _ = cmd.Wait() })
	return cancel
}

// waitForKinds polls the stored events of the test path until each kind is present.
func waitForKinds(t *testing.T, s *Server, kinds ...monitor.Kind) {
	t.Helper()
	deadline := time.Now().Add(monitorWait)
	for time.Now().Before(deadline) {
		if missing := missingKinds(t, s, kinds); len(missing) == 0 {
			return
		}
		time.Sleep(monitorPoll)
	}
	t.Fatalf("events never stored: %v (stored: %v)", missingKinds(t, s, kinds), storedKinds(t, s))
}

// missingKinds returns the kinds not yet stored for the test path.
func missingKinds(t *testing.T, s *Server, kinds []monitor.Kind) []monitor.Kind {
	t.Helper()
	have := map[string]bool{}
	for _, e := range storedMonitorEvents(t, s, monitorTestPath) {
		have[e.Kind] = true
	}
	var missing []monitor.Kind
	for _, k := range kinds {
		if !have[string(k)] {
			missing = append(missing, k)
		}
	}
	return missing
}

// storedKinds lists the stored kinds of the test path, for a failure message.
func storedKinds(t *testing.T, s *Server) []string {
	t.Helper()
	var out []string
	for _, e := range storedMonitorEvents(t, s, monitorTestPath) {
		out = append(out, e.Kind)
	}
	return out
}

// assertReaderDetails checks that the read event carries the reader details of the extended hook.
func assertReaderDetails(t *testing.T, s *Server) {
	t.Helper()
	for _, e := range storedMonitorEvents(t, s, monitorTestPath) {
		if e.Kind == string(monitor.KindRead) {
			if e.Details["readerType"] == "" || e.Details["readerId"] == "" {
				t.Errorf("read details = %v, want readerType and readerId", e.Details)
			}
			return
		}
	}
	t.Error("no read event stored")
}
