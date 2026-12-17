package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestTheCarriedApprovalBlocksCheckUntilItsAck: a docs-only carry stores an
// approval for the current tree, and that approval is pending - the gate counts
// no pending approval, carried or not. The token the carry prints is the way out.
func TestTheCarriedApprovalBlocksCheckUntilItsAck(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	// The predecessor: a verdict for this tree, acknowledged.
	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"}]}`)
	code, out, errOut := runDir(t, dir, []string{"review", "--attach", verdict}, "")
	if code != 0 {
		t.Fatalf("attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	ackStored(t, dir, out)
	predecessor := strings.TrimSuffix(reviewsIn(t, dir)[0], ".json")

	// Documents only: no lens is paid, and the carry moves the verdict to this
	// tree instead of refusing for an answer nobody owes.
	writeFile(t, dir, "docs/guia.md", "# guia\n")

	// The proof for this tree before the carry, so the carry and the proof name
	// the same bytes: a proof written after it would move the tree away from the
	// verdict the carry stored.
	_, _, _ = runDir(t, dir, []string{"check", "--run", "echo ok"}, "")

	code, out, errOut = runDir(t, dir, []string{"review", "--since", predecessor}, "")
	if code != 0 {
		t.Fatalf("carry: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	token := ackTokenFrom(t, out)

	// The gate: it does not count the carried approval while it is pending.
	code, _, errOut = runDir(t, dir, []string{"check", "--require-review"}, "")
	if code != 2 {
		t.Fatalf("check before ack: code = %d, want 2 (stderr: %q)", code, errOut)
	}
	if want := "odachi review --ack " + token; !strings.Contains(errOut, want) {
		t.Errorf("the blocked line does not name %q:\n%s", want, errOut)
	}

	if code, out, errOut := runDir(t, dir, []string{"review", "--ack", token}, ""); code != 0 {
		t.Fatalf("ack: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	if code, _, errOut := runDir(t, dir, []string{"check", "--require-review"}, ""); code != 0 {
		t.Fatalf("check after ack: code = %d, want 0 (stderr: %q)", code, errOut)
	}
}
