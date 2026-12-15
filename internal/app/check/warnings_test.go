package check_test

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	undone "github.com/biggs-100/odachi/internal/domain/undone"
	domainverify "github.com/biggs-100/odachi/internal/domain/verify"
)

// seenWarningsPath is where check records which warnings a tree already
// printed, in the fake's spelling: inside the clone's store, beside the
// verdicts and the verifications.
func seenWarningsPath() string {
	return filepath.ToSlash(filepath.Join(store, "seen-warnings.json"))
}

// selfJudgeFixture is a ready tree whose verdict and proof name the same
// model: the self-judge warning is the only reason the report says more.
func selfJudgeFixture(t *testing.T, tree string) (*fakeFiles, *fakeGit) {
	t.Helper()
	files := newFakeFiles(readyFiles())
	files.files[proofPath()] = []byte(proofFileByModel(tree, "provider/model"))
	files.files[reviewPath(tree)] = []byte(sealedVerdictFor(t, tree, "provider/model"))
	git := codeChange()
	git.tree = tree
	return files, git
}

// sealedVerdictFor seals a receipted reliability verdict judged by model, the
// way the review verb seals it.
func sealedVerdictFor(t *testing.T, tree, model string) string {
	t.Helper()
	return sealedVerdictForBase(t, tree, model, "HEAD")
}

// sealedVerdictForBase is sealedVerdictFor judged from base: the message lane
// asks for a verdict over the feature's own diff, so its base is the feature's.
func sealedVerdictForBase(t *testing.T, tree, model, base string) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "reviewer",
		Lenses:   []string{domainreview.Reliability},
		Models:   map[string]string{domainreview.Reliability: model},
		Passes: []domainreview.Pass{
			{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
		},
	}, tree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

func joinedLines(result check.Result) string {
	return strings.Join(result.Lines, "\n")
}

// TestTheSelfJudgeWarningPrintsOncePerTree: the hook prints the note on every
// commit, so a tree the model judged itself names that once. The second run -
// the commit-msg hook's quiet shape, where only the note speaks - says
// nothing, and a different tree is a different warning all over again.
func TestTheSelfJudgeWarningPrintsOncePerTree(t *testing.T) {
	files, git := selfJudgeFixture(t, currentTree)

	first := run(t, files, git, check.Options{RequireReview: true})
	if first.Code != int(gate.Ready) {
		t.Fatalf("a self-reviewed tree is ready with a warning, got %d (%s)", first.Code, first.Message)
	}
	if !strings.Contains(strings.ToLower(first.Note), "second reading") {
		t.Fatalf("the first run does not carry the self-judge warning in its note: %q", first.Note)
	}
	if !strings.Contains(joinedLines(first), "second reading") {
		t.Fatalf("the first run does not print the self-judge warning:\n%s", joinedLines(first))
	}

	second := run(t, files, git, check.Options{RequireReview: true, Quiet: true})
	if second.Code != int(gate.Ready) {
		t.Fatalf("the second run on the same tree refused: %d (%s)", second.Code, second.Message)
	}
	if strings.Contains(strings.ToLower(second.Note), "second reading") {
		t.Errorf("the self-judge warning repeated in the note on the same tree: %q", second.Note)
	}
	if strings.Contains(joinedLines(second), "second reading") {
		t.Errorf("the self-judge warning repeated in the lines on the same tree:\n%s", joinedLines(second))
	}
	// The repeat shrinks the words, never the shape: a machine reading the
	// answer sees the same keys with one line fewer.
	if second.Reason != first.Reason || second.Message != first.Message {
		t.Errorf("the repeated run changed the answer's shape: reason %q -> %q, message %q -> %q",
			first.Reason, second.Reason, first.Message, second.Message)
	}

	git.tree = otherTree
	files.files[proofPath()] = []byte(proofFileByModel(otherTree, "provider/model"))
	files.files[reviewPath(otherTree)] = []byte(sealedVerdictFor(t, otherTree, "provider/model"))
	third := run(t, files, git, check.Options{RequireReview: true})
	if !strings.Contains(strings.ToLower(third.Note), "second reading") {
		t.Errorf("a new tree did not print the self-judge warning again: %q", third.Note)
	}
}

