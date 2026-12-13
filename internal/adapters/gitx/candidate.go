package gitx

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Candidate reads the worktree once and answers the three questions every gate
// asks about it: the content tree, the paths that differ from base, and the diff.
//
// The verbs used to answer them with three reads, and each one built its own
// throwaway index and asked git for the merge-base again. On Windows a git
// process costs about 50ms, so a check spent most of its second measuring the
// same bytes. The three answers were never independent: they describe one
// worktree.
//
// One index, in a temp directory that is removed before returning, means the
// real index, the worktree and the human's git are never touched. Ignored files
// stay out; untracked files and deletions are part of the candidate.
func Candidate(root, base string) (tree string, paths []string, diff string, err error) {
	// The empty tree is "compare against nothing": there is no base commit, so
	// the index starts empty and every file in the worktree is an addition.
	target, err := compareBase(root, base)
	if err != nil {
		return "", nil, "", err
	}
	return snapshot(root, target)
}

// StagedCandidate reads the real index without modifying it and answers the same
// three questions about the tree a commit will carry. The index is first written
// as a tree, then read into a throwaway index for the cached diff: unstaged
// worktree changes can neither hide nor invent commit bytes.
func StagedCandidate(root, base string) (tree string, paths []string, diff string, err error) {
	target, err := compareBase(root, base)
	if err != nil {
		return "", nil, "", err
	}

	dir, err := os.MkdirTemp("", "odachi-staged-")
	if err != nil {
		return "", nil, "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}

	written, err := stagedTree(root)
	if err != nil {
		return "", nil, "", err
	}
	if _, err := runEnv(root, env, "read-tree", strings.TrimSpace(written)); err != nil {
		return "", nil, "", err
	}
	return indexSnapshot(root, env, target, written)
}

// StagedFile reads one file from the tree the real index will commit. It writes
// that index as a tree without taking an index lock, then reads the blob by object
// id: unstaged edits, deletions and pathspec metacharacters cannot change the
// answer. A missing path is absent, not an error; a directory is not a file.
func StagedFile(root, path string) ([]byte, bool, error) {
	name, err := stagedTreePath(path)
	if err != nil {
		return nil, false, err
	}
	if name == "." {
		return nil, false, fmt.Errorf("gitx: the staged root is not a file")
	}

	tree, err := stagedTree(root)
	if err != nil {
		return nil, false, err
	}
	entries, err := stagedEntriesOf(root, tree)
	if err != nil {
		return nil, false, err
	}
	for _, entry := range entries {
		if entry.path != name {
			continue
		}
		if entry.kind != "blob" {
			return nil, false, fmt.Errorf("gitx: staged path %s is not a file", path)
		}
		out, err := run(root, "cat-file", "blob", entry.object)
		if err != nil {
			return nil, false, err
		}
		return []byte(out), true, nil
	}
	// A recursive listing has no record for a directory: a path that only names
	// children is one, and asking for it as a file is the same refusal as before.
	for _, entry := range entries {
		if strings.HasPrefix(entry.path, name+"/") {
			return nil, false, fmt.Errorf("gitx: staged path %s is not a file", path)
		}
	}
	return nil, false, nil
}

// StagedList returns the immediate entry names of one directory in the tree the
// real index will commit, like os.ReadDir. A missing directory has no entries; a
// path that names a file is an error rather than an empty catalog.
func StagedList(root, dir string) ([]string, error) {
	name, err := stagedTreePath(dir)
	if err != nil {
		return nil, err
	}
	tree, err := stagedTree(root)
	if err != nil {
		return nil, err
	}
	entries, err := stagedEntriesOf(root, tree)
	if err != nil {
		return nil, err
	}

	prefix := ""
	if name != "." {
		prefix = name + "/"
	}
	seen := make(map[string]bool, len(entries))
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		// A path that names a file is not a directory, and the caller hears it.
		if entry.path == name && entry.kind != "tree" {
			return nil, fmt.Errorf("%s is not a directory", dir)
		}
		if !strings.HasPrefix(entry.path, prefix) {
			continue
		}
		rest := strings.TrimPrefix(entry.path, prefix)
		if rest == "" || strings.Contains(rest, "/") || seen[rest] {
			continue
		}
		seen[rest] = true
		names = append(names, rest)
	}

	slices.Sort(names)
	return names, nil
}

// stagedBatches counts the batched reads this process asked for: the artifacts of one commit are one question (0377).
var stagedBatches atomic.Int64

// stagedWriteTrees counts the write-tree processes this process asked for: two
// hundred reads of one index are one tree, and the counter is how a test proves
// the cache keeps that promise (0377).
var stagedWriteTrees atomic.Int64

