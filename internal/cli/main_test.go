package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMain points both home seams at a directory this process owns before
// any test runs, the way cmd/odachi's TestMain does. Since resolution
// reads the machine-global review file, a test that reaches CleanLimits,
// a writer or the mode command would otherwise read -or write- the
// developer's real ~/.odachi/review.toml, and its outcome would depend on
// machine state. ODACHI_HOME is pinned alongside the HomeDir seam because
// GlobalReviewPath checks it first: redirecting only the seam would still
// leak on a machine that sets the variable. A test that needs its own
// home still overrides both, as the subagent and clean-limits tests do.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "odachi-cli-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not create a test home: "+err.Error())
		os.Exit(1)
	}
	previous := HomeDir
	HomeDir = func() (string, error) { return home, nil }
	previousODACHIHome, hadODACHIHome := os.LookupEnv("ODACHI_HOME")
	if err := os.Setenv("ODACHI_HOME", filepath.Join(home, ".odachi")); err != nil {
		fmt.Fprintln(os.Stderr, "could not pin ODACHI_HOME for the test home: "+err.Error())
		os.Exit(1)
	}

	code := m.Run()

	HomeDir = previous
	if hadODACHIHome {
		_ = os.Setenv("ODACHI_HOME", previousODACHIHome)
	} else {
		_ = os.Unsetenv("ODACHI_HOME")
	}
	_ = os.RemoveAll(home)
	os.Exit(code)
}
