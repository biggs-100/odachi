package tui

import (
	"os"
	"testing"
)

// TestMain keeps the TUI suite on the legacy repo-file layout, the same default
// the cli and cmd/odachi suites pin. Tests that need the Engram project store
// opt into it themselves.
func TestMain(m *testing.M) {
	previous, had := os.LookupEnv("ODACHI_PROJECT_STORE")
	_ = os.Setenv("ODACHI_PROJECT_STORE", "legacy")
	code := m.Run()
	if had {
		_ = os.Setenv("ODACHI_PROJECT_STORE", previous)
	} else {
		_ = os.Unsetenv("ODACHI_PROJECT_STORE")
	}
	os.Exit(code)
}
