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

// TestUsageDocumentsTheStepCharacterLimit: a requirement or step is one line
// of at most 120 characters (taskdoc.MaxStepText), enforced by start --light
// and plan. The help of both lanes must name the limit before the human hits
// the refusal.
func TestUsageDocumentsTheStepCharacterLimit(t *testing.T) {
	var out bytes.Buffer
	Usage(&out)
	text := out.String()

	if count := strings.Count(text, "120 characters"); count < 2 {
		t.Errorf("usage names the 120-character limit %d time(s), want it in start and plan:\n%s", count, text)
	}

	lines := strings.Split(text, "\n")
	lightLine := false
	for i, line := range lines {
		if !strings.Contains(line, "--light") {
			continue
		}
		end := i + 4
		if end > len(lines) {
			end = len(lines)
		}
		if strings.Contains(strings.Join(lines[i:end], "\n"), "120 characters") {
			lightLine = true
		}
	}
	if !lightLine {
		t.Error("usage does not name the 120-character limit on the --light flag")
	}

	planFlags := text
	if idx := strings.Index(text, "plan flags:"); idx >= 0 {
		planFlags = text[idx:]
	}
	if end := strings.Index(planFlags, "undo flags:"); end >= 0 {
		planFlags = planFlags[:end]
	}
	if !strings.Contains(planFlags, "120 characters") {
		t.Errorf("plan flags do not name the 120-character limit:\n%s", planFlags)
	}
}
