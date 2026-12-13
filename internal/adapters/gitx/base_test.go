package gitx_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
)

// TestFeatureBaseIsTheEmptyTreeWhenTheRepositoryHasNoCommit: a project that
// starts before its first commit still records where it started. The empty
// tree is that place, and it must really be in the object database: a base
// git cannot diff against would trade "no base" for a count that never took.
func TestFeatureBaseIsTheEmptyTreeWhenTheRepositoryHasNoCommit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "odachi test")
	git(t, root, "config", "user.email", "test@odachi.local")
	write(t, filepath.Join(root, "notas.txt"), "primera línea\n")

	got, err := gitx.FeatureBase(root)
	if err != nil {
		t.Fatalf("FeatureBase(commit-less): %v", err)
	}
	if got != gitx.EmptyTree {
		t.Fatalf("FeatureBase(commit-less) = %q, want the empty tree %q", got, gitx.EmptyTree)
	}
	git(t, root, "cat-file", "-e", got)
	if kind := git(t, root, "cat-file", "-t", got); kind != "tree" {
		t.Errorf("cat-file -t %s = %q, want tree", got, kind)
	}
}

// TestFeatureBaseIsHeadWhenACommitExists: the empty tree is only the answer
// when there is no commit to start from. A repository with one records that
// commit, exactly as it always did.
func TestFeatureBaseIsHeadWhenACommitExists(t *testing.T) {
	root, base := newRepo(t)

	got, err := gitx.FeatureBase(root)
	if err != nil {
		t.Fatalf("FeatureBase: %v", err)
	}
	if got != base {
		t.Errorf("FeatureBase = %q, want HEAD %q", got, base)
	}
	if got == gitx.EmptyTree {
		t.Errorf("FeatureBase = the empty tree in a repository with a commit")
	}
}

// TestEmptyTreeBaseAnswersNothingWhenACommitExists: a document that lost its
// base in a repository that already has commits must not be stamped at the
// first plan. HEAD now is the feature's own work, and the empty tree would
// count history that predates it; neither is where the feature started.
func TestEmptyTreeBaseAnswersNothingWhenACommitExists(t *testing.T) {
	root, _ := newRepo(t)

	got, err := gitx.EmptyTreeBase(root)
	if err != nil {
		t.Fatalf("EmptyTreeBase: %v", err)
	}
	if got != "" {
		t.Errorf("EmptyTreeBase = %q, want no stamp when a commit exists", got)
	}
}

// TestEmptyTreeBaseWritesTheEmptyTreeInACommitlessRepository: the stamp a
// first plan writes names a tree git holds, so the close can diff against
// it. Computing the sha through git -not typing a constant- keeps the answer
// right whatever hash the repository uses.
func TestEmptyTreeBaseWritesTheEmptyTreeInACommitlessRepository(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "odachi test")
	git(t, root, "config", "user.email", "test@odachi.local")

	got, err := gitx.EmptyTreeBase(root)
	if err != nil {
		t.Fatalf("EmptyTreeBase(commit-less): %v", err)
	}
	if got != gitx.EmptyTree {
		t.Fatalf("EmptyTreeBase(commit-less) = %q, want the empty tree %q", got, gitx.EmptyTree)
	}
	git(t, root, "cat-file", "-e", got)

	again, err := gitx.EmptyTreeBase(root)
	if err != nil {
		t.Fatalf("EmptyTreeBase(second call): %v", err)
	}
	if again != got {
		t.Errorf("EmptyTreeBase(second call) = %q, want %q (idempotent)", again, got)
	}
}

// TestFeatureBaseRefusesAFolderGitCannotRead: outside a repository there is
// no object database to write the empty tree into, and no HEAD to record.
// The caller reads that error as "record nothing", which is what a folder
// with no git has always meant.
func TestFeatureBaseRefusesAFolderGitCannotRead(t *testing.T) {
	plain := t.TempDir()
	write(t, filepath.Join(plain, "notas.txt"), "sin repo\n")

	if got, err := gitx.FeatureBase(plain); err == nil {
		t.Errorf("FeatureBaseoutside a repository = %q, no error; want the refusal", got)
	}
	if got, err := gitx.EmptyTreeBase(plain); err == nil {
		t.Errorf("EmptyTreeBase outside a repository = %q, no error; want the refusal", got)
	}
}

