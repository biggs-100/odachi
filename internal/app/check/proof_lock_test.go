package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	applock "github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/undone"
)

type proofFakeLock struct {
	held     bool
	line     string
	err      error
	paths    []string
	owners   []string
	releases int
}

func (f *proofFakeLock) Acquire(path, owner string) (bool, string, error) {
	f.paths = append(f.paths, path)
	f.owners = append(f.owners, owner)
	return f.held, f.line, f.err
}

func (f *proofFakeLock) Release() error {
	f.releases++
	return nil
}

// TestProofRunTakesTheStoreLockAndRetiresSameTreeUndone: a green --run holds
// the store lock for the proof and removes the undo evidence of an earlier run
// for this same tree, while another tree's undo evidence is kept for reuse.
func TestProofRunTakesTheStoreLockAndRetiresSameTreeUndone(t *testing.T) {
	files := newFakeFiles(readyFiles())
	proof := filepath.Join(dir, "proof", "0007-turnos.txt")
	undonePath := filepath.Join(dir, "proof", "0007-turnos.undone.txt")
	delete(files.files, proof)
	lock := &proofFakeLock{held: true}

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 60, Lock: lock},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})
	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want Ready (%s)", got.Code, got.Message)
	}
	if _, ok := files.files[proof]; !ok {
		t.Error("the green run did not write the proof")
	}
	if _, ok := files.files[undonePath]; ok {
		t.Error("the stale same-tree .undone survived the green proof")
	}
	if len(lock.paths) != 1 || lock.paths[0] != filepath.Join(store, applock.File) {
		t.Errorf("Acquire paths = %v, want %s", lock.paths, filepath.Join(store, applock.File))
	}
	if len(lock.owners) != 1 || lock.owners[0] != "check" {
		t.Errorf("Acquire owners = %v, want check", lock.owners)
	}
	if lock.releases != 1 {
		t.Errorf("released %d times, want 1", lock.releases)
	}

	again := newFakeFiles(readyFiles())
	delete(again.files, proof)
	again.files[undonePath] = []byte(undone.Render(undone.Evidence{
		Tree: otherTree, Command: "go test ./...", Verdict: undone.Missed,
	}))
	check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 60},
		again, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})
	if _, ok := again.files[undonePath]; !ok {
		t.Error("another tree's undo evidence was deleted by this tree's green proof")
	}
}

// TestProofRunIsRefusedWhileAnotherHoldsTheLock: a second check --run that
// cannot take the store lock does not start, leaves no proof and names the
// holder instead of racing the first run.
func TestProofRunIsRefusedWhileAnotherHoldsTheLock(t *testing.T) {
	files := newFakeFiles(readyFiles())
	proof := filepath.Join(dir, "proof", "0007-turnos.txt")
	delete(files.files, proof)
	lock := &proofFakeLock{held: false, line: "another odachi run is writing to this project: check, pid 42"}
	shell := &fakeShell{output: "ok\n"}

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 60, Lock: lock},
		files, &fakeGit{tree: currentTree}, shell)
	if got.Code == int(gate.Ready) {
		t.Fatalf("a run without the lock answered ready: %s", got.Message)
	}
	if !strings.Contains(got.Message, "the proof run did not start and wrote nothing") ||
		!strings.Contains(got.Message, "check, pid 42") {
		t.Errorf("refusal = %q, want the holder and the no-write promise", got.Message)
	}
	if _, ok := files.files[proof]; ok {
		t.Error("the refused run wrote a proof")
	}
	if shell.wasAsked {
		t.Error("the refused run started the proof command")
	}
	if lock.releases != 0 {
		t.Errorf("released %d times, want 0", lock.releases)
	}
}

// TestProofRunReportsAStaleLockTakeover: lock.Take's notice reaches the answer
// when an abandoned lock is taken over, instead of disappearing.
func TestProofRunReportsAStaleLockTakeover(t *testing.T) {
	const notice = "there was an old lock from check, 31m12s ago; I took it"
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	lock := &proofFakeLock{held: true, line: notice}

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 60, Lock: lock},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})
	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want Ready (%s)", got.Code, got.Message)
	}
	if !strings.Contains(got.Message, notice) || len(got.Lines) == 0 || got.Lines[0] != notice {
		t.Errorf("message/lines did not report the takeover: %q / %v", got.Message, got.Lines)
	}
}
