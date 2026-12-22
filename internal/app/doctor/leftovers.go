package doctor

import (
	"fmt"
	"strings"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
)

// Leftovers is what git kept after the work: the branches the default branch
// does not carry, the stashes and the worktrees beyond this checkout. The
// adapter measures it, doctor reports it, and nobody deletes it here: an
// unmerged branch may be the only copy of its work.
type Leftovers struct {
	Base      string
	Branches  []string
	Stashes   int
	Worktrees int
}

// gitLeftovers reports what git kept after the work. It is a warning and never
// a problem: nothing is broken, and a branch that is not merged may be the only
// copy of its work, so the line names them and runs no command.
func (r *runner) gitLeftovers() domaindoctor.Check {
	left := r.opts.Leftovers
	if left == nil {
		return domaindoctor.OK(domaindoctor.CheckGitLeftovers, "this run was given no repository to read")
	}
	if len(left.Branches) == 0 && left.Stashes == 0 && left.Worktrees == 0 {
		if left.Base == "" {
			return domaindoctor.OK(domaindoctor.CheckGitLeftovers, "no default branch to compare against, and no stash or worktree is waiting")
		}
		return domaindoctor.OK(domaindoctor.CheckGitLeftovers, "nothing is waiting: no branch is unmerged, no stash, no extra worktree")
	}

	parts := make([]string, 0, 3)
	if len(left.Branches) > 0 {
		parts = append(parts, fmt.Sprintf("%d branch(es) not merged into %s (%s)", len(left.Branches), left.Base, namedFew(left.Branches, 5)))
	}
	if left.Stashes > 0 {
		parts = append(parts, fmt.Sprintf("%d stash(es)", left.Stashes))
	}
	if left.Worktrees > 0 {
		parts = append(parts, fmt.Sprintf("%d extra worktree(s)", left.Worktrees))
	}
	return domaindoctor.Warning(domaindoctor.CheckGitLeftovers,
		strings.Join(parts, ", ")+"; delete what you delivered: git branch -d, git stash drop, git worktree remove")
}

// namedFew names up to max entries and counts the rest: a line that lists forty
// branches is a line nobody reads.
func namedFew(names []string, max int) string {
	if len(names) <= max {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:max], ", ") + fmt.Sprintf(" and %d more", len(names)-max)
}
