package plan_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

func TestPlanWaiveExamRecordsTheReasonInThePreamble(t *testing.T) {
	files := project()
	res := plan.Run(plan.Options{Dir: "raiz", WaiveExam: true, WaiveExamReason: "documentation only"}, files)
	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want OK (%s)", res.Code, res.Message)
	}
	doc := taskdoc.Parse(files.content(t))
	if !doc.ExamWaived || doc.ExamWaiverReason != "documentation only" {
		t.Errorf("doc waiver = %v %q", doc.ExamWaived, doc.ExamWaiverReason)
	}
	if !strings.Contains(res.Message, "exam waived for odd/tasks/0001-reserva-de-turno.md") || !strings.Contains(res.Message, "documentation only") {
		t.Errorf("message = %q, want the record and reason", res.Message)
	}

	refused := plan.Run(plan.Options{Dir: "raiz", WaiveExam: true}, project())
	if refused.Code == plan.CodeOK || !strings.Contains(refused.Message, "--because") {
		t.Errorf("a waiver without a reason was not refused naming --because: %q", refused.Message)
	}
}
