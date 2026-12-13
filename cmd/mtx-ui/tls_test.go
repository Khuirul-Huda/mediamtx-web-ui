package main

import (
	"crypto/tls"
	"testing"
)

func TestTLSServerConfigRequiresTLS13WithHybridKeyExchangeFirst(t *testing.T) {
	cfg := tlsServerConfig()

	if cfg.MinVersion != tls.VersionTLS13 {
		t.Fatalf("MinVersion = %#x, want TLS 1.3", cfg.MinVersion)
	}
	if len(cfg.CurvePreferences) < 2 || cfg.CurvePreferences[0] != tls.X25519MLKEM768 {
		t.Fatalf("CurvePreferences = %v, want X25519MLKEM768 first", cfg.CurvePreferences)
	}
	if cfg.CurvePreferences[1] != tls.X25519 {
		t.Fatalf("second curve = %v, want X25519", cfg.CurvePreferences[1])
	}
}
