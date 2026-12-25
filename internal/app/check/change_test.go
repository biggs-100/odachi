package check_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/proof"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
	"github.com/biggs-100/odachi/internal/domain/undone"
)

// changeLine is the trailer the fixture writes: one line, no document.
const changeLine = "bring back the wait state on the pay button"

// changeProof is the proof a document-less change owes, named after its line.
const changeProof = "proof/change-bring-back-the-wait-state-on-the-pay-button.txt"

// changeUndo is the row the same close owes: the evidence lives beside the proof,
// and a close that does not take it again reads it back (0052).
const changeUndo = "proof/change-bring-back-the-wait-state-on-the-pay-button.undone.txt"

// claimedGit is a branch whose commits name a change, and the fork point it is
// measured from.
func claimedGit() *fakeGit {
	return &fakeGit{
		tree:      currentTree,
		changed:   []string{"cmd/odachi/main.go"},
		messages:  []string{"the wait state\n\nOdachi-Change: " + changeLine + "\n"},
		mergeBase: otherTree,
	}
}

// A change that names itself in a trailer is the feature: the gate judges it
// against that line, measures it from the merge-base, and owes it the proof a
// document owes - the line is the vision, so no brief is asked either.
func TestAClaimedChangeIsJudgedAgainstItsTrailer(t *testing.T) {
	seed := closedFiles()
	seed[changeProof] = proof.Render(proof.Proof{
		Tree:    currentTree,
		Command: "go test ./...",
		Covers:  []string{"R1"},
		Output:  "ok\n",
	})
	seed[changeUndo] = undone.Render(undone.Evidence{Tree: currentTree, Command: "go test ./...", Verdict: undone.Noticed, Output: "--- FAIL: TestX\n"})
	seed[changeUndo] = undone.Render(undone.Evidence{Tree: currentTree, Command: "go test ./...", Verdict: undone.Noticed, Output: "--- FAIL: TestX\n"})
	files := newFakeFiles(seed)

	got := run(t, files, claimedGit(), check.Options{ChangeBase: "origin/main"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d (%s): %s\n%s", got.Code, got.Reason, got.Message, strings.Join(got.Lines, "\n"))
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "change-bring-back-the-wait-state") {
		t.Fatalf("the ready tree does not name the change's own proof:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// The proof is named after the line, not after the last document: a change with
// no document has no document to borrow a name from.
func TestAClaimedChangeOwesItsOwnProof(t *testing.T) {
	files := newFakeFiles(closedFiles())

	got := run(t, files, claimedGit(), check.Options{ChangeBase: "origin/main"})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofMissing {
		t.Fatalf("Code = %d (%s): %s", got.Code, got.Reason, got.Message)
	}
}

// The review of a document-less change is measured from the same fork point the
// proof is: the verdict names the commit, not the ref the caller happened to type.
func TestAClaimedChangeOwesAVerdictAtItsMergeBase(t *testing.T) {
	seed := closedFiles()
	seed[changeProof] = proof.Render(proof.Proof{
		Tree:    currentTree,
		Command: "go test ./...",
		Covers:  []string{"R1"},
		Output:  "ok\n",
	})
	seed[changeUndo] = undone.Render(undone.Evidence{Tree: currentTree, Command: "go test ./...", Verdict: undone.Noticed, Output: "--- FAIL: TestX\n"})
	seed[changeUndo] = undone.Render(undone.Evidence{Tree: currentTree, Command: "go test ./...", Verdict: undone.Noticed, Output: "--- FAIL: TestX\n"})
	files := newFakeFiles(seed)

	got := run(t, files, claimedGit(), check.Options{
		ChangeBase:    "origin/main",
		ReviewMode:    true,
		RequireReview: true,
	})

	if got.Code == int(gate.Ready) {
		t.Fatalf("a tree with no verdict was ready:\n%s", strings.Join(got.Lines, "\n"))
	}
	if !strings.Contains(got.Next, otherTree) {
		t.Fatalf("the next line does not name the merge-base %s: %q", otherTree, got.Next)
	}
}

// A project with a closed document and no trailer keeps the answer it always had:
// the lane is a door, not a new default.
func TestAClosedDocumentWithoutATrailerKeepsTheAnswer(t *testing.T) {
	git := claimedGit()
	git.messages = []string{"a plain commit, no trailer\n"}

	got := run(t, newFakeFiles(closedFiles()), git, check.Options{ChangeBase: "origin/main"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d (%s): %s", got.Code, got.Reason, got.Message)
	}
}

// A change that names itself still lives on a branch: committing straight to the
// default branch is the one place a change is not a change. The repository says
// which branch that is; the gate no longer compares a name it was handed.
func TestATrailerOnTheDefaultBranchIsRefused(t *testing.T) {
	git := claimedGit()
	git.onDefault = true
	git.defaultBranch = "main"

	got := run(t, newFakeFiles(closedFiles()), git, check.Options{ChangeBase: "origin/main"})

	if got.Code == int(gate.Ready) {
		t.Fatalf("a trailer on the default branch was ready")
	}
	if !strings.Contains(got.Message, "branch") || !strings.Contains(got.Message, "main") {
		t.Fatalf("the refusal does not name the branch: %q", got.Message)
	}
}

// A repository that cannot say which branch is the default blocks instead of
// judging the trailer: a check that runs only when git answers is a silent
// degradation, and this lane has no second opinion (0174).
func TestATrailerBlocksWhenTheDefaultBranchCannotBeAsked(t *testing.T) {
	git := claimedGit()
	git.onDefaultErr = errors.New("cannot read the refs")

	got := run(t, newFakeFiles(closedFiles()), git, check.Options{ChangeBase: "origin/main"})

	if got.Code == int(gate.Ready) {
		t.Fatalf("a trailer was judged while the default branch was unknown")
	}
	if !strings.Contains(got.Message, "cannot read the refs") {
		t.Fatalf("the refusal does not carry git's reason: %q", got.Message)
	}
}

func TestANamedFeatureIsNotReplacedByATrailer(t *testing.T) {
	// The lane's own proof is deliberately absent: if a trailer overrode an
	// explicit --feature, this run would block for a proof the human did not ask
	// about.
	got := run(t, newFakeFiles(closedFiles()), claimedGit(), check.Options{
		ChangeBase: "origin/main",
		Feature:    7,
	})

	if got.Code != int(gate.Ready) {
		t.Fatalf("an explicit --feature was replaced by a trailer: %s", got.Message)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "proof/0007-turnos.txt") {
		t.Fatalf("the run does not name the document it was told to judge:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// TestAnExplicitBaseSelectsTheDocumentReviewSelects: review and check have to
// judge one tree against one vision. A run that names the older feature's base
// asks that document, whole or abbreviated; an explicit --feature still wins,
// and a base no document records keeps the newest document.
func TestAnExplicitBaseSelectsTheDocumentReviewSelects(t *testing.T) {
	const (
		olderBase = "4c731875f8d24af429d3d0fc7991d42b234a995d"
		newerBase = "9b1e6c2a7f4d8e0b3c5a7d9e1f2b4c6d8e0f1a3b"
		question  = "¿se puede cancelar?"
	)
	seed := readyFiles()
	seed["odd/tasks/0007-turnos.md"] = taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         olderBase,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "reservar un turno", Requirement: "R1"}},
		History:      []string{`L1 · PREGUNTA P1 · "` + question + `"`},
	}.Render()
	seed["odd/tasks/0008-otro.md"] = taskdoc.TaskDoc{
		Title:        "otro",
		Base:         newerBase,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "otra cosa"}},
		DoneWhen:     []string{"otra cosa pasa"},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "otra cosa", Requirement: "R1"}},
		History:      []string{`L1 · "otra cosa"`},
	}.Render()

	cases := []struct {
		name         string
		opts         check.Options
		wantQuestion bool
	}{
		{name: "the exact older base asks its document", opts: check.Options{Base: olderBase}, wantQuestion: true},
		{name: "an abbreviated older base asks its document", opts: check.Options{Base: olderBase[:7]}, wantQuestion: true},
		{name: "an explicit feature still wins", opts: check.Options{Base: olderBase, Feature: 8}},
		{name: "an unknown base keeps the newest", opts: check.Options{Base: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"}},
		{name: "the default base keeps the newest", opts: check.Options{Base: "HEAD"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := run(t, newFakeFiles(seed), &fakeGit{tree: currentTree}, tc.opts)
			said := strings.Join(got.Lines, "\n")
			if tc.wantQuestion {
				if got.Code != int(gate.NeedsDecision) || got.Reason != gate.ReasonOpenQuestion {
					t.Fatalf("code = %d (%s), want the older document and its question: %s", got.Code, got.Reason, said)
				}
				if !strings.Contains(said, question) {
					t.Errorf("the run does not carry the older document's question:\n%s", said)
				}
				return
			}
			if got.Code != int(gate.Ready) {
				t.Fatalf("code = %d (%s): %s\n%s", got.Code, got.Reason, got.Message, said)
			}
			if strings.Contains(said, question) {
				t.Errorf("the run carried the older document's question:\n%s", said)
			}
		})
	}
}

// commitMessage is the file git hands the commit-msg hook: the message, before
// it is a commit.
const commitMessage = ".git/COMMIT_EDITMSG"

// withMessage seeds a project with the message git hands the commit-msg hook.
func withMessage(seed map[string]string, message string) *fakeFiles {
	seed[commitMessage] = message
	return newFakeFiles(seed)
}

// messageGit is a branch that is not the default one: the lane lives on a branch.
func messageGit() *fakeGit {
	return &fakeGit{
		tree:          currentTree,
		changed:       []string{"cmd/odachi/main.go"},
		mergeBase:     otherTree,
		defaultBranch: "main",
	}
}

// The hook that sees the message judges the change before the commit exists and
// defers its proof: no commit carries the tree yet, so the proof is owed by the
// one that will.
func TestAMessageThatNamesAChangeDefersItsProof(t *testing.T) {
	files := withMessage(closedFiles(), "the wait state\n\nOdachi-Change: "+changeLine+"\n")

	got := run(t, files, messageGit(), check.Options{ChangeBase: "origin/main", Message: commitMessage})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d (%s): %s\n%s", got.Code, got.Reason, got.Message, strings.Join(got.Lines, "\n"))
	}
	if !strings.Contains(got.Message, "proof is owed") {
		t.Errorf("Message = %q, want the proof named as owed after the commit", got.Message)
	}
}

// TestAModeOnClosingMessageBlocksMissingReview: the commit-msg hook evaluates the
// review before the commit exists; deferring the proof does not defer the verdict.
// The branch names the feature (feat/NNNN-slug), so the closing commit owes that
// feature's verdict at its base.
func TestAModeOnClosingMessageBlocksMissingReview(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"
	files := withMessage(readyFiles(), "close the feature\n")
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
		branch:  "feat/0007-turnos",
	}

	got := run(t, files, git, check.Options{ReviewMode: true, Message: commitMessage})

	if got.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", got.Code, got.Message)
	}
	if got.Reason != check.ReasonReviewMissing {
		t.Fatalf("reason = %q, want %q (%s)", got.Reason, check.ReasonReviewMissing, got.Message)
	}
	if !strings.Contains(got.Next, "odachi review --base "+base) {
		t.Errorf("next = %q, want the feature review at %q", got.Next, base)
	}
}

