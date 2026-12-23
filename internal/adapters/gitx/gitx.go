// Package gitx is the git edge. It answers four questions the gates need:
// which tree is in the worktree right now, which paths changed since the base
// commit, which modules were added to go.mod, and what the candidate looks like
// as a diff.
//
// Every command is local. There is no fetch, no pull, no remote: a gate must
// work offline and must never wait on the network.
package gitx

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
)

// gitProcesses counts the git processes this process spawned. One check pays it
// in milliseconds and the suite pays it five hundred times over, so the number is
// the cost both share (0378).
var gitProcesses atomic.Int64

// run executes git in root and returns stdout. The error carries git's own
// stderr, because "exit status 128" alone tells a human nothing.
func run(root string, args ...string) (string, error) {
	return runEnv(root, nil, args...)
}

// runInput is run with the given bytes on the command's stdin, which is how
// `git cat-file --batch` takes its list of objects: one process for many blobs
// instead of one process per blob (0377).
func runInput(root, input string, args ...string) (string, error) {
	gitProcesses.Add(1)
	cmd := execGit(root, args...)
	cmd.Stdin = strings.NewReader(input)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, msg)
	}
	return stdout.String(), nil
}

// runEnv is run with extra environment variables, used to point git at a
// throwaway index file so a tree can be read without touching the real one.
func runEnv(root string, env []string, args ...string) (string, error) {
	gitProcesses.Add(1)
	cmd := execGit(root, args...)
	cmd.Env = append(cmd.Env, env...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, msg)
	}
	return stdout.String(), nil
}

