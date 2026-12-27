package verify_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/verify"
	"github.com/biggs-100/odachi/internal/domain/scope"
	verifydomain "github.com/biggs-100/odachi/internal/domain/verify"
)

// storedRecordPath is where a record for the fixture tree lives in the fake
// store: the file every refusal below must leave unwritten.
func storedRecordPath() string {
	return filepath.Join(store, "verifications", tree+".json")
}

// TestTheVerifierRunsInsideItsFrozenCandidate: the command runs in the frozen
// snapshot, not in the live worktree, the prompt describes that working
// directory as the frozen candidate without printing its absolute path and
// forbids the worktree, and the rule that confines the verifier is written
// beside the candidate where the client discovers it - the same freeze
// `review` gives its reviewers.
func TestTheVerifierRunsInsideItsFrozenCandidate(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}
	shell := &fakeShell{stdout: answer("")}

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", result.Code, verify.CodeOK, result.Message)
	}
	if shell.dir != git.frozenCandidate() {
		t.Errorf("the verifier ran in %q, want the frozen candidate %q", shell.dir, git.frozenCandidate())
	}
	if strings.Contains(shell.input, git.frozenCandidate()) {
		t.Errorf("the prompt carries the absolute frozen path %q:\n%s", git.frozenCandidate(), shell.input)
	}
	for _, want := range []string{"## The frozen candidate", "working directory", "relative path", "Do not read the live worktree"} {
		if !strings.Contains(shell.input, want) {
			t.Errorf("the prompt does not name %q:\n%s", want, shell.input)
		}
	}
	if strings.Contains(shell.input, "Read the worktree") {
		t.Errorf("the prompt still sends the verifier to the live worktree:\n%s", shell.input)
	}
	rule, ok := files.files[filepath.Join(git.frozenRun(), scope.FileName)]
	if !ok {
		t.Fatalf("the run has no %s beside the candidate, so nothing confines the verifier; it wrote %v", scope.FileName, files.files)
	}
	if !bytes.Contains([]byte(rule), []byte("external_directory")) {
		t.Errorf("the rule beside the candidate does not deny an external directory:\n%s", rule)
	}
	if got := git.archived; len(got) != 1 || got[0] != tree {
		t.Errorf("archived = %v, want the record's tree %q", got, tree)
	}
	if got := git.discarded; len(got) != 1 || got[0] != git.frozenRun() {
		t.Errorf("discarded = %v, want the whole run %q so the rule goes with it", got, git.frozenRun())
	}
}

// TestTheVerifierPromptNamesTheCandidatesMissingDependencies: the frozen
// candidate carries no installed dependencies, and the prompt says so the way
// the review prompt has since 0492 — adapted to the verifier's voice, where a
// probe that needs a compiler or package manager is unverified, never a
// guess measured on the live tree (0498).
func TestTheVerifierPromptNamesTheCandidatesMissingDependencies(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}
	shell := &fakeShell{stdout: answer("")}

	result := verify.Run(options(), files, git, shell)
	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", result.Code, verify.CodeOK, result.Message)
	}
	for _, want := range []string{
		"linked read-only",
		"never install into or write",
		"unverified",
		"exact command and that absence instead of measuring the live tree",
	} {
		if !strings.Contains(shell.input, want) {
			t.Errorf("the prompt does not name %q:\n%s", want, shell.input)
		}
	}
}

// TestExecSealsTheFrozenSnapshotDigestItMeasured: the record carries the
// digest measured over the frozen candidate before the verifier was paid,
// stamped by the tool. A snapshot the verifier claims for itself is not
// evidence: the stored file says what was measured, never what the answer
// asserted.
func TestExecSealsTheFrozenSnapshotDigestItMeasured(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}
	shell := &fakeShell{stdout: answer(`,"snapshot":"` + forgedFrozenSnapshot + `"`)}

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", result.Code, verify.CodeOK, result.Message)
	}
	stored, ok := files.files[storedRecordPath()]
	if !ok {
		t.Fatalf("no record at %s; wrote %v", storedRecordPath(), files.files)
	}
	if !strings.Contains(stored, `"snapshot": "`+frozenSnapshot+`"`) {
		t.Errorf("the stored record does not seal the measured snapshot digest:\n%s", stored)
	}
	if strings.Contains(stored, forgedFrozenSnapshot) {
		t.Errorf("the stored record carries the snapshot the verifier claimed for itself:\n%s", stored)
	}
	record, err := verifydomain.Parse([]byte(stored))
	if err != nil {
		t.Fatalf("the stored record does not parse: %v", err)
	}
	if record.Snapshot != frozenSnapshot {
		t.Errorf("snapshot = %q, want the measured digest %q", record.Snapshot, frozenSnapshot)
	}
	if git.snapshotCalls < 2 {
		t.Errorf("snapshot measurements = %d, want the before and the after reading", git.snapshotCalls)
	}
	for _, measured := range git.snapshotDirs {
		if measured != git.frozenCandidate() {
			t.Errorf("the run measured %q, want the frozen candidate %q", measured, git.frozenCandidate())
		}
	}
}