// stagedIndexPaths remembers where one repository keeps its index, so the answer
// is asked once instead of once per artifact (0377).
var stagedIndexPaths sync.Map

// stagedTrees remembers the tree one index produced, keyed by the index's bytes:
// a tree is a function of the index and of nothing else, so identical bytes
// cannot name another tree and a newly staged file changes the key (0377).
var stagedTrees sync.Map

// stagedTreesByListing caches one recursive listing per tree. The commit hook
// reads every document of a directory, and one ls-tree answers all of them; the
// tree is an object in the database, so the listing cannot go stale (0377).
var stagedTreesByListing sync.Map

// stagedTree writes a throwaway copy of the real index as a tree. The copy keeps
// split-index links readable from the repository while every write-tree cache
// update lands outside the human's index. The object database gains the tree, but
// the staged bytes and the index file itself stay untouched.
//
// One index is one tree: the bytes of the index are the key, so a run that reads
// two hundred artifacts pays one copy and one write-tree (0377).
func stagedTree(root string) (string, error) {
	indexPath, err := stagedIndexPath(root)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(indexPath)
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("gitx: could not copy the staged index: %w", err)
	}
	if os.IsNotExist(err) {
		data = nil
	}
	key := root + "\x00" + fmt.Sprintf("%x", sha256.Sum256(data))
	if tree, ok := stagedTrees.Load(key); ok {
		return tree.(string), nil
	}

	dir, err := os.MkdirTemp("", "odachi-staged-tree-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	copiedIndex := filepath.Join(dir, "index")
	if data != nil {
		if err := os.WriteFile(copiedIndex, data, 0o600); err != nil {
			return "", fmt.Errorf("gitx: could not copy the staged index: %w", err)
		}
	}

	stagedWriteTrees.Add(1)
	out, err := runEnv(root, []string{
		"GIT_INDEX_FILE=" + copiedIndex,
		"GIT_OPTIONAL_LOCKS=0",
	}, "write-tree")
	if err != nil {
		return "", err
	}
	tree := strings.TrimSpace(out)
	stagedTrees.Store(key, tree)
	return tree, nil
}

