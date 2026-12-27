package review_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/scope"
)

// TestTheReviewerRunsInsideItsOwnCandidate: the command runs in the snapshot, not
// in the project. A reviewer whose working directory is the live worktree reads
// the bytes that may move under the verdict, and the configuration that confines
// it governs the directory the run starts in, so the two have to be the same one.
// The rule is written beside the candidate, where the client discovers it.
func TestTheReviewerRunsInsideItsOwnCandidate(t *testing.T) {
	p := newProject()
	p.git.run = filepath.FromSlash("C:/temp/odachi-review-abc")
	p.git.candidateDir = filepath.Join(p.git.run, "candidate")
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.dirs) == 0 || p.shell.dirs[0] != p.git.candidateDir {
		t.Errorf("the reviewer ran in %v, want the frozen candidate %q", p.shell.dirs, p.git.candidateDir)
	}
	rule, ok := p.files.files[filepath.Join(p.git.run, scope.FileName)]
	if !ok {
		t.Fatalf("the run has no %s beside the candidate, so nothing confines the reviewer; it wrote %v", scope.FileName, keys(p.files.files))
	}
	if !bytes.Contains(rule, []byte("external_directory")) {
		t.Errorf("the rule beside the candidate does not deny an external directory:\n%s", rule)
	}
	if got := p.git.discarded; len(got) != 1 || got[0] != p.git.run {
		t.Errorf("discarded = %v, want the whole run %q so the rule goes with it", got, p.git.run)
	}
}

// candidateOnlyShell is a shell whose declared check passes only in the live
// directory -where installed deps and dirty files stand- and fails in any
// frozen candidate, which carries neither. Every other call answers as the
// fake shell answers.
type candidateOnlyShell struct {
	*fakeShell
}

