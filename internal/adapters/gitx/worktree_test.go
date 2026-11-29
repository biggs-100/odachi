package gitx_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
)

// worktreeCount counts the registered worktrees of a repository, main included.
func worktreeCount(t *testing.T, root string) int {
	t.Helper()

	out := git(t, root, "worktree", "list", "--porcelain")
	count := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "worktree ") {
			count++
		}
	}
	return count
}

// TestAddDetachedWorktreeChecksOutTheBaseWithoutABranchOrAnIndexEdit: a lease
// worktree is a detached checkout of one commit. It carries no branch, and it
// never stages, resets or otherwise touches the repository's real index.
func TestAddDetachedWorktreeChecksOutTheBaseWithoutABranchOrAnIndexEdit(t *testing.T) {
	root, base := newRepo(t)
	write(t, filepath.Join(root, "untracked.txt"), "not staged\n")
	statusBefore := git(t, root, "status", "--porcelain")
	branchesBefore := git(t, root, "for-each-ref", "--format=%(refname)", "refs/heads")

	path := filepath.Join(t.TempDir(), "lease")
	if err := gitx.AddDetachedWorktree(root, path, base); err != nil {
		t.Fatalf("AddDetachedWorktree() error = %v", err)
	}

	if head := git(t, path, "rev-parse", "HEAD"); head != base {
		t.Fatalf("worktree HEAD = %q, want the base %q", head, base)
	}
	if branch := git(t, path, "rev-parse", "--abbrev-ref", "HEAD"); branch != "HEAD" {
		t.Fatalf("worktree branch = %q, want a detached HEAD", branch)
	}
	if branches := git(t, root, "for-each-ref", "--format=%(refname)", "refs/heads"); branches != branchesBefore {
		t.Fatalf("branches = %q, want the untouched %q", branches, branchesBefore)
	}
	if status := git(t, root, "status", "--porcelain"); status != statusBefore {
		t.Fatalf("main worktree status = %q, want the untouched %q", status, statusBefore)
	}
	if count := worktreeCount(t, root); count != 2 {
		t.Fatalf("worktree count = %d, want the main one plus the lease", count)
	}
}

// TestAddDetachedWorktreeKeepsAPathWithSpaces: the destination is an argv entry,
// so a space in the store path is data and never splits the command.
func TestAddDetachedWorktreeKeepsAPathWithSpaces(t *testing.T) {
	root, base := newRepo(t)
	path := filepath.Join(t.TempDir(), "a lease with spaces")

	if err := gitx.AddDetachedWorktree(root, path, base); err != nil {
		t.Fatalf("AddDetachedWorktree() error = %v", err)
	}
	if head := git(t, path, "rev-parse", "HEAD"); head != base {
		t.Fatalf("worktree HEAD = %q, want the base %q", head, base)
	}
	if err := gitx.RemoveWorktree(root, path); err != nil {
		t.Fatalf("RemoveWorktree() error = %v", err)
	}
}

// TestAddDetachedWorktreeRefusesAPathItCannotNameNodeAbsolutely: the destination
// must be absolute, so a relative spelling can never depend on the process
// directory, and an empty base names no commit.
func TestAddDetachedWorktreeRefusesAPathItCannotNameAbsolutely(t *testing.T) {
	root, base := newRepo(t)

	for _, path := range []string{"", " ", "relative/lease"} {
		t.Run("path "+path, func(t *testing.T) {
			if err := gitx.AddDetachedWorktree(root, path, base); !errors.Is(err, gitx.ErrWorktreePath) {
				t.Fatalf("AddDetachedWorktree(path %q) error = %v, want ErrWorktreePath", path, err)
			}
		})
	}
	if err := gitx.AddDetachedWorktree(root, filepath.Join(t.TempDir(), "lease"), " "); err == nil {
		t.Fatal("AddDetachedWorktree with an empty base error = nil, want a refusal")
	}
	if count := worktreeCount(t, root); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestRemoveWorktreeRemovesARegisteredDetachedWorktreeWithEdits: rollback and
// cleanup must remove the lease worktree even though the worker left edits in
// it; the registry entry is the guard, not a clean status.
func TestRemoveWorktreeRemovesARegisteredDetachedWorktreeWithEdits(t *testing.T) {
	root, base := newRepo(t)
	path := filepath.Join(t.TempDir(), "lease")
	if err := gitx.AddDetachedWorktree(root, path, base); err != nil {
		t.Fatalf("AddDetachedWorktree() error = %v", err)
	}
	write(t, filepath.Join(path, "worker.txt"), "edit\n")

	if err := gitx.RemoveWorktree(root, path); err != nil {
		t.Fatalf("RemoveWorktree() error = %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("worktree directory still exists: %v", err)
	}
	if count := worktreeCount(t, root); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestRemoveWorktreePrunesARegisteredWorktreeWhoseDirectoryVanished: T3 meets
// leases whose directory is already gone, and the registration is what can still
// be removed.
func TestRemoveWorktreePrunesARegisteredWorktreeWhoseDirectoryVanished(t *testing.T) {
	root, base := newRepo(t)
	path := filepath.Join(t.TempDir(), "lease")
	if err := gitx.AddDetachedWorktree(root, path, base); err != nil {
		t.Fatalf("AddDetachedWorktree() error = %v", err)
	}
	if err := os.RemoveAll(path); err != nil {
		t.Fatalf("remove the worktree directory: %v", err)
	}

	if err := gitx.RemoveWorktree(root, path); err != nil {
		t.Fatalf("RemoveWorktree() error = %v", err)
	}
	if count := worktreeCount(t, root); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestRemoveWorktreeRefusesAPathThisRepositoryNeverLeased: a plain directory is
// not ours to delete, and a branch checkout belongs to whoever made it.
func TestRemoveWorktreeRefusesAPathThisRepositoryNeverLeased(t *testing.T) {
	root, _ := newRepo(t)

	plain := filepath.Join(t.TempDir(), "plain")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	write(t, filepath.Join(plain, "keep.txt"), "keep\n")

	for name, path := range map[string]string{
		"plain directory": plain,
		"main worktree":   root,
	} {
		t.Run(name, func(t *testing.T) {
			if err := gitx.RemoveWorktree(root, path); !errors.Is(err, gitx.ErrWorktreeMissing) {
				t.Fatalf("RemoveWorktree(%q) error = %v, want ErrWorktreeMissing", path, err)
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("refused path %s was touched: %v", path, err)
			}
		})
	}

	branchPath := filepath.Join(t.TempDir(), "branch")
	git(t, root, "worktree", "add", "-b", "side", branchPath)
	if err := gitx.RemoveWorktree(root, branchPath); !errors.Is(err, gitx.ErrWorktreeMissing) {
		t.Fatalf("RemoveWorktree(branch worktree) error = %v, want ErrWorktreeMissing", err)
	}
	if _, err := os.Stat(filepath.Join(branchPath, "go.mod")); err != nil {
		t.Fatalf("branch worktree was touched: %v", err)
	}
}