// StagedFiles reads several project files from the tree the index will commit,
// in one question: the listing is cached per tree, and `cat-file --batch` reads
// every blob in one process. Two hundred artifacts are one git instead of two
// hundred (0377). A path the index does not have, or one that names a
// directory, is absent from the answer rather than an error: the caller asks for
// what it may read, and decides what the absence means.
func StagedFiles(root string, paths []string) (map[string][]byte, error) {
	tree, err := stagedTree(root)
	if err != nil {
		return nil, err
	}
	entries, err := stagedEntriesOf(root, tree)
	if err != nil {
		return nil, err
	}
	byPath := make(map[string]stagedTreeEntry, len(entries))
	for _, entry := range entries {
		byPath[entry.path] = entry
	}

	objects := make([]string, 0, len(paths))
	names := make([]string, 0, len(paths))
	for _, path := range paths {
		name, err := stagedTreePath(path)
		if err != nil {
			return nil, err
		}
		entry, ok := byPath[name]
		if !ok || entry.kind != "blob" {
			continue
		}
		objects = append(objects, entry.object)
		names = append(names, name)
	}
	if len(objects) == 0 {
		return map[string][]byte{}, nil
	}

	stagedBatches.Add(1)
	out, err := runInput(root, strings.Join(objects, "\n")+"\n", "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	return splitBatch(out, names)
}

// splitBatch reads `cat-file --batch` output back into the paths it asked about:
// each record is "<object> <type> <size>\n", then exactly size bytes, then a
// newline.
func splitBatch(out string, names []string) (map[string][]byte, error) {
	files := make(map[string][]byte, len(names))
	rest := out
	for _, name := range names {
		header, after, ok := strings.Cut(rest, "\n")
		if !ok {
			return nil, fmt.Errorf("gitx: a batched read ended before %s", name)
		}
		fields := strings.Fields(header)
		if len(fields) != 3 {
			return nil, fmt.Errorf("gitx: could not read the batched object header for %s", name)
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || len(after) < size {
			return nil, fmt.Errorf("gitx: could not read the batched size for %s", name)
		}
		files[name] = []byte(after[:size])
		rest = strings.TrimPrefix(after[size:], "\n")
	}
	return files, nil
}

// stagedIndexPath answers where the repository keeps its index, once per root.
func stagedIndexPath(root string) (string, error) {
	if cached, ok := stagedIndexPaths.Load(root); ok {
		return cached.(string), nil
	}
	out, err := run(root, "rev-parse", "--git-path", "index")
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(out)
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	stagedIndexPaths.Store(root, path)
	return path, nil
}

// stagedTreePath normalizes the repository-relative spelling Git receives and
// refuses a path that could escape the tree.
func stagedTreePath(name string) (string, error) {
	if name == "" {
		name = "."
	}
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("gitx: staged path %s is outside the repository", name)
	}
	clean := filepath.Clean(name)
	if clean == "." {
		return ".", nil
	}
	return filepath.ToSlash(clean), nil
}

// stagedTreeEntry is one NUL-delimited ls-tree record.
type stagedTreeEntry struct {
	kind   string
	object string
	path   string
}

// stagedEntriesOf lists one staged tree once, recursively, and caches the
// listing: every artifact read of one commit asks the same tree, and one ls-tree
// answers all of them. -t keeps the directory entries, because a listing of
// `odd` answers `tasks` as a name even when it has no file of its own; -z keeps
// paths with newlines readable.
func stagedEntriesOf(root, tree string) ([]stagedTreeEntry, error) {
	key := root + "\x00" + tree
	if cached, ok := stagedTreesByListing.Load(key); ok {
		return cached.([]stagedTreeEntry), nil
	}
	out, err := run(root, "--literal-pathspecs", "ls-tree", "-r", "-t", "-z", tree)
	if err != nil {
		return nil, err
	}

	var entries []stagedTreeEntry
	for raw := range strings.SplitSeq(out, "\x00") {
		if raw == "" {
			continue
		}
		metadata, path, ok := strings.Cut(raw, "\t")
		if !ok {
			return nil, fmt.Errorf("gitx: could not read a staged tree entry")
		}
		fields := strings.Fields(metadata)
		if len(fields) != 3 {
			return nil, fmt.Errorf("gitx: could not read a staged tree entry for %s", path)
		}
		entries = append(entries, stagedTreeEntry{
			kind: fields[1], object: fields[2], path: path,
		})
	}
	stagedTreesByListing.Store(key, entries)
	return entries, nil
}

// Correction is the worktree compared against one exact tree, without asking git
// for a fork point: the tree is the bytes a verdict judged, and a correction
// reviews what moved since those bytes. It returns the candidate tree, the paths
// that differ and their diff from the same throwaway index, so a caller never has
// to re-read a worktree that may have moved.
//
// It reuses the one throwaway index Candidate builds, so the real index, the
// worktree and the human's git are never touched.
func Correction(root, tree string) (candidateTree string, paths []string, diff string, err error) {
	target := strings.TrimSpace(tree)
	if target == "" {
		return "", nil, "", fmt.Errorf("no tree to correct against")
	}
	return snapshot(root, target)
}

// snapshot writes the worktree into a throwaway index and answers the content
// tree the index holds, the paths that differ from target, and their diff.
//
// The index is built from HEAD, not from target: see stageWorktree. The
// comparison still runs against target, which is what the candidate adds.
func snapshot(root, target string) (tree string, paths []string, diff string, err error) {
	dir, err := os.MkdirTemp("", "odachi-candidate-")
	if err != nil {
		return "", nil, "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}

	if target == "" {
		// This repository's own empty tree, written so the diff below
		// can read it -never the sha1 constant in a sha256 repository.
		target, err = ensureEmptyTree(root)
		if err != nil {
			return "", nil, "", err
		}
	}

	if err := stageWorktree(root, env); err != nil {
		return "", nil, "", err
	}

	written, err := runEnv(root, env, "write-tree")
	if err != nil {
		return "", nil, "", err
	}
	return indexSnapshot(root, env, target, written)
}

// indexSnapshot reads paths and diff from an index that already holds the
// candidate tree. The worktree and staged snapshots differ only in how they fill
// that index; both answers describe the same written tree.
func indexSnapshot(root string, env []string, target, written string) (tree string, paths []string, diff string, err error) {
	if target == "" {
		target, err = ensureEmptyTree(root)
		if err != nil {
			return "", nil, "", err
		}
	}

	names, err := runEnv(root, env, "diff", "--cached", "--name-only", target)
	if err != nil {
		return "", nil, "", err
	}

	text, err := runEnv(root, env, "diff", "--cached", "--no-color", "--no-ext-diff", "--no-textconv", target)
	if err != nil {
		return "", nil, "", err
	}

	return strings.TrimSpace(written), splitPaths(names), text, nil
}

// splitPaths reads one path per line, sorted and de-duplicated like the old
// ChangedPaths, so callers and error messages stay deterministic.
func splitPaths(out string) []string {
	seen := map[string]bool{}
	paths := make([]string, 0, strings.Count(out, "\n")+1)
	for line := range strings.SplitSeq(out, "\n") {
		path := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}
