package gitx

import (
	"errors"
	"os/exec"
	"sync/atomic"
	"testing"
)

// stubLookPath replaces the search for one test and counts how many times it was
// asked. It answers with the real git, so a parallel test that shells out still
// finds one while this test runs.
func stubLookPath(t *testing.T) *atomic.Int64 {
	t.Helper()

	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("find git: %v", err)
	}
	var asked atomic.Int64
	lookPath = func(string) (string, error) {
		asked.Add(1)
		return real, nil
	}
	t.Cleanup(func() {
		lookPath = exec.LookPath
		forgetGitBinary()
	})
	forgetGitBinary()
	return &asked
}

// TestAThousandGitCallsResolveTheBinaryOnce: the proof's cost is the search, not
// the process. A gate that runs git in a loop and a fixture that builds a
// repository ask PATH once, because on Windows every ask stats every directory in
// PATH for every executable extension (0387).
func TestAThousandGitCallsResolveTheBinaryOnce(t *testing.T) {
	asked := stubLookPath(t)
	t.Setenv("PATH", `C:\odachi\only`)

	for range 1000 {
		_ = execGit(".")
	}

	if got := asked.Load(); got != 1 {
		t.Fatalf("the binary was resolved %d times for 1000 commands, want 1", got)
	}
}

// TestAMovedPATHResolvesTheBinaryAgain: a test puts a wrapper at the front of
// PATH and expects the product to run it, so the answer is cached per PATH and a
// moved PATH asks again (0387).
func TestAMovedPATHResolvesTheBinaryAgain(t *testing.T) {
	asked := stubLookPath(t)

	t.Setenv("PATH", `C:\odachi\one`)
	_ = execGit(".")
	t.Setenv("PATH", `C:\odachi\two`)
	_ = execGit(".")

	if got := asked.Load(); got != 2 {
		t.Fatalf("the binary was resolved %d times for two PATHs, want 2", got)
	}
}

// TestAFailedSearchStillNamesGit: when PATH has no git, the command keeps the
// bare name so the error a human reads is git's own and not an empty path (0387).
func TestAFailedSearchStillNamesGit(t *testing.T) {
	forgetGitBinary()
	lookPath = func(string) (string, error) { return "", errors.New("not found") }
	t.Cleanup(func() {
		lookPath = exec.LookPath
		forgetGitBinary()
	})
	t.Setenv("PATH", `C:\odachi\empty`)

	if got := gitBinary(); got != "git" {
		t.Fatalf("gitBinary() = %q, want %q", got, "git")
	}
}
