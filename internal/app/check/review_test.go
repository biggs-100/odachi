package check_test

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// reviewInstant is the instant a seeded verdict records.
var reviewInstant = time.Date(2026, 10, 21, 20, 31, 0, 0, time.UTC)

// The two blobs the git port can answer with: the one these bytes have now, and
// one a stale receipt would name.
const (
	checkBlob = "c1a0f9e8d7b6a5c4d3e2f1a0b9c8d7e6f5a4b3c2"
	otherBlob = "7d3c2b1a9e8f7a6b5c4d3e2f1a0b9c8d7e6f5a4b"
)

// verdictFile seals a verdict for tree and renders the bytes that live on disk.
func verdictFile(t *testing.T, tree string, findings []domainreview.Finding) string {
	t.Helper()
	return verdictFileWithRows(t, tree, findings, nil)
}

// verdictFileWithRows seals a verdict that also carries coverage rows (passes).
func verdictFileWithRows(t *testing.T, tree string, findings []domainreview.Finding, passes []domainreview.Pass) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
		Findings: findings,
		Passes:   passes,
	}, tree, "HEAD", reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// reviewPath is where a verdict for tree lives, in the fake's spelling: inside
// the clone's store, not the worktree.
func reviewPath(tree string) string {
	return filepath.Join(store, filepath.FromSlash(domainreview.Dir), tree+".json")
}

// proofPath is this feature's proof, in the fake's spelling.
func proofPath() string { return filepath.Join(dir, "proof", "0007-turnos.txt") }

// reviewableDoc is a task document that records its base and one step, open or
// done: the two states the review gate tells apart.
// reviewableDoc is a feature document; waivedRecord records the human's decision
// in the preamble, which is the only difference between the two halves of
// TestReviewOwedAnswersTheWaiver.
func reviewableDoc(base string, done bool) string {
	return reviewableDocWith(base, done, false)
}

// waivedReviewableDoc is reviewableDoc with "Review: waived" in the preamble.
func waivedReviewableDoc(base string, done bool) string {
	return reviewableDocWith(base, done, true)
}

func reviewableDocWith(base string, done, waived bool) string {
	step := taskdoc.Step{ID: "T1", Text: "reservar un turno", Requirement: "R1"}
	if done {
		step.Done = true
		step.Commit = "abc1234"
	}
	return taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         base,
		ReviewWaived: waived,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		Steps:        []taskdoc.Step{step},
		History:      []string{`L1 · "reservar turnos"`},
	}.Render()
}

// planOnlyDoc is a feature before its first step: a base and no steps at all,
// which is what `start` writes and the plan commit carries.
func planOnlyDoc(base string) string {
	return taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         base,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		History:      []string{`L1 · "reservar turnos"`},
	}.Render()
}

// verdictFileAtBase seals a verdict that says which diff it judged.
func verdictFileAtBase(t *testing.T, tree, base string) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
	}, tree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// verdictFileWithRowsAtBase seals a verdict that says which diff it judged and
// carries the coverage row for every file it passed.
func verdictFileWithRowsAtBase(t *testing.T, tree, base string, passes []domainreview.Pass) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
		Passes:   passes,
	}, tree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// codeChange is a candidate that touches ordinary code, so the evidence asks for
// the reliability lens and the review gate is on.
func codeChange() *fakeGit {
	return &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}
}

// verdictFileByModel seals a verdict that declares which model judged it.
func verdictFileByModel(t *testing.T, tree, model string) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "reviewer",
		Model:    model,
		Lenses:   []string{domainreview.Reliability},
	}, tree, "HEAD", reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// proofFileByModel seeds this tree's proof with the model that ran it, in the
// format that carries one: the model line exists only before the terminator.
func proofFileByModel(tree, model string) string {
	return "# tree " + tree + "\n# command go test ./...\n# model " + model + "\n# output\nok\n"
}

