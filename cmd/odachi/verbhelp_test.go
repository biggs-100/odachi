package main

import (
	"strings"
	"testing"
)

// TestTopLevelHelpIsFullAndVerbHelpIsConcise: odachi -h keeps the complete
// manual, while a verb's -h returns its own short section and a pointer.
func TestTopLevelHelpIsFullAndVerbHelpIsConcise(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	code, full, errOut := runDir(t, dir, []string{"-h"}, "")
	if code != 0 {
		t.Fatalf("odachi -h: exit %d, stderr=%s", code, errOut)
	}
	if len(full) <= 20000 || !strings.Contains(full, "review mode:") || !strings.Contains(full, "after start:") {
		t.Errorf("odachi -h is not the full manual (%d bytes)", len(full))
	}

	code, short, errOut := runDir(t, dir, []string{"verify", "-h"}, "")
	if code != 0 {
		t.Fatalf("verify -h: exit %d, stderr=%s", code, errOut)
	}
	if len(short) > 4096 {
		t.Errorf("verify -h is %d bytes, want <= 4096", len(short))
	}
	if !strings.Contains(short, "verify flags:") || !strings.Contains(short, "full manual: odachi -h") {
		t.Errorf("verify -h lacks its section or the manual pointer:\n%s", short)
	}
	if strings.Contains(short, "after start:") {
		t.Errorf("verify -h dumped another verb's manual:\n%s", short)
	}
}
