//go:build !unix

package main

// restrictUmask does nothing on platforms without a umask.
func restrictUmask() {}
