package gitx

import (
	"github.com/biggs-100/odachi/internal/adapters/fsx"
)

// SnapshotDigest answers the deterministic content identity of a frozen
// candidate directory: the same digest the managed verifier measures before
// and after a run, so a legacy review and a managed one prove the same thing
// about the bytes they judged. The measurement itself lives in fsx, beside
// the writer that freezes candidates here, because a second definition of
// the digest would prove a different thing under the same name.
func SnapshotDigest(dir string) (string, error) {
	return fsx.Snapshot(dir)
}
