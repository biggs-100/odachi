package verify_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/verify"
)

func TestTransientCleanupFailureIsLeftForTheNextSweep(t *testing.T) {
	busy := errors.New("remove C:/temp/odachi-run/candidate: The process cannot access the file because it is being used by another process.")
	result := verify.Run(options(), newFakeFiles(), &fakeGit{tree: tree, discardErr: busy}, &fakeShell{stdout: answer("")})
	for _, line := range result.Lines {
		if strings.Contains(line, "the frozen candidate stayed") {
			t.Errorf("transient cleanup was reported as a leftover: %q", line)
		}
	}
	real := errors.New("cannot remove the frozen run: permission denied")
	result = verify.Run(options(), newFakeFiles(), &fakeGit{tree: tree, discardErr: real}, &fakeShell{stdout: answer("")})
	found := false
	for _, line := range result.Lines {
		if strings.Contains(line, "the frozen candidate stayed") && strings.Contains(line, "permission denied") {
			found = true
		}
	}
	if !found {
		t.Errorf("real cleanup failure was not named: %v", result.Lines)
	}
}
