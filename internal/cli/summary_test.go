package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSummaryFlagsRefuseBadCombinations: the flags choose one report shape; an
// ambiguous mix is refused with the flags explained, before reading anything.
func TestSummaryFlagsRefuseBadCombinations(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"--all", "--limit", "2"},
		{"--all", "--feature", "2"},
		{"--feature", "2", "--limit", "2"},
		{"--feature", "0"},
		{"--limit", "0"},
	} {
		var out, errOut bytes.Buffer
		if code := RunSummary(dir, args, &out, &errOut); code != 1 {
			t.Errorf("%v: exit = %d, want 1", args, code)
		}
		if !strings.Contains(errOut.String(), "odachi summary -h") {
			t.Errorf("%v: refusal does not point at the help: %q", args, errOut.String())
		}
	}
}

// TestSummaryFlagsReachTheReport: --all, --feature and --limit parse at the CLI
// boundary and select the expected feature set.
func TestSummaryFlagsReachTheReport(t *testing.T) {
	dir := t.TempDir()
	tasksDir := filepath.Join(dir, "odd", "tasks")
	if err := os.MkdirAll(tasksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 10; i++ {
		body := "# feature\n\n## Requirements (verbatim, from the user)\nR1 \u00b7 \"outcome\"\n\n## Steps\n- [x] T1 \u00b7 step   R1 \u00b7 route:inline\n"
		name := filepath.Join(tasksDir, fmt.Sprintf("%04d-f%d.md", i, i))
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// 0010 catches the octal trap: a base-0 int flag reads it as 8, while
	// FeatureNumber strips the padding and selects feature 10.
	var out, errOut bytes.Buffer
	if code := RunSummary(dir, []string{"--feature", "0010"}, &out, &errOut); code != 0 {
		t.Fatalf("--feature 0010: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "0010-f10") || strings.Contains(out.String(), "0008-f8") || strings.Contains(out.String(), "0001-f1") || strings.Contains(out.String(), "0009-f9") {
		t.Errorf("--feature 0010 printed the wrong feature set:\n%s", out.String())
	}

	out.Reset()
	if code := RunSummary(dir, []string{"--limit", "2"}, &out, &errOut); code != 0 {
		t.Fatalf("--limit 2: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "0009-f9") || !strings.Contains(out.String(), "0010-f10") || strings.Contains(out.String(), "0008-f8") {
		t.Errorf("--limit 2 printed the wrong feature set:\n%s", out.String())
	}

	out.Reset()
	if code := RunSummary(dir, []string{"--all"}, &out, &errOut); code != 0 {
		t.Fatalf("--all: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "0001-f1") || !strings.Contains(out.String(), "0010-f10") {
		t.Errorf("--all did not print every feature:\n%s", out.String())
	}
}