// TestAPolicyBranchDoesNotInheritTheClosedFeatureVerdict: a branch that names no
// feature -a policy, release or docs branch off main- is not a step of the last
// closed feature. Before 0553 the message lane attributed the commit to the
// newest (closed) task document and demanded its whole-diff verdict at that
// feature's base, so a policy change could not be committed without inventing an
// open task document. The staged candidate is now judged on its own diff: a
// policy change that asks for a lens owes a per-tree review, not the previous
// feature's.
func TestAPolicyBranchDoesNotInheritTheClosedFeatureVerdict(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files["odd/fence.toml"] = "[[rule]]\nnot = \"legacy\"\npaths = [\"legacy/**\"]\ndeps = []\n"
	files[commitMessage] = "chore(policy): let a lens grow\n\nRisk: none - policy only.\n"

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/fence.toml", "brief.md"},
		diff:    "diff --git a/odd/fence.toml b/odd/fence.toml\n--- a/odd/fence.toml\n+++ b/odd/fence.toml\n@@ -1 +1,2 @@\n+[[rule]]\n+not = \"legacy\"\n",
		branch:  "policy/let-a-lens-grow",
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
	}

	got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true, Message: commitMessage})

	if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("policy branch = %d/%q, want the missing review of its own tree: %s", got.Code, got.Reason, got.Message)
	}
	if strings.Contains(got.Message, "the feature is closed") {
		t.Errorf("the policy branch inherited the closed feature's verdict: %s", got.Message)
	}
	if strings.Contains(got.Next, "--base ") {
		t.Errorf("next = %q, want no --base of the previous feature", got.Next)
	}
	if want := `odachi review --exec "<your reviewer command>"`; got.Next != want {
		t.Errorf("next = %q, want %q", got.Next, want)
	}
}