// TestTheModeAsksOnceWhenTheFeatureCloses: the project mode is a gate per
// feature, not per tree. While a step is open, the code tree is ready with its
// proof; the tree that closes the feature owes the one verdict that judged the
// feature's diff, and the closing commit itself carries only the document.
func TestTheModeAsksOnceWhenTheFeatureCloses(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"

	open := readyFiles()
	open["odd/tasks/0007-turnos.md"] = reviewableDoc(base, false)
	got := run(t, newFakeFiles(open), codeChange(), check.Options{ReviewMode: true})
	if got.Code != int(gate.Ready) {
		t.Fatalf("an open feature asked for a review: %s (%s)", got.Message, got.Next)
	}

	// The closing tree: the same document with its step done, and a docs-only
	// change. Its own lenses are none, and it still owes the feature's verdict.
	closing := readyFiles()
	closing["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	docs := &fakeGit{tree: currentTree, changed: []string{"odd/tasks/0007-turnos.md"}, between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"}}

	named := run(t, newFakeFiles(closing), docs, check.Options{ReviewMode: true})
	if named.Code != 2 || named.Reason != check.ReasonReviewMissing {
		t.Fatalf("the closing tree without a verdict = %d/%q, want review_missing", named.Code, named.Reason)
	}
	if want := "odachi review --base " + base; !strings.Contains(named.Next, want) {
		t.Fatalf("the refusal does not name %q: %q", want, named.Next)
	}

	// A verdict that judged the closing commit instead of the feature does not
	// answer this tree.
	wrong := readyFiles()
	wrong["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	wrong[filepath.ToSlash(reviewPath(currentTree))] = verdictFileAtBase(t, currentTree, "HEAD")
	got = run(t, newFakeFiles(wrong), docs, check.Options{ReviewMode: true})
	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("a verdict for another diff passed: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}

	// The verdict that names the feature's base is the one it owes.
	right := readyFiles()
	right["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	right[filepath.ToSlash(reviewPath(currentTree))] = verdictFileAtBase(t, currentTree, base)
	got = run(t, newFakeFiles(right), docs, check.Options{ReviewMode: true})
	if got.Code != int(gate.Ready) {
		t.Fatalf("the feature's own verdict was refused: %s (%s)", got.Message, got.Next)
	}

	// The same commit, spelled short, answers the same diff. A base is a commit,
	// not a text: comparing the strings made `--base 6aeb877` pay a review that
	// judged exactly these bytes and that the gate then refused.
	short := readyFiles()
	short["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	short[filepath.ToSlash(reviewPath(currentTree))] = verdictFileAtBase(t, currentTree, base[:7])
	docs.commits = map[string]string{base[:7]: base, base: base}
	got = run(t, newFakeFiles(short), docs, check.Options{ReviewMode: true})
	if got.Code != int(gate.Ready) {
		t.Fatalf("a verdict naming the same commit short was refused: %s (%s)", got.Message, got.Next)
	}
}

// TestTheBlockedMissingVerdictLineNamesTheModeSource: the gate refuses because
// odd/review.toml declares the mode on, and the blocked line has to say so -
// the same refusal in an adopted project would be a flag, and a reader who
// cannot tell the two apart goes looking for a file that never decided.
func TestTheBlockedMissingVerdictLineNamesTheModeSource(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"

	born := readyFiles()
	born["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	born[domainreview.ModePath] = "mode = \"on\"\n"
	docs := &fakeGit{tree: currentTree, changed: []string{"odd/tasks/0007-turnos.md"}, between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"}}

	got := run(t, newFakeFiles(born), docs, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("the closing tree without a verdict = %d/%q, want review_missing", got.Code, got.Reason)
	}
	if want := domainreview.ModePath + " declares on"; !strings.Contains(got.Message, want) {
		t.Errorf("the blocked line does not name its source %q: %q", want, got.Message)
	}
	if want := "odachi review --base " + base; !strings.Contains(got.Next, want) {
		t.Errorf("the blocked line lost its next %q: %q", want, got.Next)
	}
	if len(got.Lines) == 0 || !strings.HasPrefix(got.Lines[1], "next: "+got.Next) {
		t.Errorf("the next line is not intact after the blocked line: %v", got.Lines)
	}
}

// TestTheReadyLineNamesTheModeSourceWhenAVerdictSatisfiesIt: a verdict that
// satisfies the gate is the gate deciding, and the ready report carries the
// same source the blocked line would have named -born-on is visible on the
// way through, not only on the way refused.
func TestTheReadyLineNamesTheModeSourceWhenAVerdictSatisfiesIt(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"

	born := readyFiles()
	born["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	born[domainreview.ModePath] = "mode = \"on\"\n"
	born[filepath.ToSlash(reviewPath(currentTree))] = verdictFileAtBase(t, currentTree, base)
	docs := &fakeGit{tree: currentTree, changed: []string{"odd/tasks/0007-turnos.md"}, between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"}}

	got := run(t, newFakeFiles(born), docs, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the feature's own verdict was refused: %s (%s)", got.Message, got.Next)
	}
	lines := strings.Join(got.Lines, "\n")
	for _, want := range []string{"review: satisfied", domainreview.ModePath + " declares on"} {
		if !strings.Contains(lines, want) {
			t.Errorf("the ready report does not carry %q:\n%s", want, lines)
		}
	}
}

// TestTheReadyReportNamesReviewOffByAbsenceOfTheModeFile: an adopted project
// has no odd/review.toml, so the default -not a decision- left review off. The
// ready report names that absence as the source, in the same words status uses,
// and keeps it out of the hook's Note: a ready close is read once, a hook note
// is read on every commit (0473).
func TestTheReadyReportNamesReviewOffByAbsenceOfTheModeFile(t *testing.T) {
	got := run(t, newFakeFiles(readyFiles()), codeChange(), check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the adopted tree = %d/%q, want ready (%s)", got.Code, got.Reason, got.Message)
	}
	want := "review: off (without " + domainreview.ModePath + ": the default is off)"
	if lines := strings.Join(got.Lines, "\n"); !strings.Contains(lines, want) {
		t.Errorf("the ready report does not name the absence %q:\n%s", want, lines)
	}
	if strings.Contains(got.Note, want) {
		t.Errorf("the absence line leaked into the hook note: %q", got.Note)
	}
}

// TestTheReadyReportSaysNothingExtraForADeclaredOff: a file that declares the
// mode off is the human's decision, and the ready report does not repeat a
// decision back as if it were an accident (0473).
func TestTheReadyReportSaysNothingExtraForADeclaredOff(t *testing.T) {
	files := readyFiles()
	files[domainreview.ModePath] = "mode = \"off\"\n"

	got := run(t, newFakeFiles(files), codeChange(), check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the declared-off tree = %d/%q, want ready (%s)", got.Code, got.Reason, got.Message)
	}
	if lines := strings.Join(got.Lines, "\n"); strings.Contains(lines, "without "+domainreview.ModePath) {
		t.Errorf("a declared off was reported as an absence:\n%s", lines)
	}
}

// TestTheBlockedLineNamesTheResolvedLayerNotTheProjectFile: with the
// machine's global switch on and the project's saying off, the refusal
// names the layer that actually required the verdict -reading
// "odd/review.toml declares on" here would send the human to edit a file
// that never decided (0495).
func TestTheBlockedLineNamesTheResolvedLayerNotTheProjectFile(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"

	born := readyFiles()
	born["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	born[domainreview.ModePath] = "mode = \"off\"\n"
	docs := &fakeGit{tree: currentTree, changed: []string{"odd/tasks/0007-turnos.md"}, between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"}}

	got := run(t, newFakeFiles(born), docs, check.Options{ReviewMode: true, ReviewModeSource: domainreview.SourceGlobal})

	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("the closing tree without a verdict = %d/%q, want review_missing", got.Code, got.Reason)
	}
	if want := "the global review file declares on"; !strings.Contains(got.Message, want) {
		t.Errorf("the blocked line does not name the deciding layer %q: %q", want, got.Message)
	}
	if strings.Contains(got.Message, domainreview.ModePath+" declares") {
		t.Errorf("the blocked line credits the project file, which said off: %q", got.Message)
	}
}

// TestTheReadyReportSaysNothingExtraForACloneOff: a clone override off is a
// decision by a layer above the project, not an absence: even with no
// project file at all, the ready report must not narrate the missing file
// as the reason review stayed optional (0495).
func TestTheReadyReportSaysNothingExtraForACloneOff(t *testing.T) {
	got := run(t, newFakeFiles(readyFiles()), codeChange(), check.Options{ReviewModeSource: domainreview.SourceClone})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the clone-off tree = %d/%q, want ready (%s)", got.Code, got.Reason, got.Message)
	}
	if lines := strings.Join(got.Lines, "\n"); strings.Contains(lines, "without "+domainreview.ModePath) {
		t.Errorf("a clone's off was reported as a missing project file:\n%s", lines)
	}
}

// TestTheReadyReportNamesAWaiverInsteadOfTheAbsence: the human waived this
// feature's review in its document. That decision is the whole review story;
// an absence line beside it would name a file nobody consulted (0473).
func TestTheReadyReportNamesAWaiverInsteadOfTheAbsence(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	files := closedFiles()
	files["odd/tasks/0007-turnos.md"] = waivedReviewableDoc(base, true)

	got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the waived tree = %d/%q, want ready (%s)", got.Code, got.Reason, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "review: waived by the human") {
		t.Errorf("the ready report does not name the waiver:\n%s", lines)
	}
	if strings.Contains(lines, "without "+domainreview.ModePath) {
		t.Errorf("a waived feature was also told about the absence:\n%s", lines)
	}
}

// TestNoReviewDoesNotPrintTheAbsenceLine: --no-review is this run's own
// decision to skip the mode question, so the run does not also report what the
// file it never consulted would have said (0473).
func TestNoReviewDoesNotPrintTheAbsenceLine(t *testing.T) {
	got := run(t, newFakeFiles(readyFiles()), codeChange(), check.Options{NoReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the --no-review tree = %d/%q, want ready (%s)", got.Code, got.Reason, got.Message)
	}
	if lines := strings.Join(got.Lines, "\n"); strings.Contains(lines, "without "+domainreview.ModePath) {
		t.Errorf("a --no-review run reported the absence:\n%s", lines)
	}
}

// TestTheSatisfiedLineStandsAloneWithoutTheModeFile: --require-review asked for
// this verdict and a verdict satisfied it, with no odd/review.toml to name. The
// satisfied line is the whole review story; an absence line beside it would say
// the review was off on the run that required it (0473).
func TestTheSatisfiedLineStandsAloneWithoutTheModeFile(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[proofPath()] = []byte(proofFileByModel(currentTree, "provider/builder"))
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "reviewer",
		Model:    "provider/reviewer",
		Lenses:   []string{domainreview.Reliability},
		Passes: []domainreview.Pass{
			{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
		},
	}, currentTree, "HEAD", reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	files.files[reviewPath(currentTree)] = domainreview.Render(sealed)

	got := run(t, files, codeChange(), check.Options{RequireReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a verdict that satisfied --require-review was refused: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "review: satisfied (--require-review)") {
		t.Errorf("the ready report does not carry the satisfied line:\n%s", lines)
	}
	if strings.Contains(lines, "without "+domainreview.ModePath) {
		t.Errorf("the run that required the review also reported its absence:\n%s", lines)
	}
}

// TestTheModeNamesAVerdictWhoseCloseCameFirst: the close commit can land before
// the verdict -the practice is the other way round, but nothing forces it-. The
// mode asks about the diff the feature merges, not about when its document was
// committed, so the missing verdict is named either way (0185).
func TestTheModeNamesAVerdictWhoseCloseCameFirst(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
	}

	got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("a close committed before its verdict = %d/%q, want review_missing", got.Code, got.Reason)
	}
	if want := "odachi review --base " + base; !strings.Contains(got.Next, want) {
		t.Fatalf("the refusal does not name %q: %q", want, got.Next)
	}
}

// TestReviewOwedAsksAboutTheTreeThatStands: the question is about this worktree,
// so a caller that names no base gets HEAD, the same default `odachi check` uses.
// An empty base means "compare against nothing" for the fence, and here it would
// turn every file into code: the answer the report got wrong by wiring it so.
func TestReviewOwedAsksAboutTheTreeThatStands(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"CHANGELOG.md", "README.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
	}

	if _, _, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(files), git); err != nil {
		t.Fatalf("ReviewOwed: %v", err)
	}

	for _, asked := range git.bases {
		if asked == check.EmptyTree {
			t.Errorf("the rule asked about the empty tree; want HEAD, the default check uses (%v)", git.bases)
		}
	}
}

// TestReviewOwedForcedAndItsErrors: the exported question has three ways to fail
// and one way to be forced. A silent "not owed" on any of them would be the report
// telling the human there is nothing to do while the gate is asking - so each one
// is driven here.
func TestReviewOwedForcedAndItsErrors(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	t.Run("forced", func(t *testing.T) {
		tail := readyFiles()
		tail["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
		after := &fakeGit{
			tree:    currentTree,
			changed: []string{"CHANGELOG.md", "README.md"},
			filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
		}

		owed, gotBase, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true, RequireReview: true}, newFakeFiles(tail), after)
		if err != nil {
			t.Fatalf("ReviewOwed: %v", err)
		}
		if !owed || gotBase != base {
			t.Errorf("ReviewOwed(--require-review) = %v, %q; want the verdict forced at %q", owed, gotBase, base)
		}
	})

	t.Run("the project cannot be listed", func(t *testing.T) {
		files := newFakeFiles(readyFiles())
		files.err = errors.New("permiso denegado")

		if _, _, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, files, &fakeGit{tree: currentTree}); err == nil {
			t.Error("an unreadable project answered without an error")
		}
	})

	t.Run("the worktree cannot be read", func(t *testing.T) {
		// A feature with no base is not "known": the rule falls through to the
		// lenses, and reading them is where git fails.
		unknown := readyFiles()
		unknown["odd/tasks/0007-turnos.md"] = reviewableDoc("", false)
		git := &fakeGit{tree: currentTree, diffErr: errors.New("git roto")}

		if _, _, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(unknown), git); err == nil {
			t.Error("an unreadable worktree answered without an error")
		}
	})

	t.Run("the feature's range cannot be read", func(t *testing.T) {
		closed := readyFiles()
		closed["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
		git := &fakeGit{
			tree:       currentTree,
			changed:    []string{"odd/tasks/0007-turnos.md"},
			betweenErr: errors.New("git roto"),
		}

		if _, _, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(closed), git); err == nil {
			t.Error("an unreadable range answered without an error")
		}
	})
}

// TestReviewOwedAgreesWithTheGate: the exported question answers what the gate
// answers, for the same tree. That shared answer is the whole reason it is
// exported: a report that asks it cannot disagree with the gate about a tree.
func TestReviewOwedAgreesWithTheGate(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	// The release tail: a documents-only change after the close, with no verdict.
	tail := readyFiles()
	tail["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	after := &fakeGit{
		tree:    currentTree,
		changed: []string{"CHANGELOG.md", "README.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
	}
	owed, gotBase, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(tail), after)
	if err != nil {
		t.Fatalf("ReviewOwed on the release tail: %v", err)
	}
	if owed || gotBase != "" {
		t.Errorf("ReviewOwed(release tail) = %v, %q; want nothing owed", owed, gotBase)
	}
	if got := run(t, newFakeFiles(tail), after, check.Options{ReviewMode: true}); got.Code != int(gate.Ready) {
		t.Fatalf("the gate and the exported answer disagree: gate = %d %q", got.Code, got.Message)
	}

	// The close itself: the document that marked the last step done.
	closing := readyFiles()
	closing["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	atClose := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, false)},
	}
	owed, gotBase, err = check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(closing), atClose)
	if err != nil {
		t.Fatalf("ReviewOwed at the close: %v", err)
	}
	if !owed || gotBase != base {
		t.Errorf("ReviewOwed(close) = %v, %q; want owed at %q", owed, gotBase, base)
	}
	// The exported answer says a verdict is owed at the base; the gate refuses for
	// the same missing review and names the same runnable command.
	if got := run(t, newFakeFiles(closing), atClose, check.Options{ReviewMode: true}); got.Code != 2 || got.Reason != check.ReasonReviewMissing || !strings.Contains(got.Next, base) {
		t.Fatalf("the gate disagreed with the exported answer: %d/%q (%s)", got.Code, got.Reason, got.Next)
	}
}

// TestReviewOwedAnswersTheWaiver: the exported question is what the report asks,
// and its waiver branch was new behavior no test drove. Both halves run on the
// SAME tree and the SAME git -a feature whose closing step is this change-, so the
// only difference is the line in the preamble: a waived close owes nothing, and the
// same document without the line is owed at its base. Wiring the halves differently
// would let the branch disappear and the test still pass, which is the defect this
// test exists to prevent.
//
// It is a characterization test: it was observed red by removing the branch before
// it was committed.
func TestReviewOwedAnswersTheWaiver(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	// The close: the worktree document marks the last step done, and HEAD still has
	// it open. That is the tree where the gate owes the feature's verdict.
	atClose := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, false)},
	}

	waived := readyFiles()
	waived["odd/tasks/0007-turnos.md"] = waivedReviewableDoc(base, true)
	owed, gotBase, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(waived), atClose)
	if err != nil {
		t.Fatalf("ReviewOwed on the waived close: %v", err)
	}
	if owed || gotBase != "" {
		t.Errorf("ReviewOwed(waived close) = %v, %q; want nothing owed", owed, gotBase)
	}

	plain := readyFiles()
	plain["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	owed, gotBase, err = check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(plain), atClose)
	if err != nil {
		t.Fatalf("ReviewOwed on the same close without the waiver: %v", err)
	}
	if !owed || gotBase != base {
		t.Errorf("ReviewOwed(close without the waiver) = %v, %q; want owed at %q", owed, gotBase, base)
	}
}

