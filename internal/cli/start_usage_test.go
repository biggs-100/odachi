package cli

import (
	"bytes"
	"strings"
	"testing"
)

// TestStartUsageDescribesForceAsAnAppend: --force keeps the previous feature
// blocks of brief.md and appends the new one after a backup. The help must not
// describe it as a rewrite, or a human fears losing the accumulated vision.
func TestStartUsageDescribesForceAsAnAppend(t *testing.T) {
	var out bytes.Buffer
	Usage(&out)
	text := out.String()

	for _, want := range []string{
		"append this feature to an existing brief.md as a new block",
		"keeping the previous ones",
		"backed up first",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("usage does not say %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "rewrite an existing brief.md") {
		t.Error("usage still describes --force as a rewrite")
	}
}