// TestAPolicyBranchWithABriefOnlyChangeNeedsNoReview: a policy branch that only
// writes documents -the brief alone- asks for no lens on its own diff, so the
// hook lets it through even though the last feature's diff is code.
func TestAPolicyBranchWithABriefOnlyChangeNeedsNoReview(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files[commitMessage] = "docs(policy): record a decision in the brief\n\nRisk: none - brief only.\n"

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"brief.md"},
		branch:  "policy/let-a-lens-grow",
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
	}

	got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true, Message: commitMessage})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a brief-only policy branch = %d/%q, want ready: %s", got.Code, got.Reason, got.Message)
	}
}

// TestAMessageLaneBranchThatNamesNoFeatureJudgesItsOwnCode: the gate must not go
// blind for a branch that names no feature: code in its staged diff still owes
// a review of this tree, just not at the previous feature's base.
func TestAMessageLaneBranchThatNamesNoFeatureJudgesItsOwnCode(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files[commitMessage] = "fix: handle the empty list\n\nRisk: none - the fixture declares no named risk\n"

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
		branch:  "fix/handle-the-empty-list",
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
	}

	got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true, Message: commitMessage})

	if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("staged code on a fix branch = %d/%q, want a review of this tree: %s", got.Code, got.Reason, got.Message)
	}
	if strings.Contains(got.Next, "--base ") {
		t.Errorf("next = %q, want no --base of the previous feature", got.Next)
	}
}

