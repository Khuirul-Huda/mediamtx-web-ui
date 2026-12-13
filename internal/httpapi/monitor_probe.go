package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// Probe timing and naming.
const (
	probeWait        = 5 * time.Second
	probePathPrefix  = "mtxui-probe-"
	probeSuffixBytes = 4
)

// probeBoard lets an enabling request wait for the probe hook that MediaMTX runs for its path. A probe is
// accepted only for a path that is waiting, so nothing else can use the probe route.
type probeBoard struct {
	mu      sync.Mutex
	waiting map[string]chan struct{}
}

// expect registers path and returns a channel that closes when the probe for path arrives.
func (b *probeBoard) expect(path string) <-chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.waiting == nil {
		b.waiting = make(map[string]chan struct{})
	}
	arrived := make(chan struct{})
	b.waiting[path] = arrived
	return arrived
}

// arrive closes the wait for path and reports whether one was registered.
func (b *probeBoard) arrive(path string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	arrived, ok := b.waiting[path]
	if !ok {
		return false
	}
	delete(b.waiting, path)
	close(arrived)
	return true
}

// forget removes the wait for path, if any.
func (b *probeBoard) forget(path string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.waiting, path)
}

// answerProbe accepts a probe for a waiting path and refuses any other.
func (s *Server) answerProbe(w http.ResponseWriter, path string) {
	if !s.probes.arrive(path) {
		writeError(w, http.StatusNotFound, "no probe is waiting for this path")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// probeModes lists the hook modes to try, the most capable first.
func probeModes() []monitor.Mode {
	return []monitor.Mode{monitor.ModeExtended, monitor.ModeBasic}
}

// probeFailureMessage is the refusal when no probe reaches mtx-ui in any mode.
func probeFailureMessage(base string) string {
	return fmt.Sprintf(probeFailedMessage, base)
}

// probeOnce adds a temporary path whose runOnInit posts the probe, waits for it, and removes the path. It
// reports whether the probe arrived. The path is removed even when the wait fails.
func (s *Server) probeOnce(ctx context.Context, setup monitor.Setup) (bool, error) {
	name, err := newProbePath()
	if err != nil {
		return false, err
	}
	arrived := s.probes.expect(name)
	defer s.probes.forget(name)
	conf, err := encodeObject(map[string]json.RawMessage{
		"runOnInit": encodeScalar(monitor.Command(setup, monitor.KindProbe, name)),
	})
	if err != nil {
		return false, err
	}
	if err := s.cfg.MTX.AddPathConfig(ctx, name, conf); err != nil {
		return false, err
	}
	ok := waitForProbe(ctx, arrived)
	if err := s.deletePathConfig(context.WithoutCancel(ctx), name); err != nil {
		return false, err
	}
	return ok, nil
}

// waitForProbe waits up to probeWait for the probe, and reports false when it does not come or ctx ends.
func waitForProbe(ctx context.Context, arrived <-chan struct{}) bool {
	timer := time.NewTimer(probeWait)
	defer timer.Stop()
	select {
	case <-arrived:
		return true
	case <-timer.C:
		return false
	case <-ctx.Done():
		return false
	}
}

// newProbePath returns a probe path name with random hex, so two probes never share a path.
func newProbePath() (string, error) {
	suffix := make([]byte, probeSuffixBytes)
	if _, err := rand.Read(suffix); err != nil {
		return "", fmt.Errorf("creating probe path name: %w", err)
	}
	return probePathPrefix + hex.EncodeToString(suffix), nil
}
