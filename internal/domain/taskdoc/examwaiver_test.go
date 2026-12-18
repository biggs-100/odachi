package taskdoc_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

func TestTheExamWaiverTravelsWithItsReason(t *testing.T) {
	md := "# turnos\nExam: waived - guide wording only\n\n## Requirements (verbatim, from the user)\nR1 · \"reservar turnos\"\n"
	doc := taskdoc.Parse(md)
	if !doc.ExamWaived || doc.ExamWaiverReason != "guide wording only" {
		t.Fatalf("exam waiver = %v %q", doc.ExamWaived, doc.ExamWaiverReason)
	}
	again := taskdoc.Parse(doc.Render())
	if !again.ExamWaived || again.ExamWaiverReason != doc.ExamWaiverReason {
		t.Fatalf("round trip lost the exam waiver: %+v", again)
	}

	bare := taskdoc.Parse("# turnos\nExam: waived - \n")
	if bare.ExamWaived {
		t.Fatal("a waiver without a reason was read as a decision")
	}
}
