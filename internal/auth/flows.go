package auth

import (
	"sync"
	"time"
)

// flowTTL is how long a login or registration waits for its second message.
const flowTTL = 60 * time.Second

// maxPendingFlows caps the flows held in memory at once.
const maxPendingFlows = 1024

// flowKind tells the second message of a flow which operation it completes.
type flowKind int

const (
	flowLogin flowKind = iota + 1
	flowSetup
	flowEnrollment
	flowPasswordChange
)

// pendingFlow is the server state between the two messages of an OPAQUE exchange.
type pendingFlow struct {
	kind         flowKind
	expires      time.Time
	userID       int64
	username     string
	credentialID []byte
	tokenHash    []byte // enrollment: SHA-256 of the enrollment token
	expectedMAC  []byte // login: the client MAC the KE3 must match
	fake         bool   // login: answered from a fake record; can never succeed
}

// flowTable holds pending flows in memory. It starts no goroutines; expired flows
// are removed when the table is touched.
type flowTable struct {
	mu    sync.Mutex
	flows map[string]pendingFlow
}

func newFlowTable() *flowTable {
	return &flowTable{flows: make(map[string]pendingFlow)}
}

// open stores f under a new random id that expires after flowTTL. It returns
// ErrBusy when maxPendingFlows flows are still open after expired ones are removed.
func (t *flowTable) open(now time.Time, f pendingFlow) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.evictExpired(now)
	if len(t.flows) >= maxPendingFlows {
		return "", ErrBusy
	}
	id, err := newFlowID()
	if err != nil {
		return "", err
	}
	f.expires = now.Add(flowTTL)
	t.flows[id] = f
	return id, nil
}

// take removes the flow with id and returns it. The flow is removed even when it
// has expired, so a flow can be used only once.
func (t *flowTable) take(now time.Time, id string) (pendingFlow, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	f, ok := t.flows[id]
	if !ok {
		return pendingFlow{}, ErrUnknownFlow
	}
	delete(t.flows, id)
	if !isLive(f, now) {
		return pendingFlow{}, ErrUnknownFlow
	}
	return f, nil
}

// sweep removes every expired flow.
func (t *flowTable) sweep(now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.evictExpired(now)
}

// evictExpired deletes expired flows. The caller must hold t.mu.
func (t *flowTable) evictExpired(now time.Time) {
	for id, f := range t.flows {
		if !isLive(f, now) {
			delete(t.flows, id)
		}
	}
}

func isLive(f pendingFlow, now time.Time) bool {
	return now.Before(f.expires)
}
