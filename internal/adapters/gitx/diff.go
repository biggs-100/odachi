package gitx

import (
	"os"
	"path/filepath"
	"strings"
)

// EmptyTree is git's hash of the empty tree under sha1. It lives here because
// gitx is what decides that "no base" means "everything is new": a caller
// passes "" or this hash and both render the same candidate.
const EmptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// emptyTreeSHA256 is git's hash of the empty tree under the sha256 object
// format -the value `git hash-object -t tree --stdin` computes in such a
// repository, pinned by the sha256 tests in base_test.go. IsEmptyTree
// recognizes both constants without asking git, so the common paths pay
// no extra git process; any other spelling is compared against the sha
// git computes for the repository at hand.
const emptyTreeSHA256 = "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321"

// compareBase is what "against this base" means: the merge-base of HEAD and
// base, not base itself. Two dots (`git diff base`) report every commit the
// base gained after the fork as a deletion, so a candidate on a branch looks
// like it deleted code it never touched — the promptfoo bug. The fork point is
// the candidate's parent, and everything since is the candidate.
//
// "" and the empty tree are the project's first day: there is no commit to fork
// from, and the caller wants "everything is new". The answer "" means that.
// "The empty tree" is asked of the repository (IsEmptyTree), never typed
// as the sha1 constant alone: a sha256 repository's placeholder is a
// 64-hex tree, and forking from it by merge-base would fail on an unborn
// HEAD -or call a tree "not a commit" on a born one- where comparing
// against nothing is the whole point (0487 sha256 correction).
func compareBase(root, base string) (string, error) {
	target := strings.TrimSpace(base)
	if target == "" || IsEmptyTree(root, target) {
		return "", nil
	}

	// HEAD's fork point with itself is HEAD, and HEAD is the default base: one
	// git process per verb that nobody needs to pay. A named base still asks
	// merge-base, because another branch's commits must not read as deletions.
	if target == "HEAD" {
		return target, nil
	}

	out, err := run(root, "merge-base", "HEAD", target)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Diff renders the candidate as one unified diff: everything that differs
// between base and the CURRENT worktree, including files that are not tracked
// yet, and excluding files git ignores.
//
// It uses the same technique as TreeHash and for the same reason: a throwaway
// index (GIT_INDEX_FILE inside a temp directory). `git diff base` alone would
// miss every new file — a reviewer that cannot see the new file cannot review
// the change that matters most — and staging into the real index would touch the
// human's git.
func Diff(root, base string) (string, error) {
	dir, err := os.MkdirTemp("", "odachi-diff-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}

	// The empty tree is "compare against nothing": there is no base commit, so
	// the index starts empty and every file in the worktree is an addition.
	target, err := compareBase(root, base)
	if err != nil {
		return "", err
	}
	if target == "" {
		// This repository's own empty tree, written so git can diff
		// against it -never the sha1 constant, which a sha256
		// repository cannot read at all.
		target, err = ensureEmptyTree(root)
		if err != nil {
			return "", err
		}
	}

	if err := stageWorktree(root, env); err != nil {
		return "", err
	}

	return runEnv(root, env, "diff", "--cached", "--no-color", "--no-ext-diff", "--no-textconv", target)
}
