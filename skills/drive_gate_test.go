package skills_test

import (
	"strings"
	"testing"
)

// TestDriveGateNamesReviewerCommandsPerRuntime: --exec needs a concrete command
// per runtime, or a human has to reverse-engineer the reviewer invocation from
// the store. The gate reference names OpenCode, Claude Code, Codex and
// Antigravity and the placeholder contract.
func TestDriveGateNamesReviewerCommandsPerRuntime(t *testing.T) {
	var body string
	for _, file := range mustSkill(t, "drive").Files {
		if file.Path == "references/the-gate.md" {
			body = string(file.Content)
		}
	}
	if body == "" {
		t.Fatal("drive has no references/the-gate.md")
	}
	for _, want := range []string{
		"opencode run --agent odachi-reviewer --model {model} --file {prompt}",
		"claude -p --agent odachi-reviewer --model {model}",
		"codex exec --skip-git-repo-check --model {model} -",
		"agy --agent odachi-reviewer --model {model}",
		"agy --agent odachi-verify --model {model}",
		"runtime section",
		"no verified headless reviewer command",
		"OpenCode",
		"Claude Code",
		"Codex",
		"Antigravity",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("references/the-gate.md does not name %q", want)
		}
	}
	if !strings.Contains(body, "stdin") {
		t.Error("references/the-gate.md does not say that Claude Code, Codex and Antigravity read the prompt from stdin")
	}
}
