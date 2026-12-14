package cli

import (
	"bytes"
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