// TestThePlanCommitIsAFeatureThatHasNotStarted: a document with a base and no
// steps is a feature before its first step, and the plan commit is the tree that
// writes the fence. check called it a stranger and asked for a verdict before any
// behaviour existed - the fence is ordinary code on purpose, so the plan was a
// candidate - and the only way to land it was --no-verify. The same document with
// its one step done still owes the feature's verdict, so the pair stays whole.
func TestThePlanCommitIsAFeatureThatHasNotStarted(t *testing.T) {
	const base = "6f1c2d84a5e0b93c7d2f4a8b1e6c0d5f3a9b7c2e"

	plan := readyFiles()
	plan["odd/tasks/0007-turnos.md"] = planOnlyDoc(base)
	// The plan commit writes the fence, which is the path that made this a code
	// candidate in the first place.
	git := &fakeGit{tree: currentTree, changed: []string{"odd/fence.toml", "odd/tasks/0007-turnos.md"}}

	got := run(t, newFakeFiles(plan), git, check.Options{ReviewMode: true})
	if got.Code != int(gate.Ready) {
		t.Fatalf("the plan commit asked for a review: %s (%s)", got.Message, got.Next)
	}

	// The question the report asks answers the same thing the gate answers.
	owed, _, err := check.ReviewOwed(check.Options{Dir: dir, Store: store, ReviewMode: true}, newFakeFiles(plan), git)
	if err != nil {
		t.Fatalf("ReviewOwed: %v", err)
	}
	if owed {
		t.Error("ReviewOwed said the plan owes a verdict")
	}

	// The close of the same feature still owes it, at the document's base.
	closing := readyFiles()
	closing["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	docs := &fakeGit{tree: currentTree, changed: []string{"odd/tasks/0007-turnos.md"}, between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"}}
	named := run(t, newFakeFiles(closing), docs, check.Options{ReviewMode: true})
	if named.Code != 2 || named.Reason != check.ReasonReviewMissing || !strings.Contains(named.Next, "odachi review --base "+base) {
		t.Fatalf("the close of the same feature = %d/%q (%q), want the review refusal at %q",
			named.Code, named.Reason, named.Next, base)
	}
}

// TestTheReleaseTailDoesNotOweTheFeatureVerdict: after the close, a documents-
// only change -the release notes- is paperwork. The verdict it would ask for
// already judged the same code, so the gate leaves it with its proof.
func TestTheReleaseTailDoesNotOweTheFeatureVerdict(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	docs := &fakeGit{
		tree:    currentTree,
		changed: []string{"CHANGELOG.md", "README.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
	}

	got := run(t, newFakeFiles(files), docs, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the release tail asked for the feature's review: %s (%s)", got.Message, got.Next)
	}
}

// TestTheClosingCommitOwesTheFeatureVerdict: the change that marked the last step
// done is the close, even though it only carries the document. That is the tree
// the one verdict is owed by.
func TestTheClosingCommitOwesTheFeatureVerdict(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	closing := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, false)},
	}

	got := run(t, newFakeFiles(files), closing, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("the close = %d/%q, want the feature's review refusal", got.Code, got.Reason)
	}
	if want := "odachi review --base " + base; !strings.Contains(got.Next, want) {
		t.Errorf("the refusal does not carry %q: %q", want, got.Next)
	}
}

// TestCodeAfterTheCloseStillOwesAVerdict: a document written after the close is
// paperwork; code written after it is a change nobody reviewed. The gate must not
// go blind just because the feature is closed.
func TestCodeAfterTheCloseStillOwesAVerdict(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	code := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
	}

	got := run(t, newFakeFiles(files), code, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("code after the close = %d/%q, want a review refusal", got.Code, got.Reason)
	}
}

// TestAQuestionAnsweredAfterTheCloseDoesNotReopenTheGate: the close already
// happened in this document's history; adding a line to it does not owe the
// verdict again, or every note after a feature would cost a review.
func TestAQuestionAnsweredAfterTheCloseDoesNotReopenTheGate(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	const closeTree = "9e9a800f6d1578115dafb0b154ff34bfa4499bd8"
	closed := reviewableDoc(base, true)
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = strings.Replace(closed, "L1 · \"reservar turnos\"", "L1 · \"reservar turnos\"\nL2 · OFICIO · \"una respuesta\"", 1)
	files[filepath.ToSlash(reviewPath(closeTree))] = verdictFileAtBase(t, closeTree, base)
	tail := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		betweenByFrom: map[string][]string{
			base:      {"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
			closeTree: {"odd/tasks/0007-turnos.md"},
		},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": closed},
	}

	got := run(t, newFakeFiles(files), tail, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("an answered question reopened the gate: %s (%s)", got.Message, got.Next)
	}
}

// TestTheModeAsksEveryTreeWithoutABase: a document that predates the base line
// has no unit to review once, so the mode keeps the old per-tree rule.
func TestTheModeAsksEveryTreeWithoutABase(t *testing.T) {
	old := readyFiles()
	old["odd/tasks/0007-turnos.md"] = reviewableDoc("", true)
	old["commit-msg"] = "reserve a slot\n\nRisk: none - the per-tree fixture declares no named risk\n"

	got := run(t, newFakeFiles(old), codeChange(), check.Options{ReviewMode: true, Message: "commit-msg"})
	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("a document with no base = %d/%q, want the per-tree review refusal", got.Code, got.Reason)
	}
}

// TestAModeOnCommitMessageChecksStagedCodeMissingFromTheWorktree: the hook judges
// the index. An unstaged deletion must not turn staged code into a documentation-
// only candidate and let an unreviewed commit through.
func TestAModeOnCommitMessageChecksStagedCodeMissingFromTheWorktree(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "commit-msg")] = []byte("feat: reserve a slot\n\nRisk: none - the fixture declares no named risk\n")
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"README.md"},
		stagedCandidate: &fakeCandidate{
			tree:  currentTree,
			paths: []string{"code.go"},
			diff:  "diff --git a/code.go b/code.go\n--- /dev/null\n+++ b/code.go\n@@ -0,0 +1 @@\n+package code\n",
		},
	}

	got := run(t, files, git, check.Options{ReviewMode: true, Message: "commit-msg"})

	if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("staged code without a verdict = %d/%q, want %d/%q (%s)",
			got.Code, got.Reason, gate.NeedsDecision, check.ReasonReviewMissing, got.Message)
	}
	if git.candidateCalls != 0 || git.stagedCandidateCalls == 0 {
		t.Errorf("candidate reads: worktree=%d staged=%d, want only the staged snapshot", git.candidateCalls, git.stagedCandidateCalls)
	}
}

// TestCommitMessageReadsTheStagedClosingDocument: the hook must decide whether
// the feature closes from the index. An unstaged copy that leaves the step open
// must not hide the review owed by the closing commit.
func TestCommitMessageReadsTheStagedClosingDocument(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	const codePath = "internal/app/check/check.go"

	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, false))
	files.files[filepath.Join(dir, "commit-msg")] = []byte("feat: close reservations\n\nRisk: none - the fixture declares no named risk\n")

	staged := newFakeFiles(readyFiles())
	staged.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	staged.files[filepath.Join(dir, filepath.FromSlash(codePath))] = []byte("package check\n")
	git := &fakeGit{
		tree:        currentTree,
		changed:     []string{"README.md"},
		branch:      "feat/0007-turnos",
		stagedFiles: staged,
		stagedCandidate: &fakeCandidate{
			tree:  currentTree,
			paths: []string{codePath, "odd/tasks/0007-turnos.md"},
			diff:  "diff --git a/internal/app/check/check.go b/internal/app/check/check.go\n--- /dev/null\n+++ b/internal/app/check/check.go\n@@ -0,0 +1 @@\n+package check\n",
		},
		between: []string{codePath, "odd/tasks/0007-turnos.md"},
	}

	got := run(t, files, git, check.Options{ReviewMode: true, Message: "commit-msg"})

	if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("a staged close without a verdict = %d/%q, want %d/%q (%s)",
			got.Code, got.Reason, gate.NeedsDecision, check.ReasonReviewMissing, got.Message)
	}
	if want := "odachi review --base " + base; !strings.Contains(got.Next, want) {
		t.Errorf("the refusal does not name %q: %q", want, got.Next)
	}
}

