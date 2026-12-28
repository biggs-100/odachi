package main

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/cli"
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

// TestEveryVerbHelpThroughDispatch: every command in the catalog answers -h
// through its real handler with a concise help and exit 0, not the whole manual.
func TestEveryVerbHelpThroughDispatch(t *testing.T) {
	t.Parallel()
	for _, entry := range cli.VerbCatalog {
		entry := entry
		t.Run(entry.Name, func(t *testing.T) {
			t.Parallel()
			code, out, errOut := runDir(t, t.TempDir(), []string{entry.Name, "-h"}, "")
			if code != 0 {
				t.Fatalf("%s -h: exit %d, stderr=%q", entry.Name, code, errOut)
			}
			if len(out) == 0 {
				t.Fatalf("%s -h printed nothing", entry.Name)
			}
			if len(out) > 4096 {
				t.Errorf("%s -h is %d bytes, want <= 4096", entry.Name, len(out))
			}
			if !strings.Contains(out, "full manual: odachi -h") {
				t.Errorf("%s -h lacks the full-manual pointer:\n%s", entry.Name, out)
			}
		})
	}
}
