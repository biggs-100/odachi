package check_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// TestACloseRefusesAnUnformattedTree: CI runs `gofmt -l .` and refuses what it
// prints, so a local close that said ready for the same tree sent a person to a red
// pull request and a second cycle. The gate reads the Go files this change carries
// and refuses them by name, before the proof is called ready.
func TestACloseRefusesAnUnformattedTree(t *testing.T) {
	files := readyFiles()
	files["a.go"] = "package turnos\n\nfunc Saluda(){\n}\n"

	got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree, changed: []string{"a.go"}}, check.Options{})
	if got.Code == 0 {
		t.Fatalf("an unformatted tree was ready: %s", got.Message)
	}
	said := got.Message + "\n" + strings.Join(got.Lines, "\n")
	for _, want := range []string{"a.go", "gofmt -w ."} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, said)
		}
	}

	// The same tree, formatted, passes the same question: the refusal is about the
	// bytes, not about carrying a Go file.
	files["a.go"] = "package turnos\n\nfunc Saluda() {\n}\n"
	if got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree, changed: []string{"a.go"}}, check.Options{}); got.Code != 0 {
		t.Fatalf("a formatted tree = %d (%s), want ready", got.Code, got.Message)
	}
}

// TestAnUnparseableGoFileIsRefusedByName: gofmt refuses a file it cannot parse, and
// so does the gate: the name is what a reader opens, and an unreadable shape is not
// a formatting preference.
func TestAnUnparseableGoFileIsRefusedByName(t *testing.T) {
	files := readyFiles()
	files["b.go"] = "package turnos\n\nfunc Rota( {\n"

	got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree, changed: []string{"b.go"}}, check.Options{})
	if got.Code == 0 {
		t.Fatalf("a tree that does not parse was ready: %s", got.Message)
	}
	said := got.Message + "\n" + strings.Join(got.Lines, "\n")
	for _, want := range []string{"b.go", "do not parse", "gofmt -w ."} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, said)
		}
	}
}

// TestACommittedGoFileIsCheckedAgainstTheFeatureBase: the file that hurts is the one
// the branch already committed. The worktree against HEAD does not carry it, so the
// gate reads the feature's range -the document's base to this tree-, which is the
// tree CI judges.
func TestACommittedGoFileIsCheckedAgainstTheFeatureBase(t *testing.T) {
	const base = "1111222233334444555566667777888899990000"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         base,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
	}.Render()
	files["a.go"] = "package turnos\n\nfunc Saluda(){\n}\n"

	git := &fakeGit{tree: currentTree}
	git.betweenByFrom = map[string][]string{base: {"a.go"}}

	got := run(t, newFakeFiles(files), git, check.Options{})
	if got.Code == 0 {
		t.Fatalf("an unformatted file committed on the branch was ready: %s", got.Message)
	}
	if !strings.Contains(got.Message, "a.go") {
		t.Errorf("the refusal does not name a.go: %s", got.Message)
	}
}

// TestADeletedGoFileIsSkipped: the path a change deleted has no bytes to format,
// and the skip is what keeps a deletion from being read as an unreadable file.
func TestADeletedGoFileIsSkipped(t *testing.T) {
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         "1111222233334444555566667777888899990000",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
	}.Render()

	git := &fakeGit{tree: currentTree}
	git.betweenByFrom = map[string][]string{"1111222233334444555566667777888899990000": {"borrado.go"}}

	if got := run(t, newFakeFiles(files), git, check.Options{}); got.Code != 0 {
		t.Fatalf("a deleted Go file was = %d (%s), want ready", got.Code, got.Message)
	}
}
