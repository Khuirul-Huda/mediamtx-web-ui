package mtxtest

import (
	"net"
	"sync"
	"testing"
)

// maxPortTries bounds how often a free port is asked for before the test gives up.
const maxPortTries = 100

// loopbackAny asks the kernel for any free loopback port.
const loopbackAny = "127.0.0.1:0"

// handedOut remembers every address this process has handed out. The kernel can give a port that was
// just closed to the next caller, so without it two listeners of one MediaMTX could get the same port.
var handedOut = struct {
	sync.Mutex
	addrs map[string]bool
}{addrs: map[string]bool{}}

// FreeTCPAddr returns a loopback host:port that is free now and that no earlier call returned.
func FreeTCPAddr(t testing.TB) string {
	t.Helper()
	return uniqueAddr(t, func() (string, error) {
		l, err := net.Listen("tcp", loopbackAny)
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
		c, err := net.ListenPacket("udp", loopbackAny)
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
	for range maxPortTries {
		key, err := pick()
		if err != nil {
			t.Fatal(err)
		}
		if !handedOut.addrs[key] {
			handedOut.addrs[key] = true
			return key[len("tcp/"):]
		}
	}
	t.Fatalf("no unused loopback port after %d tries", maxPortTries)
	return ""
}
