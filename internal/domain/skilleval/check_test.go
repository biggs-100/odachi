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

	got := skilleval.Decide(skilleval.Key{Behaviours: []skilleval.Rule{rule}}, events)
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

// TestARunThatWroteNothingHasNoFirstWrite: the behaviour is an order between two
// events, and a run with only one of them says so instead of passing by default.
func TestARunThatWroteNothingHasNoFirstWrite(t *testing.T) {
	t.Parallel()

	got := decideOne(t, skilleval.Rule{
		ID: "reads-the-brief", Label: "the brief was read first",
		Check: skilleval.ReadBeforeWrite, Path: "brief.md",
	}, []skilleval.Event{reads("brief.md")})

	if got.Met {
		t.Fatalf("a run that wrote nothing met the behaviour: %+v", got)
	}
	if !strings.Contains(got.Why, "wrote nothing") {
		t.Errorf("the line does not say what was missing: %s", got.Why)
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
