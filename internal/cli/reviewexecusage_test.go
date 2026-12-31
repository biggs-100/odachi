package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReviewExecUsageSaysTheCommandIsTheReviewerAndMustReturnTheVerdictJSON:
// the review --exec lines are the contract a person reads before wiring a
// command: the command is the reviewer, it receives {prompt} and {model},
// and it must return the verdict JSON (on stdout or through {verdict}).
func TestReviewExecUsageSaysTheCommandIsTheReviewerAndMustReturnTheVerdictJSON(t *testing.T) {
	var out bytes.Buffer
	Usage(&out)
	text := out.String()

	start := strings.Index(text, `odachi review --exec "<command>"`)
	if start < 0 {
		t.Fatal("usage does not contain the review --exec lines")
	}
	rest := text[start:]
	end := strings.Index(rest, "odachi review --attach")
	if end < 0 {
		t.Fatal("usage does not contain the review --attach line after the --exec lines")
	}
	block := rest[:end]

	for _, want := range []string{"{prompt}", "{model}", "{verdict}", "is the reviewer", "verdict JSON"} {
		if !strings.Contains(block, want) {
			t.Errorf("the review --exec usage lines do not say %q:\n%s", want, block)
		}
	}
}

// TestUsageAndReadmeNameTheRuntimeSection: the help and the README name the
// user-level runtime section and each client's instruction file.
func TestUsageAndReadmeNameTheRuntimeSection(t *testing.T) {
	files := []string{
		"~/.config/opencode/AGENTS.md",
		"~/.claude/CLAUDE.md",
		"~/.commandcode/AGENTS.md",
		"~/.gemini/AGENTS.md",
	}
	var out bytes.Buffer
	Usage(&out)
	text := out.String()
	if !strings.Contains(text, "runtime section") {
		t.Errorf("usage does not name the runtime section")
	}
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	for _, file := range files {
		if !strings.Contains(text, file) {
			t.Errorf("usage does not name %q", file)
		}
		if !strings.Contains(string(readme), file) {
			t.Errorf("README.md does not name %q", file)
		}
	}
	if !strings.Contains(string(readme), "runtime section") {
		t.Errorf("README.md does not name the runtime section")
	}
}

// TestUsageAndReadmeNameAntigravityAsAClient: the help and the README name the
// Antigravity client, its destinations and how the human selects its agent.
func TestUsageAndReadmeNameAntigravityAsAClient(t *testing.T) {
	var out bytes.Buffer
	Usage(&out)
	text := out.String()
	for _, want := range []string{"antigravity", "~/.gemini/config/agents", "~/.gemini/config/skills", "agy --agent odachi"} {
		if !strings.Contains(text, want) {
			t.Errorf("usage does not name %q", want)
		}
	}

	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	for _, want := range []string{"Antigravity", "~/.gemini/config/skills", "~/.gemini/config/agents/", "agy --agent odachi"} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README.md does not name %q", want)
		}
	}
}

// TestUsageAndReadmeNameCommandCodeAsAClient: the help and the README name the
// third client and both of its destinations, and the help says it has no primary
// selector and no door.
func TestUsageAndReadmeNameCommandCodeAsAClient(t *testing.T) {
	var out bytes.Buffer
	Usage(&out)
	text := out.String()
	for _, want := range []string{"commandcode", "~/.commandcode/agents", "~/.commandcode/settings.json", "Command Code has no primary selector", "Command Code over ACP"} {
		if !strings.Contains(text, want) {
			t.Errorf("usage does not name %q", want)
		}
	}

	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	for _, want := range []string{"Command Code", ".commandcode/skills", "~/.commandcode/agents/", "~/.commandcode/settings.json"} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README.md does not name %q", want)
		}
	}
}
