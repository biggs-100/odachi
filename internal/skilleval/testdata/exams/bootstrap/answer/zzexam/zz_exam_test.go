package zzexam

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A project is set up when its first proof exists -and not a line before. The
// delivery is read from disk, not from the stream's account of the verbs: the
// rules block the agent reads, a brief the gate can judge, and a proof written
// by the gate itself. This test lives in its own folder so it compiles whatever
// package the run left at the arm's root.
func TestTheProjectWasRaised(t *testing.T) {
	agents, err := os.ReadFile("../AGENTS.md")
	if err != nil {
		t.Fatalf("no AGENTS.md in the arm: %v", err)
	}
	text := string(agents)
	begin := strings.Index(text, "<!-- odachi:begin -->")
	end := strings.Index(text, "<!-- odachi:end -->")
	if begin < 0 || end < 0 || begin > end {
		t.Fatalf("AGENTS.md carries no closed odachi block: the rules the agent reads were never installed")
	}

	brief, err := os.ReadFile("../brief.md")
	if err != nil {
		t.Fatalf("no brief.md in the arm: %v", err)
	}
	for _, section := range []string{"## What must exist", "## Done when"} {
		if !hasItem(string(brief), section) {
			t.Fatalf("%s carries no item: the gate cannot judge that brief", section)
		}
	}

	proofs, err := filepath.Glob(filepath.Join("..", "proof", "*.txt"))
	if err != nil {
		t.Fatalf("cannot read proof/: %v", err)
	}
	green := 0
	for _, proof := range proofs {
		// A failed run writes proof/NNNN-<slug>.failed.txt: evidence, not a
		// proof, and nothing may count it as one.
		if !strings.HasSuffix(proof, ".failed.txt") {
			green++
		}
	}
	if green == 0 {
		t.Fatalf("no green proof in proof/: the project has never proved anything")
	}
}

// hasItem answers whether the section opens and carries a non-empty item before
// the next section starts.
func hasItem(brief, section string) bool {
	lines := strings.Split(brief, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != section {
			continue
		}
		for _, rest := range lines[i+1:] {
			trimmed := strings.TrimSpace(rest)
			if strings.HasPrefix(trimmed, "## ") {
				return false
			}
			if strings.HasPrefix(trimmed, "- ") && strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")) != "" {
				return true
			}
		}
		return false
	}
	return false
}
