//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly || windows)

package main

import "os"

// tryLockFile does nothing where no file lock is wired up; serve and rotate are then not kept apart.
func tryLockFile(_ *os.File) error { return nil }
