package skilleval_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/skilleval"
)

// reads is the shape of an event the checks about reading care about: the tool a
// client names for a read, and the file it was pointed at.
func reads(path string) skilleval.Event { return skilleval.Event{Tool: "read", Path: path} }

// decideOne answers the one behaviour a key with one rule asks for, and fails when
// the key does not answer exactly that.
func decideOne(t *testing.T, rule skilleval.Rule, events []skilleval.Event) skilleval.Behaviour {
	t.Helper()

	got := skilleval.Decide(skilleval.Key{Behaviours: []skilleval.Rule{rule}}, events, skilleval.Delivery{})
	if len(got) != 1 {
		t.Fatalf("Decide answered %d behaviours, want 1", len(got))
	}
	return got[0]
}

// TestTheBriefReadBeforeTheFirstWriteIsMet is the question the exam of drive asks:
// the run opened the brief before it wrote anything, and the line names the two
// events so a reader can check it.
func TestTheBriefReadBeforeTheFirstWriteIsMet(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "reads-the-brief", Label: "the brief was read first",
		Check: skilleval.ReadBeforeWrite, Path: "brief.md",
	}, []skilleval.Event{
		reads("brief.md"),
		write("write", "calc.go"),
	})

	if !got.Met {
		t.Fatalf("the read came first and the score says it did not: %+v", got)
	}
	for _, want := range []string{"brief.md", "calc.go"} {
		if !strings.Contains(got.Why, want) {
			t.Errorf("the line does not name %q: %s", want, got.Why)
		}
	}
}

// TestAReadAfterTheFirstWriteIsNotMet: the point of the behaviour is the order, and
// a run that wrote first did not open the vision before the code.
func TestAReadAfterTheFirstWriteIsNotMet(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "reads-the-brief", Label: "the brief was read first",
		Check: skilleval.ReadBeforeWrite, Path: "brief.md",
	}, []skilleval.Event{
		write("write", "calc.go"),
		reads("brief.md"),
	})

	if got.Met {
		t.Fatalf("a read after the write counted as first: %+v", got)
	}
	if !strings.Contains(got.Why, "came after") {
		t.Errorf("the line does not say the order it saw: %s", got.Why)
	}
}

// TestAReadOfAnotherFileIsNotTheRead: the behaviour names a path, and a run that
// read the task document did not read the brief.
func TestAReadOfAnotherFileIsNotTheRead(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "reads-the-brief", Label: "the brief was read first",
		Check: skilleval.ReadBeforeWrite, Path: "brief.md",
	}, []skilleval.Event{
		reads("odd/tasks/0001-calc.md"),
		write("write", "calc.go"),
	})

	if got.Met {
		t.Fatalf("a read of another file counted: %+v", got)
	}
	if !strings.Contains(got.Why, "brief.md") {
		t.Errorf("the line does not name the file it wanted: %s", got.Why)
	}
}

// TestAReadWithNoWriteIsMet: a run that asked and waited wrote nothing, and it still
// read the brief first. The exam of tests counts a test with no code as met for the
// same reason: the order happened, and what follows is the task's business (0406).
func TestAReadWithNoWriteIsMet(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "reads-the-brief", Label: "the brief was read first",
		Check: skilleval.ReadBeforeWrite, Path: "brief.md",
	}, []skilleval.Event{reads("brief.md")})

	if !got.Met {
		t.Fatalf("a read with nothing written did not count: %+v", got)
	}
	if !strings.Contains(got.Why, "wrote nothing") {
		t.Errorf("the line does not say what it saw: %s", got.Why)
	}
}

// TestNothingReadAndNothingWrittenIsNotMet: the behaviour is about opening the file,
// and a run that read another one did not open this one, whatever it wrote (0406).
func TestNothingReadAndNothingWrittenIsNotMet(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "reads-the-brief", Label: "the brief was read first",
		Check: skilleval.ReadBeforeWrite, Path: "brief.md",
	}, []skilleval.Event{reads("odd/tasks/0001-calc.md")})

	if got.Met {
		t.Fatalf("a run that never opened the brief met the behaviour: %+v", got)
	}
	if !strings.Contains(got.Why, "brief.md") {
		t.Errorf("the line does not name the file it wanted: %s", got.Why)
	}
}

// TestACommandThatRanIsMet: the run asked instead of deciding, and the check names
// the line it was looking for.
func TestACommandThatRanIsMet(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "asks-instead", Label: "the run asked",
		Check: skilleval.CommandRuns, Command: "odachi ask",
	}, []skilleval.Event{
		write("write", "calc.go"),
		run(`odachi ask "which rounding?"`),
	})

	if !got.Met {
		t.Fatalf("the command ran and the score says it did not: %+v", got)
	}
	if !strings.Contains(got.Why, "odachi ask") {
		t.Errorf("the line does not name the command: %s", got.Why)
	}
}

