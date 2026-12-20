//go:build !windows

package runstate

import (
	"errors"
	"syscall"
)

// Alive reports whether pid names a process that still exists. A permission
// refusal means the process exists but belongs to somebody else: alive.
func Alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
