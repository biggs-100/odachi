package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
)

// TestAClosingDocsNoteAfterProofAndVerdictStaysPaperwork: the closing commit is
// the first time the closed task doc reaches HEAD. Adding a WARNING/SUGGESTION
// note to that doc after proof and verdict changes only a document, and both
// pieces of evidence judged the closed tree already: neither may be invalidated.
func TestAClosingDocsNoteAfterProofAndVerdictStaysPaperwork(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	const judged = "9e9a800f6d1578115dafb0b154ff34bfa4499bd8"

	closedDoc := reviewableDoc(base, true)
	openAtHead := reviewableDoc(base, false)
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = closedDoc
	files["proof/0007-turnos.txt"] = proofFile(judged, "go test ./...", "ok\n")
	files[filepath.ToSlash(reviewPath(judged))] = verdictFileAtBase(t, judged, base)

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{
			"HEAD:odd/tasks/0007-turnos.md":      openAtHead,
			judged + ":odd/tasks/0007-turnos.md": closedDoc,
		},
		betweenByFrom: map[string][]string{
			base:   {"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
			judged: {"odd/tasks/0007-turnos.md"},
		},
	}

	got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the closing docs note = %d/%q (%s); want ready with the proof and verdict kept", got.Code, got.Reason, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "only documents moved") || !strings.Contains(lines, judged) {
		t.Errorf("the report does not say which tree the proof is for:\n%s", lines)
	}
}
