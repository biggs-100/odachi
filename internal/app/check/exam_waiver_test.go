package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

func examDoc(t *testing.T, waived bool) string {
	t.Helper()
	doc := taskdoc.Parse(waivedReviewableDoc("abc1234", true))
	doc.ExamWaived = waived
	doc.ExamWaiverReason = "guide wording only"
	return doc.Render()
}

func TestAChangedSkillWhoseExamIsUnpaidNamesTheCostAndWaiver(t *testing.T) {
	files := newFakeFiles(closedFiles())
	driveExam(files)
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc("abc1234", true))
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{"abc1234": {"skills/drive/SKILL.md"}}}

	got := run(t, files, git, check.Options{RequireReview: true})
	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonExamUnpaid {
		t.Fatalf("Code/Reason = %d/%q, want the unpaid exam", got.Code, got.Reason)
	}
	for _, want := range []string{"with, without", "x 3 draws", "6 paid runs", "--runs 1", "odachi plan --waive-exam"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("message = %q, want it to name %q", got.Message, want)
		}
	}
}

func TestAChangedSkillWhoseExamIsWaivedCloses(t *testing.T) {
	files := newFakeFiles(closedFiles())
	driveExam(files)
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(examDoc(t, true))
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{"abc1234": {"skills/drive/SKILL.md"}}}

	got := run(t, files, git, check.Options{RequireReview: true})
	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want Ready (%s)", got.Code, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "exam: waived by the human: guide wording only") {
		t.Errorf("ready lines do not name the exam waiver:\n%s", lines)
	}
}
