package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

var (
	setupTokenPattern  = regexp.MustCompile(`token=(\S+) to create the admin account`)
	enrollTokenPattern = regexp.MustCompile(`token=([^&\s"]+)`)
)

const (
	publishTimeout  = 30 * time.Second
	readyTimeout    = 20 * time.Second
	publishDuration = "30"
)

// startProcess runs binary with the config file and stops it when the test ends.
func startProcess(t *testing.T, binary, config string) {
	t.Helper()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "mediamtx.yml")
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatalf("writing MediaMTX config: %v", err)
	}
	var output lockedBuffer
	cmd := exec.Command(binary, configPath)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &output, &output
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting MediaMTX: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if t.Failed() {
			t.Logf("MediaMTX output: %s", output.String())
		}
	})
}

// waitForMediaMTX polls MediaMTX's API with the service credential until it answers 200.
// The credential makes MediaMTX ask mtx-ui's callback, so this also proves the callback works.
func waitForMediaMTX(t *testing.T, apiBase string) {
	t.Helper()
	deadline := time.Now().Add(readyTimeout)
	for time.Now().Before(deadline) {
		if status := serviceGET(apiBase + "/v3/paths/list"); status == http.StatusOK {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("MediaMTX at %s did not accept the service credential within %s", apiBase, readyTimeout)
}

// serviceGET returns the status of a MediaMTX API GET made with the service credential, or 0 on error.
func serviceGET(url string) int {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0
	}
	req.SetBasicAuth(serviceUser, servicePass)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// publishArgs is the ffmpeg command line that publishes a synthetic signal over RTSP/TCP.
func publishArgs(rtspURL string) []string {
	return []string{"-hide_banner", "-loglevel", "error", "-re",
		"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000",
		"-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency", "-g", "25", "-pix_fmt", "yuv420p",
		"-c:a", "libopus", "-t", publishDuration, "-f", "rtsp", "-rtsp_transport", "tcp", rtspURL}
}

// startPublisher starts ffmpeg and returns a channel that receives its exit error when it ends.
func startPublisher(t *testing.T, rtspURL string) <-chan error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, "ffmpeg", publishArgs(rtspURL)...)
	var stderr lockedBuffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting ffmpeg: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	return exited
}

// assertPublishFails checks that ffmpeg is refused for rtspURL.
func assertPublishFails(t *testing.T, rtspURL string) {
	t.Helper()
	select {
	case err := <-startPublisher(t, rtspURL):
		if err == nil {
			t.Fatal("publish with a wrong password succeeded")
		}
	case <-time.After(publishTimeout):
		t.Fatal("publish with a wrong password did not finish")
	}
}

// assertPublishSucceeds checks that ffmpeg publishes to rtspURL and the path comes online in mtx-ui.
func assertPublishSucceeds(t *testing.T, rtspURL string, admin *apiClient) {
	t.Helper()
	exited := startPublisher(t, rtspURL)
	deadline := time.Now().Add(readyTimeout)
	for time.Now().Before(deadline) {
		if pathOnline(admin) {
			return
		}
		select {
		case err := <-exited:
			t.Fatalf("publish with the operator token ended early: %v", err)
		case <-time.After(200 * time.Millisecond):
		}
	}
	t.Fatalf("path %s did not come online with the operator token", realStreamPath)
}

// pathOnline asks mtx-ui whether the stream path is online.
func pathOnline(admin *apiClient) bool {
	status, data := admin.call(req(http.MethodGet, "/api/v1/paths/"+realStreamPath, nil))
	if status != http.StatusOK {
		return false
	}
	var path struct {
		Online bool `json:"online"`
	}
	return json.Unmarshal(data, &path) == nil && path.Online
}