func (s candidateOnlyShell) Run(wd, command string, timeoutSeconds int) (string, string, int, bool, error) {
	if command != lintCheck.Command {
		return s.fakeShell.Run(wd, command, timeoutSeconds)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked, s.command, s.timeout = true, command, timeoutSeconds
	s.commands = append(s.commands, command)
	s.dirs = append(s.dirs, wd)
	if wd != dir {
		return "missing dependency: the candidate carries none\n", "", 1, false, nil
	}
	return "", "", 0, false, nil
}

// TestACheckThatOnlyPassesOnLiveStateDoesNotReadAsPassed: a tool that exits
// zero live and fails in the candidate measured nothing about the candidate.
// Running it live filed a pass the bytes never earned; shown the candidate,
// the row must say it failed.
func TestACheckThatOnlyPassesOnLiveStateDoesNotReadAsPassed(t *testing.T) {
	p := newProject()
	p.approveChecks([]domainreview.Check{lintCheck})
	p.shell.output = cleanReviewerAnswer
	shell := candidateOnlyShell{fakeShell: p.shell}

	result := p.runWithPorts(review.Options{
		Exec:   "revisor",
		Checks: []domainreview.Check{lintCheck},
	}, shell)
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	// Neither the live directory nor the reviewer lane's frozen candidate:
	// the checks measure in a candidate of their own, so nothing they write
	// can move the bytes the reviewer was measured against.
	if len(p.shell.dirs) == 0 || p.shell.dirs[0] == dir || p.shell.dirs[0] == p.git.candidateDir {
		t.Fatalf("the check ran in %v, want the checks' own frozen candidate, not live %q nor the reviewer's %q",
			p.shell.dirs, dir, p.git.candidateDir)
	}
	for _, want := range []string{"- lint: failed (exit 1)", "missing dependency"} {
		if !strings.Contains(p.shell.input, want) {
			t.Errorf("the prompt does not carry %q:\n%s", want, p.shell.input)
		}
	}
	if strings.Contains(p.shell.input, "- lint: passed") {
		t.Errorf("the prompt reads the check as passed on live-only state:\n%s", p.shell.input)
	}
	stored := p.storedVerdictOf(t)
	if len(stored.Findings) != 1 {
		t.Fatalf("findings = %+v, want the candidate check's row, not a live pass", stored.Findings)
	}
	requireCausalCheck(t, stored.Findings[0], "lint", domainreview.Warning, "missing dependency")
}

// writingCheckShell runs the declared check as a tool that writes in its
// working directory -a cache, coverage, a --fix- and reports where the write
// landed through write. Every other call answers as the fake shell answers.
type writingCheckShell struct {
	*fakeShell
	write func(wd string)
}

func (s writingCheckShell) Run(wd, command string, timeoutSeconds int) (string, string, int, bool, error) {
	if command != lintCheck.Command {
		return s.fakeShell.Run(wd, command, timeoutSeconds)
	}
	s.mu.Lock()
	s.asked, s.command, s.timeout = true, command, timeoutSeconds
	s.commands = append(s.commands, command)
	s.dirs = append(s.dirs, wd)
	s.mu.Unlock()
	if s.write != nil {
		s.write(wd)
	}
	return "", "", 0, false, nil
}

// TestACheckThatWritesInItsDirectoryCannotMoveTheReviewersCandidate: the exec
// lane measures its frozen candidate before paying and re-verifies it after,
// so a check writing in the lane's candidate voids every paid answer. The
// check's write must land in the checks' own copy: the lane's snapshot stays
// the measured one and the run stores its verdict.
func TestACheckThatWritesInItsDirectoryCannotMoveTheReviewersCandidate(t *testing.T) {
	p := newProject()
	p.approveChecks([]domainreview.Check{lintCheck})
	p.shell.output = cleanReviewerAnswer
	shell := writingCheckShell{fakeShell: p.shell, write: func(wd string) {
		if wd == p.git.candidateDir {
			p.git.snapshotMoved = true
		}
	}}

	result := p.runWithPorts(review.Options{
		Exec:   "revisor",
		Checks: []domainreview.Check{lintCheck},
	}, shell)
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a writing check moved the reviewer's candidate (%s)", result.Code, result.Message)
	}
	if strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want no frozen-moved refusal", result.Message)
	}
	if p.git.snapshotMoved {
		t.Error("the check wrote into the reviewer's frozen candidate")
	}
	stored := p.storedVerdictOf(t)
	if stored.Snapshot != frozenSnapshot {
		t.Errorf("snapshot = %q, want the measured %q", stored.Snapshot, frozenSnapshot)
	}
}

// TestAChecksFreezeThatCannotBeRemovedIsNamed: the checks' own freeze is
// discarded by the checks, not by a lane that names its leftovers -so a
// cleanup that fails there must still reach the human, in the same words the
// exec lanes use, instead of staying in the temp folder unnamed.
func TestAChecksFreezeThatCannotBeRemovedIsNamed(t *testing.T) {
	p := newProject()
	p.approveChecks([]domainreview.Check{lintCheck})
	discardErr := errors.New("cannot remove the frozen run: still in use")
	p.git.discardErr = discardErr
	p.shell.script = []fakeAnswer{{}}

	result := p.run(review.Options{Checks: []domainreview.Check{lintCheck}})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if n := countLine(result.Lines, cleanupLine(p.git.run, discardErr)); n != 1 {
		t.Errorf("Lines = %q, want exactly one cleanup line %q naming the checks' leftover", result.Lines, cleanupLine(p.git.run, discardErr))
	}
}

