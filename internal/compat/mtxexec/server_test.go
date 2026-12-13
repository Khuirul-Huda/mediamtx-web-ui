package mtxexec

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// server is a running MediaMTX started by a test.
type server struct {
	api    string // control API base URL, e.g. http://127.0.0.1:40000
	rtsp   string // RTSP host:port
	dir    string // holds the config, log and recordings
	cmd    *exec.Cmd
	exited chan struct{} // closed once the process has been waited for
	log    *os.File
	cfg    string
}

// freeAddr returns a loopback host:port that is free right now.
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// baseConfig enables only the RTSP and control API servers, on the given addresses.
func baseConfig(apiAddr, rtspAddr string) string {
	return fmt.Sprintf(`logLevel: info
api: yes
apiAddress: %s
metrics: no
playback: no
rtsp: yes
rtspTransports: [tcp]
rtspAddress: %s
rtmp: no
srt: no
hls: no
webrtc: no
moq: no
`, apiAddr, rtspAddr)
}

// startServer starts MediaMTX on free loopback ports with baseConfig followed by extraYAML. It
// skips the test when MTXUI_MEDIAMTX_BIN is unset and stops MediaMTX when the test ends.
func startServer(t *testing.T, extraYAML string) *server {
	t.Helper()
	return startServerOn(t, freeAddr(t), extraYAML)
}

// bindAttempts is how many times a start is retried with a fresh API port. A port reserved by
// freeAddr can be taken by another process before MediaMTX binds it.
const bindAttempts = 3

// startServerOn is startServer with the RTSP address chosen by the caller, so that hook
// commands can name it before MediaMTX starts. The API port is retried when MediaMTX exits.
func startServerOn(t *testing.T, rtspAddr, extraYAML string) *server {
	t.Helper()
	dir := t.TempDir()
	srv := &server{rtsp: rtspAddr, dir: dir}
	srv.cfg = filepath.Join(dir, "mediamtx.yml")
	for attempt := 1; ; attempt++ {
		apiAddr := freeAddr(t)
		srv.api = "http://" + apiAddr
		writeFile(t, srv.cfg, baseConfig(apiAddr, rtspAddr)+extraYAML)
		srv.start(t, requireBinary(t))
		t.Cleanup(func() { srv.stop(t) })
		if srv.waitStarted() {
			return srv
		}
		srv.stop(t)
		if attempt == bindAttempts {
			t.Fatalf("MediaMTX exited %d times during startup", attempt)
		}
	}
}

// waitStarted waits until the control API answers. It returns false at once if MediaMTX exits.
func (s *server) waitStarted() bool {
	deadline := time.Now().Add(readyTimeout)
	for time.Now().Before(deadline) {
		if httpStatus(s.api+"/v3/info") == http.StatusOK {
			return true
		}
		select {
		case <-s.exited:
			return false
		case <-time.After(pollInterval):
		}
	}
	return false
}

// start starts the process; the log goes to mediamtx.log in the server directory.
func (s *server) start(t *testing.T, binary string) {
	t.Helper()
	logFile, err := os.Create(filepath.Join(s.dir, "mediamtx.log"))
	if err != nil {
		t.Fatal(err)
	}
	s.log = logFile
	s.cmd = exec.Command(binary, s.cfg)
	s.cmd.Dir = s.dir
	s.cmd.Stdout, s.cmd.Stderr = logFile, logFile
	if err := s.cmd.Start(); err != nil {
		t.Fatalf("starting MediaMTX: %v", err)
	}
	s.exited = make(chan struct{})
	go func() { _ = s.cmd.Wait(); close(s.exited) }()
}

// stop interrupts MediaMTX, waits for it to exit and dumps the log tail when the test failed.
func (s *server) stop(t *testing.T) {
	t.Helper()
	if s.cmd == nil || s.cmd.Process == nil {
		return
	}
	_ = s.cmd.Process.Signal(os.Interrupt)
	select {
	case <-s.exited:
	case <-time.After(stopTimeout):
		_ = s.cmd.Process.Kill()
		<-s.exited
	}
	s.log.Close()
	if t.Failed() {
		data, _ := os.ReadFile(filepath.Join(s.dir, "mediamtx.log"))
		if len(data) > logTailBytes {
			data = data[len(data)-logTailBytes:]
		}
		t.Logf("MediaMTX log tail:\n%s", data)
	}
}
