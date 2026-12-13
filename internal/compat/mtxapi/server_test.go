package mtxapi

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// addresses are the host:port of every listener of one MediaMTX instance.
type addresses struct {
	api, playback, webrtc, metrics, rtsp, rtsps, rtmp, rtmps, srt, hls, moq, moqQUIC, webrtcUDP string
}

// server is a running MediaMTX started by a test.
type server struct {
	addr   addresses
	dir    string // holds the config, log and recordings
	cfg    string
	extra  string // YAML appended to the base configuration
	cmd    *exec.Cmd
	exited chan struct{}
	log    *os.File
}

// newAddresses reserves a free loopback address for every listener.
func newAddresses(t *testing.T) addresses {
	t.Helper()
	return addresses{
		api: freeAddr(t), playback: freeAddr(t), webrtc: freeAddr(t), metrics: freeAddr(t),
		rtsp: freeAddr(t), rtsps: freeAddr(t), rtmp: freeAddr(t), rtmps: freeAddr(t), srt: freeAddr(t),
		hls: freeAddr(t), moq: freeAddr(t), moqQUIC: freeAddr(t), webrtcUDP: freeUDPAddr(t),
	}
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

// freeUDPAddr returns a loopback UDP host:port that is free right now.
func freeUDPAddr(t *testing.T) string {
	t.Helper()
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().String()
}

// requireBinary skips the test unless MTXUI_MEDIAMTX_BIN is set and names a file.
func requireBinary(t *testing.T) string {
	t.Helper()
	binary := os.Getenv(binaryEnv)
	if binary == "" {
		t.Skipf("set %s to a MediaMTX binary to run these tests", binaryEnv)
	}
	return binary
}

// requireTool skips the test when the named program is not on PATH.
func requireTool(t *testing.T, name string) {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Skipf("%s is needed for this test", name)
	}
}

// startServer starts MediaMTX with the base configuration followed by extraYAML, and stops it
// when the test ends.
func startServer(t *testing.T, extraYAML string) *server {
	t.Helper()
	return startServerWith(t, t.TempDir(), newAddresses(t), extraYAML)
}

// bindAttempts is how many times a start is retried with fresh ports. A port reserved by
// freeAddr can be taken by another process before MediaMTX binds it.
const bindAttempts = 3

// startServerWith starts MediaMTX in dir on addr, retrying with fresh ports when MediaMTX exits
// during startup. A restart reuses dir and addr.
func startServerWith(t *testing.T, dir string, addr addresses, extraYAML string) *server {
	t.Helper()
	srv := &server{addr: addr, dir: dir, extra: extraYAML}
	srv.cfg = filepath.Join(dir, "mediamtx.yml")
	for attempt := 1; ; attempt++ {
		writeFile(t, srv.cfg, srv.config())
		srv.start(t, requireBinary(t))
		t.Cleanup(func() { srv.stop(t) })
		if srv.waitStarted(t) {
			return srv
		}
		srv.stop(t)
		if attempt == bindAttempts {
			t.Fatalf("MediaMTX exited %d times during startup; last log:\n%s", attempt, srv.logTail())
		}
		srv.addr = newAddresses(t)
	}
}

// api returns the control API base URL.
func (s *server) api() string { return "http://" + s.addr.api }

// client returns an mtx client for every endpoint of this instance.
func (s *server) client() *mtx.Client {
	endpoints := mtx.Endpoints{
		API:      s.api(),
		Playback: "http://" + s.addr.playback,
		WebRTC:   "http://" + s.addr.webrtc,
		Metrics:  "http://" + s.addr.metrics,
	}
	return mtx.New(endpoints, mtx.Credentials{}, &http.Client{Timeout: requestWait})
}

// defaultPaths is the path section used when a test gives no YAML of its own.
const defaultPaths = "paths:\n  all_others:\n"

