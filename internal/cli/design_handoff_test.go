package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The `odachi design handoff` command runs through the same commit as the
// canvas: inside a repository its backups go to the clone's store, never into
// the project tree, and the linked feature logs the choice once.
func TestTheHandoffCommandBacksUpIntoTheCloneStore(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "design", "pricing"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "odd", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"title":"Pricing","brief":"b","feature":"odd/tasks/pricing.md","artboards":[{"file":"01-a.html","title":"A","tradeoff":"dense","width":1440,"height":900}]}`
	if err := os.WriteFile(filepath.Join(dir, "design", "pricing", "design.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "design", "pricing", "01-a.html"), []byte("<!doctype html><h1>A</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "odd", "tasks", "pricing.md"), []byte("# pricing\n\n## History\nL1 · \"start\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}

	var stdout, stderr bytes.Buffer
	code := RunDesign(dir, []string{"handoff", "pricing/01-a.html"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("RunDesign exit = %d, stderr: %s, stdout: %s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), "logged in odd/tasks/pricing.md") {
		t.Errorf("output does not say it logged: %s", stdout.String())
	}

	backups := filepath.Join(dir, ".git", "odachi", "backups")
	var found []string
	if err := filepath.Walk(backups, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.Contains(filepath.Base(path), ".bak-") {
			found = append(found, path)
		}
		return nil
	}); err != nil && !os.IsNotExist(err) {
		t.Fatalf("walking the store backups: %v", err)
	}
	if len(found) != 1 || !strings.Contains(found[0], "pricing.md.bak-") {
		t.Errorf("store backups = %v, want the feature document's backup under %s", found, backups)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "odd", "tasks"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".bak-") {
			t.Errorf("a backup was left in the project tree: %s", entry.Name())
		}
	}
	doc, err := os.ReadFile(filepath.Join(dir, "odd", "tasks", "pricing.md"))
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(doc), "chosen for this feature"); count != 1 {
		t.Errorf("History lines = %d, want 1:\n%s", count, doc)
	}
}
