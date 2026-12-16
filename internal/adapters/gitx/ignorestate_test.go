package gitx_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
)

// TestTreeHashIgnoresADirectoryGitIgnores is the 0499 incident shape: a
// tooling directory a .gitignore rule covers (.commandcode/ here) is
// created and changed after the state was taken, and the state must not
// move — a proof must not go stale over bytes git itself would not commit.
func TestTreeHashIgnoresADirectoryGitIgnores(t *testing.T) {
	t.Parallel()
	root, base := newRepo(t)

	write(t, filepath.Join(root, ".gitignore"), ".commandcode/\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "ignore tooling")

	before, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash before: %v", err)
	}

	dir := filepath.Join(root, ".commandcode", "taste")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "taste.md"), "v1\n")

	after, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash after creating the ignored dir: %v", err)
	}
	if after != before {
		t.Fatalf("TreeHash moved over an ignored untracked file: %q != %q", after, before)
	}

	write(t, filepath.Join(dir, "taste.md"), "v2 changed\n")
	changed, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash after modifying the ignored file: %v", err)
	}
	if changed != before {
		t.Fatalf("TreeHash moved over a modified ignored file: %q != %q", changed, before)
	}

	_, paths, _, err := gitx.Candidate(root, base)
	if err != nil {
		t.Fatalf("Candidate: %v", err)
	}
	if slices.Contains(paths, ".commandcode/taste/taste.md") {
		t.Errorf("Candidate paths = %v, want the ignored file absent", paths)
	}
}

// TestTreeHashIgnoresFilesExcludedByInfoExclude: the repository-local
// exclude file is git's own machinery too, and the state respects it the
// same way - locally ignored tooling must not stale a proof either.
func TestTreeHashIgnoresFilesExcludedByInfoExclude(t *testing.T) {
	t.Parallel()
	root, _ := newRepo(t)

	write(t, filepath.Join(root, ".git", "info", "exclude"), "tooling/\n")

	before, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash before: %v", err)
	}

	dir := filepath.Join(root, "tooling")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "notes.md"), "ruido\n")

	after, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash after: %v", err)
	}
	if after != before {
		t.Fatalf("TreeHash included a file .git/info/exclude ignores: %q != %q", after, before)
	}
}

// TestTreeHashIgnoresGloballyExcludedFiles: the excludes file git resolves
// for the human (core.excludesFile here, the same file a global config
// names) is part of git's ignore machinery, so the state respects it too.
func TestTreeHashIgnoresGloballyExcludedFiles(t *testing.T) {
	t.Parallel()
	root, _ := newRepo(t)

	excludes := filepath.Join(t.TempDir(), "global-excludes")
	write(t, excludes, "global-noise/\n")
	git(t, root, "config", "core.excludesFile", excludes)

	before, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash before: %v", err)
	}

	dir := filepath.Join(root, "global-noise")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "x.txt"), "ruido\n")

	after, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash after: %v", err)
	}
	if after != before {
		t.Fatalf("TreeHash included a globally excluded file: %q != %q", after, before)
	}
}

// TestUntrackedNonIgnoredFileStillMovesTheState is the guard: ignoring
// must not become blindness. A plain untracked file still moves the tree
// and is still named among the changed paths.
func TestUntrackedNonIgnoredFileStillMovesTheState(t *testing.T) {
	t.Parallel()
	root, base := newRepo(t)

	before, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash before: %v", err)
	}

	write(t, filepath.Join(root, "nuevo.txt"), "sin trackear\n")

	after, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash after: %v", err)
	}
	if after == before {
		t.Fatal("TreeHash ignored an untracked NON-ignored file: the state went blind")
	}

	paths, err := gitx.ChangedPaths(root, base)
	if err != nil {
		t.Fatalf("ChangedPaths: %v", err)
	}
	if !slices.Contains(paths, "nuevo.txt") {
		t.Errorf("ChangedPaths = %v, want nuevo.txt named", paths)
	}
}

// TestTrackedModificationStillMovesTheState is the other guard: a tracked
// edit after the state was taken still moves the tree and is still named.
func TestTrackedModificationStillMovesTheState(t *testing.T) {
	t.Parallel()
	root, base := newRepo(t)

	before, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash before: %v", err)
	}

	write(t, filepath.Join(root, "notes.txt"), "editado\n")

	after, err := gitx.TreeHash(root)
	if err != nil {
		t.Fatalf("TreeHash after: %v", err)
	}
	if after == before {
		t.Fatal("TreeHash ignored a tracked modification: the state went blind")
	}

	paths, err := gitx.ChangedPaths(root, base)
	if err != nil {
		t.Fatalf("ChangedPaths: %v", err)
	}
	if !slices.Contains(paths, "notes.txt") {
		t.Errorf("ChangedPaths = %v, want notes.txt named", paths)
	}
}
