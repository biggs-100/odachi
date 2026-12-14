package gitx_test

import (
	"errors"
	"path/filepath"
	"strings"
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

// TestEmptyTreeAnswersThisRepositorysEmptyTreeWhenACommitExists: the
// correction lane seals the empty tree when the commit that landed its
// predecessor's tree is a root, and it asks the repository for the tree
// rather than typing a constant - a sha256 repository's placeholder is
// its own 64-hex tree (0488 F1).
func TestEmptyTreeAnswersThisRepositorysEmptyTreeWhenACommitExists(t *testing.T) {
	root, _ := newRepo(t)

	got, err := gitx.EmptyTreeOf(root)
	if err != nil {
		t.Fatalf("EmptyTreeOf: %v", err)
	}
	if got != gitx.EmptyTree {
		t.Fatalf("EmptyTree = %q, want this repository's empty tree %q", got, gitx.EmptyTree)
	}
	git(t, root, "cat-file", "-e", got)
	if kind := git(t, root, "cat-file", "-t", got); kind != "tree" {
		t.Errorf("cat-file -t %s = %q, want tree", got, kind)
	}
}

// TestHasRefNamesHeadsTagsAndRemotesByTheirShortSpelling: a correction
// must tell a ref from a sha before it resolves anything, because an
// all-hex branch name is indistinguishable from a short sha by spelling
// alone. The probe answers short spellings against heads, tags and
// remotes, and a sha spelling against none of them (0488 F2).
func TestHasRefNamesHeadsTagsAndRemotesByTheirShortSpelling(t *testing.T) {
	root, base := newRepo(t)
	git(t, root, "update-ref", "refs/heads/deadbeef", base)
	git(t, root, "update-ref", "refs/tags/cafe", base)
	git(t, root, "update-ref", "refs/remotes/origin/main", base)

	for _, name := range []string{"deadbeef", "cafe", "origin/main"} {
		if !gitx.HasRef(root, name) {
			t.Errorf("HasRef(%q) = false, want true: the ref exists", name)
		}
	}
	for _, name := range []string{"abc1234", "nosuchref", "", "HEAD"} {
		if gitx.HasRef(root, name) {
			t.Errorf("HasRef(%q) = true, want false: no such ref", name)
		}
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

// TestRepairedBaseAnswersTheEpochAStoredVerdictJudgedFrom: a pre-fix
// verdict stored the literal "HEAD"; repairing it today must name the
// parent of the commit that landed its tree -the diff it judged- never
// today's HEAD. A root anchor repairs to the empty tree, a hex spelling
// resolves as a sha, and a tree no commit carries answers false (0488).
func TestRepairedBaseAnswersTheEpochAStoredVerdictJudgedFrom(t *testing.T) {
	root, first := newRepo(t)
	firstTree := git(t, root, "rev-parse", "HEAD^{tree}")

	write(t, filepath.Join(root, "notes.txt"), "segunda línea\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "second")
	second := git(t, root, "rev-parse", "HEAD")
	secondTree := git(t, root, "rev-parse", "HEAD^{tree}")

	if got, ok := gitx.RepairedBase(root, secondTree, "HEAD"); !ok || got != first {
		t.Errorf("RepairedBase(second tree, HEAD) = %q, %v; want the anchor's parent %q, true", got, ok, first)
	}
	if got, ok := gitx.RepairedBase(root, firstTree, "HEAD"); !ok || !gitx.IsEmptyTree(root, got) {
		t.Errorf("RepairedBase(root tree, HEAD) = %q, %v; want this repository's empty tree, true", got, ok)
	}
	if got, ok := gitx.RepairedBase(root, secondTree, second[:7]); !ok || got != second {
		t.Errorf("RepairedBase(short sha) = %q, %v; want the resolved commit %q, true", got, ok, second)
	}
	if got, ok := gitx.RepairedBase(root, secondTree, second); !ok || got != second {
		t.Errorf("RepairedBase(full sha) = %q, %v; want the sha itself %q, true", got, ok, second)
	}
	if got, ok := gitx.RepairedBase(root, secondTree, gitx.EmptyTree); !ok || got != gitx.EmptyTree {
		t.Errorf("RepairedBase(empty tree) = %q, %v; want the placeholder sealed unchanged, true", got, ok)
	}
	if got, ok := gitx.RepairedBase(root, strings.Repeat("a", 40), "HEAD"); ok || got != "" {
		t.Errorf("RepairedBase(unlanded tree, HEAD) = %q, %v; want \"\", false -no epoch can be named", got, ok)
	}
	if got, ok := gitx.RepairedBase(root, secondTree, ""); ok || got != "" {
		t.Errorf("RepairedBase(empty base) = %q, %v; want \"\", false", got, ok)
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

// newSha256Repo builds a temporary repository hashing with sha256: the
// object format whose empty tree is not the well-known sha1 constant.
func newSha256Repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "--object-format=sha256")
	git(t, root, "config", "user.name", "odachi test")
	git(t, root, "config", "user.email", "test@odachi.local")
	return root
}

// addedLines counts the authored additions in a diff: every + line that
// is not a +++ header.
func addedLines(diff string) int {
	n := 0
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			n++
		}
	}
	return n
}

// TestDiffAgainstTheSha256EmptyTreeInAnUnbornRepository: the verifier's
// probe. A sha256 repository with no commit stamps its own 64-hex empty
// tree; diffing against it must not fork from HEAD -there is none- by
// way of merge-base, which is what the sha1-constant check alone did
// ("Not a valid object name HEAD"). The diff is takeable: every seeded
// line is an addition.
func TestDiffAgainstTheSha256EmptyTreeInAnUnbornRepository(t *testing.T) {
	root := newSha256Repo(t)
	write(t, filepath.Join(root, "agenda.txt"), "uno\ndos\ntres\n")

	stamped, err := gitx.EmptyTreeBase(root)
	if err != nil {
		t.Fatalf("EmptyTreeBase(sha256, unborn): %v", err)
	}
	if len(stamped) != 64 || stamped == gitx.EmptyTree {
		t.Fatalf("stamped base = %q, want this repo's 64-hex empty tree", stamped)
	}
	if kind := git(t, root, "cat-file", "-t", stamped); kind != "tree" {
		t.Fatalf("cat-file -t stamped = %q, want tree", kind)
	}

	diff, err := gitx.Diff(root, stamped)
	if err != nil {
		t.Fatalf("Diff(sha256 empty tree, unborn HEAD): %v", err)
	}
	if got := addedLines(diff); got != 3 {
		t.Errorf("Diff added %d lines, want the 3 seeded", got)
	}
}

// TestCandidateAgainstTheSha256EmptyTreeInAnUnbornRepository: Candidate
// rests on the same compareBase fork decision as Diff, so the sha256
// placeholder must take the "compare against nothing" branch there too.
func TestCandidateAgainstTheSha256EmptyTreeInAnUnbornRepository(t *testing.T) {
	root := newSha256Repo(t)
	write(t, filepath.Join(root, "agenda.txt"), "uno\ndos\ntres\n")
	stamped, err := gitx.EmptyTreeBase(root)
	if err != nil {
		t.Fatalf("EmptyTreeBase(sha256, unborn): %v", err)
	}

	_, paths, diff, err := gitx.Candidate(root, stamped)
	if err != nil {
		t.Fatalf("Candidate(sha256 empty tree, unborn HEAD): %v", err)
	}
	if len(paths) != 1 || paths[0] != "agenda.txt" {
		t.Errorf("Candidate paths = %v, want [agenda.txt]", paths)
	}
	if got := addedLines(diff); got != 3 {
		t.Errorf("Candidate diff added %d lines, want the 3 seeded", got)
	}
}

// TestCandidateWithNoBaseInASha256Repository: the "" base substitutes
// this repository's empty tree for the diff target -never the sha1
// constant, which no git command in a sha256 repository can read.
func TestCandidateWithNoBaseInASha256Repository(t *testing.T) {
	root := newSha256Repo(t)
	write(t, filepath.Join(root, "agenda.txt"), "uno\ndos\ntres\n")

	_, paths, diff, err := gitx.Candidate(root, "")
	if err != nil {
		t.Fatalf("Candidate(\"\", sha256 repo): %v", err)
	}
	if len(paths) != 1 || paths[0] != "agenda.txt" {
		t.Errorf("Candidate paths = %v, want [agenda.txt]", paths)
	}
	if got := addedLines(diff); got != 3 {
		t.Errorf("Candidate diff added %d lines, want the 3 seeded", got)
	}
}

// TestSha256EmptyTreeAfterACommitStillDiffsAndRanges: the control. Once
// the sha256 repository has a commit, its stamped empty tree still names
// "everything is new" to Diff, Messages and CommitTrees -the range from
// the beginning- and a real HEAD base is untouched.
func TestSha256EmptyTreeAfterACommitStillDiffsAndRanges(t *testing.T) {
	root := newSha256Repo(t)
	stamped, err := gitx.EmptyTreeBase(root)
	if err != nil {
		t.Fatalf("EmptyTreeBase(sha256, unborn): %v", err)
	}
	write(t, filepath.Join(root, "agenda.txt"), "uno\ndos\ntres\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "first commit")
	head := git(t, root, "rev-parse", "HEAD")

	if !gitx.IsEmptyTree(root, stamped) {
		t.Errorf("IsEmptyTree(sha256 stamped) = false, want true")
	}
	if gitx.IsEmptyTree(root, head) {
		t.Errorf("IsEmptyTree(HEAD) = true, want false")
	}

	diff, err := gitx.Diff(root, stamped)
	if err != nil {
		t.Fatalf("Diff(sha256 empty tree, committed): %v", err)
	}
	if got := addedLines(diff); got != 3 {
		t.Errorf("Diff added %d lines, want the 3 committed", got)
	}

	messages, err := gitx.Messages(root, stamped)
	if err != nil {
		t.Fatalf("Messages(sha256 empty tree): %v", err)
	}
	if len(messages) != 1 || messages[0] != "first commit" {
		t.Errorf("Messages = %v, want [first commit]", messages)
	}

	trees, err := gitx.CommitTrees(root, stamped)
	if err != nil {
		t.Fatalf("CommitTrees(sha256 empty tree): %v", err)
	}
	if len(trees) != 1 {
		t.Errorf("CommitTrees = %v, want the one committed tree", trees)
	}
}