// TestCommitMessageKeepsTheStoreAndHookMessageOnDisk: project bytes come from
// the index, but review evidence belongs to the clone and Git owns the hook file.
// Neither path is part of the staged project tree.
func TestCommitMessageKeepsTheStoreAndHookMessageOnDisk(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	const codePath = "internal/app/check/check.go"
	cloneStore := filepath.Join(dir, "clone-store")
	message, err := filepath.Abs(filepath.Join(dir, ".git", "COMMIT_EDITMSG"))
	if err != nil {
		t.Fatalf("resolve the commit-message path: %v", err)
	}

	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	files.files[message] = []byte("feat: close reservations\n\nRisk: none - the fixture declares no named risk\n")
	verdictPath := filepath.Join(cloneStore, filepath.FromSlash(domainreview.Dir), currentTree+".json")
	files.files[verdictPath] = []byte(verdictFileWithRowsAtBase(t, currentTree, base,
		[]domainreview.Pass{{Path: codePath, Blob: checkBlob, Lens: domainreview.Reliability}}))

	staged := newFakeFiles(readyFiles())
	staged.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	staged.files[filepath.Join(dir, filepath.FromSlash(codePath))] = []byte("package check\n")
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: staged,
		stagedBlobs: map[string]string{codePath: checkBlob},
		between:     []string{codePath, "odd/tasks/0007-turnos.md"},
		stagedCandidate: &fakeCandidate{
			tree:  currentTree,
			paths: []string{codePath, "odd/tasks/0007-turnos.md"},
			diff:  "diff --git a/internal/app/check/check.go b/internal/app/check/check.go\n--- /dev/null\n+++ b/internal/app/check/check.go\n@@ -0,0 +1 @@\n+package check\n",
		},
	}

	got := check.Run(check.Options{
		Dir: dir, Store: cloneStore, Base: "HEAD", TimeoutSeconds: 120,
		ReviewMode: true, Message: message,
	}, files, git, &fakeShell{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the hook lost its real store verdict or message: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
	if len(files.writes) != 0 || len(files.removes) != 0 {
		t.Errorf("the hook changed real files: writes=%v removes=%v", files.writes, files.removes)
	}
}

// TestCommitMessageReadsAMessageOutsideTheProject: Git may place its message
// file outside the worktree. The decorator must leave that real path alone.
func TestCommitMessageReadsAMessageOutsideTheProject(t *testing.T) {
	message := filepath.Clean(filepath.Join(dir, "..", "commit-msg"))
	files := newFakeFiles(readyFiles())
	files.files[message] = []byte("docs: explain reservations\n\nRisk: none - the fixture declares no named risk\n")
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: newFakeFiles(readyFiles()),
		stagedCandidate: &fakeCandidate{
			tree: currentTree, paths: []string{"README.md"},
		},
	}

	got := run(t, files, git, check.Options{Message: message})

	if got.Code != int(gate.Ready) {
		t.Fatalf("an external commit-message file was read from the index: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestCommitMessageDoesNotInventReviewWorkFromUnstagedCode: the other half of the
// index boundary. Code left only in the worktree is not part of this commit and
// cannot invent a review obligation for it.
func TestCommitMessageDoesNotInventReviewWorkFromUnstagedCode(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "commit-msg")] = []byte("docs: explain reservations\n\nRisk: none - the fixture declares no named risk\n")
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"code.go"},
		stagedCandidate: &fakeCandidate{
			tree:  currentTree,
			paths: []string{"README.md"},
			diff:  "diff --git a/README.md b/README.md\n--- a/README.md\n+++ b/README.md\n@@ -1 +1 @@\n-old\n+new\n",
		},
	}

	got := run(t, files, git, check.Options{ReviewMode: true, Message: "commit-msg"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("unstaged code blocked a documentation-only commit: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
	if git.candidateCalls != 0 || git.stagedCandidateCalls == 0 {
		t.Errorf("candidate reads: worktree=%d staged=%d, want only the staged snapshot", git.candidateCalls, git.stagedCandidateCalls)
	}
}

// TestNoReviewBeatsTheMode: --no-review turns the project mode off for one run,
// including the closed feature's verdict.
func TestNoReviewBeatsTheMode(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	closing := readyFiles()
	closing["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)

	got := run(t, newFakeFiles(closing), &fakeGit{tree: currentTree, changed: []string{"a.go"}}, check.Options{ReviewMode: true, NoReview: true})
	if got.Code != int(gate.Ready) {
		t.Fatalf("--no-review did not turn the mode off: %s (%s)", got.Message, got.Next)
	}
}

// TestAReleaseNoteIsPaperwork: after a feature closed, the commit that only
// rewrites documents -the release note- is a new tree with no new behaviour, and
// the proof that judged the code still speaks for it; the suite runs again where
// the change is judged, which is the pull request. Every release of this project
// landed with --no-verify before this rule.
func TestAReleaseNoteIsPaperwork(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files["proof/0007-turnos.txt"] = proofFile(otherTree, "go test ./...", "ok\n")
	closedAtHead := map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)}

	paper := &fakeGit{tree: currentTree, between: []string{"CHANGELOG.md", "docs/notes.md"}, filesAt: closedAtHead}
	got := run(t, newFakeFiles(files), paper, check.Options{})
	if got.Code != int(gate.Ready) {
		t.Fatalf("the release note asked for the suite: %s (%s)", got.Message, got.Next)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, otherTree) || !strings.Contains(lines, "CHANGELOG.md") {
		t.Errorf("lines = %v, want the tree the proof belongs to and what moved", got.Lines)
	}

	// A path that is not a document keeps the proof owed.
	code := &fakeGit{tree: currentTree, between: []string{"CHANGELOG.md", "internal/app/check/check.go"}, filesAt: closedAtHead}
	if got := run(t, newFakeFiles(files), code, check.Options{}); got.Reason != gate.ReasonProofStale {
		t.Fatalf("a code change passed as paperwork: %d/%q", got.Code, got.Reason)
	}

	// A Markdown compiled into the binary is shipped text, not paperwork: the suite
	// compares those bytes. One case per prefix the lane refuses, because a dropped
	// prefix is a silent skip of the suite.
	for _, shippedPath := range []string{"skills/drive/SKILL.md", "internal/assets/review/lens_readability.md", ".agents/skills/drive/SKILL.md"} {
		shipped := &fakeGit{tree: currentTree, between: []string{shippedPath}, filesAt: closedAtHead}
		if got := run(t, newFakeFiles(files), shipped, check.Options{}); got.Reason != gate.ReasonProofStale {
			t.Fatalf("a shipped Markdown passed as paperwork: %s (%d/%q)", shippedPath, got.Code, got.Reason)
		}
	}

	// The tree that closed the feature still owes the proof: the document at HEAD
	// was open, so this is the close itself, not the paperwork after it.
	closing := &fakeGit{tree: currentTree, between: []string{"CHANGELOG.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, false)}}
	if got := run(t, newFakeFiles(files), closing, check.Options{}); got.Reason != gate.ReasonProofStale {
		t.Fatalf("the closing tree passed as paperwork: %d/%q", got.Code, got.Reason)
	}
}

// TestAStaleProofNamesWhatChanged: "from another state of the code" is true and
// useless. A stray backup, an editor and a real edit look identical in one line,
// so the gate names the paths that moved between the proof's tree and this one.
func TestAStaleProofNamesWhatChanged(t *testing.T) {
	files := closedFiles()
	files["proof/0007-turnos.txt"] = proofFile(otherTree, "go test ./...", "ok\n")
	git := &fakeGit{tree: currentTree, between: []string{"stray.bak"}}

	got := run(t, newFakeFiles(files), git, check.Options{})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofStale {
		t.Fatalf("state = %d/%q, want a stale proof", got.Code, got.Reason)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "changed since the proof: stray.bak") {
		t.Errorf("lines = %v, want the path that moved", got.Lines)
	}
	if git.betweenCalls != 1 {
		t.Errorf("Between calls = %d, want one question", git.betweenCalls)
	}

	// A current proof does not ask: the question is only for the stale case.
	fresh := closedFiles()
	freshGit := &fakeGit{tree: currentTree, between: []string{"noise"}}
	if got := run(t, newFakeFiles(fresh), freshGit, check.Options{}); got.Code != int(gate.Ready) {
		t.Fatalf("a current proof = %d (%s), want ready", got.Code, got.Message)
	}
	if freshGit.betweenCalls != 0 {
		t.Errorf("Between calls = %d for a current proof, want none", freshGit.betweenCalls)
	}
}

// TestAStaleProofWithoutAPathKeepsTheGenericMessage: if git can no longer read
// the proof's tree, the message stays as it was: a second failure is noise.
func TestAStaleProofWithoutAPathKeepsTheGenericMessage(t *testing.T) {
	files := closedFiles()
	files["proof/0007-turnos.txt"] = proofFile(otherTree, "go test ./...", "ok\n")
	git := &fakeGit{tree: currentTree, betweenErr: errors.New("fatal: bad object")}

	got := run(t, newFakeFiles(files), git, check.Options{})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofStale {
		t.Fatalf("state = %d/%q, want a stale proof", got.Code, got.Reason)
	}
	if strings.Contains(strings.Join(got.Lines, "\n"), "changed since the proof") {
		t.Errorf("lines = %v, want no note when git cannot name the paths", got.Lines)
	}
}

// TestASelfReviewDoesNotBlockWithoutReviewMode: with the mode off and no explicit
// flag, the review stays optional even when the stored verdict is a self-review.
func TestASelfReviewDoesNotBlockWithoutReviewMode(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[proofPath()] = []byte(proofFileByModel(currentTree, "provider/model#high"))
	files.files[reviewPath(currentTree)] = []byte(verdictFileByModel(t, currentTree, "provider/model"))

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120},
		files, codeChange(), &fakeShell{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a self-review without review mode blocked the close: %d (%s)", got.Code, got.Message)
	}
}

// TestReviewModeRefusesInvalidVerdicts: the project's switch makes every review
// refusal a block, not only an explicit --require-review invocation.
func TestReviewModeRefusesInvalidVerdicts(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	tests := []struct {
		name    string
		reason  string
		prepare func(*testing.T, *fakeFiles, *fakeGit)
	}{
		{name: "missing", reason: check.ReasonReviewMissing},
		{
			name:   "malformed",
			reason: check.ReasonReviewMissing,
			prepare: func(t *testing.T, files *fakeFiles, _ *fakeGit) {
				files.files[reviewPath(currentTree)] = []byte("basura")
			},
		},
		{
			name:   "wrong base",
			reason: check.ReasonReviewMissing,
			prepare: func(t *testing.T, files *fakeFiles, _ *fakeGit) {
				files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
				files.files[reviewPath(currentTree)] = []byte(verdictFileAtBase(t, currentTree, "HEAD"))
			},
		},
		{
			name:   "unattributed",
			reason: check.ReasonReviewUnattributed,
			prepare: func(t *testing.T, files *fakeFiles, _ *fakeGit) {
				files.files[proofPath()] = []byte(proofFileByModel(currentTree, "provider/builder"))
				files.files[reviewPath(currentTree)] = []byte(verdictFileByModel(t, currentTree, ""))
			},
		},
		{
			name:   "missing lens",
			reason: check.ReasonReviewLensMissing,
			prepare: func(t *testing.T, files *fakeFiles, _ *fakeGit) {
				sealed, err := domainreview.Seal(domainreview.Verdict{
					Reviewer: "reviewer",
					Lenses:   []string{domainreview.Risk},
				}, currentTree, "HEAD", reviewInstant)
				if err != nil {
					t.Fatalf("sealing the seeded verdict: %v", err)
				}
				files.files[reviewPath(currentTree)] = domainreview.Render(sealed)
			},
		},
		{
			name:   "stale coverage",
			reason: check.ReasonReviewCoverage,
			prepare: func(t *testing.T, files *fakeFiles, _ *fakeGit) {
				files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, nil, []domainreview.Pass{
					{Path: "internal/app/check/check.go", Blob: otherBlob, Lens: domainreview.Reliability},
				}))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := newFakeFiles(readyFiles())
			git := codeChange()
			if tc.prepare != nil {
				tc.prepare(t, files, git)
			}

			got := run(t, files, git, check.Options{ReviewMode: true})

			if got.Code != 2 {
				t.Fatalf("code = %d, want 2 (%s)", got.Code, got.Message)
			}
			if got.Reason != tc.reason {
				t.Fatalf("reason = %q, want %q (%s)", got.Reason, tc.reason, got.Message)
			}
		})
	}
}

