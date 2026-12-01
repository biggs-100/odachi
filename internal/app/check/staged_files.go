package check

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// stagedFiles makes project reads describe the commit a message lane is judging.
// The clone store, Git's own files, clone-local proof evidence, the explicit
// proof file and the commit-message file stay on the real filesystem: they are
// evidence about the candidate, not bytes inside it.
type stagedFiles struct {
	real    Files
	git     Git
	root    string
	store   string
	message string
	proof   string

	// cached is what one listing already answered. The gate lists a directory and
	// then reads every document in it; asking git for each one was a process per
	// document, three and a half minutes per commit (0377). The bytes come from
	// the staged tree the listing came from, which cannot change during a run, so
	// the cache needs no clock.
	cached *sync.Map // repository-relative path -> cachedFile
}

// cachedFile is one answer from the listing's batch: the bytes, or the fact that
// the staged tree does not have the path.
type cachedFile struct {
	data  []byte
	found bool
}

func newStagedFiles(opts Options, files Files, git Git) Files {
	return stagedFiles{
		real:    files,
		git:     git,
		root:    filepath.Clean(opts.Dir),
		store:   absolutePath(opts.Store),
		message: absolutePath(explicitPath(opts.Dir, opts.Message)),
		proof:   absolutePath(explicitPath(opts.Dir, opts.Proof)),
		cached:  &sync.Map{},
	}
}

// answer is one staged path: the cache the listing filled first, git second.
func (f stagedFiles) answer(rel string) (cachedFile, error) {
	if cached, ok := f.cached.Load(rel); ok {
		return cached.(cachedFile), nil
	}
	data, found, err := f.git.StagedFile(f.root, rel)
	if err != nil {
		return cachedFile{}, err
	}
	answer := cachedFile{data: data, found: found}
	f.cached.Store(rel, answer)
	return answer, nil
}

func (f stagedFiles) Exists(path string) (bool, error) {
	rel, staged := f.projectPath(path)
	if !staged {
		return f.real.Exists(path)
	}
	answer, err := f.answer(rel)
	if err != nil {
		return false, err
	}
	return answer.found, nil
}

func (f stagedFiles) Read(path string) ([]byte, error) {
	rel, staged := f.projectPath(path)
	if !staged {
		return f.real.Read(path)
	}
	answer, err := f.answer(rel)
	if err != nil {
		return nil, err
	}
	if !answer.found {
		return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrNotExist}
	}
	return answer.data, nil
}

// List names one staged directory and reads its documents in the same question:
// the gate lists the directory and then reads every document in it, and one
// batch is one git process instead of one per document (0377).
func (f stagedFiles) List(dir string) ([]string, error) {
	rel, staged := f.projectPath(dir)
	if !staged {
		return f.real.List(dir)
	}
	names, err := f.git.StagedList(f.root, rel)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(names))
	for _, name := range names {
		paths = append(paths, path.Join(rel, name))
	}
	if len(paths) == 0 {
		return names, nil
	}
	// A batch that fails is not this call's failure: the listing answered, and a
	// read that needs the bytes still asks for them one by one.
	if data, err := f.git.StagedFiles(f.root, paths); err == nil {
		for _, child := range paths {
			body, ok := data[child]
			f.cached.Store(child, cachedFile{data: body, found: ok})
		}
	}
	return names, nil
}

func (f stagedFiles) Write(path string, data []byte) error {
	if _, staged := f.projectPath(path); staged {
		return fmt.Errorf("cannot write %s during a commit-message check: project files come from the staged index", path)
	}
	return f.real.Write(path, data)
}

func (f stagedFiles) ModTime(path string) (time.Time, error) {
	if _, staged := f.projectPath(path); staged {
		return time.Time{}, fmt.Errorf("cannot read the worktree timestamp of %s during a commit-message check", path)
	}
	return f.real.ModTime(path)
}

func (f stagedFiles) Remove(path string) error {
	if _, staged := f.projectPath(path); staged {
		return fmt.Errorf("cannot remove %s during a commit-message check: project files come from the staged index", path)
	}
	return f.real.Remove(path)
}

// projectPath names a path relative to the staged tree, or reports that it
// belongs to the real filesystem. The comparisons are lexical and volume-aware:
// a sibling such as /project-other is outside /project, not inside it.
func (f stagedFiles) projectPath(path string) (string, bool) {
	abs := absolutePath(path)
	if withinPath(f.store, abs) || samePath(f.message, abs) || samePath(f.proof, abs) {
		return "", false
	}
	rel, inside := relativePath(absolutePath(f.root), abs)
	if !inside {
		return "", false
	}
	slashed := filepath.ToSlash(rel)
	if slashed == proofDir || strings.HasPrefix(slashed, proofDir+"/") {
		return "", false
	}
	for part := range strings.SplitSeq(slashed, "/") {
		if strings.EqualFold(part, ".git") {
			return "", false
		}
	}
	return slashed, true
}

func absolutePath(path string) string {
	if path == "" {
		return ""
	}
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return filepath.Clean(path)
}

func samePath(left, right string) bool {
	if left == "" || right == "" {
		return false
	}
	rel, err := filepath.Rel(left, right)
	return err == nil && rel == "."
}

func relativePath(root, path string) (string, bool) {
	if root == "" {
		return "", false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

func withinPath(root, path string) bool {
	_, inside := relativePath(root, path)
	return inside
}
