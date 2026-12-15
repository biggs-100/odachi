package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCleanLimitsShowsTheEffectiveValuesTheHubOpensWith: the wizard opens on
// the resolved values -a lens the machine named, the mode the machine
// declared- while the retention still comes from the project file it belongs
// to. Home is redirected to a temp folder and ODACHI_HOME unset, so the
// machine layer is the fixture's own.
func TestCleanLimitsShowsTheEffectiveValuesTheHubOpensWith(t *testing.T) {
	home := t.TempDir()
	previous := HomeDir
	HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { HomeDir = previous })
	t.Setenv("ODACHI_HOME", "")

	project := t.TempDir()
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	write(filepath.Join(home, ".odachi", "review.toml"), "mode = \"off\"\n\n[lenses]\nrisk = \"machine/judge\"\n")
	write(filepath.Join(project, "odd", "review.toml"), "mode = \"on\"\nkeep_verdicts = 3\n\n[lenses]\nreliability = \"project/cheap\"\n")

	config, _, problem := CleanLimits(project)
	if problem != "" {
		t.Fatalf("CleanLimits problem = %q", problem)
	}
	if config.Mode != "off" {
		t.Errorf("mode = %q, want off from the machine global the hub obeys", config.Mode)
	}
	if config.Lenses["risk"] != "machine/judge" || config.Lenses["reliability"] != "project/cheap" {
		t.Errorf("lenses = %v, want one effective model per layer", config.Lenses)
	}
	if config.KeepVerdicts != 3 {
		t.Errorf("keep_verdicts = %d, want the project's 3", config.KeepVerdicts)
	}
}
