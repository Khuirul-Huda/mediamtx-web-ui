// Package mtxtest starts a real MediaMTX server and an ffmpeg publisher for
// integration tests. Tests that use it skip unless MTXUI_MEDIAMTX_BIN points
// at a MediaMTX binary (CI downloads a pinned, checksum-verified release).
package mtxtest

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// BinaryEnv names the environment variable that holds the MediaMTX binary path.
const BinaryEnv = "MTXUI_MEDIAMTX_BIN"

const (
	readyTimeout   = 15 * time.Second
	pollInterval   = 100 * time.Millisecond
	segmentLength  = "2s"
	logTailBytes   = 4000
	configFileMode = 0o600
)

// Instance is a running MediaMTX with every server on a free loopback port.
type Instance struct {
	API, Playback, WebRTC, Metrics, HLS string // base URLs
	RTSP                                    string // rtsp://host:port
	Dir                                     string // holds config, log and recordings
}

// Options adjusts the generated configuration.
type Options struct {
	// ExtraYAML is appended at the top level, e.g. authMethod settings.
	ExtraYAML string
}

// Start launches MediaMTX and waits until its API answers. It is stopped
// when the test ends. Without MTXUI_MEDIAMTX_BIN the test is skipped.
func Start(t *testing.T, opts Options) *Instance {
	t.Helper()
	binary := os.Getenv(BinaryEnv)
	if binary == "" {
		t.Skipf("set %s to a MediaMTX binary to run integration tests", BinaryEnv)
	}
	inst := newInstance(t)
	configPath := filepath.Join(inst.Dir, "mediamtx.yml")
	writeFile(t, configPath, inst.config(t, opts))
	logFile, err := os.Create(filepath.Join(inst.Dir, "mediamtx.log"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, configPath)
	cmd.Dir, cmd.Stdout, cmd.Stderr = inst.Dir, logFile, logFile
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting MediaMTX: %v", err)
	}
	t.Cleanup(func() { stop(cmd); logFile.Close(); reportLog(t, inst.Dir) })
	waitForHTTP(t, inst.API+"/v3/info")
	return inst
}

func newInstance(t *testing.T) *Instance {
	dir := t.TempDir()
	return &Instance{
		API:      "http://" + freeTCPAddr(t),
		Playback: "http://" + freeTCPAddr(t),
		WebRTC:   "http://" + freeTCPAddr(t),
		Metrics:  "http://" + freeTCPAddr(t),
		HLS:      "http://" + freeTCPAddr(t),
		RTSP:     "rtsp://" + freeTCPAddr(t),
		Dir:      dir,
	}
}

func (inst *Instance) config(t *testing.T, opts Options) string {
	host := func(base string) string { return base[len("http://"):] }
	return fmt.Sprintf(`logLevel: info
api: yes
apiAddress: %s
metrics: yes
metricsAddress: %s
playback: yes
playbackAddress: %s
pprof: no
rtsp: yes
rtspTransports: [tcp]
rtspAddress: %s
rtmp: no
srt: no
moq: no
hls: yes
hlsAddress: %s
webrtc: yes
webrtcAddress: %s
webrtcLocalUDPAddress: %s
webrtcLocalTCPAddress: ""
%s
pathDefaults:
  record: yes
  recordPath: %s
  recordSegmentDuration: %s
paths:
  all_others:
`, host(inst.API), host(inst.Metrics), host(inst.Playback), inst.RTSP[len("rtsp://"):],
		host(inst.HLS), host(inst.WebRTC), freeUDPAddr(t), opts.ExtraYAML,
		filepath.Join(inst.Dir, "recordings", "%path", "%Y-%m-%d_%H-%M-%S-%f"), segmentLength)
}

// Publish streams a synthetic H.264 + Opus test signal to path over RTSP
// until the test ends, and waits until MediaMTX reports the path online.
func (inst *Instance) Publish(t *testing.T, path string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-re",
		"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000",
		"-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency", "-g", "25", "-pix_fmt", "yuv420p",
		"-c:a", "libopus", "-f", "rtsp", "-rtsp_transport", "tcp", inst.RTSP+"/"+path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("starting ffmpeg: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		_ = cmd.Wait()
		if t.Failed() && stderr.Len() > 0 {
			t.Logf("ffmpeg: %s", stderr.String())
		}
	})
	waitForHTTP(t, inst.API+"/v3/paths/get/"+path)
}

func freeTCPAddr(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func freeUDPAddr(t *testing.T) string {
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().String()
}

func waitForHTTP(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(readyTimeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(pollInterval)
	}
	t.Fatalf("%s did not answer 200 within %s", url, readyTimeout)
}

func writeFile(t *testing.T, path, content string) {
	if err := os.WriteFile(path, []byte(content), configFileMode); err != nil {
		t.Fatal(err)
	}
}

func stop(cmd *exec.Cmd) {
	_ = cmd.Process.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
}

func reportLog(t *testing.T, dir string) {
	if !t.Failed() {
		return
	}
	data, _ := os.ReadFile(filepath.Join(dir, "mediamtx.log"))
	if len(data) > logTailBytes {
		data = data[len(data)-logTailBytes:]
	}
	t.Logf("MediaMTX log tail:\n%s", data)
}
