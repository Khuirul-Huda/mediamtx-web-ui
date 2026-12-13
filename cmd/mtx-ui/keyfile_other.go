//go:build !unix

package main

import "os"

// refuseSharedKeyFile does nothing on platforms without unix file modes.
func refuseSharedKeyFile(_ string, _ os.FileInfo) error { return nil }
