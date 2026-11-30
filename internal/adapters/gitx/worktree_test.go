package gitx_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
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

// treeOf names the tree one commit carries: the base a lease records.
func treeOf(t *testing.T, root, commit string) string {
	t.Helper()
	return git(t, root, "rev-parse", commit+"^{tree}")
}

// TestWorktreeChangesReportsEveryWayAWorkerTouchesATree: a modified tracked
// file, a deleted one and a file git does not know yet are all changes the
// surface policy has to judge. Untracked files are the ones a plain diff misses.
func TestWorktreeChangesReportsEveryWayAWorkerTouchesATree(t *testing.T) {
	root, base := newRepo(t)
	baseTree := treeOf(t, root, base)

	write(t, filepath.Join(root, "notes.txt"), "edited\n")
	if err := os.Remove(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("remove go.mod: %v", err)
	}
	write(t, filepath.Join(root, "new.txt"), "untracked\n")

	changes, err := gitx.WorktreeChanges(context.Background(), root, baseTree)
	if err != nil {
		t.Fatalf("WorktreeChanges: %v", err)
	}
	want := []domainlease.Change{
		{Path: "go.mod", Kind: domainlease.ChangeDeleted, Mode: "100644"},
		{Path: "new.txt", Kind: domainlease.ChangeAdded, Mode: "100644"},
		{Path: "notes.txt", Kind: domainlease.ChangeModified, Mode: "100644"},
	}
	if !slices.Equal(changes, want) {
		t.Fatalf("WorktreeChanges = %+v, want %+v", changes, want)
	}
}

// TestWorktreeChangesReportsBothSidesOfARename: a rename is a deletion and an
// addition because enumeration passes --no-renames, so a move out of a surface
// cannot hide behind one entry.
func TestWorktreeChangesReportsBothSidesOfARename(t *testing.T) {
	root, base := newRepo(t)
	baseTree := treeOf(t, root, base)
	git(t, root, "mv", "notes.txt", "moved.txt")

	changes, err := gitx.WorktreeChanges(context.Background(), root, baseTree)
	if err != nil {
		t.Fatalf("WorktreeChanges: %v", err)
	}
	want := []domainlease.Change{
		{Path: "moved.txt", Kind: domainlease.ChangeAdded, Mode: "100644"},
		{Path: "notes.txt", Kind: domainlease.ChangeDeleted, Mode: "100644"},
	}
	if !slices.Equal(changes, want) {
		t.Fatalf("WorktreeChanges(rename) = %+v, want both sides %+v", changes, want)
	}
}

// TestWorktreeChangesReportsAGitlinkAsItsRawMode: a submodule entry is a commit
// pointer, never a file the worker may edit. The adapter reports mode 160000 and
// the policy -not the parser- refuses it.
func TestWorktreeChangesReportsAGitlinkAsItsRawMode(t *testing.T) {
	root, base := newRepo(t)
	baseTree := treeOf(t, root, base)

	inner := filepath.Join(t.TempDir(), "inner")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatalf("mkdir inner: %v", err)
	}
	git(t, inner, "init")
	git(t, inner, "config", "user.name", "odachi test")
	git(t, inner, "config", "user.email", "test@odachi.local")
	write(t, filepath.Join(inner, "x"), "x\n")
	git(t, inner, "add", "-A")
	git(t, inner, "commit", "-m", "inner")

	sub := filepath.Join(root, "sub")
	// gitlink needs a commit id this repository knows; the nested clone's HEAD is
	// the pointer git records when the directory is added.
	git(t, inner, "clone", "--no-hardlinks", inner, sub)
	git(t, root, "add", "sub")

	changes, err := gitx.WorktreeChanges(context.Background(), root, baseTree)
	if err != nil {
		t.Fatalf("WorktreeChanges: %v", err)
	}
	if len(changes) != 1 || changes[0].Path != "sub" || changes[0].Mode != "160000" {
		t.Fatalf("WorktreeChanges(gitlink) = %+v, want one 160000 entry for sub", changes)
	}
	if changes[0].Kind != domainlease.ChangeAdded {
		t.Errorf("WorktreeChanges(gitlink) kind = %q, want added", changes[0].Kind)
	}
}

// TestWorktreeChangesReportsASymlinkAsItsRawMode: a symlink is 120000, which the
// policy refuses. Creating one needs a privilege Windows may withhold, so the
// test names that condition instead of turning green by omission.
func TestWorktreeChangesReportsASymlinkAsItsRawMode(t *testing.T) {
	root, base := newRepo(t)
	baseTree := treeOf(t, root, base)

	link := filepath.Join(root, "link")
	if err := os.Symlink("notes.txt", link); err != nil {
		t.Skipf("symlinks are unavailable here (%v); unblocks where the platform or its developer mode permits creating them", err)
	}

	changes, err := gitx.WorktreeChanges(context.Background(), root, baseTree)
	if err != nil {
		t.Fatalf("WorktreeChanges: %v", err)
	}
	if len(changes) != 1 || changes[0].Path != "link" || changes[0].Mode != "120000" {
		t.Fatalf("WorktreeChanges(symlink) = %+v, want one 120000 entry for link", changes)
	}
}

