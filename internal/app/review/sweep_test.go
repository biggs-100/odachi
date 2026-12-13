package review_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
)

// sweptLine is the one line a sweep of stale frozen candidates adds to a
// result, in the words the exec lanes use: how many leftovers the temp
// folder lost, and which ones. It lives in the test so the wording is
// pinned, not emergent.
func sweptLine(paths []string) string {
	noun := "candidates"
	if len(paths) == 1 {
		noun = "candidate"
	}
	return "swept " + strconv.Itoa(len(paths)) + " stale frozen " + noun + " in the temp folder: " + strings.Join(paths, ", ")
}

// TestExecNamesTheStaleCandidateItSweptBeforeFreezing: a cleanup an earlier
// run could not finish leaves its frozen candidate in the temp folder, and
// the next review is the run that can take it — once, before it freezes its
// own, and naming what it removed. The naming is report-only, like a failed
// cleanup: the stored verdict, the message and the code are the ones a run
// with nothing to sweep produced.
func TestExecNamesTheStaleCandidateItSweptBeforeFreezing(t *testing.T) {
	baselineProject := newProject()
	baselineProject.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	baseline := baselineProject.run(review.Options{Exec: "revisor"})
	if baseline.Code != review.CodeOK {
		t.Fatalf("baseline code = %d, want 0 (%s)", baseline.Code, baseline.Message)
	}
	baselineStored := baselineProject.files.files[storePath(currentTree)]

	stale := filepath.FromSlash("C:/temp/odachi-review-stale")
	p := newProject()
	p.git.swept = []string{stale}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if result.Message != baseline.Message {
		t.Errorf("message = %q, want the unchanged %q: the sweep is report-only", result.Message, baseline.Message)
	}
	if got := p.files.files[storePath(currentTree)]; string(got) != string(baselineStored) {
		t.Errorf("the stored verdict changed with a sweep:\nwith sweep:\n%s\nclean:\n%s", got, baselineStored)
	}
	if n := countLine(result.Lines, sweptLine([]string{stale})); n != 1 {
		t.Errorf("Lines = %q, want exactly one sweep line naming %q", result.Lines, stale)
	}
	if p.git.sweptCalls != 1 {
		t.Errorf("sweeps = %d, want one per run", p.git.sweptCalls)
	}
	if p.git.sweptCallsAtFreeze != 1 {
		t.Errorf("sweeps at freeze = %d, want the sweep to happen before the candidate is made", p.git.sweptCallsAtFreeze)
	}
}

// TestExecNamesEveryStaleCandidateItSwept: leftovers accumulate one per
// failed cleanup, so a sweep that takes several names the count and every
// path it removed — a line that only said "some" would leave the human
// unable to tell what the temp folder lost.
func TestExecNamesEveryStaleCandidateItSwept(t *testing.T) {
	stale := []string{
		filepath.FromSlash("C:/temp/odachi-review-first"),
		filepath.FromSlash("C:/temp/odachi-review-second"),
	}
	p := newProject()
	p.git.swept = stale
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if n := countLine(result.Lines, sweptLine(stale)); n != 1 {
		t.Errorf("Lines = %q, want exactly one sweep line naming both leftovers and their count", result.Lines)
	}
}

// TestExecAddsNoSweepLineWhenNothingWasStale: the happy path stays quiet —
// a run with no leftovers to take says nothing about sweeping, because a
// line announced on every review would train the reader to skip the one
// that matters.
func TestExecAddsNoSweepLineWhenNothingWasStale(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	for _, line := range result.Lines {
		if strings.Contains(line, "swept") {
			t.Errorf("Lines = %q, want no sweep line when nothing was swept", result.Lines)
		}
	}
	if p.git.sweptCalls != 1 {
		t.Errorf("sweeps = %d, want the one sweep every frozen run makes", p.git.sweptCalls)
	}
}

// TestExecNamesTheStaleCandidatesItSweptOnAFrozenMovedRefusal: a refusal is
// a result too. When the candidate moved under the reviewers, the sweep
// this run already made is still named beside the refusal — naming both,
// losing neither, the same promise a failed cleanup keeps.
func TestExecNamesTheStaleCandidatesItSweptOnAFrozenMovedRefusal(t *testing.T) {
	stale := filepath.FromSlash("C:/temp/odachi-review-stale")
	p := newProject()
	p.git.swept = []string{stale}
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
	if n := countLine(result.Lines, sweptLine([]string{stale})); n != 1 {
		t.Errorf("Lines = %q, want exactly one sweep line beside the refusal", result.Lines)
	}
}

// TestFillExecNamesTheStaleCandidatesItSwept: a fill freezes a candidate
// exactly like an exec run, so it sweeps the same way — once, before its
// freeze, and named — while the attach that kept the answer froze nothing
// and swept nothing.
func TestFillExecNamesTheStaleCandidatesItSwept(t *testing.T) {
	stale := filepath.FromSlash("C:/temp/odachi-review-stale")
	p := fillProject()
	p.git.swept = []string{stale}
	attachRefusedFill(t, p)
	if p.git.sweptCalls != 0 {
		t.Fatalf("sweeps after attach = %d, want 0: no freeze, no sweep", p.git.sweptCalls)
	}

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if n := countLine(result.Lines, sweptLine([]string{stale})); n != 1 {
		t.Errorf("Lines = %q, want exactly one sweep line naming %q", result.Lines, stale)
	}
	if p.git.sweptCalls != 1 || p.git.sweptCallsAtFreeze != 1 {
		t.Errorf("sweeps = %d (%d at freeze), want one fill sweep before the freeze", p.git.sweptCalls, p.git.sweptCallsAtFreeze)
	}
}
