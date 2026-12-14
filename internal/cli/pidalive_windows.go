//go:build windows

package cli

import (
	"syscall"
	"unsafe"
)

// The pid probe on Windows. OpenProcess with PROCESS_QUERY_LIMITED_INFORMATION
// (0x1000, enough to ask and to read the exit code, nothing more) answers the
// same question signal 0 answers on Unix: ERROR_INVALID_PARAMETER means no
// process has that pid. Everything else — access denied on a protected
// process, an error nobody named — counts as alive: a lock is never stolen
// from a writer this run cannot prove dead. A handle that opens but reports an
// exit code other than STILL_ACTIVE (259) is a process that already ended.
//
// The calls go through the standard library's lazy DLL procs rather than
// golang.org/x/sys/windows: that module is an indirect dependency today, and
// taking a lock must not promote it for one probe.
var (
	procOpenProcess        = syscall.NewLazyDLL("kernel32.dll").NewProc("OpenProcess")
	procCloseHandle        = syscall.NewLazyDLL("kernel32.dll").NewProc("CloseHandle")
	procGetExitCodeProcess = syscall.NewLazyDLL("kernel32.dll").NewProc("GetExitCodeProcess")
)

const (
	processQueryLimitedInformation = 0x1000
	errorInvalidParameter          = 87
	stillActive                    = 259
)

// probePidAlive reports whether pid names a process that exists on this
// machine. A non-positive pid is not a process; it counts as alive so the
// caller falls back to the age rule instead of guessing.
func probePidAlive(pid int) bool {
	if pid <= 0 {
		return true
	}
	handle, _, callErr := procOpenProcess.Call(
		processQueryLimitedInformation, 0, uintptr(uint32(pid)))
	if handle == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno == errorInvalidParameter {
			return false
		}
		return true
	}
	defer func() { _, _, _ = procCloseHandle.Call(handle) }()

	var code uint32
	if ok, _, _ := procGetExitCodeProcess.Call(handle, uintptr(unsafe.Pointer(&code))); ok == 0 {
		return true
	}
	return code == stillActive
}
