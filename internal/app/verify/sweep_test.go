package verify_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/verify"
)

// sweptLine is the one line a sweep of stale frozen candidates adds to a
// result, in the words both frozen-copy lanes use: how many leftovers the
// temp folder lost, and which ones. It lives in the test so the wording is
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
// the next verification is the run that can take it — once, before it
// freezes its own, and naming what it removed. The naming is report-only,
// like a failed cleanup: the stored record, the message and the code are
// the ones a run with nothing to sweep produced.
func TestExecNamesTheStaleCandidateItSweptBeforeFreezing(t *testing.T) {
	baselineFiles := newFakeFiles()
	baseline := verify.Run(options(), baselineFiles, &fakeGit{tree: tree}, &fakeShell{stdout: answer("")})
	if baseline.Code != verify.CodeOK {
		t.Fatalf("baseline Code = %d, want %d (%s)", baseline.Code, verify.CodeOK, baseline.Message)
	}
	baselineStored := baselineFiles.files[storedRecordPath()]

	stale := filepath.FromSlash("C:/temp/odachi-review-stale")
	files := newFakeFiles()
	git := &fakeGit{tree: tree, swept: []string{stale}}
	result := verify.Run(options(), files, git, &fakeShell{stdout: answer("")})

	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d (%s)", result.Code, verify.CodeOK, result.Message)
	}
	if result.Message != baseline.Message {
		t.Errorf("Message = %q, want the unchanged %q: the sweep is report-only", result.Message, baseline.Message)
	}
	if got := files.files[storedRecordPath()]; got != baselineStored {
		t.Errorf("the stored record changed with a sweep:\nwith sweep:\n%s\nclean:\n%s", got, baselineStored)
	}
	if n := countLine(result.Lines, sweptLine([]string{stale})); n != 1 {
		t.Errorf("Lines = %q, want exactly one sweep line naming %q", result.Lines, stale)
	}
	if git.sweptCalls != 1 {
		t.Errorf("sweeps = %d, want one per run", git.sweptCalls)
	}
	if git.sweptCallsAtFreeze != 1 {
		t.Errorf("sweeps at freeze = %d, want the sweep to happen before the candidate is made", git.sweptCallsAtFreeze)
	}
}

// TestExecAddsNoSweepLineWhenNothingWasStale: the happy path stays quiet —
// a run with no leftovers to take says nothing about sweeping, because a
// line announced on every verification would train the reader to skip the
// one that matters.
func TestExecAddsNoSweepLineWhenNothingWasStale(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}

	result := verify.Run(options(), files, git, &fakeShell{stdout: answer("")})

	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d (%s)", result.Code, verify.CodeOK, result.Message)
	}
	for _, line := range result.Lines {
		if strings.Contains(line, "swept") {
			t.Errorf("Lines = %q, want no sweep line when nothing was swept", result.Lines)
		}
	}
	if git.sweptCalls != 1 {
		t.Errorf("sweeps = %d, want the one sweep every frozen run makes", git.sweptCalls)
	}
}
