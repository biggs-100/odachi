package gitx

import "testing"

// TestASnapshotWithACommitReadsHeadOnce: every verb snapshots the worktree, and
// the snapshot paid two processes to learn what one read-tree already says: HEAD
// is read into the index, and only a repository with no commit needs the empty
// tree instead. One snapshot of a repository with a commit is three processes -
// read HEAD, add the worktree, write the tree (0542).
func TestASnapshotWithACommitReadsHeadOnce(t *testing.T) {
	root := remoteRepo(t)

	before := gitProcesses.Load()
	if _, err := TreeHash(root); err != nil {
		t.Fatalf("TreeHash: %v", err)
	}
	asked := gitProcesses.Load() - before

	if asked != 3 {
		t.Errorf("one snapshot asked git %d times, want 3: read HEAD, add the worktree, write the tree", asked)
	}
}
