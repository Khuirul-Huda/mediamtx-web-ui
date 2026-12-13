//go:build unix

package main

import (
	"fmt"
	"os"
)

// sharedPermBits are the permission bits that let group or other users touch a file.
const sharedPermBits = 0o077

// refuseSharedKeyFile refuses a key file that group or other users can read or write.
func refuseSharedKeyFile(path string, info os.FileInfo) error {
	if info.Mode().Perm()&sharedPermBits == 0 {
		return nil
	}
	return fmt.Errorf("secret key file %s is readable by other users; run chmod 600 on it", path)
}
