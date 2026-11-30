package gitx

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
)

// ErrMalformedDiff reports raw diff output this adapter cannot read without
// guessing. A parser that skipped a truncated header or an unknown status would
// report fewer changes than the worker made, and the fence would pass.
var ErrMalformedDiff = errors.New("gitx: malformed raw diff")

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

// sameWorktreePath compares the path git printed with the one the caller named.
// Git prints the spelling it stored, and the caller holds the one it asked for;
// the two can name one directory differently -a symlinked prefix on macOS, a
// Windows short name- and the leaf itself may be gone, which is the case this
// guard exists for: a lease whose directory already vanished. So the longest
// existing prefix decides by identity, and the names below it decide by
// spelling. Statting only the whole path would answer "different" whenever the
// leaf is missing, which is how the gate read a real registration as foreign.
func sameWorktreePath(printed, named string) bool {
	return samePathOrAncestor(filepath.Clean(filepath.FromSlash(printed)), filepath.Clean(named))
}

// samePathOrAncestor answers whether two spellings name one directory, walking up
// while a component does not exist yet. It stops at the root, so the walk is
// bounded by the path's depth.
func samePathOrAncestor(left, right string) bool {
	if sameSpelling(left, right) {
		return true
	}
	if leftInfo, leftErr := os.Stat(left); leftErr == nil {
		if rightInfo, rightErr := os.Stat(right); rightErr == nil {
			return os.SameFile(leftInfo, rightInfo)
		}
	}
	// One side is gone: the name here has to agree, and the parent above it is
	// the first component that can still answer by identity.
	if !sameSpelling(filepath.Base(left), filepath.Base(right)) {
		return false
	}
	leftParent, rightParent := filepath.Dir(left), filepath.Dir(right)
	if leftParent == left || rightParent == right {
		return false
	}
	return samePathOrAncestor(leftParent, rightParent)
}

// sameSpelling compares two names of one path. Windows accepts both separators
// and ignores case; every other platform is exact.
func sameSpelling(left, right string) bool {
	if left == right {
		return true
	}
	return runtime.GOOS == "windows" && strings.EqualFold(left, right)
}

