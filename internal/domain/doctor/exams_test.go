package doctor

import (
	"strings"
	"testing"
)

// TestExamLedgerNamesAnExamWhoseSkillDoesNotShip: the corpus can keep an exam for
// a skill the binary no longer carries, and that exam measures nothing. It is not
// coverage, and the line says so instead of leaving a name nobody reads (0400).
func TestExamLedgerNamesAnExamWhoseSkillDoesNotShip(t *testing.T) {
	check := Exams([]string{"alpha"}, []string{"alpha", "ghost"})

	if check.Status != StatusWarning {
		t.Fatalf("an orphan exam is %v, want a warning: %s", check.Status, Line(check))
	}
	for _, want := range []string{"1 skill, every one measured", "1 exam names a skill this binary does not ship", "ghost"} {
		if !strings.Contains(check.Detail, want) {
			t.Errorf("the line does not say %q: %s", want, check.Detail)
		}
	}
}

// TestExamLedgerCountsTheSkillsWithNoExam: the debt is a number a human reads,
// and the skill that already has an exam is not in it. The line is a warning and
// not a problem: a text nobody measured is a claim nobody can repeat, and no
// command is broken by it (0400).
func TestExamLedgerCountsTheSkillsWithNoExam(t *testing.T) {
	check := Exams([]string{"alpha", "beta"}, []string{"alpha"})

	if check.Number != CheckExams {
		t.Fatalf("the debt line is check %d, want check %d", check.Number, CheckExams)
	}
	if check.Status != StatusWarning {
		t.Fatalf("the debt is %v, want a warning: %s", check.Status, Line(check))
	}
	for _, want := range []string{"1 of 2 skills have no exam", "beta"} {
		if !strings.Contains(check.Detail, want) {
			t.Errorf("the line does not say %q: %s", want, check.Detail)
		}
	}
	if strings.Contains(check.Detail, "alpha") {
		t.Errorf("the skill that has an exam is counted as debt: %s", check.Detail)
	}
}

// TestExamLedgerSaysEverySkillIsMeasured: a payload whose skills all have an exam
// has no debt, and the line says what it counted instead of a bare tick.
func TestExamLedgerSaysEverySkillIsMeasured(t *testing.T) {
	check := Exams([]string{"alpha"}, []string{"alpha"})

	if check.Status != StatusOK {
		t.Fatalf("a measured payload is %v, want ok: %s", check.Status, Line(check))
	}
	if !strings.Contains(check.Detail, "1 skill, every one measured") {
		t.Errorf("the line does not say what it counted: %s", check.Detail)
	}
}

// TestExamLedgerNamesTheFirstFourAndHowManyItHid: a doctor line is one line, so
// the debt names four skills and the rest as a number, the way the rules ledger
// does. Naming twenty-six would be a paragraph nobody reads (0299).
func TestExamLedgerNamesTheFirstFourAndHowManyItHid(t *testing.T) {
	check := Exams([]string{"a", "b", "c", "d", "e", "f"}, nil)

	want := "6 of 6 skills have no exam: a, b, c, d, and 2 more"
	if check.Detail != want {
		t.Errorf("the line reads %q, want %q", check.Detail, want)
	}
}
