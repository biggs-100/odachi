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
}
