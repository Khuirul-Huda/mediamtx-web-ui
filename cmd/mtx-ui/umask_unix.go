//go:build unix

package main

import "syscall"

// privateUmask makes new files, including the SQLite WAL and SHM files, owner-only.
const privateUmask = 0o077

// restrictUmask sets the process umask so files created from now on are private to the owner.
func restrictUmask() {
	syscall.Umask(privateUmask)
}
