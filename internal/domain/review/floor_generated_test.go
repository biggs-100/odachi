package review_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// floorAddedDiff is one ordinary-shaped diff for path carrying exactly the
// added lines given, under one context line.
func floorAddedDiff(path string, added ...string) string {
	var diff strings.Builder
	diff.WriteString("diff --git a/" + path + " b/" + path + "\n")
	diff.WriteString("--- a/" + path + "\n")
	diff.WriteString("+++ b/" + path + "\n")
	fmt.Fprintf(&diff, "@@ -1,1 +1,%d @@\n", 1+len(added))
	diff.WriteString(" package x\n")
	for _, line := range added {
		diff.WriteString("+" + line + "\n")
	}
	return diff.String()
}

// TestFloorIgnoresABareTokenWordInOrdinaryCode: the generic word alone is
// prose, not a credential - a comment naming a token bucket must not raise
// the secrets signal or the class.
func TestFloorIgnoresABareTokenWordInOrdinaryCode(t *testing.T) {
	diff := floorAddedDiff("a.go", "// the token bucket refills over time")

	floor := review.FloorFor([]string{"a.go"}, diff)

	row, ok := floor.Row("a.go")
	if !ok {
		t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
	}
	if slices.Contains(row.Signals, "secrets") {
		t.Errorf("a.go signals = %v, want no secrets from a bare generic word", row.Signals)
	}
	if floor.Class != review.Focused {
		t.Errorf("floor class = %q, want focused: a bare word raises nothing", floor.Class)
	}
}

// TestFloorReadsCredentialContextAsSecrets: a generic credential word with
// its assignment form - separator after the word, quoted or not - is a
// credential, and raises the signal and the class.
func TestFloorReadsCredentialContextAsSecrets(t *testing.T) {
	for _, tc := range []struct {
		name string
		line string
		term string
	}{
		{name: "assignment with quoted value", line: `var token = "abc123"`, term: "token"},
		{name: "json colon with quoted value", line: `"password": "hunter2"`, term: "password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			floor := review.FloorFor([]string{"a.go"}, floorAddedDiff("a.go", tc.line))

			row, ok := floor.Row("a.go")
			if !ok {
				t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
			}
			if !slices.Contains(row.Signals, "secrets") {
				t.Errorf("a.go signals = %v, want secrets from %q", row.Signals, tc.line)
			}
			if floor.Class != review.Full {
				t.Errorf("floor class = %q, want full: a credential with context raises it", floor.Class)
			}
			found := false
			for _, hit := range row.Hits {
				if hit.Signal == "secrets" && hit.Term == tc.term {
					found = true
				}
			}
			if !found {
				t.Errorf("a.go hits = %+v, want a secrets hit for term %q", row.Hits, tc.term)
			}
		})
	}
}

