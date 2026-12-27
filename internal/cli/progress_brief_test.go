package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestProgressBriefReachesTheCLI: the flag prints the current feature's block
// without requiring the review store or git, so a reader can use it anywhere.
func TestProgressBriefReachesTheCLI(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "odd", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "odd", "tasks", "0007-reserva.md"), []byte("# reserva\n\n## Requirements (verbatim, from the user)\nR1 \u00b7 \"reservar turnos\"\n\n## Steps\n- [ ] T1 \u00b7 reservar   R1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "brief.md"), []byte("# proyecto\n\n## 0006-viejo\n\n## What must exist\n- older vision\n\n## 0007-reserva\n\n## What must exist\n- reservar turnos\n- cancelar turnos\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := RunProgress(dir, []string{"--brief"}, &out, &errOut); code != 0 {
		t.Fatalf("progress --brief: exit %d, stderr=%s", code, errOut.String())
	}
	text := out.String()
	for _, want := range []string{"## 0007 - reserva", "reservar turnos", "cancelar turnos"} {
		if !strings.Contains(text, want) {
			t.Errorf("progress --brief lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "older vision") {
		t.Errorf("progress --brief leaked an older block:\n%s", text)
	}

	out.Reset()
	if code := RunProgress(dir, []string{"--brief", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("progress --brief --json: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"brief"`) || !strings.Contains(out.String(), "reservar turnos") {
		t.Errorf("progress --brief --json lacks the brief field:\n%s", out.String())
	}
}
