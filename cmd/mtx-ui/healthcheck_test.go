package main

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"
)

// healthReadyWait bounds how long a test waits for a started server to pass its health check.
const healthReadyWait = 15 * time.Second

// waitForCheck polls checkHealth until it passes or healthReadyWait ends, and returns the last result.
func waitForCheck(cfg settings) error {
	deadline := time.Now().Add(healthReadyWait)
	var err error
	for time.Now().Before(deadline) {
		if err = checkHealth(context.Background(), cfg); err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return err
}

func TestHealthURLUsesLoopbackWhenListenHostIsUnspecified(t *testing.T) {
	cases := map[string]string{
		"0.0.0.0:8080":   "http://127.0.0.1:8080/api/v1/health",
		"[::]:8080":      "http://127.0.0.1:8080/api/v1/health",
		":8080":          "http://127.0.0.1:8080/api/v1/health",
		"192.0.2.4:9000": "http://192.0.2.4:9000/api/v1/health",
		"localhost:8080": "http://localhost:8080/api/v1/health",
	}
	for listen, want := range cases {
		if got := healthURL(settings{listen: listen}); got != want {
			t.Errorf("healthURL(%q) = %q, want %q", listen, got, want)
		}
	}
}

func TestHealthURLUsesHTTPSWhenTLSIsConfigured(t *testing.T) {
	got := healthURL(settings{listen: "127.0.0.1:8443", tlsSelfSigned: true})

	if want := "https://127.0.0.1:8443/api/v1/health"; got != want {
		t.Fatalf("healthURL = %q, want %q", got, want)
	}
}

func TestHealthcheckPassesAgainstRunningPlainServer(t *testing.T) {
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.tlsSelfSigned = false
	cfg.listen = freeLoopbackAddr(t)
	startServe(t, cfg)

	if err := waitForCheck(cfg); err != nil {
		t.Fatalf("checkHealth against plain server: %v", err)
	}
}

func TestHealthcheckPassesAgainstSelfSignedServerUsingItsCertificate(t *testing.T) {
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.listen = freeLoopbackAddr(t)
	startServe(t, cfg)

	if err := waitForCheck(cfg); err != nil {
		t.Fatalf("checkHealth against self-signed server: %v", err)
	}
}

func TestHealthcheckRefusesSelfSignedCertificateFromAnotherDataDir(t *testing.T) {
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.listen = freeLoopbackAddr(t)
	startServe(t, cfg)
	if err := waitForCheck(cfg); err != nil {
		t.Fatalf("server did not become healthy: %v", err)
	}
	other := cfg
	other.dataDir = t.TempDir()
	if _, err := ensureSelfSigned(filepath.Join(other.dataDir, tlsDirName), "127.0.0.1", time.Now()); err != nil {
		t.Fatalf("ensureSelfSigned: %v", err)
	}

	err := checkHealth(context.Background(), other)

	if err == nil {
		t.Fatal("checkHealth trusted a certificate that did not serve the listener")
	}
}

func TestHealthcheckVerifiesAgainstTLSCertFileGivenToServer(t *testing.T) {
	certDir := t.TempDir()
	material, err := ensureSelfSigned(filepath.Join(certDir, tlsDirName), "127.0.0.1", time.Now())
	if err != nil {
		t.Fatalf("ensureSelfSigned: %v", err)
	}
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.tlsSelfSigned = false
	cfg.tlsCert, cfg.tlsKey = material.CertFile, material.KeyFile
	cfg.listen = freeLoopbackAddr(t)
	startServe(t, cfg)

	if err := waitForCheck(cfg); err != nil {
		t.Fatalf("checkHealth against --tls-cert server: %v", err)
	}
}

func TestHealthcheckFailsWhenNothingListens(t *testing.T) {
	cfg := settings{listen: freeLoopbackAddr(t), dataDir: t.TempDir()}

	if err := checkHealth(context.Background(), cfg); err == nil {
		t.Fatal("checkHealth passed with no server listening")
	}
}

func TestRunHealthcheckExitsZeroWhenServerAnswers(t *testing.T) {
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.tlsSelfSigned = false
	cfg.listen = freeLoopbackAddr(t)
	startServe(t, cfg)
	if err := waitForCheck(cfg); err != nil {
		t.Fatalf("server did not become healthy: %v", err)
	}
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"healthcheck", "--listen", cfg.listen, "--data", cfg.dataDir}, &stdout, &stderr)

	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %s; want 0", code, stderr.String())
	}
}

func TestRunHealthcheckExitsOneWithReasonWhenServerIsDown(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"healthcheck", "--listen", freeLoopbackAddr(t), "--data", t.TempDir()}, &stdout, &stderr)

	if code != exitFailure || stderr.Len() == 0 {
		t.Fatalf("exit = %d, stderr = %q; want 1 with a reason", code, stderr.String())
	}
}