// TestReviewModeAcceptsAValidIndependentVerdict: strict mode is a door, not a
// wall; a current verdict from another model with complete coverage stays ready.
func TestReviewModeAcceptsAValidIndependentVerdict(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[proofPath()] = []byte(proofFileByModel(currentTree, "provider/builder"))
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "reviewer",
		Model:    "provider/reviewer",
		Lenses:   []string{domainreview.Reliability},
		Passes: []domainreview.Pass{
			{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
		},
	}, currentTree, "HEAD", reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	files.files[reviewPath(currentTree)] = domainreview.Render(sealed)

	got := run(t, files, codeChange(), check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a valid independent verdict was refused: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestRequireReviewRefusesASelfReview: the proof and the verdict name the same
// model, so the tree is approving itself. The gate names the identity and the
// command that fixes it, because "find another reviewer" is not a next step.
func TestRequireReviewWarnsAboutASelfReview(t *testing.T) {
	cases := []struct{ name, proofModel, verdictModel string }{
		{
			name:         "the same model",
			proofModel:   "provider/model#variant",
			verdictModel: "provider/model#variant",
		},
		{
			// A self-review named differently is still the same judge: model ids are
			// lowercase in the wild, and case is not a second model.
			name:         "the same model in another case",
			proofModel:   "Provider/Model",
			verdictModel: "provider/model",
		},
		{
			// The variant is an effort of the same model, not another judge: a
			// reviewer at #high reading a tree built by the same model is exactly the
			// second reading this line has to name.
			name:         "the same model at another effort",
			proofModel:   "provider/model#high",
			verdictModel: "provider/model",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := newFakeFiles(readyFiles())
			files.files[proofPath()] = []byte(proofFileByModel(currentTree, tc.proofModel))
			files.files[reviewPath(currentTree)] = []byte(receiptedVerdict(t, tc.verdictModel))

			got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120, RequireReview: true},
				files, codeChange(), &fakeShell{})

			// 0380: odd/review.toml names the judge, and a project that names one
			// model has said so on purpose. The gate says what that evidence is worth
			// and lets the close through.
			if got.Code != int(gate.Ready) {
				t.Fatalf("a self-review blocked the close: %d %q (%s)", got.Code, got.Reason, got.Message)
			}
			lines := strings.ToLower(strings.Join(got.Lines, "\n"))
			for _, want := range []string{"warning:", "provider/model", "second reading"} {
				if !strings.Contains(lines, want) {
					t.Errorf("the report does not carry %q:\n%s", want, strings.Join(got.Lines, "\n"))
				}
			}
		})
	}
}

// receiptedVerdict is a verdict the coverage rule can read: one reliability lens
// judged by model, sealed the way the review verb seals it, receipts included.
func receiptedVerdict(t *testing.T, model string) string {
	t.Helper()

	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "reviewer",
		Lenses:   []string{domainreview.Reliability},
		Models:   map[string]string{domainreview.Reliability: model},
		Passes: []domainreview.Pass{
			{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
		},
	}, currentTree, "HEAD", reviewInstant)
	if err != nil {
		t.Fatalf("sealing the verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// TestRequireReviewRefusesAVerdictThatSaysNobodyJudged: the identity gate compares
// two declarations, and a silence is the cheapest way past it. A verdict that names
// no model while the proof names one is refused, and the refusal offers the two
// honest roads: name the model that judged, or record the human's waiver.
func TestRequireReviewRefusesAVerdictThatSaysNobodyJudged(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[proofPath()] = []byte(proofFileByModel(currentTree, "provider/builder"))
	files.files[reviewPath(currentTree)] = []byte(verdictFileByModel(t, currentTree, ""))

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120, RequireReview: true},
		files, codeChange(), &fakeShell{})

	if got.Reason != check.ReasonReviewUnattributed {
		t.Fatalf("Reason = %q, want %q (message: %s)", got.Reason, check.ReasonReviewUnattributed, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	// The tree, the lens, the model the proof carries and the two roads out: the
	// refusal has to name the file it is about, the way lensMissing does, or a
	// project with more than one tree cannot tell which review it read.
	for _, want := range []string{currentTree, "provider/builder", "odachi review --model", "waive-review"} {
		if !strings.Contains(strings.ToLower(lines), want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, lines)
		}
	}
}

// TestRequireReviewWarnsOnlyAboutTheLensesTheBuilderJudged: with a model per lens,
// the gate names the lenses that are self-reviewed and leaves the others alone.
func TestRequireReviewWarnsOnlyAboutTheLensesTheBuilderJudged(t *testing.T) {
	cases := []struct {
		name       string
		models     map[string]string
		wantSelf   []string
		wantReason string
	}{
		{
			name:     "the builder judged one lens",
			models:   map[string]string{"reliability": "provider/builder", "risk": "provider/other"},
			wantSelf: []string{"reliability"},
		},
		{
			name:   "the builder judged none",
			models: map[string]string{"reliability": "provider/other", "risk": "provider/builder"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := newFakeFiles(readyFiles())
			files.files[proofPath()] = []byte(proofFileByModel(currentTree, "provider/builder"))

			sealed, err := domainreview.Seal(domainreview.Verdict{
				Reviewer: "reviewer",
				Lenses:   []string{"reliability"},
				Models:   tc.models,
				Passes: []domainreview.Pass{
					{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
				},
			}, currentTree, "HEAD", reviewInstant)
			if err != nil {
				t.Fatalf("sealing the seeded verdict: %v", err)
			}
			files.files[reviewPath(currentTree)] = []byte(domainreview.Render(sealed))

			got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120, RequireReview: true},
				files, codeChange(), &fakeShell{})

			self := strings.Contains(strings.ToLower(got.Note), "second reading")
			if len(tc.wantSelf) > 0 {
				if !self {
					t.Fatalf("the report does not warn about the self-reviewed lens: %s", got.Note)
				}
				for _, lens := range tc.wantSelf {
					if !strings.Contains(got.Note, lens) {
						t.Errorf("the warning does not name the lens %q: %s", lens, got.Note)
					}
				}
				return
			}
			if self {
				t.Fatalf("the gate warned about a lens another model judged: %s", got.Note)
			}
		})
	}
}

// TestRequireReviewAcceptsAReviewByAnotherModelOrByNobody: a review by another
// model, and a proof that names none, are not a self-review. Both fixtures carry
// receipts, so the run reaches the ready path and the assertion about the warning
// means something: a verdict without coverage blocks earlier and leaves no note at
// all, which is how the first version of this test passed without testing anything.
func TestRequireReviewAcceptsAReviewByAnotherModelOrByNobody(t *testing.T) {
	cases := []struct {
		name    string
		proof   string
		verdict string
	}{
		{"another model", proofFileByModel(currentTree, "provider/builder"), receiptedVerdict(t, "provider/reviewer")},
		{"proof without a model", "# tree " + currentTree + "\n# command go test ./...\nok\n", receiptedVerdict(t, "provider/reviewer")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := newFakeFiles(readyFiles())
			files.files[proofPath()] = []byte(tc.proof)
			files.files[reviewPath(currentTree)] = []byte(tc.verdict)

			got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120, RequireReview: true},
				files, codeChange(), &fakeShell{})

			if got.Code != int(gate.Ready) {
				t.Fatalf("a review by another model blocked the close: %d %q (%s)", got.Code, got.Reason, got.Message)
			}
			if strings.Contains(strings.ToLower(got.Note), "second reading") {
				t.Fatalf("the gate warned about a review it cannot attribute to the builder: %s", got.Note)
			}
		})
	}
}

// filesWithVerdict is a ready project plus one stored verdict.
func filesWithVerdict(t *testing.T, tree string, findings []domainreview.Finding) *fakeFiles {
	t.Helper()
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(tree)] = []byte(verdictFile(t, tree, findings))
	return files
}

// TestReviewDoesNotInfluenceTheGateWithoutTheFlag is the opt-in rule: a beginner
// who has never heard of a review must not be blocked by one.
func TestReviewDoesNotInfluenceTheGateWithoutTheFlag(t *testing.T) {
	files := filesWithVerdict(t, currentTree, []domainreview.Finding{
		{Path: "a.go", Severity: domainreview.Blocker, Causal: true, Why: "pierde el turno"},
	})

	result := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0: without the flag a review never blocks (%s)", result.Code, result.Message)
	}
	if result.Reason != "ready" {
		t.Errorf("reason = %q, want the gate's own ready", result.Reason)
	}
}

// concurrentCheckDiff is content the path class cannot see: a goroutine and a
// mutex in an otherwise ordinary file.
const concurrentCheckDiff = "diff --git a/internal/app/check/check.go b/internal/app/check/check.go\n--- a/internal/app/check/check.go\n+++ b/internal/app/check/check.go\n@@ -1 +1,2 @@\n package check\n+go func() { sync.Mutex{} }()\n"

// TestRequireReviewAsksTheRaisedClass: a changed file whose added lines spawn
// concurrency asks the four lenses. A verdict that covers only the path class is
// missing the rest, and the gate names it.
func TestRequireReviewAsksTheRaisedClass(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, nil, []domainreview.Pass{
		{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
	}))

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		diff:    concurrentCheckDiff,
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if result.Reason != "review_lens_missing" {
		t.Errorf("reason = %q, want review_lens_missing", result.Reason)
	}
	if !strings.Contains(result.Message, "risk") {
		t.Errorf("message = %q, want the first raised lens named", result.Message)
	}
}

// TestRequireReviewNeedsTheContentRows: declaring the lens is not enough; the
// rows are per file. A verdict that claims the four lenses but answers only the
// path-class row of the concurrent file has not covered it.
func TestRequireReviewNeedsTheContentRows(t *testing.T) {
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Risk, domainreview.Readability, domainreview.Reliability, domainreview.Resilience},
		Findings: []domainreview.Finding{},
		Passes: []domainreview.Pass{
			{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
		},
	}, currentTree, "HEAD", reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}

	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = domainreview.Render(sealed)

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		diff:    concurrentCheckDiff,
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if result.Reason != "review_coverage" {
		t.Errorf("reason = %q, want review_coverage", result.Reason)
	}
	if !strings.Contains(result.Message, "risk") {
		t.Errorf("message = %q, want the missing raised lens named", result.Message)
	}
}

// TestRequireReviewBlocksWhenTheDiffCannotBeRead: the class cannot be measured
// without the diff, and a measurement nobody can make is not a pass.
func TestRequireReviewBlocksWhenTheDiffCannotBeRead(t *testing.T) {
	files := filesWithVerdict(t, currentTree, nil)

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		diffErr: errors.New("fatal: bad revision"),
	}, check.Options{RequireReview: true})

	if result.Code == 0 {
		t.Fatal("a diff failure must not read as an assessed class")
	}
	if !strings.Contains(result.Message, "could not read") {
		t.Errorf("message = %q, want the read failure named", result.Message)
	}
}

// TestCheckReadsTheWorktreeOnce: the fence, the lens class and the proof tree
// describe the same bytes. One read answers all three, however the gate ends.
func TestCheckReadsTheWorktreeOnce(t *testing.T) {
	files := filesWithVerdict(t, currentTree, nil)
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		diff:    "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n",
	}

	run(t, files, git, check.Options{RequireReview: true})

	if git.candidateCalls != 1 {
		t.Errorf("candidate reads = %d, want 1: check asks the worktree once", git.candidateCalls)
	}
}