// TestIsEmptyTreeAnswersInTheRepositorysOwnHash: plan asks the adapter
// whether a recorded base is the empty tree, because the answer depends on
// the repository's hash, not on a sha1 constant typed in the caller. The
// sha git computed for this repository is the test: the well-known sha1
// empty tree answers true here, and HEAD, empty and garbage answer false.
func TestIsEmptyTreeAnswersInTheRepositorysOwnHash(t *testing.T) {
	root, base := newRepo(t)

	if !gitx.IsEmptyTree(root, gitx.EmptyTree) {
		t.Errorf("IsEmptyTree(EmptyTree) = false, want true")
	}
	if gitx.IsEmptyTree(root, base) {
		t.Errorf("IsEmptyTree(HEAD) = true, want false")
	}
	if gitx.IsEmptyTree(root, "") {
		t.Errorf("IsEmptyTree(empty) = true, want false")
	}
	if gitx.IsEmptyTree(root, "not-a-tree-at-all") {
		t.Errorf("IsEmptyTree(garbage) = true, want false")
	}
}

// TestParentNamesTheCommitBefore: the restamp at a close counts from the
// parent of the step's commit, so the adapter answers that parent -and
// distinguishes the three states a caller must not confuse: a true root
// (no parent header), a readable parent, and a commit git cannot read.
func TestParentNamesTheCommitBefore(t *testing.T) {
	root, first := newRepo(t)

	got, isRoot, err := gitx.Parent(root, first)
	if err != nil {
		t.Fatalf("Parent(first commit): %v", err)
	}
	if got != "" || !isRoot {
		t.Errorf("Parent(first commit) = %q, root=%v; want \"\", true -a true root", got, isRoot)
	}

	write(t, filepath.Join(root, "notes.txt"), "segunda línea\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "second")
	second := git(t, root, "rev-parse", "HEAD")

	got, isRoot, err = gitx.Parent(root, second)
	if err != nil {
		t.Fatalf("Parent(second): %v", err)
	}
	if got != first || isRoot {
		t.Errorf("Parent(second) = %q, root=%v; want %q, false -a readable parent", got, isRoot, first)
	}

	if _, _, err := gitx.Parent(root, "no-such-commit"); err == nil {
		t.Error("Parent(unknown) = nil error, want the refusal")
	}
	if _, _, err := gitx.Parent(root, ""); err == nil {
		t.Error("Parent(empty) = nil error, want the refusal")
	}
}

// TestParentReportsAnUnreadableParentInAShallowClone: a depth-1 clone
// holds the tip commit but not its parent object, and git grafts the
// boundary so rev-parse <tip>^ fails exactly like a root commit's would.
// Reading the parent header separates the states, and probing the parent
// object separates them again: this parent is present in the tip's
// header but unreadable here, so Parent answers ("", false, an
// ErrParentUnreadable) -unknown, never the root answer and never a sha
// no caller could diff against (0487 third correction; flipped from
// answering the header sha, which let a close persist an unreadable base).
func TestParentReportsAnUnreadableParentInAShallowClone(t *testing.T) {
	root, _ := newRepo(t)
	write(t, filepath.Join(root, "notes.txt"), "segunda línea\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "second")
	tip := git(t, root, "rev-parse", "HEAD")

	dest := filepath.Join(t.TempDir(), "clone")
	git(t, root, "-c", "protocol.file.allow=always", "clone", "--depth", "1", "file:///"+filepath.ToSlash(root), dest)
	if shallow := git(t, dest, "rev-parse", "--is-shallow-repository"); shallow != "true" {
		t.Fatalf("fixture clone is-shallow-repository = %q, want true -the test needs the grafted boundary", shallow)
	}

	got, isRoot, err := gitx.Parent(dest, tip)
	if !errors.Is(err, gitx.ErrParentUnreadable) {
		t.Fatalf("Parent(shallow tip) err = %v, want ErrParentUnreadable", err)
	}
	if got != "" || isRoot {
		t.Errorf("Parent(shallow tip) = %q, root=%v; want \"\", false -unknown, not root, not a sha", got, isRoot)
	}
}
