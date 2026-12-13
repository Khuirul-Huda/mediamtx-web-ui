package main

import "crypto/tls"

// tlsServerConfig allows only TLS 1.3 and prefers the hybrid post-quantum key exchange.
func tlsServerConfig() *tls.Config {
	return &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519},
	}
}