// TestADismissedFindingDoesNotBlockTheGate: a dismissal was judged with
// evidence in its verdict. The gate records it and lets the tree through — the
// receipt still covers the row, the severity no longer blocks.
func TestADismissedFindingDoesNotBlockTheGate(t *testing.T) {
	dismissed := domainreview.Finding{
		Path: "internal/app/check/check.go", Line: 12, Severity: domainreview.Critical, Causal: true,
		Why: "pierde el turno", Lens: domainreview.Reliability, Blob: checkBlob,
		Status: domainreview.Dismissed, Reason: "la transaccion lo cubre, la cita lo prueba",
	}
	dismissed.Fingerprint = domainreview.Fingerprint(dismissed)

	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, []domainreview.Finding{dismissed}, nil))

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{RequireReview: true})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0: a dismissal never blocks (%s)", result.Code, result.Message)
	}
}

// TestCheckGateUsesOnlyTheCurrentTreesCheckDismissal: a stored verdict cannot
// dismiss its own deterministic row. Only a readable sidecar for this exact tree
// retires it; missing, foreign and broken sidecars leave the row blocking.
func TestCheckGateUsesOnlyTheCurrentTreesCheckDismissal(t *testing.T) {
	for _, tc := range []struct {
		name       string
		forged     bool
		sidecar    string
		malformed  bool
		unreadable bool
		wantReady  bool
	}{
		{name: "legacy forged dismissal", forged: true},
		{name: "wrong tree sidecar", forged: true, sidecar: otherTree},
		{name: "current tree sidecar", sidecar: currentTree, wantReady: true},
		{name: "malformed current sidecar", forged: true, sidecar: currentTree, malformed: true},
		{name: "unreadable current sidecar", forged: true, sidecar: currentTree, unreadable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := domainreview.Finding{
				Check: "lint", Severity: domainreview.Critical, Causal: true,
				Evidence: domainreview.EvidenceCited, Why: "the check lint exited 1\ncurrent lint output",
			}
			if tc.forged {
				row.Status = domainreview.Dismissed
				row.Reason = "reviewer-forged waiver"
				row.Fingerprint = domainreview.Fingerprint(row)
			}
			files := newFakeFiles(readyFiles())
			files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, []domainreview.Finding{row}, []domainreview.Pass{
				{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
			}))
			if tc.sidecar != "" {
				rel, err := domainreview.DismissedPath(tc.sidecar)
				if err != nil {
					t.Fatalf("DismissedPath: %v", err)
				}
				path := filepath.Join(store, filepath.FromSlash(rel))
				switch {
				case tc.malformed:
					files.files[path] = []byte("not json")
				case tc.unreadable:
					files.files[path] = domainreview.RenderDismissals(domainreview.Dismissals{Rows: []domainreview.Dismissal{{
						Fingerprint: domainreview.Fingerprint(row), Check: row.Check, Reason: "human current waiver",
					}}})
					files.denyRead = func(candidate string) error {
						if filepath.ToSlash(candidate) == filepath.ToSlash(path) {
							return errors.New("permission denied")
						}
						return nil
					}
				default:
					files.files[path] = domainreview.RenderDismissals(domainreview.Dismissals{Rows: []domainreview.Dismissal{{
						Fingerprint: domainreview.Fingerprint(row), Check: row.Check, Reason: "human current waiver",
					}}})
				}
			}

			got := run(t, files, &fakeGit{
				tree:    currentTree,
				changed: []string{"internal/app/check/check.go"},
				blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
			}, check.Options{RequireReview: true})
			if tc.wantReady {
				if got.Code != int(gate.Ready) {
					t.Fatalf("code = %d, want 0 with the current tree's sidecar (%s)", got.Code, got.Message)
				}
				return
			}
			if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewChanges {
				t.Fatalf("code = %d reason = %q, want review_changes_requested (%s)", got.Code, got.Reason, got.Message)
			}
			if !strings.Contains(got.Message, "check:lint") {
				t.Errorf("message = %q, want the check row named", got.Message)
			}
			if tc.malformed || tc.unreadable {
				if !strings.Contains(got.Message, "dismissal") {
					t.Errorf("message = %q, want the unreadable dismissal authority named", got.Message)
				}
			}
		})
	}
}

// TestCheckGateBlocksSyntheticUnexecutedCheckRows: approval is execution
// authority, not a severity setting. A declared WARNING or SUGGESTION that never
// ran is stored as a synthetic BLOCKER and stops the gate until the exact tree's
// human sidecar dismisses it.
func TestCheckGateBlocksSyntheticUnexecutedCheckRows(t *testing.T) {
	for _, declared := range []domainreview.Severity{domainreview.Warning, domainreview.Suggestion} {
		t.Run(string(declared), func(t *testing.T) {
			row := domainreview.Finding{
				Check: "lint", Severity: domainreview.Blocker, Causal: true,
				Evidence: domainreview.EvidenceCited,
				Why:      "the check lint did not run: this clone has not approved it; declared severity " + string(declared),
			}
			files := newFakeFiles(readyFiles())
			files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, []domainreview.Finding{row}, []domainreview.Pass{
				{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
			}))
			got := run(t, files, &fakeGit{
				tree:    currentTree,
				changed: []string{"internal/app/check/check.go"},
				blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
			}, check.Options{RequireReview: true})
			if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewChanges {
				t.Fatalf("code = %d reason = %q, want the synthetic BLOCKER for an unexecuted %s check to stop the gate (%s)", got.Code, got.Reason, declared, got.Message)
			}
		})
	}
}

// TestRequireReviewWithoutAVerdictBlocks: the flag is on, this tree has no
// verdict, so a human decision is missing: exit 2, and the continuation is the
// command that produces one.
func TestRequireReviewWithoutAVerdictBlocks(t *testing.T) {
	files := newFakeFiles(readyFiles())

	result := run(t, files, &fakeGit{tree: currentTree, changed: []string{"internal/app/check/check.go"}}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if want := "no review for this tree (review mode: --require-review)"; result.Message != want {
		t.Errorf("message = %q, want %q", result.Message, want)
	}
	if want := `odachi review --exec "<your reviewer command>"`; result.Next != want {
		t.Errorf("next = %q, want %q", result.Next, want)
	}
	if len(files.writes) != 0 {
		t.Fatalf("writes = %v, want none: the gate writes nothing", files.writes)
	}
}

// TestRequireReviewWithApprovedContinues continues only when the verdict can
// serve coverage: a current answer — a pass row whose blob is exactly what git
// measures now — for every lens the candidate's files ask for.
func TestRequireReviewWithApprovedContinues(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, nil, []domainreview.Pass{
		{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
	}))

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{RequireReview: true})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if result.Reason != "ready" {
		t.Errorf("reason = %q, want ready", result.Reason)
	}
}

// TestRequireReviewRefusesReceiptsForOtherBytes: a pass whose blob describes
// other bytes is the potency boundary — the file changed and the old answer is
// dead. The gate says so instead of reusing it.
func TestRequireReviewRefusesReceiptsForOtherBytes(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, nil, []domainreview.Pass{
		{Path: "internal/app/check/check.go", Blob: otherBlob, Lens: domainreview.Reliability},
	}))

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if result.Reason != "review_coverage" {
		t.Errorf("reason = %q, want review_coverage", result.Reason)
	}
	if !strings.Contains(result.Message, "internal/app/check/check.go") {
		t.Errorf("message = %q, want the file whose answer is dead", result.Message)
	}
	if want := `odachi review --exec "<your reviewer command>"`; result.Next != want {
		t.Errorf("next = %q, want %q", result.Next, want)
	}
	rel := filepath.ToSlash(reviewPath(currentTree))
	for _, want := range []string{"delete", rel} {
		if !slices.ContainsFunc(result.Lines, func(line string) bool { return strings.Contains(line, want) }) {
			t.Errorf("lines %v do not tell the human to delete %s", result.Lines, rel)
		}
	}
}

// TestRequireReviewNamesAnOldVerdictUncomputable: a verdict written before
// content receipts carries no coverage at all. The gate reports it as not
// computable — an approval the tool cannot prove is an approval it must not use.
func TestRequireReviewNamesAnOldVerdictUncomputable(t *testing.T) {
	files := filesWithVerdict(t, currentTree, nil)

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if result.Reason != "review_coverage" {
		t.Errorf("reason = %q, want review_coverage", result.Reason)
	}
	if !strings.Contains(result.Message, "before content receipts") {
		t.Errorf("message = %q, want the old-format diagnosis", result.Message)
	}
	if want := `odachi review --exec "<your reviewer command>"`; result.Next != want {
		t.Errorf("next = %q, want %q", result.Next, want)
	}
}

// TestCoverageNeverAsksAboutAbsentBytes: a path git cannot hash has no bytes in
// the worktree — the candidate deleted it, and there is nothing to answer about.
// The gate demands coverage of changed content, not of absence.
func TestCoverageNeverAsksAboutAbsentBytes(t *testing.T) {
	files := filesWithVerdict(t, currentTree, nil)

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
	}, check.Options{RequireReview: true})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0: no bytes, no coverage to ask for (%s)", result.Code, result.Message)
	}
}

// TestRequireReviewBlocksWhenTheBlobCannotBeMeasured: git failing for real is
// not a coverage answer — the measurement is load-bearing, so a failure blocks
// instead of pretending the rows are current.
func TestRequireReviewBlocksWhenTheBlobCannotBeMeasured(t *testing.T) {
	files := filesWithVerdict(t, currentTree, nil)

	result := run(t, files, &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
		blobErr: errors.New("fatal: bad object"),
	}, check.Options{RequireReview: true})

	if result.Code == 0 {
		t.Fatal("a git failure must not read as a current receipt")
	}
	if !strings.Contains(result.Message, "could not measure") {
		t.Errorf("message = %q, want the measurement failure", result.Message)
	}
}

// TestRequireReviewWithChangesRequestedNamesTheFirstFinding: exit 2, and the
// sentence names the finding that blocks, so the human knows what to fix.
func TestRequireReviewWithChangesRequestedNamesTheFirstFinding(t *testing.T) {
	files := filesWithVerdict(t, currentTree, []domainreview.Finding{
		{Path: "estilo.go", Severity: domainreview.Warning, Causal: true, Why: "nombres largos"},
		{Path: "internal/app/check/check.go", Line: 42, Severity: domainreview.Critical, Causal: true, Why: "un fallo de lectura se informa como listo"},
		{Path: "otro.go", Severity: domainreview.Blocker, Causal: true, Why: "cobra dos veces"},
	})

	result := run(t, files, &fakeGit{tree: currentTree, changed: []string{"internal/app/check/check.go"}}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"internal/app/check/check.go:42", "CRITICAL", "un fallo de lectura se informa como listo"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message %q does not name %q", result.Message, want)
		}
	}
	if strings.Contains(result.Message, "cobra dos veces") {
		t.Errorf("message %q names the second blocking finding, want the first", result.Message)
	}
	if !strings.Contains(result.Next, "odachi review") {
		t.Errorf("next = %q, want a command that shows the review", result.Next)
	}
}