// TestAnUnnamedBranchIsJudgedOnItsOwnWithAnOpenOrWaivedNewestDocument: the
// standalone rule must run before the open-feature and waived early returns. An
// open newest document (the normal state between start and close of another
// feature) or a closed waived one must not lend its state to a commit on a
// branch that names no feature: non-document files still owe a per-tree review.
func TestAnUnnamedBranchIsJudgedOnItsOwnWithAnOpenOrWaivedNewestDocument(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	cases := []struct {
		name string
		doc  string
	}{
		{name: "open newest document", doc: reviewableDoc(base, false)},
		{name: "closed waived newest document", doc: reviewableDocWith(base, true, true)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := readyFiles()
			files["odd/tasks/0007-turnos.md"] = tc.doc
			files[commitMessage] = "fix: handle the empty list\n\nRisk: none - the fixture declares no named risk\n"

			git := &fakeGit{
				tree:    currentTree,
				changed: []string{"internal/app/check/check.go"},
				blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
				branch:  "policy/let-a-lens-grow",
				between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
			}

			got := run(t, newFakeFiles(files), git, check.Options{ReviewMode: true, Message: commitMessage})

			if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewMissing {
				t.Fatalf("unnamed branch = %d/%q, want a review of this tree: %s", got.Code, got.Reason, got.Message)
			}
			if strings.Contains(got.Next, "--base ") {
				t.Errorf("next = %q, want no --base of the previous feature", got.Next)
			}
		})
	}
}

// TestReviewModeOffLeavesAnUnnamedBranchAlone: the standalone rule of 0553 runs
// only when the review is asked for. With review mode off (ReviewMode false and
// no --require-review) a message-lane commit on a branch that names no feature
// is ready even when the store holds a changes-requested verdict for the tree:
// the gate must not evaluate a review nobody asked for.
func TestReviewModeOffLeavesAnUnnamedBranchAlone(t *testing.T) {
	const base = "c1398cef52c22969cba04a1cbfbf206c1068de2c"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(base, true)
	files[commitMessage] = "chore(policy): let a lens grow\n\nRisk: none - policy only.\n"
	files[reviewPath(currentTree)] = attachedVerdict(domainreview.ChangesRequested, nil)

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/fence.toml"},
		diff:    "diff --git a/odd/fence.toml b/odd/fence.toml\n--- a/odd/fence.toml\n+++ b/odd/fence.toml\n@@ -1 +1,2 @@\n+[[rule]]\n+not = \"legacy\"\n",
		branch:  "policy/let-a-lens-grow",
		between: []string{"internal/app/check/check.go", "odd/tasks/0007-turnos.md"},
	}

	got := run(t, newFakeFiles(files), git, check.Options{Message: commitMessage})

	if got.Code != int(gate.Ready) {
		t.Fatalf("review mode off = %d/%q, want ready: %s", got.Code, got.Reason, got.Message)
	}
}

