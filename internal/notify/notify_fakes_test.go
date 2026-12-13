package notify

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// testEpoch is the start of every fake clock.
var testEpoch = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

// fakeClock is a Clock that moves only when a test advances it.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock { return &fakeClock{now: testEpoch} }

// Now returns the fake time.
func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// advance moves the fake time forward by d.
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// memStore is an in-memory Store. Missing keys answer store.ErrNotFound.
type memStore struct {
	mu     sync.Mutex
	values map[string][]byte
}

func newMemStore() *memStore { return &memStore{values: map[string][]byte{}} }

// SecretSetting returns the value under key, or store.ErrNotFound.
func (m *memStore) SecretSetting(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.values[key]
	if !ok {
		return nil, store.ErrNotFound
	}
	return append([]byte(nil), value...), nil
}

// PutSecretSetting stores value under key.
func (m *memStore) PutSecretSetting(_ context.Context, key string, value []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values[key] = append([]byte(nil), value...)
	return nil
}

// fakeSender records every message it is asked to send. Results are answered in order; after them it succeeds.
// When gate is set, Send blocks until the gate closes or the context ends.
type fakeSender struct {
	sent    chan Message
	results []error
	gate    chan struct{}
	mu      sync.Mutex
}

func newFakeSender(results ...error) *fakeSender {
	return &fakeSender{sent: make(chan Message, 100), results: results}
}

// Send records msg and answers the next scripted result.
func (f *fakeSender) Send(ctx context.Context, msg Message) error {
	if f.gate != nil {
		select {
		case <-f.gate:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	f.mu.Lock()
	var result error
	if len(f.results) > 0 {
		result, f.results = f.results[0], f.results[1:]
	}
	f.mu.Unlock()
	f.sent <- msg
	return result
}

// fakeDoc is a Document whose sender is a fakeSender and whose validation is scripted.
type fakeDoc struct {
	Filter
	sender     Sender
	validation error
}

// Validate returns the scripted validation error.
func (d *fakeDoc) Validate() error { return d.validation }

// Secrets has none.
func (d *fakeDoc) Secrets() []*string { return nil }

// Sender returns the fake sender.
func (d *fakeDoc) Sender() Sender { return d.sender }

// enabledDoc returns a fake document that sends the online and offline events on every channel.
func enabledDoc(sender Sender) *fakeDoc {
	return &fakeDoc{Filter: Filter{Enabled: true, Events: []string{string(monitor.KindOnline), string(monitor.KindOffline)}}, sender: sender}
}

// errFake is a generic failure for scripted results.
var errFake = errors.New("provider said no")
