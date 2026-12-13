package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"

	alerts "github.com/Khuirul-Huda/mediamtx-web-ui/internal/notify"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// memSecrets is an in-memory notify.Store. It keeps values as they are, so tests can read what was stored.
type memSecrets struct {
	mu     sync.Mutex
	values map[string][]byte
}

// SecretSetting returns the value under key, or store.ErrNotFound.
func (m *memSecrets) SecretSetting(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.values[key]
	if !ok {
		return nil, store.ErrNotFound
	}
	return append([]byte(nil), value...), nil
}

// PutSecretSetting stores value under key.
func (m *memSecrets) PutSecretSetting(_ context.Context, key string, value []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.values == nil {
		m.values = map[string][]byte{}
	}
	m.values[key] = append([]byte(nil), value...)
	return nil
}

// storedSettings returns the stored JSON of card, as the store holds it.
func (m *memSecrets) storedSettings(t *testing.T, card alerts.Card) map[string]any {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	var out map[string]any
	if err := json.Unmarshal(m.values["notify."+string(card)], &out); err != nil {
		t.Fatalf("stored %s settings are not JSON: %v", card, err)
	}
	return out
}

// withNotifier attaches a notifier built over secrets.
func withNotifier(n *alerts.Notifier) testOption {
	return func(c *Config) { c.Notifier = n }
}

// newNotifierTestEnv builds a server with a real notifier over an in-memory store.
func newNotifierTestEnv(t *testing.T) (*testEnv, *memSecrets) {
	t.Helper()
	secrets := &memSecrets{}
	n, err := alerts.New(t.Context(), secrets, &fakeClock{now: testEpoch}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("notify.New: %v", err)
	}
	return newTestServer(t, withNotifier(n)), secrets
}

// startLoopbackSMTP accepts plain SMTP on 127.0.0.1 and accepts every message. It returns the port.
func startLoopbackSMTP(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go acceptSMTPMessages(conn)
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

// acceptSMTPMessages answers each SMTP command with success until QUIT.
func acceptSMTPMessages(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	in := bufio.NewReader(conn)
	_, _ = fmt.Fprint(conn, "220 fake.test ready\r\n")
	inData := false
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return
		}
		if inData {
			inData = line != ".\r\n"
			if !inData {
				_, _ = fmt.Fprint(conn, "250 queued\r\n")
			}
			continue
		}
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "DATA"):
			inData = true
			_, _ = fmt.Fprint(conn, "354 end with a dot\r\n")
		case strings.HasPrefix(upper, "QUIT"):
			_, _ = fmt.Fprint(conn, "221 bye\r\n")
			return
		case strings.HasPrefix(upper, "EHLO"):
			_, _ = fmt.Fprint(conn, "250 fake.test\r\n")
		default:
			_, _ = fmt.Fprint(conn, "250 ok\r\n")
		}
	}
}

// closedLoopbackPort returns a loopback port with nothing listening on it.
func closedLoopbackPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}
