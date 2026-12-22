package gitx

import "strings"

// Leftovers is what git kept after the work in one repository: the local
// branches the default branch does not carry, the stashes and the worktrees
// beyond the one that is checked out.
type Leftovers struct {
	Base      string
	Branches  []string
	Stashes   int
	Worktrees int
}

// Empty answers whether there is nothing waiting at all.
func (l Leftovers) Empty() bool {
	return len(l.Branches) == 0 && l.Stashes == 0 && l.Worktrees == 0
}

// ReadLeftovers reads them with four git calls and writes nothing. A repository
// with no default branch to compare against still reports its stashes and
// worktrees: what could not be measured is named by an empty Base, never guessed.
func ReadLeftovers(root string) (Leftovers, error) {
	out := Leftovers{Base: defaultBase(root)}

	if out.Base != "" {
		listed, err := run(root, "branch", "--no-merged", out.Base, "--format=%(refname:short)")
		if err != nil {
			return Leftovers{}, err
		}
		for _, line := range strings.Split(listed, "\n") {
			if name := strings.TrimSpace(line); name != "" {
				out.Branches = append(out.Branches, name)
			}
		}
	}

	stashes, err := run(root, "stash", "list")
	if err != nil {
		return Leftovers{}, err
	}
	for _, line := range strings.Split(stashes, "\n") {
		if strings.TrimSpace(line) != "" {
			out.Stashes++
		}
	}

	worktrees, err := run(root, "worktree", "list", "--porcelain")
	if err != nil {
		return Leftovers{}, err
	}
	for _, line := range strings.Split(worktrees, "\n") {
		if strings.HasPrefix(line, "worktree ") {
			out.Worktrees++
		}
	}
	// The checkout the command runs in is not a leftover.
	if out.Worktrees > 0 {
		out.Worktrees--
	}
	return out, nil
}

// defaultBase is the branch a delivered feature merges into: the remote's
// default branch when this clone knows it, then main, then master.
func defaultBase(root string) string {
	if shown, err := run(root, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		if name := strings.TrimPrefix(strings.TrimSpace(shown), "origin/"); name != "" {
			return name
		}
	}
	for _, name := range []string{"main", "master"} {
		if _, err := run(root, "rev-parse", "--verify", "--quiet", name); err == nil {
			return name
		}
	}
	return ""
}
