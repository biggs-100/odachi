package skilleval_test

import (
	"slices"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/skilleval"
)

// TestChangedNamesTheSkillAndItsExam: the close looks at what moved, and a skill
// owns two folders -its text and the exam that measures it- because the key is
// part of the identity: editing the question is editing the measurement (0410).
func TestChangedNamesTheSkillAndItsExam(t *testing.T) {
	t.Parallel()

	paths := []string{
		"skills/drive/SKILL.md",
		"internal/skilleval/testdata/exams/drive/key.json",
		"skills/drive/SKILL.md",
		"skills/.embed-fixture/SKILL.md",
		"skills/driven/SKILL.md",
		"docs/drive.md",
	}
	got := skilleval.Changed(paths, []string{"drive", "tests"})
	if !slices.Equal(got.Text, []string{"drive"}) {
		t.Fatalf("Changed.Text = %v, want [drive]", got.Text)
	}
	if !slices.Equal(got.Exam, []string{"drive"}) {
		t.Errorf("Changed.Exam = %v, want [drive]: the key and the task are the question", got.Exam)
	}
}

// TestChangedAnswersInOneOrder: two runs over the same tree answer the same words,
// so a close is reproducible instead of a map order (0410).
func TestChangedAnswersInOneOrder(t *testing.T) {
	t.Parallel()

	paths := []string{"skills/tests/SKILL.md", "skills/drive/SKILL.md"}
	got := skilleval.Changed(paths, []string{"tests", "drive"})
	if !slices.Equal(got.Text, []string{"drive", "tests"}) {
		t.Fatalf("Changed.Text = %v, want [drive tests]", got.Text)
	}
}

// TestDemandedBlocksOnTheSkillWhoseExamIsUnpaid: a changed skill with an exam and
// no record for the identity this tree gives it is what the close cannot pass; a
// changed skill with no exam is debt the close names and lets through (0410).
func TestDemandedBlocksOnTheSkillWhoseExamIsUnpaid(t *testing.T) {
	t.Parallel()

	got := skilleval.Demanded(
		skilleval.Moved{Text: []string{"drive", "commits"}},
		[]string{"drive", "tests"},
		map[string]bool{},
	)
	if !slices.Equal(got.Unpaid, []string{"drive"}) {
		t.Errorf("Unpaid = %v, want [drive]", got.Unpaid)
	}
	if !slices.Equal(got.Unmeasured, []string{"commits"}) {
		t.Errorf("Unmeasured = %v, want [commits]", got.Unmeasured)
	}
}

// TestDemandedPassesWhenTheRecordAnswersThisIdentity: the identity is the whole
// answer. A record filed for these bytes is exactly what the close asks for, and
// a second record is not owed (0410).
func TestDemandedPassesWhenTheRecordAnswersThisIdentity(t *testing.T) {
	t.Parallel()

	got := skilleval.Demanded(
		skilleval.Moved{Text: []string{"drive"}},
		[]string{"drive"},
		map[string]bool{"drive": true},
	)
	if len(got.Unpaid) != 0 || len(got.Unmeasured) != 0 {
		t.Fatalf("a paid skill still owes something: %+v", got)
	}
}

// TestDemandedDoesNotBlockOnASkillNobodyCanMeasure: a skill with no exam is a
// number nobody paid, not a gate: blocking it would demand writing the exam first,
// and that is another feature (0410).
func TestDemandedDoesNotBlockOnASkillNobodyCanMeasure(t *testing.T) {
	t.Parallel()

	got := skilleval.Demanded(
		skilleval.Moved{Text: []string{"commits"}},
		[]string{"drive", "tests"},
		map[string]bool{"commits": false},
	)
	if len(got.Unpaid) != 0 {
		t.Fatalf("a skill with no exam blocked the close: %v", got.Unpaid)
	}
	if !slices.Equal(got.Unmeasured, []string{"commits"}) {
		t.Errorf("Unmeasured = %v, want [commits]", got.Unmeasured)
	}
}
