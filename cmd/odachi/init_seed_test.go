package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/cli"
)

// TestInitSeedsNoModeOrModelsAndResolutionInheritsTheMachine: a project
// born by init carries only what stays per-project -retention defaults and
// the commented lens rows- and resolving it yields the machine global's
// switch and models, or the shipped on when the machine never decided
// (0495). A re-run over the seeded file keeps it byte for byte: seeding
// fills an absent file, it never rewrites a project's own.
func TestInitSeedsNoModeOrModelsAndResolutionInheritsTheMachine(t *testing.T) {
	home := t.TempDir()
	withHome(t, home)
	machine := t.TempDir()
	t.Setenv("ODACHI_HOME", machine)
	dir := t.TempDir()
	initRepo(t, dir)

	if code, out, errOut := runDir(t, dir, []string{"init", "--agents", "opencode"}, ""); code != 0 {
		t.Fatalf("init: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	seeded, err := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if err != nil {
		t.Fatalf("read the seeded review file: %v", err)
	}
	for _, line := range strings.Split(string(seeded), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		for _, banned := range []string{"mode =", "verify =", "max_prompt_kb", "lens_timeout_s", "[lenses]", "[subagents]"} {
			if strings.HasPrefix(trimmed, banned) {
				t.Errorf("the seed writes the active line %q: a born project inherits the machine layer (0495):\n%s", line, seeded)
			}
		}
	}
	for _, want := range []string{"keep_verdicts = 10", "keep_prompts = 0", `# risk = "provider/model"`} {
		if !strings.Contains(string(seeded), want) {
			t.Errorf("the seed = %q, want %q kept exactly as today", seeded, want)
		}
	}

	// The machine decides: global off + a global judge resolve over the
	// silent born project.
	if err := os.WriteFile(filepath.Join(machine, "review.toml"), []byte("mode = \"off\"\n\n[lenses]\nrisk = \"machine/judge\"\n"), 0o644); err != nil {
		t.Fatalf("write the global file: %v", err)
	}
	resolved, err := reviewapp.ResolvedConfig(dir, cli.Files{}, cli.ReviewModeCodec{})
	if err != nil {
		t.Fatalf("ResolvedConfig over the seeded project: %v", err)
	}
	if resolved.Config.Mode != "off" || resolved.Sources.Mode != "global" {
		t.Errorf("mode = %q from %q, want off from the global layer", resolved.Config.Mode, resolved.Sources.Mode)
	}
	if resolved.Config.Lenses["risk"] != "machine/judge" {
		t.Errorf("risk = %q, want the machine judge over the silent seed", resolved.Config.Lenses["risk"])
	}

	if code, _, errOut := runDir(t, dir, []string{"init", "--agents", "opencode"}, ""); code != 0 {
		t.Fatalf("second init: code = %d (stderr: %q)", code, errOut)
	}
	again, err := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if err != nil || string(again) != string(seeded) {
		t.Errorf("a re-run rewrote the seeded file:\n%s\nwant untouched:\n%s", again, seeded)
	}
}
