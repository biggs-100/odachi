//go:build !windows

package cli

import (
	"errors"
	"syscall"
)

// probePidAlive reports whether pid names a process that exists on this
// machine, by signal 0: no signal is sent, only existence is asked. ESRCH is
// the one proof of death; EPERM — the process exists but this run may not
// signal it — and every other error count as alive. A non-positive pid is not
// a process; it counts as alive so the caller falls back to the age rule
// instead of guessing.
func probePidAlive(pid int) bool {
	if pid <= 0 {
		return true
	}
	err := syscall.Kill(pid, syscall.Signal(0))
	if err == nil {
		return true
	}
	return !errors.Is(err, syscall.ESRCH)
}