// TestFloorReadsCredentialFormsWithoutAStructureBeforeTheSeparator: the
// context grammar is wider than word-separator - a quoted value right after
// the word, an identifier that continues past the word before its separator,
// and quotes/brackets intervening before the separator are all credential
// context, and each raises the signal and the class.
func TestFloorReadsCredentialFormsWithoutAStructureBeforeTheSeparator(t *testing.T) {
	for _, tc := range []struct{ name, line string }{
		{name: "quoted value no separator", line: `token 'abc123'`},
		{name: "screaming identifier continuation", line: `SECRET_KEY = 'x'`},
		{name: "camel identifier continuation", line: `secretKey = 'x'`},
		{name: "token value identifier", line: `tokenValue = 'x'`},
		{name: "environ bracket", line: `os.environ['TOKEN'] = 'x'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			floor := review.FloorFor([]string{"a.go"}, floorAddedDiff("a.go", tc.line))

			row, ok := floor.Row("a.go")
			if !ok {
				t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
			}
			if !slices.Contains(row.Signals, "secrets") {
				t.Errorf("a.go signals = %v, want secrets from %q", row.Signals, tc.line)
			}
			if floor.Class != review.Full {
				t.Errorf("floor class = %q, want full: %q is credential context", floor.Class, tc.line)
			}
		})
	}
}

// TestFloorIgnoresGenericWordsInProseWithoutCredentialContext: broadening
// the grammar must not resurrect the bare word - prose that merely names or
// pluralizes the word, with ordinary words after it, stays silent.
func TestFloorIgnoresGenericWordsInProseWithoutCredentialContext(t *testing.T) {
	for _, tc := range []struct{ name, line string }{
		{name: "bare word in prose", line: "// the token"},
		{name: "word then prose verb", line: "the token is a string"},
		{name: "plural then prose", line: "tokens are listed here"},
		{name: "word list", line: "token, secret and password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			floor := review.FloorFor([]string{"a.go"}, floorAddedDiff("a.go", tc.line))

			row, ok := floor.Row("a.go")
			if !ok {
				t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
			}
			if slices.Contains(row.Signals, "secrets") {
				t.Errorf("a.go signals = %v, want no secrets from prose %q", row.Signals, tc.line)
			}
			if floor.Class != review.Focused {
				t.Errorf("floor class = %q, want focused: prose raises nothing", floor.Class)
			}
		})
	}
}

// TestFloorStillReadsACompoundCredentialNameBare: api_key and its kin are
// credential context by themselves - the name is the assignment's subject,
// so no separator is owed.
func TestFloorStillReadsACompoundCredentialNameBare(t *testing.T) {
	floor := review.FloorFor([]string{"a.go"}, floorAddedDiff("a.go", "var k = settings.api_key"))

	row, ok := floor.Row("a.go")
	if !ok {
		t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
	}
	if !slices.Contains(row.Signals, "secrets") {
		t.Errorf("a.go signals = %v, want secrets from a bare compound name", row.Signals)
	}
	if floor.Class != review.Full {
		t.Errorf("floor class = %q, want full", floor.Class)
	}
}

// generatedSignalLine carries both a credential with context and a
// concurrency cue: in ordinary code it raises both signals.
const generatedSignalLine = `var token = "abc123"; go func() { _ = sync.Mutex{} }`

// TestFloorDropsGeneratedRowsEntirely: a generated file contributes no floor
// signals at all - not secrets, not concurrency - whether the catalog
// recognizes it by path or by its standard header, exactly like a plumbing
// row is dropped.
func TestFloorDropsGeneratedRowsEntirely(t *testing.T) {
	for _, tc := range []struct {
		name  string
		path  string
		added []string
	}{
		{name: "dist path", path: "dist/bundle.js", added: []string{generatedSignalLine}},
		{name: "header marked ordinary path", path: "src/widget.go", added: []string{
			"// Code generated by widgetgen. DO NOT EDIT.",
			generatedSignalLine,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			floor := review.FloorFor([]string{tc.path}, floorAddedDiff(tc.path, tc.added...))

			if row, ok := floor.Row(tc.path); ok {
				t.Errorf("floor kept a row for generated %s: %+v, want it dropped like plumbing", tc.path, row)
			}
			if floor.Class != review.Focused {
				t.Errorf("floor class = %q, want focused: generated rows raise nothing", floor.Class)
			}
		})
	}
}

// TestFloorReadsTheSameSignalLinesInAnOrdinaryFile: the drop is by
// convention, not by content - the same lines under an ordinary path are
// the candidate's own writing and still signal.
func TestFloorReadsTheSameSignalLinesInAnOrdinaryFile(t *testing.T) {
	floor := review.FloorFor([]string{"src/widget.go"}, floorAddedDiff("src/widget.go", generatedSignalLine))

	row, ok := floor.Row("src/widget.go")
	if !ok {
		t.Fatalf("floor has no row for src/widget.go: %+v", floor.Rows)
	}
	for _, signal := range []string{"secrets", "concurrency"} {
		if !slices.Contains(row.Signals, signal) {
			t.Errorf("src/widget.go signals = %v, want %s from the same lines in ordinary code", row.Signals, signal)
		}
	}
	if floor.Class != review.Full {
		t.Errorf("floor class = %q, want full", floor.Class)
	}
}

// TestFloorIgnoresCredentialContextInALineOverTheThreshold: the 0493 guard
// precedes context logic - a line over 500 chars is ignored by the secrets
// heuristic even when it carries an assignment, while it stays audited.
func TestFloorIgnoresCredentialContextInALineOverTheThreshold(t *testing.T) {
	content := `token = "` + strings.Repeat("x", 501-len(`token = ""`)) + `"`
	if got := len([]rune(content)); got != 501 {
		t.Fatalf("fixture line is %d chars, want 501", got)
	}
	floor := review.FloorFor([]string{"a.go"}, floorAddedDiff("a.go", content))

	row, ok := floor.Row("a.go")
	if !ok {
		t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
	}
	if !slices.Equal(row.Lines, []int{2}) {
		t.Errorf("a.go lines = %v, want the long added line still audited", row.Lines)
	}
	if slices.Contains(row.Signals, "secrets") {
		t.Errorf("a.go signals = %v, want no secrets from a line over the threshold", row.Signals)
	}
	if floor.Class != review.Focused {
		t.Errorf("floor class = %q, want focused", floor.Class)
	}
}
