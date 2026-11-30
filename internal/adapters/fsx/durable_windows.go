//go:build windows

package fsx

import (
	"fmt"
	"syscall"
)

// syncDir flushes the directory entry that names a published record. Windows
// does not expose directory sync through os.File.Sync, so the directory is
// reopened as a handle with FILE_FLAG_BACKUP_SEMANTICS and flushed directly.
// FlushFileBuffers requires write access on that handle, which is why the
// directory is opened read-write rather than read-only.
func syncDir(dir string) error {
	name, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return fmt.Errorf("fsx: could not encode the directory %s for syncing: %w", dir, err)
	}

	handle, err := syscall.CreateFile(
		name,
		syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return fmt.Errorf("fsx: could not open the directory %s to sync it: %w", dir, err)
	}
	defer func() { _ = syscall.CloseHandle(handle) }()

	if err := syscall.FlushFileBuffers(handle); err != nil {
		return fmt.Errorf("fsx: could not sync the directory %s: %w", dir, err)
	}
	return nil
}
