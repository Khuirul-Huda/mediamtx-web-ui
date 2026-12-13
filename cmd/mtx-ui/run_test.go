package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// lockedBuffer is a buffer that concurrent loggers may write to.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// freeLoopbackAddr returns an address on 127.0.0.1 that was free a moment ago.
func freeLoopbackAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("finding a free port: %v", err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

func TestRunPrintsVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"version"}, &stdout, &stderr)

	if code != exitOK || stdout.String() != version+"\n" {
		t.Fatalf("code %d, stdout %q; want 0 and the version", code, stdout.String())
	}
}

func TestRunRejectsUnknownCommandWithUsageCode(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"frobnicate"}, &stdout, &stderr)

	if code != exitUsage {
		t.Fatalf("exit code = %d, want %d", code, exitUsage)
	}
}

func TestRunRejectsRemoteAuthOffWithUsageCode(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"--auth", "off", "--listen", "0.0.0.0:8080"}, &stdout, &stderr)

	if code != exitUsage || !strings.Contains(stderr.String(), "--allow-remote-without-auth") {
		t.Fatalf("code %d, stderr %q; want usage error naming the opt-in flag", code, stderr.String())
	}
}

func TestRunHelpExitsZero(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"-h"}, &stdout, &stderr)

	if code != exitOK || !strings.Contains(stderr.String(), "-listen") {
		t.Fatalf("code %d; want 0 and the flag list on stderr", code)
	}
}

func TestRunServesUntilContextEndsThenExitsZero(t *testing.T) {
	addr := freeLoopbackAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stdout bytes.Buffer
	var stderr lockedBuffer
	done := make(chan int, 1)
	go func() {
		args := []string{"--listen", addr, "--callback-listen", freeLoopbackAddr(t), "--data", t.TempDir(), "--mtx-api", "http://127.0.0.1:1"}
		done <- run(ctx, args, &stdout, &stderr)
	}()

	waitForHealth(t, "http://"+addr+"/api/v1/health")
	cancel()

	select {
	case code := <-done:
		if code != exitOK {
			t.Fatalf("exit code = %d, stderr = %s; want 0", code, stderr.String())
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return after its context ended")
	}
	setupLine := regexp.MustCompile(`First run: open http://` + regexp.QuoteMeta(addr) + `/#/setup\?token=\S+ to create the admin account\.`)
	if !setupLine.MatchString(stderr.String()) {
		t.Fatalf("stderr = %s, want the one-line first-run setup link", stderr.String())
	}
}

// waitForHealth polls url until it answers 200 or the test times out.
func waitForHealth(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s did not answer 200", url)
}
