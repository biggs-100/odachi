//go:build !windows && !unix

package fsx

import "fmt"

// syncDir refuses on a platform with no proven directory-durability call.
// Reporting success would claim a guarantee this platform does not make.
func syncDir(dir string) error {
	return fmt.Errorf("%w: cannot sync the directory %s", ErrDurabilityUnsupported, dir)
}