// TreeHash returns the tree of the CURRENT worktree, not just HEAD.
//
// Why it matters: a proof is only valid for the exact bytes it was produced
// from. Hashing HEAD would accept a proof recorded before an uncommitted edit,
// which is precisely the mistake this tool exists to prevent.
//
// The tree is written through a THROWAWAY index (GIT_INDEX_FILE inside a temp
// directory): the real index, the worktree and the human's git configuration
// are never touched. Untracked files are part of the worktree and are included;
// files git ignores stay out, so build output cannot invalidate a proof.
// A repository with no commit yet hashes the same way, from an empty index.
//
// `git stash create` was the first implementation and it was wrong twice: it
// ignores untracked files, so a new file left the hash unchanged and a stale
// proof still looked valid, and it fails before the first commit.
func TreeHash(root string) (string, error) {
	dir, err := os.MkdirTemp("", "odachi-index-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}

	if err := stageWorktree(root, env); err != nil {
		return "", err
	}

	tree, err := runEnv(root, env, "write-tree")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(tree), nil
}

// stageWorktree fills the caller's throwaway index with the worktree: HEAD's
// tree first, nothing at all when there is no commit, then every file git does
// not ignore.
//
// The index starts at HEAD and not at the base the caller compares against. A
// path the base tracked and a later commit untracked keeps its index entry when
// the index is read from that base, and `add --all` then stages the file again
// although git ignores it now: `review` named a tree `check` never asks about,
// and a machine-local edit to that file moved the verdict's id. HEAD is the only
// parent that agrees with TreeHash, so every verb names the same bytes.
func stageWorktree(root string, env []string) error {
	// HEAD's tree first, and nothing at all when there is no commit. One
	// read-tree answers both: it fails exactly when HEAD names no commit, so
	// the rev-parse guard in front of it bought a second process for every
	// snapshot (0542). A failure while HEAD does exist is a real error, so the
	// empty tree is read only after HEAD itself failed to resolve.
	if _, err := runEnv(root, env, "read-tree", "HEAD"); err != nil {
		if _, headErr := runEnv(root, env, "rev-parse", "--verify", "HEAD"); headErr == nil {
			return err
		}
		if _, err := runEnv(root, env, "read-tree", "--empty"); err != nil {
			return err
		}
	}

	_, err := runEnv(root, env, "add", "--all", "--", ".")
	return err
}

// CommitTrees names the tree of every commit from base to HEAD, newest first. A
// verification is signed on a worktree that becomes the tree of the commit that
// follows it, so the record a later documents-only tree may reuse is found among
// these trees and nowhere else (0382).
func CommitTrees(root, base string) ([]string, error) {
	base = strings.TrimSpace(base)
	if base == "" {
		return nil, nil
	}
	// An empty-tree base -either format's, asked of this repository- is
	// a range from the beginning, like Messages: git log must never be
	// handed a tree as a range endpoint (0487 sha256 correction).
	rangeSpec := base + "..HEAD"
	if IsEmptyTree(root, base) {
		rangeSpec = "HEAD"
	}
	out, err := run(root, "log", "--format=%T", rangeSpec)
	if err != nil {
		return nil, err
	}

	trees := make([]string, 0, 4)
	for _, line := range strings.Split(out, "\n") {
		tree := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if tree == "" {
			continue
		}
		trees = append(trees, tree)
	}
	return trees, nil
}

// Between names the paths that differ between two trees. Both are tree ids, as
// git writes them; the empty tree is one of them when the proof predates the
// first commit. A tree git no longer has in its object database is an error, and
// the caller keeps the generic message it already had.
func Between(root, from, to string) ([]string, error) {
	// An empty-tree side is read as this repository's own empty tree,
	// written so the diff can read it: a caller handing the sha1
	// constant to a sha256 repository would otherwise name an object
	// that format cannot read (0487 sha256 correction).
	var err error
	if IsEmptyTree(root, from) {
		from, err = ensureEmptyTree(root)
		if err != nil {
			return nil, err
		}
	}
	if IsEmptyTree(root, to) {
		to, err = ensureEmptyTree(root)
		if err != nil {
			return nil, err
		}
	}
	out, err := run(root, "diff", "--name-only", from, to)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	paths := make([]string, 0, 8)
	for _, line := range strings.Split(out, "\n") {
		path := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths, nil
}

// Head is the commit the worktree is on: what a feature starts from when its
// task doc is written. A repository with no commit has no HEAD, and that error is
// the answer "nothing to record".
func Head(root string) (string, error) {
	out, err := run(root, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Branch is the name of the branch HEAD is on. The message lane reads the
// feature from it: `feat/0373-slug` selects the same task document the commit-msg
// hook passes as --feature, so one staged candidate is judged once.
//
// A detached HEAD sits on no branch and answers "": CI checks a pull request out
// that way, and "no name" is the fallback the lane already had, not a failure. A
// repository git cannot read is an error, and the caller keeps the fallback
// instead of guessing a feature from a broken answer.
func Branch(root string) (string, error) {
	out, err := run(root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(out)
	if name == "HEAD" {
		return "", nil
	}
	return name, nil
}

// HeadTree is the tree HEAD carries: the bytes of the last commit. A step is
// remembered by these bytes because a rebase rewrites the commit, never the tree.
// A repository with no commit has no tree, and the error says so.
func HeadTree(root string) (string, error) {
	out, err := run(root, "rev-parse", "--verify", "HEAD^{tree}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// TreeOf is the tree a commit carries. The commit must still exist in this clone:
// an unknown or collected sha is an error, and the caller says so instead of
// guessing.
func TreeOf(root, commit string) (string, error) {
	trimmed := strings.TrimSpace(commit)
	if trimmed == "" {
		return "", fmt.Errorf("no commit to read a tree from")
	}
	out, err := run(root, "rev-parse", "--verify", trimmed+"^{tree}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Stage adds one path to the real index. Unlike stageWorktree, this touches the
// human's index: the close calls it for the task doc it just wrote, so the tree
// a proof describes and the tree the commit carries are one tree. Only the named
// path is added - sweeping the worktree in would stage work nobody chose.
func Stage(root, path string) error {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return fmt.Errorf("git: no path to stage")
	}
	_, err := run(root, "add", "--", trimmed)
	return err
}

// Has reports whether commit is reachable from HEAD: "this commit is on this
// branch". Exit 1 is the answer "no", not an error; any other failure is an error.
func Has(root, commit string) (bool, error) {
	trimmed := strings.TrimSpace(commit)
	if trimmed == "" {
		return false, nil
	}

	cmd := execGit(root, "merge-base", "--is-ancestor", trimmed, "HEAD")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("git merge-base --is-ancestor %s HEAD: %w: %s", trimmed, err, strings.TrimSpace(stderr.String()))
}

// CommitWithTree is the oldest commit reachable from HEAD carrying the tree: the
// commit those bytes landed in, when they landed as one. A rebase rewrites the
// commit and keeps the tree, so this is how a step is found on the branch. The
// oldest match is the commit that introduced the bytes, not a later return to them.
func CommitWithTree(root, tree string) (string, error) {
	trimmed := strings.TrimSpace(tree)
	if trimmed == "" {
		return "", nil
	}
	if _, err := run(root, "rev-parse", "--verify", "HEAD"); err != nil {
		// No commit yet: no history to search, and nothing to claim.
		return "", nil
	}

	out, err := run(root, "log", "--format=%H %T", "HEAD")
	if err != nil {
		return "", err
	}

	found := ""
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if strings.HasPrefix(fields[1], trimmed) {
			found = fields[0]
		}
	}
	return found, nil
}

// Messages answers the commit messages of a range: every commit reachable from
// HEAD and not from base, whole, so a reader can find a trailer a change wrote
// about itself. Nothing here decides what a trailer is.
//
// A base with no commit behind it -the empty tree, or nothing- is a range from
// the beginning: every commit HEAD carries. A repository whose HEAD is an unborn
// branch has an empty history, not a failure: the first change of a new project is
// reviewed before it has a commit, and a log ranged from the empty tree
// would turn that into a dead end. A repository git cannot read keeps its
// error: reading it as "no commits" hid the trailers of a tree that did
// have them (0207). The empty tree is asked of this repository
// (IsEmptyTree), so a sha256 placeholder takes the same branch as the
// sha1 constant (0487 sha256 correction).
func Messages(root, base string) ([]string, error) {
	rangeSpec := base + "..HEAD"
	if base == "" || IsEmptyTree(root, base) {
		if _, err := Head(root); err != nil {
			// Only an unborn HEAD is an empty history. symbolic-ref answers
			// whenever HEAD names a branch, with or without a commit behind it.
			if _, unreadable := run(root, "symbolic-ref", "-q", "HEAD"); unreadable != nil {
				return nil, err
			}
			return []string{}, nil
		}
		rangeSpec = "HEAD"
	}

	out, err := run(root, "log", "--format=%B%x00", rangeSpec)
	if err != nil {
		return nil, err
	}

	messages := []string{}
	for _, raw := range strings.Split(out, "\x00") {
		if text := strings.TrimSpace(raw); text != "" {
			messages = append(messages, text)
		}
	}
	return messages, nil
}

// MergeBase is the fork point of HEAD and a ref: the commit a document-less
// change started from, and the base its review must name. It answers the same
// fork point Candidate diffs against, so the proof and the review describe one
// range.
func MergeBase(root, ref string) (string, error) {
	return compareBase(root, strings.TrimSpace(ref))
}

// Ancestor answers whether older is an ancestor of newer: the question
// `git merge-base --is-ancestor` answers, and equal commits are not "an ancestor"
// -the caller already decided equality, and folding the two would hide which one
// it heard.
func Ancestor(root, older, newer string) (bool, error) {
	older, newer = strings.TrimSpace(older), strings.TrimSpace(newer)
	if older == "" || newer == "" {
		return false, errors.New("git: an ancestry question needs two commits")
	}
	return reachableFrom(root, newer, older)
}

// OnDefaultBranch answers whether HEAD sits on the default branch of the clone
// as base names it: origin/main names `main`, refs/remotes/origin/main names
// `main` too, and a remote on `trunk` names `trunk`. A local branch is the
// default one when it carries that name; its upstream is not the test, because
// `git checkout -b feat origin/main` gives the feature branch exactly that
// upstream (branch.autoSetupMerge), and a feature branch is not the default one.
//
// A detached HEAD has no name, so the refs answer: that branch's commits, and
// whether HEAD is one of them. A clone with no such branch -CI checks a pull
// request out detached and keeps no local default- answers no, which is what
// keeps the trailer lane verifiable there.
func OnDefaultBranch(root, base string) (branch string, on bool, err error) {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		return "", false, fmt.Errorf("no base to follow: a default branch is named by the ref it tracks")
	}

	listing, err := run(root, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if err != nil {
		return "", false, err
	}
	candidates := defaultCandidates(listing, trimmed)
	if len(candidates) == 0 {
		return "", false, nil
	}

	name, detached, err := checkedOut(root)
	if err != nil {
		return "", false, err
	}
	if !detached {
		for _, candidate := range candidates {
			if candidate == name {
				return candidate, true, nil
			}
		}
		return "", false, nil
	}

	for _, candidate := range candidates {
		inside, err := reachableFrom(root, candidate, "HEAD")
		if err != nil {
			return "", false, err
		}
		if inside {
			return candidate, true, nil
		}
	}
	return "", false, nil
}

// defaultCandidates reads the local branch a base ref names: the ref without its
// remote. The listing is one branch name per line, and the comparison is the
// whole name, so feat/main is not `main`.
func defaultCandidates(listing, base string) []string {
	short := localName(base)

	names := []string{}
	for _, line := range strings.Split(listing, "\n") {
		if name := strings.TrimSpace(line); name == short {
			names = append(names, name)
		}
	}
	return names
}

// localName is the local spelling a base ref would have: origin/main and
// refs/remotes/origin/main both name `main`, and any other ref names itself.
func localName(base string) string {
	if rest, ok := strings.CutPrefix(base, "refs/remotes/"); ok {
		if _, branch, found := strings.Cut(rest, "/"); found {
			return branch
		}
		return rest
	}
	if rest, ok := strings.CutPrefix(base, "origin/"); ok {
		return rest
	}
	return base
}

// checkedOut names the branch HEAD is on, or reports that it is detached. A
// detached HEAD is an answer here, not an error: the exit code tells them apart,
// because a repository git cannot read is a failure this lane must not swallow.
func checkedOut(root string) (name string, detached bool, err error) {
	cmd := execGit(root, "symbolic-ref", "--short", "-q", "HEAD")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err == nil {
		return strings.TrimSpace(stdout.String()), false, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return "", true, nil
	}
	return "", false, fmt.Errorf("git symbolic-ref --short -q HEAD: %w: %s", err, strings.TrimSpace(stderr.String()))
}

// reachableFrom reports whether commit is reachable from ref: "this commit is on
// that branch". Exit 1 is the answer "no", not an error.
func reachableFrom(root, ref, commit string) (bool, error) {
	cmd := execGit(root, "merge-base", "--is-ancestor", commit, ref)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("git merge-base --is-ancestor %s %s: %w: %s", commit, ref, err, strings.TrimSpace(stderr.String()))
}

// Resolve names the commit a spelling points at, in full. A base is a commit, not
// a text: `6aeb877` and its forty characters describe the same diff, and a gate
// that compared the strings refused a verdict that judged exactly those bytes.
// The `^{commit}` suffix refuses a tree or a blob: what a base must name is the
// commit itself.
func Resolve(root, ref string) (string, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "", fmt.Errorf("no ref to resolve: a base names a commit")
	}
	out, err := run(root, "rev-parse", "--verify", trimmed+"^{commit}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// ChangedPaths returns every path that differs between the base's fork point and
// the worktree: tracked files changed or staged since that merge-base, plus
// untracked files that are not ignored. The result is sorted and de-duplicated
// so callers and error messages are deterministic.
func ChangedPaths(root, base string) ([]string, error) {
	target, err := compareBase(root, base)
	if err != nil {
		return nil, err
	}
	if target == "" {
		target, err = ensureEmptyTree(root)
		if err != nil {
			return nil, err
		}
	}

	diff, err := run(root, "diff", "--name-only", target)
	if err != nil {
		return nil, err
	}
	untracked, err := run(root, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}

	paths := map[string]bool{}
	for _, out := range []string{diff, untracked} {
		for _, line := range strings.Split(out, "\n") {
			path := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if path == "" {
				continue
			}
			paths[path] = true
		}
	}

	result := make([]string, 0, len(paths))
	for path := range paths {
		result = append(result, path)
	}
	sort.Strings(result)
	return result, nil
}

// BlobHash returns the content hash of one worktree file: the blob id git
// already owns, computed from the bytes with `git hash-object`. It is the
// receipt a finding carries — identity by content, not by environment.
//
// A path that is not an existing worktree file returns "" with no error: the
// candidate deleted it, or the reviewer invented it. That answer is a fact too,
// and the store must be able to tell "no file here" apart from "git broke", so a
// real git failure is an err and blocks the caller instead.
func BlobHash(root, path string) (string, error) {
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("gitx: could not stat %s: %w", path, err)
	}
	if info.IsDir() {
		return "", nil
	}

	out, err := run(root, "hash-object", "--", path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// StagedBlobHash returns the object id of one staged entry. A staged deletion
// answers an empty hash; an unmerged path is not one blob and is an error.
func StagedBlobHash(root, path string) (string, error) {
	if path == "" {
		return "", nil
	}
	out, err := run(root, "ls-files", "--stage", "-z", "--", ":(literal)"+filepath.ToSlash(path))
	if err != nil {
		return "", err
	}

	hash := ""
	for entry := range strings.SplitSeq(out, "\x00") {
		if entry == "" {
			continue
		}
		metadata, _, ok := strings.Cut(entry, "\t")
		if !ok {
			return "", fmt.Errorf("gitx: could not read the staged entry for %s", path)
		}
		fields := strings.Fields(metadata)
		if len(fields) != 3 || fields[2] != "0" {
			return "", fmt.Errorf("gitx: staged path %s is not a single unmerged entry", path)
		}
		if hash != "" {
			return "", fmt.Errorf("gitx: staged path %s names more than one entry", path)
		}
		hash = fields[1]
	}
	return hash, nil
}

// AddedDeps returns the module paths that go.mod requires now but did not
// require at base. A missing go.mod on either side means no dependencies, not
// an error: the first module in a project is not a failure.
func AddedDeps(root, base string) ([]string, error) {
	before, err := goModAt(root, base)
	if err != nil {
		return nil, err
	}
	after, err := worktreeFile(root, "go.mod")
	if err != nil {
		return nil, err
	}
	return addedDeps(before, after), nil
}

// StagedAddedDeps compares go.mod at base with :go.mod from the real index. A
// staged deletion means the candidate has no go.mod, not a read failure.
func StagedAddedDeps(root, base string) ([]string, error) {
	before, err := goModAt(root, base)
	if err != nil {
		return nil, err
	}
	hash, err := StagedBlobHash(root, "go.mod")
	if err != nil {
		return nil, err
	}
	if hash == "" {
		return addedDeps(before, nil), nil
	}
	out, err := run(root, "show", ":go.mod")
	if err != nil {
		return nil, err
	}
	return addedDeps(before, []byte(out)), nil
}

func addedDeps(before, after []byte) []string {
	existing := map[string]bool{}
	for _, path := range modulePaths(before) {
		existing[path] = true
	}

	added := map[string]bool{}
	for _, path := range modulePaths(after) {
		if !existing[path] {
			added[path] = true
		}
	}

	return slices.Sorted(maps.Keys(added))
}

// goModAt returns the go.mod content at rev, or nil when the revision has none.
// `cat-file -e` decides existence with its exit code, so a missing file is not
// confused with a real git failure.
func goModAt(root, rev string) ([]byte, error) {
	if _, err := run(root, "cat-file", "-e", rev+":go.mod"); err != nil {
		return nil, nil
	}
	out, err := run(root, "show", rev+":go.mod")
	if err != nil {
		return nil, err
	}
	return []byte(out), nil
}

// worktreeFile reads a file from the worktree, returning nil when it does not
// exist.
func worktreeFile(root, name string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(root, name))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("gitx: could not read %s: %w", name, err)
	}
	return data, nil
}

// modulePaths extracts the module paths of every require directive, single-line
// or block. Versions, comments and indirect markers are irrelevant here: the
// fence cares about which dependency appeared, not which version.
func modulePaths(gomod []byte) []string {
	var paths []string
	inBlock := false

	for raw := range strings.SplitSeq(string(gomod), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		if inBlock {
			if strings.HasPrefix(line, ")") {
				inBlock = false
				continue
			}
			if path := firstField(line); path != "" {
				paths = append(paths, path)
			}
			continue
		}

		if !strings.HasPrefix(line, "require") {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(line, "require"))
		if strings.HasPrefix(rest, "(") {
			inBlock = true
			continue
		}
		if path := firstField(rest); path != "" {
			paths = append(paths, path)
		}
	}

	return paths
}

// firstField returns the first whitespace-separated token of a go.mod directive,
// without quotes or a trailing comment.
func firstField(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	path := fields[0]
	if path == ")" || strings.HasPrefix(path, "//") {
		return ""
	}
	return strings.Trim(path, `"`)
}
