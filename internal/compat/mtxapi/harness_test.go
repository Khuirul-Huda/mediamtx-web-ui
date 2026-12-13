package mtxapi

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"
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
	requestWait  = 10 * time.Second
)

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

// mustNoError stops the test when err is not nil.
func mustNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// requestContext returns a context that ends after requestWait.
func requestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), requestWait)
	t.Cleanup(cancel)
	return ctx
}
