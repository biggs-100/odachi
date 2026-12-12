package check_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestMissingReviewNextCarriesTheResolvedExecForm: the bare `odachi review`
// only prints a prompt and stores no verdict, so a hook refusal that hands
// that over sends the human to a command that cannot close the gate. The
// next line is the saving form, with the reviewer command left to fill in.
func TestMissingReviewNextCarriesTheResolvedExecForm(t *testing.T) {
	files := newFakeFiles(readyFiles())

	result := run(t, files, &fakeGit{tree: currentTree, changed: []string{"internal/app/check/check.go"}}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	want := `odachi review --exec "<your reviewer command>"`
	if result.Next != want {
		t.Errorf("next = %q, want %q", result.Next, want)
	}
	if !slices.Contains(result.Lines, "next: "+want) {
		t.Errorf("lines %v do not carry the resolved next", result.Lines)
	}
}

// TestMissingReviewNextNamesTheSessionModelWhenKnown: when the session model
// is known it travels in the next line, so the command a human copies runs
// the reviewer they already have named instead of asking again.
func TestMissingReviewNextNamesTheSessionModelWhenKnown(t *testing.T) {
	files := newFakeFiles(readyFiles())

	result := run(t, files, &fakeGit{tree: currentTree, changed: []string{"internal/app/check/check.go"}},
		check.Options{RequireReview: true, Model: "host/session-model"})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	want := `odachi review --model host/session-model --exec "<your reviewer command>"`
	if result.Next != want {
		t.Errorf("next = %q, want %q", result.Next, want)
	}
}

// TestMissingReviewNextKeepsTheBaseAndResolvesExecAndModel: a closing tree
// owes the verdict of the feature's diff, so the base stays in the line; the
// resolved exec form and the known model compose with it, not instead of it.
func TestMissingReviewNextKeepsTheBaseAndResolvesExecAndModel(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	closing := readyFiles()
	closing["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	docs := &fakeGit{tree: currentTree, changed: []string{"odd/tasks/0007-turnos.md"}, between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"}}

	named := run(t, newFakeFiles(closing), docs, check.Options{ReviewMode: true, Model: "host/session-model"})

	if named.Code != 2 || named.Reason != check.ReasonReviewMissing {
		t.Fatalf("the close = %d/%q, want the missing-review refusal (%s)", named.Code, named.Reason, named.Message)
	}
	want := `odachi review --base ` + base + ` --model host/session-model --exec "<your reviewer command>"`
	if named.Next != want {
		t.Errorf("next = %q, want %q", named.Next, want)
	}
}

// TestLensMissingNextCarriesTheResolvedExecForm: a verdict that does not
// cover a required lens is replaced by deleting it and paying again; that
// command carries the lens and the exec form together, or it pays for a
// prompt instead of a verdict.
func TestLensMissingNextCarriesTheResolvedExecForm(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictWithLenses(t, currentTree, nil, nil))

	result := run(t, files, &fakeGit{tree: currentTree, changed: []string{"internal/gastos/x.go"}}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Next, `--exec "<your reviewer command>"`) {
		t.Errorf("next = %q, want the resolved exec form", result.Next)
	}
	want := `odachi review --lens reliability --exec "<your reviewer command>"`
	found := false
	for _, line := range result.Lines {
		if strings.Contains(line, want) {
			found = true
		}
	}
	if !found {
		t.Errorf("lines %v do not name the exact lens-paying command %q", result.Lines, want)
	}
}

// TestClosingLensMissingNextCarriesTheBase: a closing tree owes the verdict
// of the feature's diff, so the lens refusal's command carries --base
// beside --lens and --exec. Without the base the copied command seals a
// verdict for HEAD, and the next close refuses it as another diff.
func TestClosingLensMissingNextCarriesTheBase(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	files.files[reviewPath(currentTree)] = []byte(verdictAtBase(t, currentTree, base, []string{domainreview.Readability}))
	git := featureCloseCandidate(base, []string{"internal/app/check/check.go"}, ordinaryFeatureDiff)

	got := run(t, files, git, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewLensMissing {
		t.Fatalf("clean close = %d/%q, want the feature's missing lens (%s)", got.Code, got.Reason, got.Message)
	}
	said := got.Next + "\n" + strings.Join(got.Lines, "\n")
	for _, want := range []string{"--base " + base, "--lens " + domainreview.Reliability, `--exec "<your reviewer command>"`} {
		if !strings.Contains(said, want) {
			t.Errorf("next and lines do not carry %q:\n%s", want, said)
		}
	}
	wantCommand := `odachi review --base ` + base + ` --lens reliability --exec "<your reviewer command>"`
	if !strings.Contains(said, wantCommand) {
		t.Errorf("lines %v do not name the exact composed command %q", got.Lines, wantCommand)
	}
}

// TestClosingCoverageMissingNextCarriesTheBase: the coverage refusal grows
// the same dead end when its command lacks the feature base — a verdict
// paid at HEAD is refused at the close as judging another diff.
func TestClosingCoverageMissingNextCarriesTheBase(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	const closingDoc = "odd/tasks/0007-turnos.md"
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithRowsAtBase(t, currentTree, base, []domainreview.Pass{
		{Path: closingDoc, Blob: checkBlob, Lens: domainreview.Reliability},
	}))
	git := featureCloseCandidate(base, []string{"internal/app/check/check.go"}, ordinaryFeatureDiff)

	got := run(t, files, git, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewCoverage {
		t.Fatalf("clean close = %d/%q, want the feature coverage refusal (%s)", got.Code, got.Reason, got.Message)
	}
	want := `odachi review --base ` + base + ` --exec "<your reviewer command>"`
	if got.Next != want {
		t.Errorf("next = %q, want %q", got.Next, want)
	}
	if !slices.Contains(got.Lines, "next: "+want) {
		t.Errorf("lines %v do not carry the base next", got.Lines)
	}
}