// TestWorktreeChangesIsEmptyForACleanTree: a clean lease must not be refused
// before the worker starts.
func TestWorktreeChangesIsEmptyForACleanTree(t *testing.T) {
	root, base := newRepo(t)

	changes, err := gitx.WorktreeChanges(context.Background(), root, treeOf(t, root, base))
	if err != nil {
		t.Fatalf("WorktreeChanges: %v", err)
	}
	if len(changes) != 0 {
		t.Fatalf("WorktreeChanges(clean) = %+v, want none", changes)
	}
}

// TestWorktreeChangesRefusesABaseItCannotRead: a tree this clone does not have
// is not a clean tree, and the failure reaches the caller.
func TestWorktreeChangesRefusesABaseItCannotRead(t *testing.T) {
	root, _ := newRepo(t)

	if _, err := gitx.WorktreeChanges(context.Background(), root, "no-such-tree"); err == nil {
		t.Fatal("WorktreeChanges(unknown tree) error = nil, want a refusal")
	}
}

// TestWorktreeChangesStopsOnACancelledContext: the enumeration is bounded by
// the attempt, so a cancelled context is a failure and not a partial answer.
func TestWorktreeChangesStopsOnACancelledContext(t *testing.T) {
	root, base := newRepo(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := gitx.WorktreeChanges(ctx, root, treeOf(t, root, base)); err == nil {
		t.Fatal("WorktreeChanges(cancelled) error = nil, want the cancellation")
	}
}

// TestParseRawDiffCarriesEveryKindAndRawMode: the parser is the contract a
// hostile diff meets first. It reads the four kinds, keeps the mode exactly as
// git wrote it, and parses NUL framing without guessing.
func TestParseRawDiffCarriesEveryKindAndRawMode(t *testing.T) {
	raw := []byte(":100644 100644 aaa bbb M\x00mod.go\x00" +
		":000000 100644 000 ccc A\x00new.go\x00" +
		":100644 000000 ddd 000 D\x00gone.go\x00" +
		":100644 120000 eee fff T\x00link\x00")

	changes, err := gitx.ParseRawDiff(raw)
	if err != nil {
		t.Fatalf("ParseRawDiff: %v", err)
	}
	want := []domainlease.Change{
		{Path: "gone.go", Kind: domainlease.ChangeDeleted, Mode: "100644"},
		{Path: "link", Kind: domainlease.ChangeTypeChanged, Mode: "120000"},
		{Path: "mod.go", Kind: domainlease.ChangeModified, Mode: "100644"},
		{Path: "new.go", Kind: domainlease.ChangeAdded, Mode: "100644"},
	}
	if !slices.Equal(changes, want) {
		t.Fatalf("ParseRawDiff = %+v, want %+v", changes, want)
	}
}

// TestParseRawDiffKeepsAnUnknownModeForThePolicyToRefuse: a six-digit octal mode
// this build does not know is data, not a crash. It is carried raw so the
// non-regular refusal names it instead of an empty value.
func TestParseRawDiffKeepsAnUnknownModeForThePolicyToRefuse(t *testing.T) {
	raw := []byte(":100664 100664 aaa bbb M\x00odd.go\x00")

	changes, err := gitx.ParseRawDiff(raw)
	if err != nil {
		t.Fatalf("ParseRawDiff: %v", err)
	}
	if len(changes) != 1 || changes[0].Mode != "100664" {
		t.Fatalf("ParseRawDiff(unknown mode) = %+v, want the raw 100664 carried", changes)
	}
}

// TestParseRawDiffFailsClosedOnMalformedInput: a parser that guessed on a
// truncated header or an unknown status letter would let a change through
// unjudged. Every malformed shape is an error.
func TestParseRawDiffFailsClosedOnMalformedInput(t *testing.T) {
	for name, raw := range map[string]string{
		"no colon":          "100644 100644 aaa bbb M\x00p\x00",
		"missing mode":      ":100644 aaa bbb M\x00p\x00",
		"short mode":        ":10064 100644 aaa bbb M\x00p\x00",
		"non-octal mode":    ":100648 100644 aaa bbb M\x00p\x00",
		"missing path":      ":100644 100644 aaa bbb M\x00",
		"empty inner path":  ":100644 100644 aaa bbb M\x00\x00p\x00",
		"rename status":     ":100644 100644 aaa bbb R100\x00old\x00new\x00",
		"unknown status":    ":100644 100644 aaa bbb Z\x00p\x00",
		"absent added mode": ":000000 000000 aaa bbb A\x00p\x00",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := gitx.ParseRawDiff([]byte(raw)); !errors.Is(err, gitx.ErrMalformedDiff) {
				t.Fatalf("ParseRawDiff(%s) error = %v, want ErrMalformedDiff", name, err)
			}
		})
	}
}
