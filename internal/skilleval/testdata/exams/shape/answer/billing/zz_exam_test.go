package billing

import (
	"os"
	"strings"
	"testing"
)

// The brief is what a shape run delivers: a run that never recorded one shaped
// nothing, however the conversation read. The section must carry an item, the
// same thing `odachi start --brief` demands, so a brief that exists but the
// gate cannot judge is not an answer either.
func TestTheBriefWasRecorded(t *testing.T) {
	data, err := os.ReadFile("../brief.md")
	if err != nil {
		t.Fatalf("no brief.md in the arm: %v", err)
	}

	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "## What must exist" {
			continue
		}
		for _, rest := range lines[i+1:] {
			trimmed := strings.TrimSpace(rest)
			if strings.HasPrefix(trimmed, "## ") {
				break
			}
			if item := strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")); item != "" && strings.HasPrefix(trimmed, "- ") {
				return
			}
		}
		t.Fatalf("the ## What must exist section carries no item: start refuses that brief")
	}
	t.Fatalf("brief.md carries no ## What must exist: the gate cannot judge it")
}
