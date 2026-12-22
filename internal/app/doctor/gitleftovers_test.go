package doctor

import (
	"strings"
	"testing"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
)

// TestTheGitLeftoversLineNamesWhatWaits: the line is a warning that counts what
// git kept, names a few branches and says how to finish - never a problem, and
// never a command that runs.
func TestTheGitLeftoversLineNamesWhatWaits(t *testing.T) {
	r := &runner{opts: Options{Leftovers: &Leftovers{
		Base:      "main",
		Branches:  []string{"feat/a", "feat/b"},
		Stashes:   2,
		Worktrees: 1,
	}}}

	check := r.gitLeftovers()
	if check.Status != domaindoctor.StatusWarning {
		t.Fatalf("status = %v, want a warning: leftovers are dead weight, not a break", check.Status)
	}
	for _, want := range []string{
		"2 branch(es) not merged into main (feat/a, feat/b)",
		"2 stash(es)",
		"1 extra worktree(s)",
		"git branch -d",
	} {
		if !strings.Contains(check.Detail, want) {
			t.Errorf("the line does not say %q: %s", want, check.Detail)
		}
	}
}

// TestNoRepositoryLeavesTheGitLeftoversLineOK: a folder that is not a repository
// was never asked, and the line says that instead of inventing zero leftovers.
func TestNoRepositoryLeavesTheGitLeftoversLineOK(t *testing.T) {
	check := (&runner{}).gitLeftovers()
	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("status = %v, want ok when nothing was measured: %s", check.Status, check.Detail)
	}
}