// TestRequireReviewIsPerTree: a verdict belongs to one tree. A different tree is
// a different candidate, and approval does not travel.
func TestRequireReviewIsPerTree(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(otherTree)] = []byte(verdictFile(t, otherTree, nil))

	result := run(t, files, &fakeGit{tree: currentTree, changed: []string{"internal/app/check/check.go"}}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2: another tree's approval must not count", result.Code)
	}
	if want := "no review for this tree (review mode: --require-review)"; result.Message != want {
		t.Errorf("message = %q, want %q", result.Message, want)
	}
}

// TestRequireReviewReportsAMangledVerdict: the store is a plain file, so a human
// can break one. A verdict that cannot be read is not an approval.
func TestRequireReviewReportsAMangledVerdict(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte("basura")

	result := run(t, files, &fakeGit{tree: currentTree, changed: []string{"internal/app/check/check.go"}}, check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, currentTree) {
		t.Errorf("message = %q, want the tree named", result.Message)
	}
	if !strings.Contains(result.Message, "odachi review --attach") {
		t.Errorf("message = %q, want the command that rewrites it", result.Message)
	}
}

// TestRequireReviewComesAfterTheGatesTheAgentCanActOn: a missing proof is
// actionable, so it is reported before a missing review. Sending an agent to
// `odachi review` while the gate is failing for another reason is a dead end.
func TestRequireReviewComesAfterTheGatesTheAgentCanActOn(t *testing.T) {
	files := newFakeFiles(closedFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))

	result := run(t, files, &fakeGit{tree: currentTree}, check.Options{RequireReview: true})

	if result.Code != 1 {
		t.Fatalf("code = %d, want 1: the proof gate comes first", result.Code)
	}
	if result.Reason != "proof_missing" {
		t.Errorf("reason = %q, want proof_missing", result.Reason)
	}
}

// TestAnOpenFeatureOwesTheProofAtItsClose: the wiring, not the rule. An open
// feature's tree is ready without a proof - the plan and every step commit land
// cheap - and the tree that closes it owes one again. Without this test the rule
// could exist in the domain and never reach the gate.
func TestAnOpenFeatureOwesTheProofAtItsClose(t *testing.T) {
	open := readyFiles()
	delete(open, "proof/0007-turnos.txt")

	got := run(t, newFakeFiles(open), &fakeGit{tree: currentTree}, check.Options{})
	if got.Code != int(gate.Ready) {
		t.Fatalf("an open feature without a proof = %d (%s), want ready", got.Code, got.Message)
	}
	if !strings.Contains(got.Message, "owed when this feature closes") {
		t.Errorf("message = %q, want the close named", got.Message)
	}

	closed := closedFiles()
	delete(closed, "proof/0007-turnos.txt")

	got = run(t, newFakeFiles(closed), &fakeGit{tree: currentTree}, check.Options{})
	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofMissing {
		t.Fatalf("the closing tree without a proof = %d/%q, want proof_missing", got.Code, got.Reason)
	}
}

// TestADocumentsOnlyCloseOwesNoVerdict: the review twin of the proof's paperwork
// rule. A feature whose own diff -base to the tree that closes it- asks for no lens
// has nothing for a verdict to judge, so the gate that would demand one answers
// "none is due" the way the review itself does. Without it a measurement feature pays
// a forced four-lens review of a paragraph, or has to be waived before it starts.
func TestADocumentsOnlyCloseOwesNoVerdict(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	docs := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md", "docs/review-debt.md"},
		between: []string{"CHANGELOG.md", "docs/review-debt.md", "odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, false)},
	}

	got := run(t, newFakeFiles(files), docs, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a documents-only close asked for a verdict: %s (%s)", got.Message, got.Next)
	}
}

// TestACodeFeatureStillOwesTheVerdictAtItsClose: the rule reads the feature's own
// diff, so a close that only marks a step still owes the verdict when the feature
// wrote code. Measuring the closing tree alone would go blind here.
func TestACodeFeatureStillOwesTheVerdictAtItsClose(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	code := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, false)},
	}

	got := run(t, newFakeFiles(files), code, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("a code feature closed without a verdict: %d/%q", got.Code, got.Reason)
	}
	if want := "odachi review --base " + base; !strings.Contains(got.Next, want) {
		t.Errorf("the refusal does not carry %q: %q", want, got.Next)
	}
}

// TestACommittedCodeChangeAfterTheCloseOwesTheVerdict: the candidate is measured
// against HEAD, so a change that is already committed has disappeared from it - and a
// local check answered "ready" for a tree CI would block. The question is what arrived
// after the verdict that judged the close, which the store already names.
func TestACommittedCodeChangeAfterTheCloseOwesTheVerdict(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	const closeTree = "9e9a800f6d1578115dafb0b154ff34bfa4499bd8"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files[filepath.ToSlash(reviewPath(closeTree))] = verdictFileAtBase(t, closeTree, base)

	after := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
		betweenByFrom: map[string][]string{
			base:      {"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
			closeTree: {"internal/app/check/check.go"},
		},
	}

	got := run(t, newFakeFiles(files), after, check.Options{ReviewMode: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("a committed code change after the close = %d/%q, want the verdict refusal", got.Code, got.Reason)
	}
	if want := "odachi review --base " + base; !strings.Contains(got.Next, want) {
		t.Errorf("the refusal does not carry %q: %q", want, got.Next)
	}
}

// TestACommittedReleaseNoteAfterTheCloseStaysPaperwork: the same anchor must not reopen
// the gate for the note that follows every release. A document after the verdict that
// judged the close is the paperwork the exemption exists for.
func TestACommittedReleaseNoteAfterTheCloseStaysPaperwork(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	const closeTree = "9e9a800f6d1578115dafb0b154ff34bfa4499bd8"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files[filepath.ToSlash(reviewPath(closeTree))] = verdictFileAtBase(t, closeTree, base)

	note := &fakeGit{
		tree:    currentTree,
		changed: []string{"CHANGELOG.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
		betweenByFrom: map[string][]string{
			base:      {"internal/app/check/check.go", "CHANGELOG.md", "odd/tasks/0007-turnos.md"},
			closeTree: {"CHANGELOG.md"},
		},
	}

	got := run(t, newFakeFiles(files), note, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a release note after the close asked for a verdict: %s (%s)", got.Message, got.Next)
	}
}

// featureDiffGit keeps the worktree candidate documentation-only while returning
// the code path when review asks for the whole feature diff from its base.
type featureDiffGit struct {
	check.Git
	base string
}

func (g featureDiffGit) Candidate(root, base string) (string, []string, string, error) {
	if base != g.base {
		return g.Git.Candidate(root, base)
	}
	tree, _, diff, err := g.Git.Candidate(root, "HEAD")
	return tree, []string{"internal/app/check/check.go"}, diff, err
}

// TestInvalidVerdictForClosingTreeIsNotSkipped: an empty delta since the verdict
// does not make a non-passive feature paperwork. The closing tree's stored verdict
// still has to cover the feature diff, even when that verdict names this exact tree.
func TestInvalidVerdictForClosingTreeIsNotSkipped(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files[proofPath()] = proofFileByModel(currentTree, "provider/builder")
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "reviewer",
		Model:    "provider/reviewer",
		Lenses:   []string{domainreview.Risk},
	}, currentTree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the incomplete verdict: %v", err)
	}
	files[filepath.ToSlash(reviewPath(currentTree))] = string(domainreview.Render(sealed))

	git := featureDiffGit{
		Git: &fakeGit{
			tree:    currentTree,
			changed: []string{"odd/tasks/0007-turnos.md"},
			betweenByFrom: map[string][]string{
				base:        {"internal/app/check/check.go"},
				currentTree: {},
			},
		},
		base: base,
	}

	got := check.Run(check.Options{
		Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120, ReviewMode: true,
	}, newFakeFiles(files), git, &fakeShell{})

	if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewLensMissing {
		t.Fatalf("an incomplete verdict for the closing tree = %d/%q, want %d/%q (%s)",
			got.Code, got.Reason, gate.NeedsDecision, check.ReasonReviewLensMissing, got.Message)
	}
}

// TestAVerdictWithAnEarlierBaseCoversTheFeature is 0268: a verdict that judged a
// wider diff judged this feature's too. Two features closed on one branch and the
// review used the older base; the gate read it as "another diff" and sent the human
// to `odachi review --base`, a command the store answers with "this tree already
// has a verdict".
func TestAVerdictWithAnEarlierBaseCoversTheFeature(t *testing.T) {
	const featureBase = "3ba149ebc39c806fc9a0e832b3decd15eb82f1cc"
	const judgedFrom = "dac1e1bfaf2c6a3c39418ff689700a1fadef6adf"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(featureBase, true)
	files[filepath.ToSlash(reviewPath(currentTree))] = verdictFileWithRowsAtBase(t, currentTree, judgedFrom,
		[]domainreview.Pass{{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability}})

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
		ancestor: func(older, newer string) (bool, error) {
			return older == judgedFrom && newer == featureBase, nil
		},
	}

	got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a verdict with an earlier base was read as another diff: %s (%s)", got.Message, got.Next)
	}
	if note := strings.Join(got.Lines, "\n"); strings.Contains(note, "odachi review --base") {
		t.Errorf("the run still asks for a command the store refuses:\n%s", note)
	}
}

// TestAVerdictWithALaterBaseStillOwesTheVerdict is the other half: a base after
// the feature's start means the review never saw the beginning of the diff, and
// that is the one case the base field exists for.
func TestAVerdictWithALaterBaseStillOwesTheVerdict(t *testing.T) {
	const featureBase = "3ba149ebc39c806fc9a0e832b3decd15eb82f1cc"
	const judgedFrom = "9e9a800f6d1578115dafb0b154ff34bfa4499bd8" // after the feature started

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(featureBase, true)
	files[filepath.ToSlash(reviewPath(currentTree))] = verdictFileWithRowsAtBase(t, currentTree, judgedFrom,
		[]domainreview.Pass{{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability}})

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
		ancestor: func(older, newer string) (bool, error) {
			// The feature's base is the ancestor here, not the verdict's.
			return older == featureBase && newer == judgedFrom, nil
		},
	}

	got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true, RequireReview: true})

	if got.Code == int(gate.Ready) {
		t.Fatal("a verdict whose base starts after the feature was accepted")
	}
	if !strings.Contains(got.Message, featureBase) {
		t.Errorf("the refusal does not name the base the feature starts from: %q", got.Message)
	}
}