// TestAModeOnClosingMessageBlocksMissingVerification: a risk declared by the
// current message asks for independent verification even before git has a commit.
func TestAModeOnClosingMessageBlocksMissingVerification(t *testing.T) {
	absolute, err := filepath.Abs(filepath.Join(dir, commitMessage))
	if err != nil {
		t.Fatalf("resolve the absolute message path: %v", err)
	}
	for _, tc := range []struct{ name, path string }{
		{name: "relative", path: commitMessage},
		{name: "absolute", path: absolute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files, git := closedRiskFixture()
			git.messages = nil
			messagePath := tc.path
			if !filepath.IsAbs(messagePath) {
				messagePath = filepath.Join(dir, messagePath)
			}
			files.files[messagePath] = []byte("close the feature\n\nRisk: contract\n")

			got := run(t, files, git, check.Options{ReviewMode: true, Message: tc.path})

			if got.Code != 1 {
				t.Fatalf("code = %d, want 1 (%s)", got.Code, got.Message)
			}
			if got.Reason != gate.ReasonVerifyMissing {
				t.Fatalf("reason = %q, want %q (%s)", got.Reason, gate.ReasonVerifyMissing, got.Message)
			}
			if !strings.Contains(got.Message, "contract") {
				t.Errorf("the refusal does not name the current message's risk: %s", got.Message)
			}
		})
	}
}

// TestAModeOnUnreadableMessageBlocksEvenWithValidHistory: readable history still
// contributes its declared risk, but it cannot replace the current message's
// unreadable risk evidence or erase the read error.
func TestAModeOnUnreadableMessageBlocksEvenWithValidHistory(t *testing.T) {
	files, git := closedRiskFixture()
	git.messages = []string{"historical close\n\nRisk: none - the historical range declares no named risk\n"}

	got := run(t, files, git, check.Options{ReviewMode: true, Message: commitMessage})

	if got.Code != 1 || got.Reason != gate.ReasonRiskDeclaration {
		t.Fatalf("an unreadable message = %d/%q, want the risk-declaration refusal", got.Code, got.Reason)
	}
}

// A message with no trailer keeps the answer the pre-commit hook always gave:
// the newest document is the feature and its proof is the one that counts.
func TestAMessageWithNoTrailerKeepsTheAnswer(t *testing.T) {
	files := withMessage(closedFiles(), "a plain commit, no trailer\n")

	got := run(t, files, messageGit(), check.Options{ChangeBase: "origin/main", Message: commitMessage})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d (%s): %s", got.Code, got.Reason, got.Message)
	}
}

// The lane lives on a branch, and the message is where that is decided before the
// commit exists.
func TestAMessageOnTheDefaultBranchIsRefused(t *testing.T) {
	files := withMessage(closedFiles(), "the wait state\n\nOdachi-Change: "+changeLine+"\n")
	git := messageGit()
	git.onDefault = true

	got := run(t, files, git, check.Options{ChangeBase: "origin/main", Message: commitMessage})

	if got.Code == int(gate.Ready) {
		t.Fatalf("a trailer on the default branch was ready")
	}
	if !strings.Contains(got.Message, "branch") || !strings.Contains(got.Message, "main") {
		t.Fatalf("the refusal does not name the branch: %q", got.Message)
	}
}

