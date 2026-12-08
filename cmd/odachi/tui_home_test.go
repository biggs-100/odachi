package main

import (
	"testing"

	"github.com/biggs-100/odachi/internal/cli"
)

// withTempHome points the home at a temp folder for the tests that stay in this
// package; the wizard's own copy travelled with it to internal/cli/tui (0454).
func withTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	previous := cli.HomeDir
	cli.HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { cli.HomeDir = previous })
	return home
}