// TestADocumentsOnlyCloseAfterAWiderVerdictStaysPaperwork is 0268's second half:
// the verdict that judged the close started from an earlier base, so the store's
// search for "a verdict at this feature's base" missed it and the close asked for a
// review it already had.
func TestADocumentsOnlyCloseAfterAWiderVerdictStaysPaperwork(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	const judgedFrom = "dac1e1bfaf2c6a3c39418ff689700a1fadef6adf"
	const closeTree = "9e9a800f6d1578115dafb0b154ff34bfa4499bd8"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files[filepath.ToSlash(reviewPath(closeTree))] = verdictFileAtBase(t, closeTree, judgedFrom)

	note := &fakeGit{
		tree:    currentTree,
		changed: []string{"CHANGELOG.md"},
		filesAt: map[string]string{"HEAD:odd/tasks/0007-turnos.md": reviewableDoc(base, true)},
		betweenByFrom: map[string][]string{
			base:      {"internal/app/check/check.go", "CHANGELOG.md", "odd/tasks/0007-turnos.md"},
			closeTree: {"CHANGELOG.md"},
		},
		ancestor: func(older, newer string) (bool, error) {
			return older == judgedFrom && newer == base, nil
		},
	}

	got := run(t, newFakeFiles(files), note, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a release note after a wider verdict asked for a verdict: %s (%s)", got.Message, got.Next)
	}
	if note := reviewNote(got); strings.Contains(note, "odachi review --base") {
		t.Errorf("the run still asks for a command the store refuses:\n%s", note)
	}
}

// reviewNote is what a ready run said about the review it did not make. Strict
// review mode returns a refusal instead, so this helper is for optional-review and
// paperwork cases that stay ready.
func reviewNote(result check.Result) string {
	if result.Code != int(gate.Ready) {
		return ""
	}
	for _, line := range result.Lines {
		if strings.Contains(line, "odachi review") {
			return line
		}
	}
	return ""
}

// TestAModeOnCloseStillStopsForABlocker: the review does not authorise delivery, but
// what it FOUND does. With the project's switch alone, a causal BLOCKER in the tree's
// verdict stops the ship -that is the review saying no, not the review being absent-
// and only a refutation or the flag's absence changes it.
func TestAModeOnCloseStillStopsForABlocker(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	// The blocking verdict is about this tree and this base, with a current receipt.
	blocking, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
		Findings: []domainreview.Finding{{
			Path: "internal/app/check/check.go", Line: 1, Severity: domainreview.Blocker,
			Causal: true, Lens: domainreview.Reliability, Why: "pierde el turno", Blob: checkBlob,
		}},
	}, currentTree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the blocking verdict: %v", err)
	}
	files[filepath.ToSlash(reviewPath(currentTree))] = string(domainreview.Render(blocking))

	got := run(t, newFakeFiles(files), &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{ReviewMode: true})

	if got.Code == int(gate.Ready) {
		t.Fatalf("a causal blocker passed with the switch alone: %s", got.Message)
	}
	if got.Reason != check.ReasonReviewChanges {
		t.Errorf("reason = %q, want %q", got.Reason, check.ReasonReviewChanges)
	}

	// The refusal is a decision the human can make: it hands over the exact row —
	// by fingerprint — and the command that records the decision, so the way out
	// is not "edit something until the gate goes quiet".
	printed := strings.Join(append([]string{got.Message}, got.Lines...), "\n")
	row := domainreview.Fingerprint(blocking.Findings[0])
	for _, want := range []string{
		"the review asks for changes",
		"pierde el turno",
		"--row " + row,
		`--because "<why the tree ships with this row open>"`,
	} {
		if !strings.Contains(printed, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, printed)
		}
	}
}

// waivedRowDoc is reviewableDoc whose history carries one row waiver: the shape
// `odachi review waive --row` writes.
func waivedRowDoc(base, fingerprint string, done bool) string {
	doc := taskdoc.Parse(reviewableDoc(base, done))
	return doc.AppendHistory(`L2 · "waived the row ` + fingerprint + `: the tree ships with it open, by biggs at 2026-11-12T09:00:00Z"`).Render()
}

// blockingRow is the row the blocking close stands behind.
func blockingRow() domainreview.Finding {
	return domainreview.Finding{
		Path: "internal/app/check/check.go", Line: 1, Severity: domainreview.Blocker,
		Causal: true, Lens: domainreview.Reliability, Why: "pierde el turno", Blob: checkBlob,
	}
}

// secondBlockingRow is a different defect in the same verdict: another path, so
// another fingerprint.
func secondBlockingRow() domainreview.Finding {
	return domainreview.Finding{
		Path: "internal/app/check/fence.go", Line: 2, Severity: domainreview.Critical,
		Causal: true, Lens: domainreview.Reliability, Why: "el fence se lee tarde", Blob: checkBlob,
	}
}

// blockingClose is the close that a causal blocker refuses, with the document the
// caller asked for.
func blockingClose(t *testing.T, doc string, findings ...domainreview.Finding) check.Result {
	t.Helper()
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	if len(findings) == 0 {
		findings = []domainreview.Finding{blockingRow()}
	}
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = doc
	blocking, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
		Findings: findings,
	}, currentTree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the blocking verdict: %v", err)
	}
	files[filepath.ToSlash(reviewPath(currentTree))] = string(domainreview.Render(blocking))

	return run(t, newFakeFiles(files), &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{ReviewMode: true})
}

// TestAWaivedRowLetsTheCloseThroughAndSaysSo: the verdict still asked for changes
// and the document still records who answered it. A decision written down is not
// the same as a gate nobody asked.
func TestAWaivedRowLetsTheCloseThroughAndSaysSo(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	row := domainreview.Fingerprint(domainreview.Finding{
		Path: "internal/app/check/check.go", Line: 1, Severity: domainreview.Blocker,
		Causal: true, Lens: domainreview.Reliability, Why: "pierde el turno", Blob: checkBlob,
	})

	got := blockingClose(t, waivedRowDoc(base, row, true))
	if got.Code != int(gate.Ready) {
		t.Fatalf("a waived row did not let the close through: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
	printed := strings.Join(append([]string{got.Message}, got.Lines...), "\n")
	for _, want := range []string{"the review asked for changes", "waived row " + row} {
		if !strings.Contains(printed, want) {
			t.Errorf("the ready line does not carry %q:\n%s", want, printed)
		}
	}
}

// TestADocumentWaiverCannotRetireACheckRow: deterministic evidence has one human
// authority, the exact tree's dismissal sidecar. A task-document row waiver may
// answer reviewer findings, but it cannot retire a tool's incomplete measurement.
func TestADocumentWaiverCannotRetireACheckRow(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	row := domainreview.Finding{
		Check: "lint", Severity: domainreview.Blocker, Causal: true,
		Evidence: domainreview.EvidenceCited,
		Why:      "the check lint did not run: missing approval; status blocked; declared severity WARNING; measurement did not complete",
	}

	got := blockingClose(t, waivedRowDoc(base, domainreview.Fingerprint(row), true), row)
	if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewChanges {
		t.Fatalf("code = %d reason = %q, want the check row to remain blocking (%s)", got.Code, got.Reason, got.Message)
	}
	printed := strings.Join(append([]string{got.Message}, got.Lines...), "\n")
	for _, want := range []string{"check:lint", "odachi review --dismiss check:lint --because"} {
		if !strings.Contains(printed, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, printed)
		}
	}
	if strings.Contains(printed, "odachi review waive --row") {
		t.Errorf("the refusal offered a task-document waiver for a deterministic row:\n%s", printed)
	}
}

// TestAWaiverOfAnotherRowDoesNotOpenThisOne: the decision answers what the human
// read. A tree that brings another row asks again.
func TestAWaiverOfAnotherRowDoesNotOpenThisOne(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	got := blockingClose(t, waivedRowDoc(base, "3f2a1b4c5d6e7f80", true))
	if got.Code == int(gate.Ready) {
		t.Fatalf("a waiver of another row opened this one: %s", got.Message)
	}
	if got.Reason != check.ReasonReviewChanges {
		t.Errorf("reason = %q, want %q", got.Reason, check.ReasonReviewChanges)
	}
}

// TestAModeOnCloseDoesNotStopForAFollowUp: a row carried from an earlier verdict
// keeps its severity but loses its causality when the feature never introduced its
// path. The gate blocks on a row that is causal AND blocking, so a follow-up is
// visible in the verdict and is not a verdict of its own: the tree ships.
func TestAModeOnCloseDoesNotStopForAFollowUp(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	followUp, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
		Findings: []domainreview.Finding{{
			Path: "internal/app/check/check.go", Line: 1, Severity: domainreview.Blocker,
			Causal: false, Lens: domainreview.Reliability, Why: "pierde el turno", Blob: checkBlob,
		}},
	}, currentTree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the follow-up verdict: %v", err)
	}
	files[filepath.ToSlash(reviewPath(currentTree))] = string(domainreview.Render(followUp))

	got := run(t, newFakeFiles(files), &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}, check.Options{ReviewMode: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a follow-up stopped the close: code = %d reason = %q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestWaivingOneRowDoesNotAnswerTheOther: a verdict can stand behind two rows, and
// the decision answers the one the human read. The gate keeps refusing on the row
// nobody answered, and its line names it.
func TestWaivingOneRowDoesNotAnswerTheOther(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	waived := domainreview.Fingerprint(blockingRow())

	got := blockingClose(t, waivedRowDoc(base, waived, true), blockingRow(), secondBlockingRow())
	if got.Code != int(gate.NeedsDecision) {
		t.Fatalf("a waived row hid the other blocker: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
	if got.Reason != check.ReasonReviewChanges {
		t.Errorf("reason = %q, want %q", got.Reason, check.ReasonReviewChanges)
	}
	printed := strings.Join(append([]string{got.Message}, got.Lines...), "\n")
	for _, want := range []string{"el fence se lee tarde", "waived: " + waived} {
		if !strings.Contains(printed, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, printed)
		}
	}
}

// TestBothRowsAnsweredLetsTheCloseThrough: the human answered every row the review
// stands behind, and the ready line says how many.
func TestBothRowsAnsweredLetsTheCloseThrough(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	doc := waivedRowDoc(base, domainreview.Fingerprint(blockingRow()), true)
	doc = taskdoc.Parse(doc).AppendHistory(`L3 · "waived the row ` + domainreview.Fingerprint(secondBlockingRow()) + `: also this one, by biggs"`).Render()

	got := blockingClose(t, doc, blockingRow(), secondBlockingRow())
	if got.Code != int(gate.Ready) {
		t.Fatalf("two waived rows did not let the close through: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
	printed := strings.Join(append([]string{got.Message}, got.Lines...), "\n")
	if !strings.Contains(printed, "waived rows ") {
		t.Errorf("the ready line does not say how many rows were waived:\n%s", printed)
	}
}
