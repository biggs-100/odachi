//go:build unix

package fsx

import (
	"fmt"
	"os"
)

// syncDir flushes a directory entry to stable storage. On unix the directory
// itself is synced; that is what makes a new name, a link or a removal durable.
func syncDir(dir string) error {
	handle, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("fsx: could not open the directory %s to sync it: %w", dir, err)
	}
	defer func() { _ = handle.Close() }()

	if err := handle.Sync(); err != nil {
		return fmt.Errorf("fsx: could not sync the directory %s: %w", dir, err)
	}
	return nil
}