// TestTheSliceNotePrintsOncePerTree: the candidate's size is context a human
// reads once per tree. A second check on the same tree does not repeat it,
// and a new tree measures - and says - again.
func TestTheSliceNotePrintsOncePerTree(t *testing.T) {
	files, git := closedRiskFixture()
	git.diff = sliceDiff(401)
	files.files[verifyPath(currentTree)] = []byte(verificationFile(t, currentTree, "otro/modelo", domainverify.Verified, nil))

	first := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if first.Code != 0 {
		t.Fatalf("a 401-line close with its record was refused: %d (%s)", first.Code, first.Message)
	}
	if !strings.Contains(joinedLines(first), "401 authored lines") {
		t.Fatalf("the first run does not carry the slice note:\n%s", joinedLines(first))
	}

	second := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if second.Code != 0 {
		t.Fatalf("the second run on the same tree refused: %d (%s)", second.Code, second.Message)
	}
	if strings.Contains(joinedLines(second), "authored lines") {
		t.Errorf("the slice note repeated on the same tree:\n%s", joinedLines(second))
	}
	if second.Reason != first.Reason || second.Message != first.Message {
		t.Errorf("the repeated run changed the answer's shape: reason %q -> %q, message %q -> %q",
			first.Reason, second.Reason, first.Message, second.Message)
	}

	git.tree = otherTree
	files.files[verifyPath(otherTree)] = []byte(verificationFile(t, otherTree, "otro/modelo", domainverify.Verified, nil))
	files.files[proofPath()] = []byte(proofFile(otherTree, "go test ./...", "ok\n"))
	files.files[filepath.Join(dir, "proof", "0007-turnos.undone.txt")] = []byte(undone.Render(undone.Evidence{
		Tree:    otherTree,
		Command: "go test ./...",
		Verdict: undone.Noticed,
		Output:  "--- FAIL: TestTurno\n",
	}))
	third := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if third.Code != 0 {
		t.Fatalf("the new-tree run refused: %d (%s)", third.Code, third.Message)
	}
	if !strings.Contains(joinedLines(third), "authored lines") {
		t.Errorf("a new tree did not print the slice note again:\n%s", joinedLines(third))
	}
}

// TestACorruptSeenWarningsFilePrintsAndRepairs: the seen file is bookkeeping,
// never evidence, so a file nobody can read prints the warnings as if it were
// absent, the check stays ready, and the write that follows the print leaves
// a readable file that suppresses the next repeat.
func TestACorruptSeenWarningsFilePrintsAndRepairs(t *testing.T) {
	files, git := closedRiskFixture()
	git.diff = sliceDiff(401)
	files.files[verifyPath(currentTree)] = []byte(verificationFile(t, currentTree, "otro/modelo", domainverify.Verified, nil))
	files.files[seenWarningsPath()] = []byte("{basura")

	first := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if first.Code != 0 {
		t.Fatalf("a corrupt seen file refused the check: %d (%s)", first.Code, first.Message)
	}
	if !strings.Contains(joinedLines(first), "authored lines") {
		t.Fatalf("a corrupt seen file swallowed the slice note:\n%s", joinedLines(first))
	}

	data, ok := files.files[seenWarningsPath()]
	if !ok {
		t.Fatalf("the run wrote no seen file after printing: writes = %v", files.writes)
	}
	seen := map[string][]string{}
	if err := json.Unmarshal(data, &seen); err != nil {
		t.Fatalf("the seen file was not repaired into readable JSON: %v (%q)", err, data)
	}
	if !strings.Contains(strings.Join(seen[currentTree], ","), "slice-size") {
		t.Fatalf("the repaired seen file does not name the printed warning: %v", seen)
	}

	second := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if strings.Contains(joinedLines(second), "authored lines") {
		t.Errorf("the repaired seen file did not suppress the repeat:\n%s", joinedLines(second))
	}
}

// TestTheHookRunRecordsTheSelfJudgeWarningItPrints: the commit-msg hook is a
// real print -its note is the one place a human reads the warning- so a
// message-lane run records what it said in the real store, beside the
// verdict it read there, and the next commit on the same staged tree is
// silent. Project bytes still come from the index; only the bookkeeping
// file is written, and only because the warning printed.
func TestTheHookRunRecordsTheSelfJudgeWarningItPrints(t *testing.T) {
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
	files.files[proofPath()] = []byte(proofFileByModel(currentTree, "provider/model"))
	verdictPath := filepath.Join(cloneStore, filepath.FromSlash(domainreview.Dir), currentTree+".json")
	files.files[verdictPath] = []byte(sealedVerdictForBase(t, currentTree, "provider/model", base))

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
	opts := check.Options{
		Dir: dir, Store: cloneStore, Base: "HEAD", TimeoutSeconds: 120,
		ReviewMode: true, Message: message, Quiet: true,
	}

	first := check.Run(opts, files, git, &fakeShell{})
	if first.Code != int(gate.Ready) {
		t.Fatalf("the hook lost its real store verdict: %d/%q (%s)", first.Code, first.Reason, first.Message)
	}
	if !strings.Contains(strings.ToLower(first.Note), "second reading") {
		t.Fatalf("the hook's first run did not print the self-judge warning: %q", first.Note)
	}
	seenPath := filepath.ToSlash(filepath.Join(cloneStore, "seen-warnings.json"))
	if _, ok := files.files[seenPath]; !ok {
		t.Fatalf("the hook run recorded nothing in the real store: writes = %v", files.writes)
	}

	second := check.Run(opts, files, git, &fakeShell{})
	if second.Code != int(gate.Ready) {
		t.Fatalf("the hook's second run on the same tree refused: %d/%q (%s)", second.Code, second.Reason, second.Message)
	}
	if strings.Contains(strings.ToLower(second.Note), "second reading") {
		t.Errorf("the self-judge warning repeated on the next commit of the same tree: %q", second.Note)
	}
}

