package plan_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
)

// dirtyGit is a worktree that is not the commit: HEAD carries one tree and the
// worktree another, which is the state the task doc itself creates.
type dirtyGit struct{}

func (dirtyGit) HeadTree(string) (string, error)       { return "aaaaaaaa", nil }
func (dirtyGit) WorktreeTree(string) (string, error)   { return "bbbbbbbb", nil }
func (dirtyGit) TreeOf(string, string) (string, error) { return "", errors.New("no such commit") }
func (dirtyGit) Stage(string, string) error            { return nil }

// Diff answers the add form, which this file never runs: the close asks for trees,
// not for the candidate it already paid for.
func (dirtyGit) Diff(string, string) (string, error) { return "", nil }

// TestPlanNamesTheFlagWhenItCannotRecordTheTree: the refusal has to name the way
// past it, or the human is left with a step that will not close and no reason why.
func TestPlanNamesTheFlagWhenItCannotRecordTheTree(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: dirtyGit{}}, files)

	if res.Code == plan.CodeOK {
		t.Fatalf("Code = %d, want a refusal: the worktree is not the commit", res.Code)
	}
	if !strings.Contains(res.Message, "not a commit") && !strings.Contains(res.Message, "not the commit") {
		t.Errorf("message %q does not say why the step did not close", res.Message)
	}
	if !strings.Contains(res.Message, "--commit") {
		t.Errorf("message %q does not name --commit: the human is left with a mark nobody can write", res.Message)
	}
	step := lastStep(t, files)
	if step.Done {
		t.Error("Done = true, want false: a step closes on its commit")
	}
	if step.Commit != "" {
		t.Errorf("Commit = %q, want empty: nothing is guessed", step.Commit)
	}
}
