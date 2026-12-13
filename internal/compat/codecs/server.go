//go:build codecmatrix

package codecs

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

// binaryEnv names the environment variable that holds the MediaMTX binary path.
const binaryEnv = "MTXUI_MEDIAMTX_BIN"

// serverLogName is the file, inside the server's directory, that receives MediaMTX's log.
const serverLogName = "mediamtx.log"

const (
	loopbackHost   = "127.0.0.1"
	readyTimeout   = 15 * time.Second
	readyPoll      = 100 * time.Millisecond
	requestTimeout = 30 * time.Second
	stopGrace      = 5 * time.Second
	configFileMode = 0o600
	logTailBytes   = 4000
)

// server is one MediaMTX instance on free loopback ports, shared by every run of the matrix.
type server struct {
	dir       string
	ports     serverPorts
	endpoints mtx.Endpoints
	client    *mtx.Client
}

// startServer starts MediaMTX with the matrix configuration and stops it when the test ends.
// It skips the test when MTXUI_MEDIAMTX_BIN is not set.
func startServer(t *testing.T) *server {
	t.Helper()
	binary := os.Getenv(binaryEnv)
	if binary == "" {
		t.Skipf("set %s to a MediaMTX binary to run the codec matrix", binaryEnv)
	}
	srv := newServer(t)
	configPath := filepath.Join(srv.dir, "mediamtx.yml")
	if err := os.WriteFile(configPath, []byte(serverConfig(srv.ports)), configFileMode); err != nil {
		t.Fatal(err)
	}
	logFile, err := os.Create(filepath.Join(srv.dir, serverLogName))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, configPath)
	cmd.Dir, cmd.Stdout, cmd.Stderr = srv.dir, logFile, logFile
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting MediaMTX: %v", err)
	}
	t.Cleanup(func() { stopProcess(cmd); logFile.Close() })
	if err := waitForHTTP(srv.endpoints.API + "/v3/info"); err != nil {
		t.Fatalf("%v; MediaMTX log tail:\n%s", err, srv.logTail())
	}
	return srv
}

// logTail returns the last part of the server's log, for a failure message.
func (s *server) logTail() string {
	data, _ := os.ReadFile(filepath.Join(s.dir, serverLogName))
	if len(data) > logTailBytes {
		data = data[len(data)-logTailBytes:]
	}
	return string(data)
}

// newServer picks free ports and a fresh directory for one instance.
func newServer(t *testing.T) *server {
	t.Helper()
	dir := t.TempDir()
	ports := serverPorts{
		API:        tcpAddr(t),
		Playback:   tcpAddr(t),
		RTSP:       tcpAddr(t),
		RTMP:       tcpAddr(t),
		SRT:        udpAddr(t),
		RecordPath: filepath.Join(dir, "recordings", "%path", "%Y-%m-%d_%H-%M-%S-%f"),
	}
	endpoints := mtx.Endpoints{API: "http://" + ports.API, Playback: "http://" + ports.Playback}
	return &server{
		dir:       dir,
		ports:     ports,
		endpoints: endpoints,
		client:    mtx.New(endpoints, mtx.Credentials{}, &http.Client{Timeout: requestTimeout}),
	}
}

// addrFor returns the loopback address MediaMTX listens on for protocol.
func (s *server) addrFor(protocol Protocol) string {
	switch protocol.ID {
	case protocolRTSP.ID:
		return s.ports.RTSP
	case protocolRTMP.ID:
		return s.ports.RTMP
	default:
		return s.ports.SRT
	}
}

// tcpAddr returns a free loopback TCP address.
func tcpAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", net.JoinHostPort(loopbackHost, "0"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// udpAddr returns a free loopback UDP address, for SRT.
func udpAddr(t *testing.T) string {
	t.Helper()
	c, err := net.ListenPacket("udp", net.JoinHostPort(loopbackHost, "0"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().String()
}

// waitForHTTP polls url until it answers 200, and returns an error after readyTimeout.
func waitForHTTP(url string) error {
	deadline := time.Now().Add(readyTimeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(readyPoll)
	}
	return fmt.Errorf("%s did not answer 200 within %s", url, readyTimeout)
}

// stopProcess asks cmd to exit, and kills it if it has not exited after stopGrace.
func stopProcess(cmd *exec.Cmd) {
	_ = cmd.Process.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(stopGrace):
		_ = cmd.Process.Kill()
		<-done
	}
}