// TestAQuietRunDoesNotRecordTheSliceNoteItNeverDelivered: a ready --quiet
// run prints only the note, never the lines -the commit-msg hook is exactly
// that shape- so the slice note a quiet run builds was seen by nobody.
// Recording it there would suppress the note forever on later plain checks:
// printed zero times. The quiet run's lines stay built as today; only the
// recording waits for a run that delivers them.
func TestAQuietRunDoesNotRecordTheSliceNoteItNeverDelivered(t *testing.T) {
	files, git := closedRiskFixture()
	git.diff = sliceDiff(401)
	files.files[verifyPath(currentTree)] = []byte(verificationFile(t, currentTree, "otro/modelo", domainverify.Verified, nil))
	opts := check.Options{NoReview: true, RequireReview: true}

	quiet := run(t, files, git, withQuiet(opts, true))
	if quiet.Code != 0 {
		t.Fatalf("the quiet run refused: %d (%s)", quiet.Code, quiet.Message)
	}
	if !strings.Contains(joinedLines(quiet), "authored lines") {
		t.Fatalf("the quiet run's lines no longer carry the slice note as built:\n%s", joinedLines(quiet))
	}
	if data, ok := files.files[seenWarningsPath()]; ok && strings.Contains(string(data), "slice-size") {
		t.Fatalf("the quiet run recorded a slice note nobody was delivered: %s", data)
	}

	plain := run(t, files, git, opts)
	if plain.Code != 0 {
		t.Fatalf("the plain run after the quiet one refused: %d (%s)", plain.Code, plain.Message)
	}
	if !strings.Contains(joinedLines(plain), "authored lines") {
		t.Fatalf("the slice note never reached a human: the quiet run recorded it unseen and this run suppressed it:\n%s", joinedLines(plain))
	}

	third := run(t, files, git, opts)
	if strings.Contains(joinedLines(third), "authored lines") {
		t.Errorf("the slice note repeated after the plain run delivered it:\n%s", joinedLines(third))
	}
}

// TestAQuietRunRecordsTheSelfJudgeNoteItDelivers: the other channel goes the
// other way -a --quiet run DOES print the note, which is where the hook's
// reminder lives- so a quiet first run has delivered the self-judge warning
// and records it; the plain run after it is silent.
func TestAQuietRunRecordsTheSelfJudgeNoteItDelivers(t *testing.T) {
	files, git := selfJudgeFixture(t, currentTree)

	quiet := run(t, files, git, check.Options{RequireReview: true, Quiet: true})
	if quiet.Code != int(gate.Ready) {
		t.Fatalf("the quiet run refused: %d (%s)", quiet.Code, quiet.Message)
	}
	if !strings.Contains(strings.ToLower(quiet.Note), "second reading") {
		t.Fatalf("the quiet run did not deliver the self-judge warning in its note: %q", quiet.Note)
	}

	plain := run(t, files, git, check.Options{RequireReview: true})
	if plain.Code != int(gate.Ready) {
		t.Fatalf("the plain run after the quiet one refused: %d (%s)", plain.Code, plain.Message)
	}
	if strings.Contains(strings.ToLower(plain.Note), "second reading") ||
		strings.Contains(joinedLines(plain), "second reading") {
		t.Errorf("the self-judge warning repeated after the quiet run delivered it: note %q lines:\n%s", plain.Note, joinedLines(plain))
	}
}

