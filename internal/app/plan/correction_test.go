package plan_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

func TestAPlanCorrectionCrossesTheSliceWithoutReopeningSteps(t *testing.T) {
	diff := authoredDiff("internal/app/thing.go", 401)
	files := newFakeFiles(map[string]string{taskPath: seedWithBase("abc1234")})

	blocked := plan.Run(plan.Options{Dir: "raiz", Text: "corregir hallazgo", Requirement: "R1", Git: fakeGit{diff: diff}}, files)
	if blocked.Code != plan.CodeBlocked || !strings.Contains(blocked.Message, "401") {
		t.Fatalf("a normal step past the slice was not refused: code %d %q", blocked.Code, blocked.Message)
	}

	res := plan.Run(plan.Options{Dir: "raiz", Text: "corregir hallazgo", Requirement: "R1", Correction: true, Git: fakeGit{diff: diff}}, files)
	if res.Code != plan.CodeOK {
		t.Fatalf("correction code = %d: %s", res.Code, res.Message)
	}
	doc := taskdoc.Parse(files.content(t))
	if len(doc.Steps) != 3 {
		t.Fatalf("steps = %d, want a new correction step beside the closed and open ones", len(doc.Steps))
	}
	if !doc.Steps[0].Done || doc.Steps[1].Done {
		t.Errorf("earlier steps changed state: %+v", doc.Steps[:2])
	}
	if !strings.Contains(res.Message, "correction step") || !strings.Contains(res.Message, "bypasses the 400-line cap") {
		t.Errorf("message = %q, want the correction note", res.Message)
	}
	if !doc.Steps[2].Correction {
		t.Errorf("the opened step is not marked as a correction: %+v", doc.Steps[2])
	}
}

func TestACorrectionBudgetIsProportionalAndNeedsBecauseToExceed(t *testing.T) {
	seedDoc := taskdoc.Parse(seedWithBase("abc1234"))
	seedDoc.AuthoredLines = 100
	rendered := seedDoc.Render()

	// original 100 => ceil(100/2) = 50; current 150 is exactly at the budget.
	exact := newFakeFiles(map[string]string{taskPath: rendered})
	res := plan.Run(plan.Options{Dir: "raiz", Text: "corregir hallazgo", Requirement: "R1", Correction: true, Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 150)}}, exact)
	if res.Code != plan.CodeOK {
		t.Fatalf("exact budget correction = %d: %s", res.Code, res.Message)
	}

	over := newFakeFiles(map[string]string{taskPath: rendered})
	refused := plan.Run(plan.Options{Dir: "raiz", Text: "corregir hallazgo", Requirement: "R1", Correction: true, Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 151)}}, over)
	if refused.Code != plan.CodeBlocked {
		t.Fatalf("over-budget correction = %d, want blocked (%s)", refused.Code, refused.Message)
	}
	for _, want := range []string{"51", "50", "--because"} {
		if !strings.Contains(refused.Message, want) {
			t.Errorf("refusal %q does not name %q", refused.Message, want)
		}
	}

	withReason := newFakeFiles(map[string]string{taskPath: rendered})
	accepted := plan.Run(plan.Options{Dir: "raiz", Text: "corregir hallazgo", Requirement: "R1", Correction: true, CorrectionReason: "el fix cruza el parser y el llamador", Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 151)}}, withReason)
	if accepted.Code != plan.CodeOK {
		t.Fatalf("over-budget correction with --because = %d: %s", accepted.Code, accepted.Message)
	}
	if !strings.Contains(accepted.Message, "el fix cruza el parser y el llamador") {
		t.Errorf("message = %q, want the recorded reason", accepted.Message)
	}
	doc := taskdoc.Parse(withReason.content(t))
	if !strings.Contains(strings.Join(doc.History, "\n"), "el fix cruza el parser y el llamador") {
		t.Errorf("task doc history does not record the correction reason: %v", doc.History)
	}
}

func TestAClosingStepRecordsTheOriginalAuthoredLines(t *testing.T) {
	files := newFakeFiles(map[string]string{taskPath: seedWithBase("abc1234")})
	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 120), worktree: "tree-close", head: "tree-close"}}, files)
	if res.Code != plan.CodeOK {
		t.Fatalf("close = %d: %s", res.Code, res.Message)
	}
	got := taskdoc.Parse(files.content(t))
	if got.AuthoredLines != 120 {
		t.Errorf("AuthoredLines = %d, want 120 recorded at the first close", got.AuthoredLines)
	}
	if round := taskdoc.Parse(got.Render()); round.AuthoredLines != 120 {
		t.Errorf("AuthoredLines did not survive Render/Parse: %d", round.AuthoredLines)
	}
}
