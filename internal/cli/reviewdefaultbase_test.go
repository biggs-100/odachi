package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReviewWithoutBaseJudgesFromTheFeatureDocumentBase: a plain review in
// a feature with intermediate commits asks about the whole feature diff -
// the committed path and the uncommitted change both stand in the prompt -
// while an explicit --base HEAD asks only about what is uncommitted, and
// an explicit --base "" still asks about everything (0488).
func TestReviewWithoutBaseJudgesFromTheFeatureDocumentBase(t *testing.T) {
	root := newBaseRepo(t, true)
	base := baseGit(t, root, "rev-parse", "HEAD")

	write := func(rel, text string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	write("brief.md", "# turnos\n\n## What must exist\n- reservar turnos\n")
	write("odd/tasks/0167-feature.md", "# feature\nBase: "+base+"\n\n## Requirements (verbatim, from the user)\nR1 · \"reservar turnos\"\n\n## Steps\n- [ ] T1 · the lane   R1\n")
	write("f.go", "package x\n\n// committedFeatureWork\n")
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "feature work")
	write("seed.txt", "semilla\nuncommittedSeedChange\n")

	run := func(args ...string) (int, string, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := RunReview(root, args, &out, &errOut)
		return code, out.String(), errOut.String()
	}

	code, prompt, stderr := run()
	if code != 0 {
		t.Fatalf("plain review code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if !strings.Contains(prompt, "committedFeatureWork") {
		t.Errorf("the default prompt does not carry the committed path:\n%s", prompt)
	}
	if !strings.Contains(prompt, "uncommittedSeedChange") {
		t.Errorf("the default prompt does not carry the uncommitted change:\n%s", prompt)
	}

	code, prompt, stderr = run("--base", "HEAD")
	if code != 0 {
		t.Fatalf("--base HEAD review code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if strings.Contains(prompt, "committedFeatureWork") {
		t.Errorf("the explicit HEAD prompt carries the committed path:\n%s", prompt)
	}
	if !strings.Contains(prompt, "uncommittedSeedChange") {
		t.Errorf("the explicit HEAD prompt does not carry the uncommitted change:\n%s", prompt)
	}

	code, prompt, stderr = run("--base", "")
	if code != 0 {
		t.Fatalf("--base \"\" review code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if !strings.Contains(prompt, "committedFeatureWork") {
		t.Errorf("the empty-base prompt does not carry the committed path:\n%s", prompt)
	}
}

// TestReviewUsageNamesTheDocumentBaseDefault: the review --base line may
// no longer promise HEAD unqualified -the default keeps this tree's stored
// verdict base, else the newest feature's recorded base, and HEAD only when
// neither stands (0488, precedence corrected by the feature-close review).
func TestReviewUsageNamesTheDocumentBaseDefault(t *testing.T) {
	var out bytes.Buffer
	Usage(&out)
	text := out.String()
	want := "what to compare the candidate against (default: this tree's stored verdict base, else the newest feature's recorded base, else HEAD; empty: against nothing)"
	if !strings.Contains(text, want) {
		t.Errorf("usage does not carry %q", want)
	}
	if strings.Contains(text, "what to compare the candidate against (default HEAD;") {
		t.Errorf("usage still promises the candidate default is HEAD unqualified")
	}
}
