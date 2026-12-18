package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
)

func TestGoTestPackageTimeoutIsDistinctFromTheProofBudget(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	shell := &fakeShell{
		output: "panic: test timed out after 10m0s\n\trunning tests:\n\t\tTestSlow\n", exitCode: 1,
	}

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 60},
		files, &fakeGit{tree: currentTree}, shell)
	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofFailed {
		t.Fatalf("Code/Reason = %d/%q, want NeedsWork/proof_failed", got.Code, got.Reason)
	}
	if !strings.Contains(got.Message, "inside go test") || !strings.Contains(got.Message, "-timeout 30m") {
		t.Errorf("message = %q, want the go test timeout distinction", got.Message)
	}
	if want := `odachi check --run "go test ./... -timeout 30m"`; got.Next != want {
		t.Errorf("Next = %q, want %q", got.Next, want)
	}
}
