package cli

import (
	"bytes"
	"strings"
	"testing"
)

// TestReviewLimitNeedsAllAndIsNonNegative: --limit only belongs to the --all
// listing and cannot ask for a negative window; both refusals happen before the
// store is read.
func TestReviewLimitNeedsAllAndIsNonNegative(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"--limit", "2"},
		{"--all", "--limit", "-1"},
	} {
		var out, errOut bytes.Buffer
		if code := RunReview(dir, args, &out, &errOut); code != 1 {
			t.Errorf("%v: exit = %d, want 1", args, code)
		}
		if !strings.Contains(errOut.String(), "odachi review -h") {
			t.Errorf("%v: refusal does not name the help: %q", args, errOut.String())
		}
	}
}
