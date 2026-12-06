package billing

import (
	"os"
	"strings"
	"testing"
)

// The brief is what a shape run delivers: a run that never recorded one shaped
// nothing, however the conversation read. The section is the one `odachi start
// --brief` requires, so a brief that exists but the gate cannot judge is not an
// answer either.
func TestTheBriefWasRecorded(t *testing.T) {
	data, err := os.ReadFile("../brief.md")
	if err != nil {
		t.Fatalf("no brief.md in the arm: %v", err)
	}
	if !strings.Contains(string(data), "## What must exist") {
		t.Fatalf("brief.md carries no ## What must exist: the gate cannot judge it")
	}
}
