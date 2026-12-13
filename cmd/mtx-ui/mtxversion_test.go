package main

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newMediaMTXInfoServer answers MediaMTX's /v3/info with the given version string.
func newMediaMTXInfoServer(t *testing.T, version string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/info" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"` + version + `","started":"2026-01-01T00:00:00Z"}`))
	}))
	t.Cleanup(server.Close)
	return server
}

// versionLogger writes text log lines into a buffer the test can read.
func versionLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, nil)), &buf
}

// settingsForMediaMTXAPI returns settings whose MediaMTX API points at url.
func settingsForMediaMTXAPI(t *testing.T, url string) settings {
	t.Helper()
	return settings{
		dataDir: t.TempDir(),
		mtxAPI:  url,
	}
}

func TestMinorOfVersionReturnsMajorAndMinor(t *testing.T) {
	cases := []struct {
		version string
		want    string
	}{
		{"v1.22.1", "1.22"},
		{"1.21.4", "1.21"},
		{"v1.19.3", "1.19"},
		{"v1.22", "1.22"},
		{"unknown", ""},
		{"", ""},
	}
	for _, tc := range cases {
		got := minorOfVersion(tc.version)
		if got != tc.want {
			t.Errorf("minorOfVersion(%q) = %q, want %q", tc.version, got, tc.want)
		}
	}
}

func TestIsSupportedMediaMTXVersionAcceptsOnlyFullyWorkingMinors(t *testing.T) {
	cases := []struct {
		version string
		want    bool
	}{
		{"v1.22.1", true},
		{"v1.21.4", true},
		{"v1.20.1", false},
		{"v1.19.3", false},
		{"v1.18.2", false},
		{"v1.23.0", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isSupportedMediaMTXVersion(tc.version); got != tc.want {
			t.Errorf("isSupportedMediaMTXVersion(%q) = %v, want %v", tc.version, got, tc.want)
		}
	}
}

func TestLogMediaMTXVersionLogsSupportedVersionWithoutWarning(t *testing.T) {
	server := newMediaMTXInfoServer(t, "v1.22.1")
	logger, buf := versionLogger()

	logMediaMTXVersion(context.Background(), settingsForMediaMTXAPI(t, server.URL), logger)

	out := buf.String()
	if !strings.Contains(out, "MediaMTX version") || !strings.Contains(out, "version=v1.22.1") {
		t.Fatalf("log = %q, want the MediaMTX version line", out)
	}
	if strings.Contains(out, "level=WARN") {
		t.Fatalf("log = %q, want no WARN for a supported version", out)
	}
}

func TestLogMediaMTXVersionWarnsForUnsupportedVersion(t *testing.T) {
	server := newMediaMTXInfoServer(t, "v1.23.0")
	logger, buf := versionLogger()

	logMediaMTXVersion(context.Background(), settingsForMediaMTXAPI(t, server.URL), logger)

	out := buf.String()
	if !strings.Contains(out, "level=WARN") || !strings.Contains(out, "version=v1.23.0") {
		t.Fatalf("log = %q, want a WARN naming v1.23.0", out)
	}
}

func TestLogMediaMTXVersionContinuesWhenMediaMTXDoesNotAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	server.Close()
	logger, buf := versionLogger()

	logMediaMTXVersion(context.Background(), settingsForMediaMTXAPI(t, server.URL), logger)

	out := buf.String()
	if !strings.Contains(out, "unknown") {
		t.Fatalf("log = %q, want a line saying the MediaMTX version is unknown", out)
	}
	if strings.Contains(out, "level=ERROR") {
		t.Fatalf("log = %q, want no ERROR when MediaMTX does not answer", out)
	}
}

// newMediaMTXInfoBehindCallback answers /v3/info with 401 until the callback listener accepts a
// connection, the way MediaMTX refuses API calls until mtx-ui's auth callback is reachable.
func newMediaMTXInfoBehindCallback(t *testing.T, callbackAddr, version string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !listenerAccepts(callbackAddr) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"` + version + `"}`))
	}))
	t.Cleanup(server.Close)
	return server
}

// listenerAccepts reports whether a TCP connection to addr succeeds.
func listenerAccepts(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func TestServeChecksMediaMTXVersionOnlyAfterCallbackListenerIsBound(t *testing.T) {
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.tlsSelfSigned = false
	cfg.listen = freeLoopbackAddr(t)
	cfg.callbackListen = freeLoopbackAddr(t)
	mediamtx := newMediaMTXInfoBehindCallback(t, cfg.callbackListen, "v1.22.1")
	cfg.mtxAPI = mediamtx.URL
	var logs lockedBuffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, cfg, keyBox(t, cfg), &logs) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	waitForHealth(t, "http://"+cfg.listen+"/api/v1/health")

	out := logs.String()
	if strings.Contains(out, "MediaMTX version unknown") {
		t.Fatalf("version check ran before the callback listener was bound:\n%s", out)
	}
	if !strings.Contains(out, "version=v1.22.1") {
		t.Fatalf("serve did not log the MediaMTX version:\n%s", out)
	}
}
