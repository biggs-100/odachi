package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// pendingUnderJudgedProject is the state the formatting-delta reuse branch
// exists for: a closed feature whose tree was judged and approved, but whose
// approval is still pending, and then gofmt alone moves the worktree. The
// verdict is filed under the judged tree, which is no longer the worktree's.
func pendingUnderJudgedProject(t *testing.T) (dir, base, token string) {
	t.Helper()
	dir = t.TempDir()
	initRepo(t, dir)
	seedProject(t, dir)
	// The close path is the one that reuses an approval; it needs the mode on,
	// and the undo row is waived because this fixture is not about it.
	writeFile(t, dir, "odd/review.toml", "mode = \"on\"\n")
	commitAll(t, dir, "the project")
	base = headSHA(t, dir)

	writeFile(t, dir, "odd/tasks/0001-turnos.md", taskdoc.TaskDoc{
		Title:            "turnos",
		Base:             base,
		UndoWaived:       true,
		UndoWaiverReason: "the fixture does not exercise the undo row",
		Requirements:     []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:         []string{"reservo un turno"},
		Steps:            []taskdoc.Step{{ID: "T1", Text: "un paso", Requirement: "R1", Done: true, Commit: base}},
		History:          []string{`L1 · "reservar turnos"`},
	}.Render())

	// The judged bytes are Go that gofmt would rewrite: the delta that follows
	// is formatting only.
	writeFile(t, dir, "internal/app/turnos.go", "package app\n\nfunc Reservar() string {\nreturn \"nuevo\"\n}\n")

	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"},{"path":"odd/tasks/0001-turnos.md","lens":"reliability"}]}`)
	code, out, errOut := runDir(t, dir, []string{"review", "--attach", verdict, "--base", base}, "")
	if code != 0 {
		t.Fatalf("attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	token = ackTokenFrom(t, out)

	// gofmt only: the same code, formatted.
	writeFile(t, dir, "internal/app/turnos.go", "package app\n\nfunc Reservar() string {\n\treturn \"nuevo\"\n}\n")
	return dir, base, token
}

// namedExit is the command a refusal hands over, read from its "next:" line.
func namedExit(t *testing.T, output string) []string {
	t.Helper()
	for _, line := range strings.Split(output, "\n") {
		command, ok := strings.CutPrefix(strings.TrimSpace(line), "next: ")
		if !ok || strings.TrimSpace(command) == "" {
			continue
		}
		fields := strings.Fields(command)
		if len(fields) > 1 && fields[0] == "odachi" {
			return fields[1:]
		}
		t.Fatalf("the named exit %q is not an odachi command", command)
	}
	t.Fatalf("the refusal names no next command:\n%s", output)
	return nil
}

// TestThePendingAckRefusalNamesAnExitThatWorks: the formatting delta reuses the
// approval of the JUDGED tree, and --ack reads only the worktree's tree - so
// the ack command the exact-tree gate prints cannot be burned from here. The
// refusal must name an exit that works where it is printed, and the test runs
// it instead of trusting the words.
func TestThePendingAckRefusalNamesAnExitThatWorks(t *testing.T) {
	t.Parallel()
	dir, _, _ := pendingUnderJudgedProject(t)

	code, _, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, "")
	if code != 2 {
		t.Fatalf("check: code = %d, want 2 (stderr: %q)", code, errOut)
	}

	exit := namedExit(t, errOut)
	if code, out, errOut := runDir(t, dir, exit, ""); code != 0 {
		t.Fatalf("the named exit %q does not work from the refusal state: code = %d (stdout: %q, stderr: %q)",
			"odachi "+strings.Join(exit, " "), code, out, errOut)
	}
}

// TestThePendingApprovalUnderAnotherTreeBlocksWithItsOwnReason: the refusal is
// the pending-ack one, not a generic missing review: the approval exists and
// waits, and the message says so.
func TestThePendingApprovalUnderAnotherTreeBlocksWithItsOwnReason(t *testing.T) {
	t.Parallel()
	dir, _, token := pendingUnderJudgedProject(t)

	code, _, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, "")
	if code != 2 {
		t.Fatalf("check: code = %d, want 2 (stderr: %q)", code, errOut)
	}
	if !strings.Contains(errOut, "pending acknowledgement") {
		t.Errorf("the refusal does not say the approval is pending:\n%s", errOut)
	}
	if strings.Contains(errOut, "odachi review --ack "+token) {
		t.Errorf("the refusal names the ack of %s, which --ack cannot read from this tree:\n%s", token, errOut)
	}
}