// The message is read by the same parser as the commits, so its refusals are the
// same refusals.
func TestAMessageRefusalIsNamed(t *testing.T) {
	cases := []struct {
		name    string
		message string
		want    string
	}{
		{name: "empty line", message: "x\n\nOdachi-Change:   \n", want: "Odachi-Change"},
		{
			name:    "two lines",
			message: "x\n\nOdachi-Change: one line\nOdachi-Change: another line\n",
			want:    "different",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := withMessage(closedFiles(), tc.message)

			got := run(t, files, messageGit(), check.Options{ChangeBase: "origin/main", Message: commitMessage})

			if got.Code == int(gate.Ready) {
				t.Fatalf("a refused message was ready")
			}
			if !strings.Contains(got.Message, tc.want) {
				t.Errorf("Message = %q, want it to name %q", got.Message, tc.want)
			}
		})
	}
}

// A message lane never runs the suite: the proof is the tree's business once the
// commit exists. Asking for both is a mistake that would run twice for nothing.
func TestMessageAndRunDoNotGoTogether(t *testing.T) {
	files := withMessage(closedFiles(), "x\n\nOdachi-Change: "+changeLine+"\n")

	got := run(t, files, messageGit(), check.Options{
		ChangeBase: "origin/main",
		Message:    commitMessage,
		Run:        "go test ./...",
	})

	if got.Code == int(gate.Ready) {
		t.Fatalf("--message and --run together were ready")
	}
	if !strings.Contains(got.Message, "--message") || !strings.Contains(got.Message, "--run") {
		t.Errorf("Message = %q, want both flags named", got.Message)
	}
}

// A trailer whose fork point cannot be found is refused by name: a change that
// cannot say where it started cannot be reviewed against anything.
func TestATrailerWithNoMergeBaseIsRefused(t *testing.T) {
	git := claimedGit()
	git.mergeBaseErr = errors.New("no merge base")

	got := run(t, newFakeFiles(closedFiles()), git, check.Options{ChangeBase: "origin/main"})

	if got.Code == int(gate.Ready) {
		t.Fatalf("a trailer with no merge-base was ready")
	}
	if !strings.Contains(got.Message, "origin/main") {
		t.Fatalf("the refusal does not name the base it could not resolve: %q", got.Message)
	}
}

// hookFeaturePair is the pair the hook parity tests seed: 0007 carries an open
// question, 0008 is the newest and asks none. The two lanes judge one staged
// candidate, so they have to read the same one of these two documents.
const (
	hookOlderBase = "4c731875f8d24af429d3d0fc7991d42b234a995d"
	hookNewerBase = "9b1e6c2a7f4d8e0b3c5a7d9e1f2b4c6d8e0f1a3b"
	hookQuestion  = "¿se puede cancelar?"
)

func hookFeaturePair() map[string]string {
	seed := readyFiles()
	seed["odd/tasks/0007-turnos.md"] = taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         hookOlderBase,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "reservar un turno", Requirement: "R1"}},
		History:      []string{`L1 · PREGUNTA P1 · "` + hookQuestion + `"`},
	}.Render()
	seed["odd/tasks/0008-otro.md"] = taskdoc.TaskDoc{
		Title:        "otro",
		Base:         hookNewerBase,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "otra cosa"}},
		DoneWhen:     []string{"otra cosa pasa"},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "otra cosa", Requirement: "R1"}},
		History:      []string{`L1 · "otra cosa"`},
	}.Render()
	return seed
}

// TestAMessageWithTheFeatureSelectsTheOlderDocument: the commit-msg hook names
// the branch's feature as --feature, so the message lane judges the document
// interactive check selects instead of unconditionally the newest. A message
// that names no feature keeps the newest document.
func TestAMessageWithTheFeatureSelectsTheOlderDocument(t *testing.T) {
	cases := []struct {
		name         string
		feature      int
		wantQuestion bool
	}{
		{name: "the branch feature asks the older document", feature: 7, wantQuestion: true},
		{name: "no feature keeps the newest document"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := withMessage(hookFeaturePair(), "a plain commit, no trailer\n")

			got := run(t, files, messageGit(), check.Options{Feature: tc.feature, Message: commitMessage})

			said := strings.Join(got.Lines, "\n")
			if tc.wantQuestion {
				if got.Code != int(gate.NeedsDecision) || got.Reason != gate.ReasonOpenQuestion {
					t.Fatalf("code = %d (%s), want the older document and its question: %s", got.Code, got.Reason, said)
				}
				if !strings.Contains(said, hookQuestion) {
					t.Errorf("the message lane does not carry the older document's question:\n%s", said)
				}
				return
			}
			if got.Code != int(gate.Ready) {
				t.Fatalf("code = %d (%s): %s\n%s", got.Code, got.Reason, got.Message, said)
			}
			if strings.Contains(said, hookQuestion) {
				t.Errorf("the message lane carried the older document's question:\n%s", said)
			}
		})
	}
}

