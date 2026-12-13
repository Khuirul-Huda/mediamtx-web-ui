package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"
)

// shutdownWait bounds how long a test waits for serve to return after its context ends.
const shutdownWait = 10 * time.Second

// startServe runs serve in the background and stops it when the test ends.
func startServe(t *testing.T, cfg settings) {
	t.Helper()
	box := keyBox(t, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, cfg, box, io.Discard) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("serve returned an error: %v", err)
			}
		case <-time.After(shutdownWait):
			t.Error("serve did not return after its context ended")
		}
	})
}

// postCallback sends a MediaMTX-style auth callback with the service credentials to url.
func postCallback(t *testing.T, url string) int {
	t.Helper()
	body := `{"user":"` + serviceUser + `","password":"` + servicePass + `","action":"read","path":"cam","protocol":"rtsp"}`
	resp, err := http.Post(url, "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestServeAnswersCallbacksOnlyOnCallbackListenerWhenConfigured(t *testing.T) {
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.tlsSelfSigned = false
	cfg.listen = freeLoopbackAddr(t)
	cfg.callbackListen = freeLoopbackAddr(t)
	startServe(t, cfg)
	waitForHealth(t, "http://"+cfg.listen+"/api/v1/health")

	mainStatus := postCallback(t, "http://"+cfg.listen+"/api/v1/mtx/auth")
	callbackStatus := postCallback(t, "http://"+cfg.callbackListen+"/api/v1/mtx/auth")

	if mainStatus != http.StatusNotFound {
		t.Errorf("main listener callback status = %d, want 404", mainStatus)
	}
	if callbackStatus != http.StatusOK {
		t.Errorf("callback listener status = %d, want 200", callbackStatus)
	}
}

func TestServeCallbackListenerServesNoUIRoute(t *testing.T) {
	cfg := stackSettingsFor(t, newFakeMediaMTX(t))
	cfg.tlsSelfSigned = false
	cfg.listen = freeLoopbackAddr(t)
	cfg.callbackListen = freeLoopbackAddr(t)
	startServe(t, cfg)
	waitForHealth(t, "http://"+cfg.listen+"/api/v1/health")

	resp, err := http.Get("http://" + cfg.callbackListen + "/api/v1/health")
	if err != nil {
		t.Fatalf("GET health on callback listener: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("callback listener GET /api/v1/health = %d, want 404", resp.StatusCode)
	}
}
