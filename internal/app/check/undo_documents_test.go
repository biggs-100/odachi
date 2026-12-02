package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/undone"
)

// undoFor writes the row a close stores, and the proof that names this tree: the
// state a plain `odachi check` sees after a documents-only commit moved the tree
// the row was taken for (0385).
func undoFor(t *testing.T, tree string, verdict undone.Verdict) *fakeFiles {
	t.Helper()
	files := storedClose(t)
	files.files[filepath.Join(dir, "proof", "0007-turnos.undone.txt")] =
		[]byte(undone.Render(undone.Evidence{
			Tree:    tree,
			Command: "go test ./...",
			Verdict: verdict,
			Note:    "the change adds no production behavior",
		}))
	return files
}

// TestAUndoRowOfADocumentsOnlyTreeSpeaksForThisOne: the row reverted the change of
// the tree the proof names, and the only thing that moved since is a document. A
// paragraph cannot flip a test, so this tree owes no second run, and the close says
// which tree the row is for (0385).
func TestAUndoRowOfADocumentsOnlyTreeSpeaksForThisOne(t *testing.T) {
	const proved = "1111222233334444555566667777888899990000"

	files := undoFor(t, proved, undone.NotOwed)
	git := &fakeGit{tree: currentTree}
	git.commitTrees = []string{proved}
	git.betweenByFrom = map[string][]string{proved: {"CHANGELOG.md"}}

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD"}, files, git, &fakeShell{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a documents-only delta owed a second row: %d %s %q", got.Code, got.Reason, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "only documents moved") || !strings.Contains(lines, proved) {
		t.Errorf("the report does not say which tree the row is for:\n%s", lines)
	}
}

// TestAUndoRowOfACodeDeltaDoesNotSpeakForThisOne: the delta carries code, so the row
// judged other bytes and the close still owes its own.
func TestAUndoRowOfACodeDeltaDoesNotSpeakForThisOne(t *testing.T) {
	const proved = "1111222233334444555566667777888899990000"

	files := undoFor(t, proved, undone.NotOwed)
	git := &fakeGit{tree: currentTree}
	git.commitTrees = []string{proved}
	git.betweenByFrom = map[string][]string{proved: {"internal/gastos/x.go"}}

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD"}, files, git, &fakeShell{})

	if got.Reason != gate.ReasonUndoMissing {
		t.Fatalf("reason = %q, want %q: code moved since the row was taken", got.Reason, gate.ReasonUndoMissing)
	}
}

// TestAMissedRowOfADocumentsOnlyTreeStillBlocks: the delta is paperwork and the row
// says the suite stayed green with the change undone. Paperwork never turns a miss
// into a pass.
func TestAMissedRowOfADocumentsOnlyTreeStillBlocks(t *testing.T) {
	const proved = "1111222233334444555566667777888899990000"

	files := undoFor(t, proved, undone.Missed)
	git := &fakeGit{tree: currentTree}
	git.commitTrees = []string{proved}
	git.betweenByFrom = map[string][]string{proved: {"odd/tasks/0007-turnos.md"}}

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD"}, files, git, &fakeShell{})

	if got.Reason != gate.ReasonUndoMissed {
		t.Fatalf("reason = %q, want %q: the row it would reuse is a miss", got.Reason, gate.ReasonUndoMissed)
	}
}
