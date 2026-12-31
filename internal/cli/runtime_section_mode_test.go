package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/rules"
)

// TestSetupRuntimeSectionKeepsTheExistingFileMode: the user-level runtime
// section is written through WriteProfile, so an existing private CLAUDE.md or
// AGENTS.md keeps its 0600 mode instead of being widened to 0644.
func TestSetupRuntimeSectionKeepsTheExistingFileMode(t *testing.T) {
	home := t.TempDir()
	previous := HomeDir
	HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { HomeDir = previous })
	t.Setenv("ODACHI_HOME", filepath.Join(home, ".odachi"))

	target := filepath.Join(home, ".claude", "CLAUDE.md")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("# mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(target, 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := RunSetup([]string{"--agents", "claude"}, &out, &errOut); code != 0 {
		t.Fatalf("RunSetup code = %d (stdout %q, stderr %q)", code, out.String(), errOut.String())
	}

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	note, _, _ := rules.RuntimeFileFor(persona.SelectionClaude, persona.Novato, persona.SkillsHome)
	if !strings.HasPrefix(string(data), "# mine\n") || !strings.Contains(string(data), note.Content) {
		t.Errorf("%s did not keep the user content and runtime section:\n%s", target, data)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %04o, want 0600: the runtime section widened a private instruction file", info.Mode().Perm())
	}
}