// config is the base YAML: every server on its own loopback port, followed by the extra YAML.
func (s *server) config() string {
	a := s.addr
	extra := s.extra
	if extra == "" {
		extra = defaultPaths
	}
	return fmt.Sprintf(`logLevel: info
api: yes
apiAddress: %s
metrics: yes
metricsAddress: %s
playback: yes
playbackAddress: %s
rtsp: yes
rtspTransports: [tcp]
rtspAddress: %s
rtspsAddress: %s
rtspEncryption: "optional"
rtspServerKey: %s
rtspServerCert: %s
rtmp: yes
rtmpAddress: %s
rtmpsAddress: %s
rtmpEncryption: "optional"
rtmpServerKey: %s
rtmpServerCert: %s
srt: yes
srtAddress: %s
hls: yes
hlsAddress: %s
webrtc: yes
webrtcAddress: %s
webrtcLocalUDPAddress: %s
webrtcLocalTCPAddress: ""
moq: yes
moqHTTP2Address: %s
moqHTTP3Address: %s
moqQUICAddress: %s
moqServerKey: %s
moqServerCert: %s
%s`, a.api, a.metrics, a.playback, a.rtsp, a.rtsps, s.keyPath(), s.certPath(), a.rtmp, a.rtmps,
		s.keyPath(), s.certPath(), a.srt, a.hls, a.webrtc, a.webrtcUDP, a.moq, a.moq, a.moqQUIC,
		s.keyPath(), s.certPath(), extra)
}

// keyPath and certPath name the self-signed certificate used by the encrypted listeners.
func (s *server) keyPath() string  { return filepath.Join(s.dir, "server.key") }
func (s *server) certPath() string { return filepath.Join(s.dir, "server.crt") }

// start launches the process; its log goes to mediamtx.log in the server directory.
func (s *server) start(t *testing.T, binary string) {
	t.Helper()
	s.ensureCertificate(t)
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

// ensureCertificate creates the self-signed certificate for the encrypted listeners, once.
func (s *server) ensureCertificate(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(s.certPath()); err == nil {
		return
	}
	requireTool(t, "openssl")
	out, err := exec.Command("openssl", "req", "-x509", "-newkey", "ec", "-pkeyopt", "ec_paramgen_curve:prime256v1",
		"-nodes", "-keyout", s.keyPath(), "-out", s.certPath(), "-days", "1", "-subj", "/CN=localhost").CombinedOutput()
	if err != nil {
		t.Fatalf("creating certificate: %v\n%s", err, out)
	}
}

// waitReady waits until the control API answers, and fails the test if MediaMTX exits first.
func (s *server) waitReady(t *testing.T) {
	t.Helper()
	if !s.waitStarted(t) {
		t.Fatal("MediaMTX exited before its API answered")
	}
}

// waitStarted waits until the control API answers. It returns false at once if MediaMTX exits.
func (s *server) waitStarted(t *testing.T) bool {
	t.Helper()
	waitFor(t, readyTimeout, func() bool {
		return httpStatus(s.api()+"/v3/info") == http.StatusOK || s.hasExited()
	}, "MediaMTX API did not answer")
	return !s.hasExited()
}

// logTail returns the last part of the MediaMTX log.
func (s *server) logTail() string {
	data, _ := os.ReadFile(filepath.Join(s.dir, "mediamtx.log"))
	if len(data) > logTailBytes {
		data = data[len(data)-logTailBytes:]
	}
	return string(data)
}

// hasExited reports whether the MediaMTX process has ended.
func (s *server) hasExited() bool {
	select {
	case <-s.exited:
		return true
	default:
		return false
	}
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
		t.Logf("MediaMTX log tail:\n%s", s.logTail())
	}
}

// restart stops MediaMTX and starts it again with the same directory, addresses and YAML.
func (s *server) restart(t *testing.T) {
	t.Helper()
	s.stop(t)
	s.start(t, requireBinary(t))
	s.waitReady(t)
}