// TestAQuietBlockedRunNeitherPrintsNorRecordsTheSliceNote: a blocked
// report's lines never carried the slice note -the ready report is where
// the candidate's size is context- so a blocked --quiet run neither prints
// it nor records it, and the once-print survives intact to the first ready
// run that delivers it.
func TestAQuietBlockedRunNeitherPrintsNorRecordsTheSliceNote(t *testing.T) {
	files, git := closedRiskFixture()
	git.diff = sliceDiff(401)
	// No verification record yet: the close owes one and is blocked on it.
	blocked := run(t, files, git, check.Options{NoReview: true, RequireReview: true, Quiet: true})
	if blocked.Code == 0 {
		t.Fatalf("the staged close was not blocked: %d (%s)", blocked.Code, blocked.Message)
	}
	if strings.Contains(joinedLines(blocked), "authored lines") {
		t.Fatalf("a blocked report printed the slice note:\n%s", joinedLines(blocked))
	}
	if data, ok := files.files[seenWarningsPath()]; ok && strings.Contains(string(data), "slice-size") {
		t.Fatalf("a blocked run recorded a slice note it never printed: %s", data)
	}

	files.files[verifyPath(currentTree)] = []byte(verificationFile(t, currentTree, "otro/modelo", domainverify.Verified, nil))
	ready := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if ready.Code != 0 {
		t.Fatalf("the ready run after the blocked one refused: %d (%s)", ready.Code, ready.Message)
	}
	if !strings.Contains(joinedLines(ready), "authored lines") {
		t.Fatalf("the slice note was consumed by the blocked run and never printed:\n%s", joinedLines(ready))
	}

	third := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if strings.Contains(joinedLines(third), "authored lines") {
		t.Errorf("the slice note repeated after the ready run delivered it:\n%s", joinedLines(third))
	}
}

// TestAQuietJSONRunRecordsTheSliceNoteItDelivers: --json is decided before
// --quiet at the printer, and its payload carries the lines, so a
// quiet+JSON run DID deliver the slice note and records it; the plain run
// after it is silent. Ready+quiet without JSON stays the one undelivered
// shape (TestAQuietRunDoesNotRecordTheSliceNoteItNeverDelivered).
func TestAQuietJSONRunRecordsTheSliceNoteItDelivers(t *testing.T) {
	files, git := closedRiskFixture()
	git.diff = sliceDiff(401)
	files.files[verifyPath(currentTree)] = []byte(verificationFile(t, currentTree, "otro/modelo", domainverify.Verified, nil))

	jsonRun := run(t, files, git, check.Options{NoReview: true, RequireReview: true, Quiet: true, JSON: true})
	if jsonRun.Code != 0 {
		t.Fatalf("the quiet+JSON run refused: %d (%s)", jsonRun.Code, jsonRun.Message)
	}
	if !strings.Contains(joinedLines(jsonRun), "authored lines") {
		t.Fatalf("the quiet+JSON run's lines do not carry the slice note the JSON payload prints:\n%s", joinedLines(jsonRun))
	}
	if data, ok := files.files[seenWarningsPath()]; !ok || !strings.Contains(string(data), "slice-size") {
		t.Fatalf("the quiet+JSON run delivered the slice note but did not record it: %q (writes %v)", data, files.writes)
	}

	plain := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if strings.Contains(joinedLines(plain), "authored lines") {
		t.Errorf("the slice note repeated after the quiet+JSON run delivered and recorded it:\n%s", joinedLines(plain))
	}
}

// openSliceFixture is an open feature -no step done, so no verifier is owed
// and the close's slice context is never computed- whose candidate authors
// lines: the early proof run a feature takes mid-work (0492).
func openSliceFixture(lines int) (*fakeFiles, *fakeGit) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc("abc1234", false))
	git := &fakeGit{tree: currentTree, diff: sliceDiff(lines)}
	return files, git
}

// proofRun takes the proof run itself: `check --run` with a command that
// passes, so the run writes the proof and answers for this tree.
func proofRun(files *fakeFiles, git *fakeGit) check.Result {
	return check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 45},
		files, git, &fakeShell{output: "ok\n"})
}

// TestTheSliceWarningReachesTheFirstProofRun: the size warning used to surface
// only at a close that owed a verifier -by then splitting the work means
// rewriting history- so the first `check --run` of an over-limit tree names
// the count and the 400 even though this open feature owes no verifier (0492).
func TestTheSliceWarningReachesTheFirstProofRun(t *testing.T) {
	files, git := openSliceFixture(401)

	first := proofRun(files, git)
	if first.Code != int(gate.Ready) {
		t.Fatalf("the early proof run was refused: %d (%s)", first.Code, first.Message)
	}
	if !strings.Contains(joinedLines(first), "401 authored lines") {
		t.Fatalf("the first proof run does not carry the slice warning naming the count:\n%s", joinedLines(first))
	}
	if !strings.Contains(joinedLines(first), "400") {
		t.Fatalf("the slice warning does not name the 400 it passed:\n%s", joinedLines(first))
	}
}