// TestExecStoresNoRecordWhenTheFrozenCandidateMovesDuringTheRun: a verifier
// that changes the frozen copy it was given judged bytes the record cannot
// name. The run refuses and stores nothing.
func TestExecStoresNoRecordWhenTheFrozenCandidateMovesDuringTheRun(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}
	shell := &fakeShell{stdout: answer("")}
	shell.after = func() { git.snapshotDigest = movedFrozenSnapshot }

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeBlocked {
		t.Fatalf("Code = %d, want blocked for a frozen candidate that moved (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want it to say the frozen candidate changed", result.Message)
	}
	if _, ok := files.files[storedRecordPath()]; ok {
		t.Error("a record was stored over a frozen candidate that moved during the run")
	}
	if git.snapshotCalls < 2 {
		t.Errorf("snapshot measurements = %d, want the before and the after reading", git.snapshotCalls)
	}
}

// TestExecDoesNotPayAVerifierItCannotMeasure: a frozen candidate whose digest
// cannot be read is not a candidate the run can prove anything about, so the
// refusal comes before the paid call, not after it.
func TestExecDoesNotPayAVerifierItCannotMeasure(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree, snapshotErrAt: 1, snapshotErr: errors.New("cannot read the frozen candidate")}
	shell := &fakeShell{stdout: answer("")}

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeBlocked {
		t.Fatalf("Code = %d, want blocked for an unreadable frozen candidate (%s)", result.Code, result.Message)
	}
	if shell.calls != 0 {
		t.Errorf("a verifier was paid over a candidate nobody could measure: %d calls", shell.calls)
	}
	if _, ok := files.files[storedRecordPath()]; ok {
		t.Error("a record was stored without a measured snapshot")
	}
}

// TestExecStoresNoRecordWhenTheFrozenSnapshotCannotBeReRead: failing closed
// after the run is the same refusal as a moved candidate. An after-reading
// that cannot be taken proves nothing about the bytes the answer judged, so
// no record is sealed, however clean the answer was.
func TestExecStoresNoRecordWhenTheFrozenSnapshotCannotBeReRead(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree, snapshotErrAt: 2, snapshotErr: errors.New("cannot re-read the frozen candidate")}
	shell := &fakeShell{stdout: answer("")}

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeBlocked {
		t.Fatalf("Code = %d, want blocked when the frozen candidate cannot be re-read (%s)", result.Code, result.Message)
	}
	if _, ok := files.files[storedRecordPath()]; ok {
		t.Error("a record was stored without an after reading of the frozen candidate")
	}
}

// TestAFrozenCandidateIsRequired: a repository that cannot export the tree
// must not start a verifier that would then read the live worktree instead.
func TestAFrozenCandidateIsRequired(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree, archiveErr: errors.New("git archive failed")}
	shell := &fakeShell{stdout: answer("")}

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeBlocked {
		t.Fatalf("Code = %d, want blocked (%s)", result.Code, result.Message)
	}
	if shell.calls != 0 {
		t.Error("the verifier ran without a frozen candidate")
	}
	if len(git.discarded) != 0 {
		t.Error("a failed freeze discarded a directory it never made")
	}
	if _, ok := files.files[storedRecordPath()]; ok {
		t.Error("a record was stored without a frozen candidate")
	}
}

