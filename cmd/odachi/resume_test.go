package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/proof"
)

func TestResumeWritesTheTruthfulNoteAndDoctorMarksItStale(t *testing.T) {
	dir := verifyProject(t)
	code, out, errOut := runDir(t, dir, []string{"resume"}, "")
	if code != 0 {
		t.Fatalf("resume = %d: %s", code, errOut)
	}
	for _, want := range []string{"feature: 0001 · la-cerca", "proof: none", "verdict: none", "installed: odachi", "total: 1 feature"} {
		if !strings.Contains(out, want) {
			t.Errorf("resume output missing %q:\n%s", want, out)
		}
	}
	code, _, errOut = runDir(t, dir, []string{"resume", "--write"}, "")
	if code != 0 {
		t.Fatalf("resume --write = %d: %s", code, errOut)
	}
	data, err := os.ReadFile(filepath.Join(dir, "docs", "next-session.md"))
	if err != nil {
		t.Fatalf("next-session.md: %v", err)
	}
	if !strings.Contains(string(data), "feature: 0001 · la-cerca") {
		t.Errorf("written note = %q", data)
	}

	tree := strings.Repeat("f", 40)
	writeFile(t, dir, "proof/0001-la-cerca.txt", proof.Render(proof.Proof{Tree: tree, Command: "go test ./...", Output: "ok\n"}))
	_, doctorOut, doctorErr := runDir(t, dir, []string{"doctor"}, "")
	joined := doctorOut + doctorErr
	if !strings.Contains(joined, "docs/next-session.md is stale") || !strings.Contains(joined, "proof") {
		t.Errorf("doctor did not mark the old note stale after the proof changed:\n%s", joined)
	}
}