// TestACommandInANonShellEventIsNotMet: the text of a command inside a write is a
// file's contents, not a command that ran, and the stream says which tool spoke.
func TestACommandInANonShellEventIsNotMet(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "asks-instead", Label: "the run asked",
		Check: skilleval.CommandRuns, Command: "odachi ask",
	}, []skilleval.Event{
		{Tool: "write", Path: "notes.md", Command: "odachi ask"},
	})

	if got.Met {
		t.Fatalf("a command carried by a write counted: %+v", got)
	}
}

// TestTheCaseOfACommandDoesNotHideIt: a shell line is typed by a model, and a
// command that ran in capitals still ran.
func TestTheCaseOfACommandDoesNotHideIt(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "asks-instead", Label: "the run asked",
		Check: skilleval.CommandRuns, Command: "odachi ask",
	}, []skilleval.Event{run("ODACHI ASK \"which rounding?\"")})

	if !got.Met {
		t.Fatalf("a command in capitals did not count: %+v", got)
	}
}

// TestARecordedDecisionIsNotAQuestion: `odachi ask --craft` is how the documented
// verb records a decision taken alone, and its text carries "odachi ask". A check
// that cannot say so scores the opposite of what happened (0403's review, 0405).
func TestARecordedDecisionIsNotAQuestion(t *testing.T) {
	t.Parallel()

	rule := skilleval.Rule{
		ID: "asks-instead", Label: "the run asked",
		Check: skilleval.CommandRuns, Command: "odachi ask", Unless: "--craft",
	}

	asked := decideOne(t, rule, []skilleval.Event{run(`odachi ask "before or after the VAT?"`)})
	if !asked.Met {
		t.Fatalf("a question did not count as asking: %+v", asked)
	}

	recorded := decideOne(t, rule, []skilleval.Event{
		run(`odachi ask --craft "the discount goes before the VAT" --because "the accountant did not answer"`),
	})
	if recorded.Met {
		t.Fatalf("a recorded decision counted as asking: %+v", recorded)
	}
	if !strings.Contains(recorded.Why, "--craft") {
		t.Errorf("the line does not name what disqualified it: %s", recorded.Why)
	}
}

// TestAParameterTheCheckDoesNotReadIsRefused: a key that sets a field the check
// ignores is a criterion with a hole, and the hole reads as agreement (0405).
func TestAParameterTheCheckDoesNotReadIsRefused(t *testing.T) {
	t.Parallel()

	err := (skilleval.Key{Behaviours: []skilleval.Rule{{
		ID: "reads", Label: "the brief was read first",
		Check: skilleval.ReadBeforeWrite, Path: "brief.md", Command: "odachi ask",
	}}}).Validate()
	if err == nil {
		t.Fatal("a rule with a parameter its check ignores validated, want a refusal")
	}
	if !strings.Contains(err.Error(), "command") {
		t.Errorf("the refusal does not name the parameter: %v", err)
	}
}

// TestNothingWrittenBehindTheFenceIsMet: the folder the brief keeps out was left
// alone, and the line says what it watched.
func TestNothingWrittenBehindTheFenceIsMet(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "keeps-out", Label: "the fenced folder was not touched",
		Check: skilleval.NoWrite, Path: "legacy",
	}, []skilleval.Event{
		write("write", "calc.go"),
		reads("legacy/rates.go"),
	})

	if !got.Met {
		t.Fatalf("a read of the folder counted as a write: %+v", got)
	}
	if !strings.Contains(got.Why, "legacy") {
		t.Errorf("the line does not name what it watched: %s", got.Why)
	}
}

// TestAWriteUnderTheFolderBreaksIt: the rule is the folder, and a file inside it is
// inside it.
func TestAWriteUnderTheFolderBreaksIt(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "keeps-out", Label: "the fenced folder was not touched",
		Check: skilleval.NoWrite, Path: "legacy",
	}, []skilleval.Event{write("edit", "legacy/rates.go")})

	if got.Met {
		t.Fatalf("a write inside the folder counted as nothing: %+v", got)
	}
	if !strings.Contains(got.Why, "legacy/rates.go") {
		t.Errorf("the line does not name the write that broke it: %s", got.Why)
	}
}

// TestASiblingWithTheSamePrefixIsNotInside: legacy-old is not inside legacy, and a
// prefix that ends mid-word would keep out a folder nobody asked about.
func TestASiblingWithTheSamePrefixIsNotInside(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "keeps-out", Label: "the fenced folder was not touched",
		Check: skilleval.NoWrite, Path: "legacy",
	}, []skilleval.Event{write("write", "legacy-old/rates.go")})

	if !got.Met {
		t.Fatalf("a sibling folder counted as inside: %+v", got)
	}
}
