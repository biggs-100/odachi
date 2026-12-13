package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// floorDiff is a real-shaped diff: two files, two hunks, context lines that
// must not be mistaken for the candidate's own writing.
const floorDiff = `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1,2 +1,4 @@
 package a
+func Nueva() {}
 func Vieja() {}
+// fin
diff --git a/b.go b/b.go
--- a/b.go
+++ b/b.go
@@ -10,1 +10,2 @@
 func B() {}
+func C() { go func() { sync.Mutex{} }() }
`

// TestFloorReadsTheAddedLines: the floor's audit set is the new file's added
// lines. Context lines belong to nobody's citation; a finding that cites them
// cites code this candidate did not write.
func TestFloorReadsTheAddedLines(t *testing.T) {
	floor := review.FloorFor([]string{"a.go", "b.go"}, floorDiff)

	a := review.FloorRow{}
	b := review.FloorRow{}
	for _, row := range floor.Rows {
		switch row.Path {
		case "a.go":
			a = row
		case "b.go":
			b = row
		}
	}

	if !slices.Equal(a.Lines, []int{2, 4}) {
		t.Errorf("a.go lines = %v, want the two added lines 2 and 4", a.Lines)
	}
	if !slices.Equal(b.Lines, []int{11}) {
		t.Errorf("b.go lines = %v, want the added line 11: the hunk starts at 10", b.Lines)
	}
}

