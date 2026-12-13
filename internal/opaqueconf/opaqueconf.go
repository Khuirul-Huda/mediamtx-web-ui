// Package opaqueconf holds the one OPAQUE (RFC 9807) configuration that the
// server and the browser client (compiled to WebAssembly) must share. Any
// change here breaks every stored registration record.
package opaqueconf

import "github.com/bytemare/opaque"

// Context binds every OPAQUE transcript to this application and protocol
// version, so a transcript from another OPAQUE deployment cannot be replayed.
const Context = "mtx-ui/opaque/v1"

// Configuration returns the shared suite: ristretto255 with SHA-512 for the
// OPRF and the AKE, Argon2id as the key stretching function (run on the
// client), and the application context above.
func Configuration() *opaque.Configuration {
	conf := opaque.DefaultConfiguration()
	conf.Context = []byte(Context)
	return conf
}
