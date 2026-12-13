package mtxtest

import "testing"

func TestFreeTCPAddrNeverReturnsTheSameAddressTwice(t *testing.T) {
	const count = 256
	seen := make(map[string]bool, count)
	for range count {
		addr := FreeTCPAddr(t)
		if seen[addr] {
			t.Fatalf("address %s returned twice", addr)
		}
		seen[addr] = true
	}
}

func TestFreeUDPAddrNeverReturnsTheSameAddressTwice(t *testing.T) {
	const count = 64
	seen := make(map[string]bool, count)
	for range count {
		addr := FreeUDPAddr(t)
		if seen[addr] {
			t.Fatalf("address %s returned twice", addr)
		}
		seen[addr] = true
	}
}