// TestTheSliceWarningPrintsOncePerTreeOnProofRuns: a second `check --run` on
// the same tree does not repeat the warning -0489's once-per-tree record- and
// a new tree over the limit warns again, because the record is keyed by tree
// (0492).
func TestTheSliceWarningPrintsOncePerTreeOnProofRuns(t *testing.T) {
	files, git := openSliceFixture(401)

	first := proofRun(files, git)
	if !strings.Contains(joinedLines(first), "401 authored lines") {
		t.Fatalf("the first proof run did not warn:\n%s", joinedLines(first))
	}

	second := proofRun(files, git)
	if strings.Contains(joinedLines(second), "authored lines") {
		t.Errorf("the slice warning repeated on a second proof run of the same tree:\n%s", joinedLines(second))
	}

	git.tree = otherTree
	third := proofRun(files, git)
	if !strings.Contains(joinedLines(third), "401 authored lines") {
		t.Errorf("a new tree over the limit did not warn again:\n%s", joinedLines(third))
	}
}

// TestASliceWarningReachesABlockedProofRunOnce: a proof run whose command
// fails is still the first run of this tree, so its refusal carries the slice
// warning and records it - the next, ready, proof run of the same tree stays
// silent instead of repeating a note a blocked run already delivered (0492).
func TestASliceWarningReachesABlockedProofRunOnce(t *testing.T) {
	files, git := openSliceFixture(401)
	opts := check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 45}

	blocked := check.Run(opts, files, git, &fakeShell{output: "FAIL\n", exitCode: 1})
	if blocked.Code != int(gate.NeedsWork) {
		t.Fatalf("the failing proof run was not blocked: %d (%s)", blocked.Code, blocked.Message)
	}
	if !strings.Contains(joinedLines(blocked), "401 authored lines") {
		t.Fatalf("the blocked proof run does not carry the slice warning:\n%s", joinedLines(blocked))
	}

	ready := proofRun(files, git)
	if ready.Code != int(gate.Ready) {
		t.Fatalf("the ready proof run after the blocked one was refused: %d (%s)", ready.Code, ready.Message)
	}
	if strings.Contains(joinedLines(ready), "authored lines") {
		t.Errorf("the slice warning repeated after the blocked run delivered and recorded it:\n%s", joinedLines(ready))
	}
}

// TestAProofRunAtOrUnderTheSliceStaysSilent: the warning starts past the
// limit, so a proof run at 400 lines -and under it- names no slice at all
// (0492).
func TestAProofRunAtOrUnderTheSliceStaysSilent(t *testing.T) {
	for _, n := range []int{400, 399} {
		t.Run(strconv.Itoa(n)+" lines", func(t *testing.T) {
			files, git := openSliceFixture(n)

			got := proofRun(files, git)
			if strings.Contains(joinedLines(got), "authored lines") {
				t.Errorf("a %d-line proof run warned about the slice:\n%s", n, joinedLines(got))
			}
		})
	}
}

// withQuiet returns opts with Quiet set, so one options value names the run
// shape a test repeats in both channels.
func withQuiet(opts check.Options, quiet bool) check.Options {
	opts.Quiet = quiet
	return opts
}

// TestWithoutAStoreTheWarningsPrintEveryTime: CI has no clone store, so there
// is nowhere to remember a print and the warnings keep today's behaviour -
// every run says them, because no run can know another said them.
func TestWithoutAStoreTheWarningsPrintEveryTime(t *testing.T) {
	files, git := closedRiskFixture()
	git.diff = sliceDiff(401)
	opts := check.Options{Dir: dir, Store: "", Base: "HEAD", TimeoutSeconds: 120, NoReview: true}

	first := check.Run(opts, files, git, &fakeShell{})
	if first.Code != 0 {
		t.Fatalf("a storeless close was refused: %d (%s)", first.Code, first.Message)
	}
	if !strings.Contains(joinedLines(first), "authored lines") {
		t.Fatalf("the first storeless run does not carry the slice note:\n%s", joinedLines(first))
	}

	second := check.Run(opts, files, git, &fakeShell{})
	if second.Code != 0 {
		t.Fatalf("the second storeless run refused: %d (%s)", second.Code, second.Message)
	}
	if !strings.Contains(joinedLines(second), "authored lines") {
		t.Errorf("a storeless run suppressed a warning it could not have recorded:\n%s", joinedLines(second))
	}
}