// TestExecSealsTheFrozenSnapshotDigestItMeasured: the verdict carries the
// digest of the frozen candidate the run measured before paying, stamped by
// the tool the way the model and the draws are. A snapshot the reviewer claims
// for itself is not evidence: the bytes are the tool's to measure, and the
// stored file says what was measured, never what the answer asserted.
func TestExecSealsTheFrozenSnapshotDigestItMeasured(t *testing.T) {
	p := newProject()
	p.shell.output = `{"snapshot":"` + forgedFrozenSnapshot + `","findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	raw, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the verdict was not stored")
	}
	if !strings.Contains(string(raw), `"snapshot": "`+frozenSnapshot+`"`) {
		t.Errorf("the stored verdict does not seal the measured snapshot digest:\n%s", raw)
	}
	if strings.Contains(string(raw), forgedFrozenSnapshot) {
		t.Errorf("the stored verdict carries the snapshot the reviewer claimed for itself:\n%s", raw)
	}
	stored, err := domainreview.Parse(raw)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Snapshot != frozenSnapshot {
		t.Errorf("snapshot = %q, want the measured digest %q", stored.Snapshot, frozenSnapshot)
	}
	if p.git.snapshotCalls == 0 {
		t.Error("the run never measured the frozen candidate")
	}
	for _, measured := range p.git.snapshotDirs {
		if measured != p.git.candidateDir {
			t.Errorf("the run measured %q, want the frozen candidate %q", measured, p.git.candidateDir)
		}
	}
}

// TestExecStoresNoVerdictWhenTheFrozenCandidateMovesDuringTheRun: a reviewer
// that changes the frozen copy it was given judged bytes the verdict cannot
// name. The run refuses and stores nothing: a verdict sealed over a moved
// candidate would say the tree was reviewed when the bytes that stood under
// the reviewer are not the bytes that were paid for.
func TestExecStoresNoVerdictWhenTheFrozenCandidateMovesDuringTheRun(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	p.shell.after = func() {
		p.git.snapshotMoved = true
	}

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a frozen candidate that moved (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want it to say the frozen candidate changed", result.Message)
	}
	if strings.Contains(result.Message, "could not be restored") {
		t.Errorf("message = %q, want no restore-failure claim over a store nothing was ever written to", result.Message)
	}
	if strings.Contains(result.Message, "suspect") {
		t.Errorf("message = %q, want no suspect-store claim over a clean store", result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Error("a verdict was stored over a frozen candidate that moved during the run")
	}
	if p.git.snapshotCalls < 2 {
		t.Errorf("snapshot measurements = %d, want the before and the after reading", p.git.snapshotCalls)
	}
}

// TestExecDoesNotPayAReviewerItCannotMeasure: a frozen candidate whose digest
// cannot be read is not a candidate the run can prove anything about, so the
// refusal comes before the paid calls, not after them.
func TestExecDoesNotPayAReviewerItCannotMeasure(t *testing.T) {
	p := newProject()
	p.git.snapshotFailNow = true
	p.git.snapshotErr = errors.New("cannot read the frozen candidate")

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for an unreadable frozen candidate (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("a reviewer was paid over a candidate nobody could measure: %v", p.shell.commands)
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Error("a verdict was stored without a measured snapshot")
	}
}

// TestExecStoresNoVerdictWhenTheFrozenSnapshotCannotBeReRead: failing closed
// after the run is the same refusal as a moved candidate. An after-reading
// that cannot be taken proves nothing about the bytes the answers judged, so
// no verdict is sealed, however clean the answers were.
func TestExecStoresNoVerdictWhenTheFrozenSnapshotCannotBeReRead(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	p.git.snapshotErr = errors.New("cannot re-read the frozen candidate")
	// The reader starts failing once the verdict lands: the after-reading at
	// the close of the run is the one that cannot be taken, by state and not
	// by counting measurements.
	p.files.afterWrite = func(path string) {
		if path == storePath(currentTree) {
			p.git.snapshotFailNow = true
		}
	}

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 when the frozen candidate cannot be re-read (%s)", result.Code, result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Error("a verdict was stored without an after reading of the frozen candidate")
	}
}

// TestExecStoresNoVerdictWhenTheFrozenCandidateMovesAfterTheRounds: the
// digest is measured again after the last round, not only between rounds. A
// candidate that still stood while the reviewers answered and moved before
// the run closed voids the verdict this run wrote, and the file it created
// ex novo goes with the refusal.
func TestExecStoresNoVerdictWhenTheFrozenCandidateMovesAfterTheRounds(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	moveFrozenAfterVerdictStored(p)

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a frozen candidate that moved after the rounds (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want it to say the frozen candidate changed", result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Error("the verdict this run wrote stayed stored after the frozen candidate moved")
	}
}

// TestAnAttachedVerdictSealsNoSnapshotItDidNotMeasure: --attach stores a
// document somebody wrote by hand, and no measurement stands behind a digest
// it declares. The stored verdict carries none instead of laundering the
// claim into the tool's own measurement.
func TestAnAttachedVerdictSealsNoSnapshotItDidNotMeasure(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","snapshot":"` + forgedFrozenSnapshot +
		`","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Snapshot != "" {
		t.Errorf("snapshot = %q, want none: an attached answer measured no frozen candidate", stored.Snapshot)
	}
}

// moveFrozenAfterVerdictStored flips the fake frozen candidate to its moved
// identity the moment this run's verdict lands in the store. The move is a
// state the store write creates, so the next measurement -the final one, or
// the next round's boundary- sees it regardless of how many measurements ran
// before or how the paid calls interleaved.
func moveFrozenAfterVerdictStored(p *project) {
	p.files.afterWrite = func(path string) {
		if path == storePath(currentTree) {
			p.git.snapshotMoved = true
		}
	}
}

// seedPreRunVerdict stores a verdict the tree already holds before a run
// starts, and answers its exact bytes: the bytes a refused run must leave
// behind, byte for byte. Reliability carries two draws already paid, so even
// a --runs 2 top-up owes only the lens it buys: one unit per round, and no
// concurrent script pairing for the shell to schedule.
func seedPreRunVerdict(t *testing.T, p *project) []byte {
	t.Helper()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"reliability"},
		Draws:    map[string]int{"reliability": 2},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the pre-run verdict: %v", err)
	}
	raw := domainreview.Render(sealed)
	p.files.files[storePath(currentTree)] = raw
	return raw
}

// TestExecRestoresThePreRunVerdictWhenTheFrozenCandidateMovesAfterTheRounds:
// a top-up run merges its answers into the verdict the tree already holds, so
// a candidate that moves after the rounds cannot be answered by leaving that
// file alone: it already carries this run's answers sealed with the pre-move
// digest. The refusal restores the exact bytes the file held before the run.
func TestExecRestoresThePreRunVerdictWhenTheFrozenCandidateMovesAfterTheRounds(t *testing.T) {
	p := newProject()
	preRun := seedPreRunVerdict(t, p)
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"risk"}],"inspection":{"status":"completed","paths":["a.go"]}}`
	moveFrozenAfterVerdictStored(p)

	result := p.run(review.Options{Exec: "revisor", Lens: "risk", Because: "the test buys the risk lens over a stored verdict"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a frozen candidate that moved after the rounds (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want it to say the frozen candidate changed", result.Message)
	}
	if got := p.files.files[storePath(currentTree)]; string(got) != string(preRun) {
		t.Errorf("the stored verdict is not the pre-run verdict:\nbefore:\n%s\nafter:\n%s", preRun, got)
	}
}

// TestExecRestoresThePreRunVerdictWhenTheFrozenCandidateMovesBetweenRounds:
// the first round lands and merges into the stored verdict; the second
// round's reviewer moves the frozen candidate. The refusal at the round
// boundary restores the exact pre-run bytes, so what the store holds after
// the run is the verdict the run found, not a merge its own refusal voids.
func TestExecRestoresThePreRunVerdictWhenTheFrozenCandidateMovesBetweenRounds(t *testing.T) {
	p := newProject()
	preRun := seedPreRunVerdict(t, p)
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"risk"}],"inspection":{"status":"completed","paths":["a.go"]}}`
	// The candidate answers frozen until the first round's verdict lands in
	// the store, and moved from then on: the first round landed and merged,
	// and the re-measure that follows the second round's payment sees the
	// moved candidate.
	moveFrozenAfterVerdictStored(p)

	result := p.run(review.Options{Exec: "revisor", Lens: "risk", Because: "the test buys two draws over a stored verdict", Runs: 2})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a frozen candidate that moved between rounds (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want it to say the frozen candidate changed", result.Message)
	}
	if got := p.files.files[storePath(currentTree)]; string(got) != string(preRun) {
		t.Errorf("the stored verdict is not the pre-run verdict:\nbefore:\n%s\nafter:\n%s", preRun, got)
	}
}

// TestACorrectionVerdictDoesNotInheritThePredecessorsSnapshot: a correction
// merges the predecessor's rows into a verdict for a new tree, and the
// predecessor's digest describes the predecessor's frozen candidate. When
// the incoming answer measured no snapshot -an attached correction- the
// merged verdict carries none, never a digest of bytes it did not judge.
func TestACorrectionVerdictDoesNotInheritThePredecessorsSnapshot(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}

	predecessor, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Snapshot: movedFrozenSnapshot,
		Lenses:   []string{"reliability"},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, correctedTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.files.files[storePath(correctedTree)] = domainreview.Render(predecessor)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Snapshot != "" {
		t.Errorf("snapshot = %q, want none: the correction inherits no digest from the predecessor's candidate", stored.Snapshot)
	}
}

// TestExecNamesTheRestoreFailureWhenTheVerdictStoreCannotBeWrittenBack: a
// frozen-moved refusal is only true once the pre-run file is back in place.
// When the restore write itself fails, the merged verdict stays in the store
// under the pre-move digest, so the refusal must say the store could not be
// restored and name any stored verdict for this tree suspect -never claim
// the store is clean while this run's answers are still in it.
func TestExecNamesTheRestoreFailureWhenTheVerdictStoreCannotBeWrittenBack(t *testing.T) {
	p := newProject()
	preRun := seedPreRunVerdict(t, p)
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"risk"}],"inspection":{"status":"completed","paths":["a.go"]}}`
	moveFrozenAfterVerdictStored(p)

	verdictPath := storePath(currentTree)
	writes := 0
	p.files.failWrite = func(path string) error {
		if path == verdictPath {
			writes++
			if writes >= 2 {
				return errors.New("store is read-only")
			}
		}
		return nil
	}

	result := p.run(review.Options{Exec: "revisor", Lens: "risk", Because: "the test buys the risk lens over a stored verdict"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "could not be restored") {
		t.Errorf("message = %q, want it to name the restore failure", result.Message)
	}
	if !strings.Contains(result.Message, "store is read-only") {
		t.Errorf("message = %q, want the underlying restore error", result.Message)
	}
	if !strings.Contains(result.Message, "suspect") {
		t.Errorf("message = %q, want any stored verdict for this tree named suspect", result.Message)
	}
	if strings.Contains(result.Message, "no verdict was stored") {
		t.Errorf("message = %q, want no clean-store claim while the restore failed", result.Message)
	}
	if got := p.files.files[verdictPath]; string(got) == string(preRun) {
		t.Error("the pre-run bytes are back although the restore write failed")
	}
}

