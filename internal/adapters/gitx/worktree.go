package gitx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The worktree edge creates and removes the detached checkout one leased worker
// edits. It creates no branch and never touches the repository's real index:
// `git worktree add --detach` gives the new worktree its own index, and every
// argument is an argv entry, so a space in a path is data and not a word break.
var (
	// ErrWorktreePath reports a destination the adapter refuses before it runs
	// git: empty or relative. A relative path would silently depend on the
	// process directory instead of the repository the caller named.
	ErrWorktreePath = errors.New("gitx: invalid worktree path")
	// ErrWorktreeMissing reports a path this repository does not register as a
	// removable detached worktree: a plain directory, the main working tree, a
	// branch checkout, or an already removed worktree. Removal refuses rather
	// than deletes work this adapter did not create.
	ErrWorktreeMissing = errors.New("gitx: the path is not a removable detached worktree")
)

// AddDetachedWorktree creates a worktree at path, checked out at base in detached
// HEAD. It creates no branch and leaves the repository's real index alone, so the
// caller can create one per attempt without disturbing the checkout the human is
// working in.
//
// The destination must be an absolute path: the adapter never resolves a
// destination against the process directory.
func AddDetachedWorktree(root, path, base string) error {
	target, err := absoluteWorktreePath(path)
	if err != nil {
		return err
	}
	commit := strings.TrimSpace(base)
	if commit == "" {
		return errors.New("gitx: no base to check the worktree out at")
	}
	_, err = run(root, "worktree", "add", "--detach", target, commit)
	return err
}

// RemoveWorktree removes one detached worktree this repository registered, with
// `--force` because a worker leaves edits and those edits are not a reason to
// keep the directory.
//
// The registry entry is the guard: a path that is not registered, is the main
// working tree, or is checked out on a branch is refused, so a caller can never
// force-remove a checkout it did not create. A registered worktree whose
// directory already vanished is still removable, which is how recovery cleans up
// after a crash.
func RemoveWorktree(root, path string) error {
	target, err := absoluteWorktreePath(path)
	if err != nil {
		return err
	}
	entries, err := worktreeEntries(root)
	if err != nil {
		return err
	}

	registered := false
	for _, entry := range entries {
		if !sameWorktreePath(entry.path, target) {
			continue
		}
		if entry.main || !entry.detached {
			return fmt.Errorf("%w: %s is %s", ErrWorktreeMissing, target, describeWorktree(entry))
		}
		registered = true
		break
	}
	if !registered {
		return fmt.Errorf("%w: %s", ErrWorktreeMissing, target)
	}

	_, err = run(root, "worktree", "remove", "--force", "--", target)
	return err
}

// worktreeEntry is one block of `git worktree list --porcelain`.
type worktreeEntry struct {
	path     string
	detached bool
	main     bool
}

// describeWorktree names why an entry is not removable, in the words a human
// reading the refusal needs.
func describeWorktree(entry worktreeEntry) string {
	if entry.main {
		return "the main working tree"
	}
	return "not detached"
}

// worktreeEntries reads the registered worktrees. Porcelain is line-based and
// prints paths unquoted: the first entry is the main working tree, a `detached`
// line marks a detached checkout, and a blank line ends an entry.
func worktreeEntries(root string) ([]worktreeEntry, error) {
	out, err := run(root, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}

	entries := []worktreeEntry{}
	current := worktreeEntry{}
	started := false
	flush := func() {
		if started {
			entries = append(entries, current)
			current = worktreeEntry{}
			started = false
		}
	}

	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSuffix(line, "\r")
		switch {
		case line == "":
			flush()
		case strings.HasPrefix(line, "worktree "):
			flush()
			current = worktreeEntry{
				path: strings.TrimSpace(strings.TrimPrefix(line, "worktree ")),
				main: len(entries) == 0,
			}
			started = true
		case line == "detached":
			current.detached = true
		}
	}
	flush()
	return entries, nil
}

// absoluteWorktreePath refuses a path that is not named absolutely and returns
// its cleaned form.
func absoluteWorktreePath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("%w: the path is empty", ErrWorktreePath)
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%w: %q is not absolute", ErrWorktreePath, path)
	}
	return filepath.Clean(path), nil
}

// sameWorktreePath compares the spelling git printed with the one the caller
// named. Windows accepts both separators and ignores case, and two different
// spellings can name one directory, so both are asked.
func sameWorktreePath(printed, named string) bool {
	left := filepath.Clean(filepath.FromSlash(printed))
	right := filepath.Clean(named)
	if runtime.GOOS == "windows" && strings.EqualFold(left, right) {
		return true
	}
	if left == right {
		return true
	}
	leftInfo, leftErr := os.Stat(left)
	rightInfo, rightErr := os.Stat(right)
	if leftErr != nil || rightErr != nil {
		return false
	}
	return os.SameFile(leftInfo, rightInfo)
}
