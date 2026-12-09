package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The 400-line PR budget is enforced in CI, not only advised in a skill: a PR
// over additions + deletions fails unless it carries size:exception, and
// removing that label re-runs the check so the failure returns (0464).
func TestThePrCheckWorkflowFailsOverTheBudget(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	path := filepath.Join(repoRoot, ".github", "workflows", "pr-check.yml")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the pr-check workflow: %v", err)
	}
	workflow := string(body)
	for _, want := range []string{
		"pull_request:",
		"labeled",
		"unlabeled",
		"400",
		"additions,deletions",
		"gh pr view",
		"github.event.pull_request.number",
		"github.token",
		"size:exception",
		"pull-requests: read",
		"ubuntu-latest",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("the pr-check workflow does not carry %q:\n%s", want, workflow)
		}
	}
}
