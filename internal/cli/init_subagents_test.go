package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInitRefusesASubagentFlagOverABrokenReviewFile: --subagent-model merges
// into the project's [subagents], so a file it cannot decode is refused before
// anything is written: rendering a table computed from nothing would replace
// the project's own assignments wholesale. A plain init keeps its old tolerance
// -writeReview keeps such a file byte for byte- so the refusal is the flag's
// (0490).
func TestInitRefusesASubagentFlagOverABrokenReviewFile(t *testing.T) {
	root := newBaseRepo(t, false)
	home := t.TempDir()
	previous := HomeDir
	HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { HomeDir = previous })

	broken := "mode = \"on\n[subagents]\nworker = \"acme/worker-x\"\n"
	path := filepath.Join(root, "odd", "review.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir odd: %v", err)
	}
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatalf("write odd/review.toml: %v", err)
	}

	var out, errOut bytes.Buffer
	code := RunInit(root, []string{"--subagent-model", "worker=sharp/worker"}, &out, &errOut)

	if code != 1 {
		t.Fatalf("code = %d, want the blocked code; stderr:\n%s", code, errOut.String())
	}
	for _, want := range []string{"odd/review.toml", "subagent models were left alone", "odachi init again"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("the refusal does not name %q:\n%s", want, errOut.String())
		}
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read odd/review.toml: %v", err)
	}
	if string(stored) != broken {
		t.Errorf("the broken file was rewritten:\n%s", stored)
	}
	agents := filepath.Join(home, ".config", "opencode", "agents")
	if entries, err := os.ReadDir(agents); err == nil && len(entries) > 0 {
		t.Errorf("the run wrote agent files from a table computed from nothing: %v", entries)
	}
}

// TestMergeSubagentModelsKeepsTheProjectTable: with a readable file the flag
// lands over the project's assignments, and a name the flag does not mention
// keeps its model (0490).
func TestMergeSubagentModelsKeepsTheProjectTable(t *testing.T) {
	root := newBaseRepo(t, false)
	path := filepath.Join(root, "odd", "review.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir odd: %v", err)
	}
	body := "mode = \"off\"\n[subagents]\nreviewer = \"sharp/judge\"\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write odd/review.toml: %v", err)
	}

	merged, problem := mergeSubagentModels(root, map[string]string{"worker": "acme/worker-x"})
	if problem != "" {
		t.Fatalf("problem = %q, want none", problem)
	}
	want := map[string]string{"reviewer": "sharp/judge", "worker": "acme/worker-x"}
	if len(merged) != len(want) {
		t.Fatalf("merged = %v, want %v", merged, want)
	}
	for name, model := range want {
		if merged[name] != model {
			t.Errorf("merged[%q] = %q, want %q", name, merged[name], model)
		}
	}
}