// TestExecNamesTheRestoreFailureWhenTheVerdictStoreCannotRemove: the same
// refusal on the removal branch: the run created the verdict file, the
// candidate moved after the rounds, and removing the file fails. The store
// still holds this run's verdict, and the message says so instead of
// claiming nothing was stored.
func TestExecNamesTheRestoreFailureWhenTheVerdictStoreCannotRemove(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	moveFrozenAfterVerdictStored(p)

	verdictPath := storePath(currentTree)
	p.files.failRemove = func(path string) error {
		if path == verdictPath {
			return errors.New("store is read-only")
		}
		return nil
	}

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "could not be restored") {
		t.Errorf("message = %q, want it to name the restore failure", result.Message)
	}
	if !strings.Contains(result.Message, "suspect") {
		t.Errorf("message = %q, want any stored verdict for this tree named suspect", result.Message)
	}
	if strings.Contains(result.Message, "no verdict was stored") {
		t.Errorf("message = %q, want no clean-store claim while the restore failed", result.Message)
	}
	if _, ok := p.files.files[verdictPath]; !ok {
		t.Error("the verdict this run stored is gone although the restore removal failed")
	}
}

// TestExecRefusesAFailedRoundWhoseReviewerMovedTheFrozenCandidate: round 1
// lands and merges into the stored verdict; by round 2 the frozen candidate
// answers moved and round 2's answer fails. The round-boundary re-measure runs
// after payRound and before any unit is processed, so the move is caught
// before the failed answer is even read, the restore puts the pre-run bytes
// back, and the refusal is the frozen-moved one. No store in this run ever
// happens without its own round's measurement immediately before it: between
// that measurement and storeIn nothing executes the shell (checks are cached
// from before the first round), so a failed round cannot leave answers
// sealed under a digest nobody measured for them.
func TestExecRefusesAFailedRoundWhoseReviewerMovedTheFrozenCandidate(t *testing.T) {
	p := newProject()
	preRun := seedPreRunVerdict(t, p)
	p.shell.script = []fakeAnswer{
		{output: `{"findings":[],"passes":[{"path":"a.go","lens":"risk"}],"inspection":{"status":"completed","paths":["a.go"]}}`},
		{output: "boom: the model did not answer", exitCode: 1},
	}
	moveFrozenAfterVerdictStored(p)

	result := p.run(review.Options{Exec: "revisor", Lens: "risk", Because: "the test buys two draws over a stored verdict", Runs: 2})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want the frozen-moved refusal, not the failed draw's", result.Message)
	}
	if len(p.shell.commands) < 2 {
		t.Errorf("commands = %v, want both rounds paid", p.shell.commands)
	}
	if got := p.files.files[storePath(currentTree)]; string(got) != string(preRun) {
		t.Errorf("the stored verdict is not the pre-run verdict:\nbefore:\n%s\nafter:\n%s", preRun, got)
	}
}