// WorktreeChanges enumerates every change a detached worktree carries against
// the tree its lease recorded: tracked edits and deletions, and the files git
// does not track yet. The two commands are one question each: `git diff --raw
// --no-renames` reports the tracked half, and `git ls-files --others
// --exclude-standard` reports the untracked half a plain diff would miss.
//
// `--no-renames` is deliberate. A rename is reported as the deletion of the old
// path and the addition of the new one, so a move out of a mission surface is
// refused on both sides instead of hidden behind one entry. `-z` keeps a path
// with a space, a quote or a newline one token; nothing here reads lines.
func WorktreeChanges(ctx context.Context, dir, baseTree string) ([]domainlease.Change, error) {
	if ctx == nil {
		return nil, errors.New("gitx: the context is missing")
	}
	target := strings.TrimSpace(baseTree)
	if target == "" {
		return nil, errors.New("gitx: no base tree to compare the worktree against")
	}

	raw, err := runCtx(ctx, dir, "diff", "--raw", "-z", "--no-renames", target, "--")
	if err != nil {
		return nil, err
	}
	changes, err := ParseRawDiff([]byte(raw))
	if err != nil {
		return nil, err
	}

	others, err := runCtx(ctx, dir, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	untracked, err := untrackedChanges(dir, []byte(others))
	if err != nil {
		return nil, err
	}
	changes = append(changes, untracked...)
	return sortChanges(changes), nil
}

// ParseRawDiff reads the NUL-separated output of `git diff --raw -z
// --no-renames <tree> --`. Each entry is a colon-prefixed metadata token followed
// by one path token: old mode, new mode, old id, new id and the status letter.
//
// The mode a change carries is the side that exists: the new mode for an
// addition, a modification or a type change, the old mode for a deletion. It is
// kept exactly as git wrote it, and an unknown but well-formed mode is carried
// for the policy to refuse. A malformed mode, a truncated entry, an empty path or
// a status this command cannot produce is an error, never a skipped line. The
// result is ordered by path, kind and mode.
func ParseRawDiff(out []byte) ([]domainlease.Change, error) {
	tokens := strings.Split(string(out), "\x00")
	changes := make([]domainlease.Change, 0, len(tokens)/2)

	for i := 0; i < len(tokens); i++ {
		header := tokens[i]
		if header == "" {
			// One trailing NUL is how git ends the last entry; any other empty
			// token is a missing entry in the middle of the stream.
			if i == len(tokens)-1 {
				break
			}
			return nil, fmt.Errorf("%w: empty entry at token %d", ErrMalformedDiff, i)
		}
		if !strings.HasPrefix(header, ":") {
			return nil, fmt.Errorf("%w: entry %q does not begin with a colon", ErrMalformedDiff, header)
		}
		fields := strings.Fields(header[1:])
		if len(fields) != 5 {
			return nil, fmt.Errorf("%w: entry %q does not carry two modes, two ids and a status", ErrMalformedDiff, header)
		}

		i++
		if i >= len(tokens) || tokens[i] == "" {
			return nil, fmt.Errorf("%w: entry %q names no path", ErrMalformedDiff, header)
		}

		change, err := rawChange(fields, tokens[i])
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return sortChanges(changes), nil
}

// sortChanges orders the enumeration by path, kind and mode, and collapses an
// exact duplicate. Git and the untracked listing are two sources; one stable
// answer is what a caller can compare and report.
func sortChanges(changes []domainlease.Change) []domainlease.Change {
	slices.SortFunc(changes, func(left, right domainlease.Change) int {
		return cmp.Or(
			cmp.Compare(left.Path, right.Path),
			cmp.Compare(string(left.Kind), string(right.Kind)),
			cmp.Compare(left.Mode, right.Mode),
		)
	})
	return slices.Compact(changes)
}

// rawChange turns one parsed header and its path into a change. Both modes are
// validated even when only one side is used, because a malformed old mode in a
// deletion is still output this build does not understand.
func rawChange(fields []string, path string) (domainlease.Change, error) {
	oldMode, newMode, status := fields[0], fields[1], fields[4]
	for _, mode := range []string{oldMode, newMode} {
		if !validModeToken(mode) {
			return domainlease.Change{}, fmt.Errorf("%w: mode %q for %s is not six octal digits", ErrMalformedDiff, mode, path)
		}
	}
	if len(status) != 1 {
		return domainlease.Change{}, fmt.Errorf("%w: status %q for %s is not one letter", ErrMalformedDiff, status, path)
	}

	kind, mode := domainlease.ChangeKind(""), ""
	switch status[0] {
	case 'A':
		kind, mode = domainlease.ChangeAdded, newMode
	case 'M':
		kind, mode = domainlease.ChangeModified, newMode
	case 'D':
		kind, mode = domainlease.ChangeDeleted, oldMode
	case 'T':
		kind, mode = domainlease.ChangeTypeChanged, newMode
	default:
		return domainlease.Change{}, fmt.Errorf("%w: status %q for %s is not a change this command produces", ErrMalformedDiff, status, path)
	}
	if mode == "000000" {
		return domainlease.Change{}, fmt.Errorf("%w: %s carries no mode for its %s entry", ErrMalformedDiff, path, kind)
	}
	return domainlease.Change{Path: path, Kind: kind, Mode: mode}, nil
}

// validModeToken accepts exactly what git writes for a mode: six octal digits.
// The value is not restricted to the modes this build knows; that refusal belongs
// to the surface policy, which can name the raw value it refused.
func validModeToken(mode string) bool {
	if len(mode) != 6 {
		return false
	}
	for _, digit := range mode {
		if digit < '0' || digit > '7' {
			return false
		}
	}
	return true
}

// untrackedChanges turns the `ls-files --others` listing into additions. Git
// does not print a mode for a file it has never staged, so the worktree entry
// decides: a symlink is 120000, an executable regular file 100755, a regular file
// 100644, and anything else 000000, which the policy refuses as non-regular.
func untrackedChanges(dir string, out []byte) ([]domainlease.Change, error) {
	changes := make([]domainlease.Change, 0, 8)
	for path := range strings.SplitSeq(string(out), "\x00") {
		if path == "" {
			continue
		}
		info, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(path)))
		if err != nil {
			return nil, fmt.Errorf("gitx: could not inspect untracked %s: %w", path, err)
		}
		changes = append(changes, domainlease.Change{
			Path: path,
			Kind: domainlease.ChangeAdded,
			Mode: untrackedMode(info.Mode()),
		})
	}
	return changes, nil
}

// untrackedMode is the raw git mode an untracked worktree entry would carry.
func untrackedMode(mode fs.FileMode) string {
	switch {
	case mode&fs.ModeSymlink != 0:
		return "120000"
	case mode.IsRegular() && mode&0o111 != 0:
		return "100755"
	case mode.IsRegular():
		return "100644"
	default:
		return "000000"
	}
}

// runCtx is run under a context, so a cancelled attempt stops git instead of
// waiting for a tree it no longer needs. The environment is pinned the same way
// execGit pins it.
func runCtx(ctx context.Context, root string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=echo")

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
