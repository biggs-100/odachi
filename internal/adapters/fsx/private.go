package fsx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
)

// ErrPrivateMode reports that the filesystem did not honor a private
// permission mode: the bytes were asked to be owner-only and the stored mode
// grants access to the group or to others. It is the signature of WSL's DrvFS
// mounted without the metadata option, where chmod succeeds and changes
// nothing.
var ErrPrivateMode = errors.New("fsx: private permissions are not honored")

// wslFix names the cause and both repairs a human can choose between. It is
// part of every ErrPrivateMode message so the refusal is actionable without
// reading the source.
const wslFix = `if this is WSL, it is DrvFS without metadata: add "metadata" to the [automount] options in /etc/wsl.conf (for example options = "metadata,umask=22,fmask=11"), run "wsl --shutdown" from Windows, or move the repository to the Linux filesystem (for example ~/projects)`

// The steps below are variables so a test can simulate a filesystem that
// accepts chmod and ignores it (DrvFS without metadata) on any platform.
var (
	// applyMode is os.Chmod in production.
	applyMode = os.Chmod
	// hostGOOS is runtime.GOOS in production: Windows has no POSIX permission
	// bits to verify.
	hostGOOS = runtime.GOOS
)

// IsPrivate reports whether perm is owner-only: the owner has access and the
// group and others have none. 0600 and 0700 are private; 0644 and 0755 are not.
func IsPrivate(perm fs.FileMode) bool {
	return perm&0o077 == 0 && perm&0o700 != 0
}

// VerifyPrivateMode reports ErrPrivateMode when the permission bits stored at
// path differ from perm. It is a no-op on Windows and for a mode that grants
// group or other access: only an owner-only mode is a promise worth checking.
func VerifyPrivateMode(path string, perm fs.FileMode) error {
	return verifyPrivateMode(path, path, perm)
}

// verifyPrivateMode checks probed for the mode requested for target. The two
// differ while a file is staged: the bytes are verified under their temporary
// name and the error names the destination a human knows.
func verifyPrivateMode(target, probed string, perm fs.FileMode) error {
	if hostGOOS == "windows" || !IsPrivate(perm) {
		return nil
	}
	info, err := os.Lstat(probed)
	if err != nil {
		return fmt.Errorf("fsx: could not verify the permissions of %s: %w", target, err)
	}
	if got := info.Mode().Perm(); got != perm {
		return fmt.Errorf("%w: %s has mode %04o, wanted %04o; %s", ErrPrivateMode, target, got, perm, wslFix)
	}
	return nil
}
