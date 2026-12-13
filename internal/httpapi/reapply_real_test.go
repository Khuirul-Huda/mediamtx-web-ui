package httpapi

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"bytes"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtxtest"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

const (
	realRunOnInit   = "sleep 60"
	realStartWait   = 15 * time.Second
	realStopWait    = 10 * time.Second
	realPollEvery   = 100 * time.Millisecond
	realLogLevelNow = "error"
)

// TestRealReapplyRestoresChannelAndGlobalChangesAfterRestart runs a real MediaMTX, changes it through
// mtx-ui, restarts it so that its mediamtx.yml wins again, and checks that ReapplyConfig restores the
// changes while leaving the YAML path alone. It skips unless MTXUI_MEDIAMTX_BIN names a MediaMTX binary.
func TestRealReapplyRestoresChannelAndGlobalChangesAfterRestart(t *testing.T) {
	binary := os.Getenv(mtxtest.BinaryEnv)
	if binary == "" {
		t.Skipf("set %s to a MediaMTX binary to run this test", mtxtest.BinaryEnv)
	}
	mediaAPI := freeLoopback(t)
	config := writeRealConfig(t, mediaAPI)
	media := startRealMediaMTX(t, binary, config, mediaAPI)
	s := realServer(t, mediaAPI)

	created := createAdminChannel(t, s, `{"name":"Cam","path":"cam","source":"publisher","extra":{"runOnInit":"`+realRunOnInit+`"}}`)
	patchRealGlobal(t, s, `{"logLevel":"`+realLogLevelNow+`"}`)
	media.restart(t, binary, config, mediaAPI)

	report, err := s.ReapplyConfig(t.Context())

	if err != nil {
		t.Fatalf("ReapplyConfig after restart: %v", err)
	}
	if report.PathsAdded != 1 || report.GlobalKeys != 1 {
		t.Errorf("report = %+v, want the channel path and the global log level restored", report)
	}
	assertRealPathSetting(t, s, created.Path, "runOnInit", realRunOnInit)
	assertRealPathSetting(t, s, "yamlcam", "runOnInit", "")

	again, err := s.ReapplyConfig(t.Context())
	if err != nil || again.Changed() {
		t.Errorf("second ReapplyConfig = %+v, err %v; want no write", again, err)
	}
}

// realMediaMTX is a MediaMTX process that tests can stop and start again on the same ports.
type realMediaMTX struct{ cmd *exec.Cmd }

// freeLoopback returns a loopback address whose port was free a moment ago.
func freeLoopback(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer l.Close()
	return l.Addr().String()
}

// writeRealConfig writes a mediamtx.yml with one path of its own and an API on mediaAPI.
func writeRealConfig(t *testing.T, mediaAPI string) string {
	t.Helper()
	config := fmt.Sprintf(`logLevel: info
api: yes
apiAddress: %s
rtsp: no
rtmp: no
hls: no
webrtc: no
srt: no
playback: no
metrics: no
pprof: no
paths:
  yamlcam:
    source: publisher
`, mediaAPI)
	path := filepath.Join(t.TempDir(), "mediamtx.yml")
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatalf("writing config: %v", err)
	}
	return path
}

// startRealMediaMTX starts MediaMTX and stops it when the test ends.
func startRealMediaMTX(t *testing.T, binary, config, mediaAPI string) *realMediaMTX {
	t.Helper()
	m := &realMediaMTX{}
	m.restart(t, binary, config, mediaAPI)
	t.Cleanup(func() { m.stop(t) })
	return m
}

// restart stops MediaMTX when it runs and starts it again with the same config.
func (m *realMediaMTX) restart(t *testing.T, binary, config, mediaAPI string) {
	t.Helper()
	m.stop(t)
	m.cmd = exec.Command(binary, config)
	m.cmd.Dir = filepath.Dir(config)
	if err := m.cmd.Start(); err != nil {
		t.Fatalf("starting MediaMTX: %v", err)
	}
	waitForRealAPI(t, "http://"+mediaAPI+"/v3/info")
}

// stop interrupts MediaMTX and waits for it to exit, killing it when it does not.
func (m *realMediaMTX) stop(t *testing.T) {
	t.Helper()
	if m.cmd == nil || m.cmd.Process == nil {
		return
	}
	_ = m.cmd.Process.Signal(os.Interrupt)
	done := make(chan error, 1)
	go func() { done <- m.cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(realStopWait):
		_ = m.cmd.Process.Kill()
		<-done
	}
	m.cmd = nil
}

// waitForRealAPI polls url until MediaMTX answers.
func waitForRealAPI(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(realStartWait)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(realPollEvery)
	}
	t.Fatalf("MediaMTX API at %s did not answer", url)
}

// realServer builds a Server with a real store and a real MediaMTX client.
func realServer(t *testing.T, mediaAPI string) *Server {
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
	client := mtx.New(mtx.Endpoints{API: "http://" + mediaAPI}, mtx.Credentials{}, nil)
	return &Server{cfg: Config{Store: st, MTX: client, Clock: mediaFixedClock{}}}
}

// patchRealGlobal sends a global PATCH through the handler and requires success.
func patchRealGlobal(t *testing.T, s *Server, body string) {
	t.Helper()
	rec := serve(s.handleGlobalConfigPatch, patchRequest(body))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("global PATCH status = %d (body %s)", rec.Code, rec.Body.String())
	}
}

// assertRealPathSetting reads a path config from MediaMTX and checks one string setting.
func assertRealPathSetting(t *testing.T, s *Server, path, key, want string) {
	t.Helper()
	raw, err := s.cfg.MTX.PathConfig(t.Context(), path)
	if err != nil {
		t.Fatalf("reading path %s: %v", path, err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("decoding path %s: %v", path, err)
	}
	if got, _ := fields[key].(string); got != want {
		t.Errorf("path %s %s = %q, want %q", path, key, got, want)
	}
}