// TestShowPrintsTheSnapshotDigestAStoredVerdictCarries: the sealed digest is
// the proof a reader comes to --show for, so the printed form names it when
// the stored verdict carries one.
func TestShowPrintsTheSnapshotDigestAStoredVerdictCarries(t *testing.T) {
	p := newProject()
	p.files.files[storePath(currentTree)] = []byte(`{"schema":13,"tree":"` + currentTree +
		`","base":"HEAD","reviewer":"first","at":"2026-10-21T20:31:00Z","findings":[],"verdict":"approved","lenses":["reliability"],"snapshot":"` +
		frozenSnapshot + `"}`)

	got := p.run(review.Options{Show: true})

	if got.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "snapshot: "+frozenSnapshot) {
		t.Errorf("--show does not print the sealed snapshot digest:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// keys is the names of the files a run wrote, in the assertion's words: a map of
// bytes prints as a page nobody can read.
func keys(files map[string][]byte) []string {
	out := make([]string, 0, len(files))
	for path := range files {
		out = append(out, path)
	}
	return out
}

// TestTheReviewerGetsTheFrozenTree: exec freezes the tree the verdict names,
// starts the reviewer in that directory, tells the prompt the working directory
// is the candidate without printing its absolute path, and discards it when the
// run ends. A prompt naming no snapshot leaves the reviewer blind; one naming a
// different tree approves bytes it never judged.
func TestTheReviewerGetsTheFrozenTree(t *testing.T) {
	p := newProject()
	p.git.run = filepath.FromSlash("C:/temp/odachi-review-abc")
	p.git.candidateDir = filepath.Join(p.git.run, "candidate")
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if got := p.git.archived; len(got) != 1 || got[0] != currentTree {
		t.Errorf("archived = %v, want the verdict's tree %q", got, currentTree)
	}
	if strings.Contains(p.shell.input, p.git.candidateDir) {
		t.Errorf("the reviewer's prompt carries the absolute frozen path %q:\n%s", p.git.candidateDir, p.shell.input)
	}
	for _, want := range []string{"## The frozen candidate", "working directory", "relative path"} {
		if !strings.Contains(p.shell.input, want) {
			t.Errorf("the reviewer's prompt does not carry %q:\n%s", want, p.shell.input)
		}
	}
	if got := p.git.discarded; len(got) != 1 || got[0] != p.git.run {
		t.Errorf("discarded = %v, want %q", got, p.git.run)
	}
}

// TestAFrozenCandidateIsRequired: a repository that cannot export the tree must
// not start a reviewer that would then read the live worktree instead.
func TestAFrozenCandidateIsRequired(t *testing.T) {
	p := newProject()
	p.git.archiveErr = errors.New("git archive failed")

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Error("the reviewer ran without a frozen candidate")
	}
	if len(p.git.discarded) != 0 {
		t.Error("a failed freeze discarded a directory it never made")
	}
}

// TestACandidateThatCarriesItsOwnRuleIsRefused: the client reads the nearest
// configuration, so a file inside the candidate is discovered after the rule
// odachi writes beside it and wins. A reviewer started over such a candidate
// reads whatever the candidate allows while the verdict still claims a boundary,
// which is the one answer this run may never give: it refuses and names the file.
func TestACandidateThatCarriesItsOwnRuleIsRefused(t *testing.T) {
	p := newProject()
	p.git.run = filepath.FromSlash("C:/temp/odachi-review-abc")
	p.git.candidateDir = filepath.Join(p.git.run, "candidate")
	carried := filepath.Join(p.git.candidateDir, scope.FileName)
	p.files.files[carried] = []byte(`{"permissions": []}`)

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, scope.FileName) {
		t.Errorf("the refusal does not name the file that voids the boundary: %q", result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran over a candidate that voids the boundary: %v", p.shell.commands)
	}
	if got := p.git.discarded; len(got) != 1 || got[0] != p.git.run {
		t.Errorf("discarded = %v, want the whole run %q", got, p.git.run)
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

// TestACleanupFailureIsNamedOnAStoredVerdict: on Windows the removal of the
// frozen copy fails while a stopped reviewer still holds handles, and the copy
// leaks under %TEMP%. The failure is named in the result's Lines — and only
// there: the stored verdict, the message and the exit code are exactly what a
// clean cleanup produced.
func TestACleanupFailureIsNamedOnAStoredVerdict(t *testing.T) {
	baselineProject := newProject()
	baselineProject.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	baseline := baselineProject.run(review.Options{Exec: "revisor"})
	if baseline.Code != review.CodeOK {
		t.Fatalf("baseline code = %d, want 0 (%s)", baseline.Code, baseline.Message)
	}
	baselineStored := baselineProject.files.files[storePath(currentTree)]

	discardErr := errors.New("cannot remove the frozen run: still in use")
	p := newProject()
	p.git.discardErr = discardErr
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a cleanup failure changes no outcome (%s)", result.Code, result.Message)
	}
	if result.Message != baseline.Message {
		t.Errorf("message = %q, want the unchanged %q: the cleanup failure is report-only", result.Message, baseline.Message)
	}
	if got := p.files.files[storePath(currentTree)]; string(got) != string(baselineStored) {
		t.Errorf("the stored verdict changed with a failed cleanup:\nwith failure:\n%s\nclean:\n%s", got, baselineStored)
	}
	want := cleanupLine(p.git.run, discardErr)
	if n := countLine(result.Lines, want); n != 1 {
		t.Errorf("Lines = %q, want exactly one cleanup line %q", result.Lines, want)
	}
}

// TestACleanupFailureIsNamedOnAFrozenMovedRefusal: a refusal is a result too.
// When the candidate moved under the reviewers and the cleanup of that same
// frozen copy also fails, the refusal stands word for word and the cleanup
// line is added beside it — naming both, losing neither.
func TestACleanupFailureIsNamedOnAFrozenMovedRefusal(t *testing.T) {
	discardErr := errors.New("cannot remove the frozen run: still in use")
	p := newProject()
	p.git.discardErr = discardErr
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	p.shell.after = func() {
		p.git.snapshotMoved = true
	}

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a frozen candidate that moved (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "frozen candidate changed") {
		t.Errorf("message = %q, want the frozen-moved refusal intact", result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Error("a verdict was stored over a frozen candidate that moved during the run")
	}
	want := cleanupLine(p.git.run, discardErr)
	if n := countLine(result.Lines, want); n != 1 {
		t.Errorf("Lines = %q, want exactly one cleanup line %q beside the refusal", result.Lines, want)
	}
}
