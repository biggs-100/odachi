package check_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/undone"
)

// TestProofRunEmitsStartAndHeartbeat: a long silent proof announces itself
// before the command finishes and keeps beating while it runs.
func TestProofRunEmitsStartAndHeartbeat(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	shell := &fakeShell{output: "ok\n", delay: 60 * time.Millisecond}
	var stream, progress bytes.Buffer

	got := check.Run(check.Options{
		Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 60,
		Out: &stream, Progress: &progress, Heartbeat: 10 * time.Millisecond,
	}, files, &fakeGit{tree: currentTree}, shell)
	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want Ready (%s)", got.Code, got.Message)
	}
	text := progress.String()
	for _, want := range []string{`proof: running "go test ./..." (timeout 60s)`, "proof: still running after"} {
		if !strings.Contains(text, want) {
			t.Errorf("progress = %q, want %q", text, want)
		}
	}
	if strings.TrimSpace(stream.String()) != "ok" {
		t.Errorf("stream = %q, want the command output mirrored", stream.String())
	}
}

// TestTimedOutRunWritesTimeoutInUndoneAndReleasesLock: the timeout names itself
// in the undo sidecar a later green proof retires, frees the run lock, and the
// next command suggests twice the budget.
func TestTimedOutRunWritesTimeoutInUndoneAndReleasesLock(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.undone.txt"))
	lock := &proofFakeLock{held: true}

	got := check.Run(check.Options{
		Dir: dir, Store: store, Run: "sleep 60", Base: "HEAD", TimeoutSeconds: 7, Lock: lock,
	}, files, &fakeGit{tree: currentTree}, &fakeShell{timedOut: true, exitCode: -1})
	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofFailed {
		t.Fatalf("Code/Reason = %d/%q, want NeedsWork/proof_failed", got.Code, got.Reason)
	}
	if got.Next != `odachi check --run "sleep 60" --timeout 14` {
		t.Errorf("Next = %q, want the doubled timeout", got.Next)
	}
	path := filepath.Join(dir, "proof", "0007-turnos.undone.txt")
	data, ok := files.files[path]
	if !ok {
		t.Fatalf("timed-out run wrote no undo sidecar; writes: %v", files.writes)
	}
	evidence, err := undone.Parse(string(data))
	if err != nil {
		t.Fatalf("the undo sidecar does not parse: %v\n%s", err, data)
	}
	if !strings.Contains(evidence.Note, "timed out after 7s") {
		t.Errorf("undo note = %q, want the timeout reason", evidence.Note)
	}
	if evidence.Tree != currentTree {
		t.Errorf("undo tree = %q, want the current tree", evidence.Tree)
	}
	if lock.releases != 1 {
		t.Errorf("lock released %d times, want 1 after the timeout", lock.releases)
	}
}

// TestTimeoutKeepsABlockingUndoVerdict: a later timed-out proof does not
// replace the undo row that blocks the close, even when the green proof still
// stands from the earlier run.
func TestTimeoutKeepsABlockingUndoVerdict(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "proof", "0007-turnos.undone.txt")] = []byte(undone.Render(undone.Evidence{
		Tree: currentTree, Command: "go test ./...", Verdict: undone.Missed,
	}))

	check.Run(check.Options{Dir: dir, Store: store, Run: "sleep 60", Base: "HEAD", TimeoutSeconds: 7},
		files, &fakeGit{tree: currentTree}, &fakeShell{timedOut: true, exitCode: -1})

	evidence, err := undone.Parse(string(files.files[filepath.Join(dir, "proof", "0007-turnos.undone.txt")]))
	if err != nil {
		t.Fatalf("undo evidence: %v", err)
	}
	if evidence.Verdict != undone.Missed {
		t.Errorf("undo verdict = %q, want the blocking missed row preserved", evidence.Verdict)
	}
}