// TestFloorDoesNotReadAnAddedLineAsAFileHeader: inside a hunk, a line that
// starts with "+++ " is the candidate's own writing -its content begins with
// "++ "— not the next file's header. Reading it as a header ends the hunk,
// invents a file, and drops every added line after it: the audit set loses
// exactly the lines a finding may cite.
func TestFloorDoesNotReadAnAddedLineAsAFileHeader(t *testing.T) {
	diff := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1,1 +1,3 @@
 package a
+++ go func() { sync.Mutex{} }()
+func Despues() {}
`
	floor := review.FloorFor([]string{"a.go"}, diff)

	if len(floor.Rows) != 1 {
		t.Fatalf("rows = %+v, want one row for a.go: an added line opened a file", floor.Rows)
	}
	row := floor.Rows[0]
	if row.Path != "a.go" {
		t.Errorf("row path = %q, want a.go", row.Path)
	}
	if !slices.Equal(row.Lines, []int{2, 3}) {
		t.Errorf("a.go lines = %v, want the two added lines 2 and 3", row.Lines)
	}
	if !slices.Contains(row.Signals, "concurrency") {
		t.Errorf("a.go signals = %v, want concurrency from the line that looks like a header", row.Signals)
	}
}

// TestFloorSurvivesADeletedFile: a deletion is `+++ /dev/null` plus a hunk of
// removed lines. That hunk has no row to spend its counts on, so entering it
// would strand the parser inside it and lose every file after the deletion -
// the audit set of a later file vanishing because an earlier one was removed.
func TestFloorSurvivesADeletedFile(t *testing.T) {
	diff := `diff --git a/viejo.go b/viejo.go
deleted file mode 100644
--- a/viejo.go
+++ /dev/null
@@ -1,2 +0,0 @@
-func Vieja() {}
-func Otra() {}
diff --git a/nuevo.go b/nuevo.go
--- a/nuevo.go
+++ b/nuevo.go
@@ -1,1 +1,2 @@
 package nuevo
+func Nueva() { go func() {}() }
`
	floor := review.FloorFor([]string{"nuevo.go"}, diff)

	if len(floor.Rows) != 1 {
		t.Fatalf("rows = %+v, want only the file after the deletion", floor.Rows)
	}
	row := floor.Rows[0]
	if row.Path != "nuevo.go" {
		t.Errorf("row path = %q, want nuevo.go", row.Path)
	}
	if !slices.Equal(row.Lines, []int{2}) {
		t.Errorf("nuevo.go lines = %v, want its added line 2", row.Lines)
	}
	if !slices.Contains(row.Signals, "concurrency") {
		t.Errorf("nuevo.go signals = %v, want concurrency", row.Signals)
	}
}

// TestFloorNamesTheSignals: the floor reads the added lines with a fixed
// vocabulary and says which categories they touch — the same categories the
// lenses exist for. Deterministic, no model, no filesystem.
func TestFloorNamesTheSignals(t *testing.T) {
	floor := review.FloorFor([]string{"a.go", "b.go"}, floorDiff)
	for _, row := range floor.Rows {
		switch row.Path {
		case "a.go":
			if len(row.Signals) != 0 {
				t.Errorf("a.go signals = %v, want none: a plain function and a comment say nothing", row.Signals)
			}
		case "b.go":
			if !slices.Contains(row.Signals, "concurrency") {
				t.Errorf("b.go signals = %v, want concurrency: the added line spawns a goroutine and takes a mutex", row.Signals)
			}
		}
	}
}

// TestFloorClassFollowsTheAssessment: the report says the class the lenses
// were chosen from. A document stays passive; ordinary code whose added lines
// carry a raised category reports full.
func TestFloorClassFollowsTheAssessment(t *testing.T) {
	docs := review.FloorFor([]string{"docs/notas.md"}, floorDiff)
	if docs.Class != review.Passive {
		t.Errorf("floor class for a doc = %q, want passive", docs.Class)
	}

	code := review.FloorFor([]string{"a.go", "b.go"}, floorDiff)
	if code.Class != review.Full {
		t.Errorf("floor class for code with a goroutine = %q, want full: content raises the path class", code.Class)
	}
}

// TestEarnedBlockingNeedsACitation: a finding that can block must cite the
// candidate's own writing or its immediate context. Without that citation it
// goes down one tier — blocking is earned, never declared.
func TestEarnedBlockingNeedsACitation(t *testing.T) {
	floor := review.FloorFor([]string{"a.go", "b.go"}, floorDiff)
	findings := []review.Finding{
		{Path: "a.go", Line: 2, Severity: review.Critical, Causal: true, Why: "cita una linea cambiada"},
		{Path: "a.go", Line: 20, Severity: review.Critical, Causal: true, Why: "cita lejos"},
		{Path: "a.go", Line: 0, Severity: review.Blocker, Causal: true, Why: "no cita nada"},
		{Path: "a.go", Line: 4, Severity: review.Warning, Causal: true, Why: "no bloquea, no baja"},
		{Path: "a.go", Line: 20, Severity: review.Suggestion, Causal: true, Why: "no bloquea, no baja"},
		{Path: "a.go", Line: 20, Severity: review.Critical, Causal: false, Why: "ya estaba, no bloquea"},
		{Path: "otro.go", Line: 20, Severity: review.Critical, Causal: true, Why: "no esta en el piso"},
		{Path: "a.go", Line: 7, Severity: review.Critical, Causal: true, Why: "cita el contexto inmediato"},
	}

	earned, downgraded := review.Earned(findings, floor)

	want := []review.Severity{review.Critical, review.Warning, review.Critical, review.Warning, review.Suggestion, review.Critical, review.Critical, review.Critical}
	for i, severity := range want {
		if earned[i].Severity != severity {
			t.Errorf("finding %d (%s) = %s, want %s", i+1, findings[i].Why, earned[i].Severity, severity)
		}
	}
	if downgraded != 2 {
		t.Errorf("downgraded = %d, want 2: the ones that cannot cite and can block", downgraded)
	}
}

// TestAFloorWithNoRowsJudgesNothing: a diff the floor cannot read (binary, or
// a test fixture that is not a diff) never downgrades a finding. Silence is not
// evidence of an uncited finding.
func TestAFloorWithNoRowsJudgesNothing(t *testing.T) {
	floor := review.FloorFor([]string{"a.go"}, "Binary files a/x.png and b/x.png differ\n")
	findings := []review.Finding{
		{Path: "a.go", Line: 40, Severity: review.Critical, Causal: true, Why: "no hay piso que lo juzgue"},
	}

	earned, downgraded := review.Earned(findings, floor)
	if downgraded != 0 || earned[0].Severity != review.Critical {
		t.Errorf("severity = %s, downgraded = %d; want the finding untouched", earned[0].Severity, downgraded)
	}
}

// TestFloorRecordsAHitPerTermForEverySignalClass: the scan keeps the evidence
// its categories came from -signal, matched term and new-file line- for every
// class in the vocabulary, so a reason can name what fired without ever
// carrying the added line's own content. One hit per (signal, term) per file:
// the first occurrence wins and a repeat adds nothing.
func TestFloorRecordsAHitPerTermForEverySignalClass(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +2,7 @@\n package a\n+var password = \"hunter2\"\n+var password = again()\n+func C() { go func() {}() }\n+var _ = http.Get\n+panic(err)\n+time.Sleep(0)\n"
	floor := review.FloorFor([]string{"a.go"}, diff)
	row, ok := floor.Row("a.go")
	if !ok {
		t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
	}
	want := []review.SignalHit{
		{Signal: "secrets", Term: "password", Line: 3},
		{Signal: "concurrency", Term: "go func", Line: 5},
		{Signal: "network", Term: "http.", Line: 6},
		{Signal: "failure", Term: "panic(", Line: 7},
		{Signal: "time", Term: "time.sleep", Line: 8},
	}
	if !slices.Equal(row.Hits, want) {
		t.Errorf("a.go hits = %+v, want %+v", row.Hits, want)
	}
}

// TestFloorLinesAreCompressedForReading: the prompt says what to cite in a
// shape a human and a model read the same way.
func TestFloorLinesAreCompressedForReading(t *testing.T) {
	got := review.FloorLines([]int{1, 2, 3, 7, 9, 10})
	if got != "1-3, 7, 9-10" {
		t.Errorf("lines = %q, want the compressed ranges", got)
	}
	if text := strings.Join([]string{got}, ""); strings.Contains(text, "  ") {
		t.Errorf("lines = %q, want no double separators", got)
	}
}
