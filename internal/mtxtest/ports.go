package mtxtest

import (
	"math/rand/v2"
	"net"
	"strconv"
	"sync"
	"testing"
)

// maxPortTries bounds how often a free port is asked for before the test gives up.
const maxPortTries = 100

const loopbackHost = "127.0.0.1"

// Test ports come from below the ephemeral ranges of Linux (32768 up), macOS and Windows (49152 up).
// A port the kernel picks itself can be taken again, by another test process or by an outgoing
// connection, before the server under test binds it.
const (
	firstTestPort = 20000
	lastTestPort  = 32000
)

// candidateAddr returns a random loopback address in the test port range. It is random so that test
// packages running side by side rarely try the same port.
func candidateAddr() string {
	return net.JoinHostPort(loopbackHost, strconv.Itoa(firstTestPort+rand.IntN(lastTestPort-firstTestPort)))
}

// handedOut remembers every address this process has handed out. A port that was just closed can be
// picked again, so without it two listeners of one MediaMTX could get the same port.
var handedOut = struct {
	sync.Mutex
	addrs map[string]bool
}{addrs: map[string]bool{}}

// FreeTCPAddr returns a loopback host:port that is free now and that no earlier call returned.
func FreeTCPAddr(t testing.TB) string {
	t.Helper()
	return uniqueAddr(t, func() (string, error) {
		l, err := net.Listen("tcp", candidateAddr())
		if err != nil {
			return "", err
		}
		defer l.Close()
		return "tcp/" + l.Addr().String(), nil
	})
}

// FreeUDPAddr returns a loopback UDP host:port that is free now and that no earlier call returned.
func FreeUDPAddr(t testing.TB) string {
	t.Helper()
	return uniqueAddr(t, func() (string, error) {
		c, err := net.ListenPacket("udp", candidateAddr())
		if err != nil {
			return "", err
		}
		defer c.Close()
		return "udp/" + c.LocalAddr().String(), nil
	})
}

// uniqueAddr asks pick for addresses until it gets one not handed out before, and returns it without
// its network prefix.
func uniqueAddr(t testing.TB, pick func() (string, error)) string {
	t.Helper()
	handedOut.Lock()
	defer handedOut.Unlock()
	var lastErr error
	for range maxPortTries {
		key, err := pick()
		if err != nil {
			lastErr = err // taken: try another port
			continue
		}
		if !handedOut.addrs[key] {
			handedOut.addrs[key] = true
			return key[len("tcp/"):]
		}
	}
	t.Fatalf("no unused loopback port after %d tries: %v", maxPortTries, lastErr)
	return ""
}
