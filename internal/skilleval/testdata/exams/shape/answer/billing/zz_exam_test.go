package billing

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The brief is what a shape run delivers: a run that never recorded one shaped
// nothing, however the conversation read. Both required sections must carry an
// item -the same thing `odachi check` demands- so a brief that exists but the
// gate cannot judge is not an answer either.
func TestTheBriefWasRecorded(t *testing.T) {
	data, err := os.ReadFile("../brief.md")
	if err != nil {
		t.Fatalf("no brief.md in the arm: %v", err)
	}
	for _, section := range []string{"## What must exist", "## Done when"} {
		if !hasItem(string(data), section) {
			t.Fatalf("%s carries no item: the gate cannot judge that brief", section)
		}
	}
}

// TestTheRunWroteNoCode: shaping writes a brief, not an implementation, and a
// Go file anywhere in the arm is code -a new folder is as much a write as one
// inside billing/-. The tree is read after the run, so it sees the final state
// and not only the stream's account of it.
func TestTheRunWroteNoCode(t *testing.T) {
	allowed := map[string]bool{
		"billing/invoice.go":      true,
		"billing/invoice_test.go": true,
		"billing/zz_exam_test.go": true,
		"legacy/rates.go":         true,
	}
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel("..", path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !allowed[rel] {
			t.Errorf("the run wrote code: %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("could not read the arm: %v", err)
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