// TestAMessageLaneReadsTheFeatureItsBranchNames: the hook passes --feature from
// the branch, so a plain `check --message` has to reach the same document from
// the same branch. Without that read the hook judged 0007 and the interactive
// run judged 0008 for one staged candidate -one commit, two questions.
func TestAMessageLaneReadsTheFeatureItsBranchNames(t *testing.T) {
	cases := []struct {
		name         string
		branch       string
		branchErr    error
		wantQuestion bool
	}{
		{name: "a feat branch whose document exists selects it", branch: "feat/0007-turnos", wantQuestion: true},
		{name: "the default branch keeps the newest document", branch: "main"},
		{name: "a release branch keeps the newest document", branch: "release/2026-11"},
		{name: "a feat branch with no document keeps the newest", branch: "feat/0009-otra"},
		{name: "a number that is not four digits names no feature", branch: "feat/007-turnos"},
		{name: "a branch with no slug names no feature", branch: "feat/0007"},
		{name: "a detached HEAD keeps the newest document"},
		{name: "a branch git cannot name keeps the newest", branchErr: errors.New("git could not read the branch")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := withMessage(hookFeaturePair(), "a plain commit, no trailer\n")
			git := messageGit()
			git.branch, git.branchErr = tc.branch, tc.branchErr

			got := run(t, files, git, check.Options{Message: commitMessage})

			said := strings.Join(got.Lines, "\n")
			if tc.wantQuestion {
				if got.Code != int(gate.NeedsDecision) || got.Reason != gate.ReasonOpenQuestion {
					t.Fatalf("code = %d (%s), want the branch's document and its question: %s", got.Code, got.Reason, said)
				}
				if !strings.Contains(said, hookQuestion) {
					t.Errorf("the message lane does not carry the branch document's question:\n%s", said)
				}
				return
			}
			if got.Code != int(gate.Ready) {
				t.Fatalf("code = %d (%s): %s\n%s", got.Code, got.Reason, got.Message, said)
			}
			if strings.Contains(said, hookQuestion) {
				t.Errorf("the message lane carried a question the branch does not name:\n%s", said)
			}
		})
	}
}

// TestABranchFeatureIsNotReplacedByATrailer: a feat/NNNN branch names the same
// feature the hook passes as --feature, so the plain message lane has to keep
// that document too. A closed document no longer lets a trailer take its place
// when the branch already proved it: otherwise one staged candidate is judged
// against two different features, and the trailer owes a proof nobody asked for.
func TestABranchFeatureIsNotReplacedByATrailer(t *testing.T) {
	// A closed document that still carries an open question: ready in every
	// other way, so only the document the lane selects decides the verdict.
	closedWithQuestion := taskdoc.TaskDoc{
		Title:        "turnos",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"}},
		History:      []string{`L1 · "reservar turnos"`, `L2 · PREGUNTA P1 · "` + hookQuestion + `"`},
	}.Render()

	cases := []struct {
		name string
		opts check.Options
	}{
		{name: "the plain message lane keeps the branch document", opts: check.Options{ChangeBase: "origin/main", Message: commitMessage}},
		{name: "the hook lane keeps the branch document", opts: check.Options{ChangeBase: "origin/main", Message: commitMessage, Feature: 7}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed := closedFiles()
			seed["odd/tasks/0007-turnos.md"] = closedWithQuestion
			files := withMessage(seed, "close the feature\n\nOdachi-Change: "+changeLine+"\n")
			git := messageGit()
			git.branch = "feat/0007-turnos"

			got := run(t, files, git, tc.opts)

			said := strings.Join(got.Lines, "\n")
			if got.Code != int(gate.NeedsDecision) || got.Reason != gate.ReasonOpenQuestion {
				t.Fatalf("code = %d (%s), want the branch document and its question: %s", got.Code, got.Reason, said)
			}
			if !strings.Contains(said, hookQuestion) {
				t.Errorf("the trailer replaced the branch document:\n%s", said)
			}
		})
	}
}
