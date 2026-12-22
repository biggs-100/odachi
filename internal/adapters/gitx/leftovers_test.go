package gitx_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
)

// TestReadLeftoversNamesWhatGitKept: a delivered feature can leave a branch, a
// stash and a worktree behind. The read names them all and deletes nothing.
func TestReadLeftoversNamesWhatGitKept(t *testing.T) {
	root, _ := newRepo(t)
	trunk := git(t, root, "branch", "--show-current")

	git(t, root, "checkout", "-b", "feat/left")
	write(t, filepath.Join(root, "left.txt"), "work\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "left behind")
	write(t, filepath.Join(root, "wip.txt"), "wip\n")
	git(t, root, "stash", "push", "-u", "-m", "wip")
	git(t, root, "checkout", trunk)

	extra := filepath.Join(t.TempDir(), "extra")
	git(t, root, "worktree", "add", "--quiet", "-b", "parked", extra, "HEAD")

	got, err := gitx.ReadLeftovers(root)
	if err != nil {
		t.Fatalf("ReadLeftovers: %v", err)
	}
	if got.Base != trunk {
		t.Errorf("Base = %q, want %q", got.Base, trunk)
	}
	if !slices.Contains(got.Branches, "feat/left") {
		t.Errorf("Branches = %v, want feat/left", got.Branches)
	}
	if got.Stashes != 1 {
		t.Errorf("Stashes = %d, want 1", got.Stashes)
	}
	if got.Worktrees != 1 {
		t.Errorf("Worktrees = %d, want 1 beside this checkout", got.Worktrees)
	}
}
