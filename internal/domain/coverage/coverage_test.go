package coverage_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/coverage"
)

// TestParseReadsBlocksAndCounts: a cover profile is one block per line -the
// range it instruments and how many times that range ran- grouped by file.
func TestParseReadsBlocksAndCounts(t *testing.T) {
	profile, err := coverage.Parse([]byte("mode: set\n" +
		"example.com/m/a.go:1.1,3.10 2 1\n" +
		"example.com/m/a.go:5.2,6.3 1 0\n" +
		"example.com/m/b.go:1.1,2.2 1 4\n"))
	if err != nil {
		t.Fatalf("Parse = %v, want no error", err)
	}

	want := coverage.Profile{
		"example.com/m/a.go": {{StartLine: 1, EndLine: 3, Count: 1}, {StartLine: 5, EndLine: 6, Count: 0}},
		"example.com/m/b.go": {{StartLine: 1, EndLine: 2, Count: 4}},
	}
	if !reflect.DeepEqual(profile, want) {
		t.Errorf("Parse = %+v, want %+v", profile, want)
	}
}

// TestParseRefusesALineItCannotRead: half a profile is not a measurement, and a
// parser that skipped a broken line would report a percentage over less code
// than the command actually ran.
func TestParseRefusesALineItCannotRead(t *testing.T) {
	for name, line := range map[string]string{
		"one field":     "example.com/m/a.go:1.1,3.10\n",
		"no line range": "example.com/m/a.go 2 1\n",
		"a word count":  "example.com/m/a.go:1.1,3.10 2 many\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := coverage.Parse([]byte("mode: set\n" + line)); err == nil {
				t.Fatalf("Parse(%q) = %+v, want a refusal", line, got)
			}
		})
	}
}

// TestParseOfAModeOnlyProfileIsEmpty: a package with no statements writes the
// mode line alone, and that is an empty profile, not a broken one.
func TestParseOfAModeOnlyProfileIsEmpty(t *testing.T) {
	profile, err := coverage.Parse([]byte("mode: atomic\n"))
	if err != nil {
		t.Fatalf("Parse = %v, want no error", err)
	}
	if len(profile) != 0 {
		t.Errorf("Parse = %+v, want an empty profile", profile)
	}
}

// TestParseDiffKeepsOnlyAddedLines: the measurement is about the candidate's
// new lines, so a context line and a removed line are not changed lines, and the
// "+++" header is a file name rather than content.
func TestParseDiffKeepsOnlyAddedLines(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n" +
		"--- a/a.go\n" +
		"+++ b/a.go\n" +
		"@@ -1,2 +1,3 @@\n" +
		" context\n" +
		"-removed\n" +
		"+added one\n" +
		"+added two\n"
	got := coverage.ParseDiff(diff)
	want := coverage.Diff{"a.go": {2, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseDiff = %+v, want %+v", got, want)
	}
}

// TestParseDiffFollowsEveryHunkAndFile: the new line number restarts at each
// hunk header and the file changes at each "+++" header, so a later hunk is not
// measured at the first one's offset.
func TestParseDiffFollowsEveryHunkAndFile(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n" +
		"--- a/a.go\n" +
		"+++ b/a.go\n" +
		"@@ -10,1 +10,1 @@\n" +
		"-old\n" +
		"+ten\n" +
		"@@ -20,0 +21,2 @@\n" +
		"+twenty one\n" +
		"+twenty two\n" +
		"diff --git a/b.go b/b.go\n" +
		"--- a/b.go\n" +
		"+++ b/b.go\n" +
		"@@ -1 +1 @@\n" +
		"-old\n" +
		"+one\n"
	got := coverage.ParseDiff(diff)
	want := coverage.Diff{"a.go": {10, 21, 22}, "b.go": {1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseDiff = %+v, want %+v", got, want)
	}
}

// TestParseDiffReadsAnAddedLineThatLooksLikeAHeader: a line of content can begin
// with "++", and inside a hunk it is content, not the file header it resembles.
func TestParseDiffReadsAnAddedLineThatLooksLikeAHeader(t *testing.T) {
	diff := "--- a/a.go\n+++ b/a.go\n@@ -1 +1,2 @@\n-old\n+++ this is content\n+more\n"
	got := coverage.ParseDiff(diff)
	want := coverage.Diff{"a.go": {1, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseDiff = %+v, want %+v", got, want)
	}
}

// TestMeasureCountsOnlyInstrumentedChangedLines: a changed line outside every
// instrumented block is not executable, a line inside a block that never ran is
// uncovered, and one inside a block that ran is covered.
func TestMeasureCountsOnlyInstrumentedChangedLines(t *testing.T) {
	profile := coverage.Profile{
		"example.com/m/a.go": {
			{StartLine: 1, EndLine: 3, Count: 1},
			{StartLine: 4, EndLine: 5, Count: 0},
		},
	}
	diff := coverage.Diff{"a.go": {2, 4, 6}}

	got := coverage.Measure(profile, diff)
	if got.Executable != 2 || got.Covered != 1 {
		t.Errorf("Measure = %+v, want 1 covered of 2 executable", got)
	}
	if percent := got.Percent(); percent != 50 {
		t.Errorf("Percent = %v, want 50", percent)
	}
	want := []coverage.Position{{File: "a.go", Line: 4}}
	if !reflect.DeepEqual(got.Uncovered, want) {
		t.Errorf("Uncovered = %+v, want %+v", got.Uncovered, want)
	}
}

// TestMeasureMatchesTheModulesLongPath: the profile names a file by import path
// and the diff by repository path; the shorter one is the same file when it is
// the tail of the longer, at a path boundary.
func TestMeasureMatchesTheModulesLongPath(t *testing.T) {
	profile := coverage.Profile{
		"github.com/biggs-100/odachi/internal/app/review/checks.go": {{StartLine: 10, EndLine: 10, Count: 0}},
		"github.com/biggs-100/odachi/elsewhere/checks.go":           {{StartLine: 10, EndLine: 10, Count: 1}},
	}
	got := coverage.Measure(profile, coverage.Diff{"internal/app/review/checks.go": {10}})
	if got.Executable != 1 || got.Covered != 0 {
		t.Errorf("Measure = %+v, want the repository path matched once and uncovered", got)
	}
}

// TestMeasureIsFullWhenNothingExecutableChanged: a change with no executable
// line -a comment, a document, a blank line- is fully covered by definition, so
// a floor never fails on a diff that has nothing to execute.
func TestMeasureIsFullWhenNothingExecutableChanged(t *testing.T) {
	profile := coverage.Profile{"a.go": {{StartLine: 1, EndLine: 2, Count: 0}}}
	got := coverage.Measure(profile, coverage.Diff{"a.go": {9}})
	if got.Executable != 0 {
		t.Errorf("Executable = %d, want 0", got.Executable)
	}
	if percent := got.Percent(); percent != 100 {
		t.Errorf("Percent = %v, want 100", percent)
	}
	if len(got.Uncovered) != 0 {
		t.Errorf("Uncovered = %+v, want none", got.Uncovered)
	}
}

// TestParseReportsTheLineItCouldNotRead: the refusal is the repair instruction,
// so it names the line a human can open.
func TestParseReportsTheLineItCouldNotRead(t *testing.T) {
	_, err := coverage.Parse([]byte("mode: set\nnonsense\n"))
	if err == nil {
		t.Fatal("Parse accepted a broken line")
	}
	if !strings.Contains(err.Error(), "2") {
		t.Errorf("the refusal %q does not name the line", err)
	}
}
