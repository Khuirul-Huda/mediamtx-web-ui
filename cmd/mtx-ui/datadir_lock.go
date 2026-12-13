package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// lockFileName is the file in the data directory that serve and secrets rotate lock.
	lockFileName = "mtx-ui.lock"
	lockFileMode = 0o600
)

// errDataDirInUse means another mtx-ui process holds the data directory lock.
var errDataDirInUse = errors.New("data directory is in use by another mtx-ui process; stop it first")

// dataDirLock is an exclusive lock on <data>/mtx-ui.lock. The operating system drops it
// when the process ends, so a crash never leaves the directory locked.
type dataDirLock struct {
	file *os.File
}

// lockDataDir takes the data directory lock without waiting, creating the directory if needed.
func lockDataDir(dir string) (*dataDirLock, error) {
	if err := os.MkdirAll(dir, dataDirMode); err != nil {
		return nil, fmt.Errorf("creating data directory: %w", err)
	}
	path := filepath.Join(dir, lockFileName)
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, lockFileMode)
	if err != nil {
		return nil, fmt.Errorf("opening lock file: %w", err)
	}
	if err := tryLockFile(file); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	return &dataDirLock{file: file}, nil
}

// release drops the lock.
func (l *dataDirLock) release() error {
	return l.file.Close()
}