// TestACandidateThatCarriesItsOwnRuleIsRefused: the client reads the nearest
// configuration, so a file inside the candidate is discovered after the rule
// written beside it and wins. A verifier started over such a candidate reads
// whatever the candidate allows while the record still claims a boundary,
// which is the one answer this run may never give: it refuses and names the
// file.
func TestACandidateThatCarriesItsOwnRuleIsRefused(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}
	carried := filepath.Join(git.frozenCandidate(), scope.FileName)
	files.files[carried] = `{"permissions": []}`
	shell := &fakeShell{stdout: answer("")}

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeBlocked {
		t.Fatalf("Code = %d, want blocked (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, scope.FileName) {
		t.Errorf("the refusal does not name the file that voids the boundary: %q", result.Message)
	}
	if shell.calls != 0 {
		t.Errorf("the verifier ran over a candidate that voids the boundary: %d calls", shell.calls)
	}
	if got := git.discarded; len(got) != 1 || got[0] != git.frozenRun() {
		t.Errorf("discarded = %v, want the whole run %q", got, git.frozenRun())
	}
	if _, ok := files.files[storedRecordPath()]; ok {
		t.Error("a record was stored over a candidate that voids the boundary")
	}
}

// cleanupLine is the one line a failed Discard adds to a result, in the words
// both frozen-copy runs use: where the leftover stayed, and the error that
// left it there. It lives in the test so the wording is pinned, not emergent.
func cleanupLine(run string, err error) string {
	return "the frozen candidate stayed in " + run + ": " + err.Error()
}

func countLine(lines []string, want string) int {
	n := 0
	for _, line := range lines {
		if line == want {
			n++
		}
	}
	return n
}

// TestACleanupFailureIsNamedOnAStoredVerification: on Windows the removal of
// the frozen copy fails while a stopped verifier still holds handles, and the
// copy leaks under %TEMP%. The failure is named in the result's Lines — and
// only there: the stored record, the message and the exit code are exactly
// what a clean cleanup produced.
func TestACleanupFailureIsNamedOnAStoredVerification(t *testing.T) {
	baselineFiles := newFakeFiles()
	baseline := verify.Run(options(), baselineFiles, &fakeGit{tree: tree}, &fakeShell{stdout: answer("")})
	if baseline.Code != verify.CodeOK {
		t.Fatalf("baseline Code = %d, want %d (%s)", baseline.Code, verify.CodeOK, baseline.Message)
	}
	baselineStored := baselineFiles.files[storedRecordPath()]

	discardErr := errors.New("cannot remove the frozen run: still in use")
	files := newFakeFiles()
	git := &fakeGit{tree: tree, discardErr: discardErr}
	result := verify.Run(options(), files, git, &fakeShell{stdout: answer("")})

	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d: a cleanup failure changes no outcome (%s)", result.Code, verify.CodeOK, result.Message)
	}
	if result.Message != baseline.Message {
		t.Errorf("Message = %q, want the unchanged %q: the cleanup failure is report-only", result.Message, baseline.Message)
	}
	if got := files.files[storedRecordPath()]; got != baselineStored {
		t.Errorf("the stored record changed with a failed cleanup:\nwith failure:\n%s\nclean:\n%s", got, baselineStored)
	}
	want := cleanupLine(git.frozenRun(), discardErr)
	if n := countLine(result.Lines, want); n != 1 {
		t.Errorf("Lines = %q, want exactly one cleanup line %q", result.Lines, want)
	}
}

// TestACleanupFailureIsNamedOnAMovedCandidateRefusal: a refusal is a result
// too. When the candidate moved under the verifier and the cleanup of that
// same frozen copy also fails, the refusal stands word for word and the
// cleanup line is added beside it — naming both, losing neither.
func TestACleanupFailureIsNamedOnAMovedCandidateRefusal(t *testing.T) {
	discardErr := errors.New("cannot remove the frozen run: still in use")
	files := newFakeFiles()
	git := &fakeGit{tree: tree, discardErr: discardErr}
	shell := &fakeShell{stdout: answer("")}
	shell.after = func() { git.snapshotDigest = movedFrozenSnapshot }

	result := verify.Run(options(), files, git, shell)

	if result.Code != verify.CodeBlocked {
		t.Fatalf("Code = %d, want blocked for a frozen candidate that moved (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want the moved-candidate refusal intact", result.Message)
	}
	if _, ok := files.files[storedRecordPath()]; ok {
		t.Error("a record was stored over a frozen candidate that moved during the run")
	}
	want := cleanupLine(git.frozenRun(), discardErr)
	if n := countLine(result.Lines, want); n != 1 {
		t.Errorf("Lines = %q, want exactly one cleanup line %q beside the refusal", result.Lines, want)
	}
}
