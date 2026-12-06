package skilleval

import (
	"strings"
	"testing"
	"testing/fstest"
)

// TestLoadRefusesAResponseItCannotQuote: the response reaches the arm inside
// a shell command, quoted by wrapping alone, so a quote, a percent or a
// newline in it would mangle the answer silently. The corpus refuses it at
// load instead of letting a draw fail for a reason that has nothing to do
// with the skill (0433's review).
func TestLoadRefusesAResponseItCannotQuote(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"testdata/exams/x/task.md":          {Data: []byte("work\n")},
		"testdata/exams/x/key.json":         {Data: []byte(`{"behaviours":[{"id":"asks-instead","label":"asked","check":"command-runs","command":"odachi ask"}]}`)},
		"testdata/exams/x/project/brief.md": {Data: []byte("# x\n")},
		"testdata/exams/x/respond.txt":      {Data: []byte("answers \"zero\"\n")},
	}
	_, err := load(fsys, "x")
	if err == nil {
		t.Fatal("load accepted a response it cannot quote safely")
	}
	if !strings.Contains(err.Error(), RespondFile) {
		t.Errorf("the refusal does not name %s: %v", RespondFile, err)
	}
}

// TestLoadRefusesAnEmptyResponse: a respond.txt that says nothing would load
// as no response at all, and the tirada would silently reproduce the asking
// that never triggers -an exam that carries the file must say something
// (0433's review).
func TestLoadRefusesAnEmptyResponse(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"testdata/exams/x/task.md":          {Data: []byte("work\n")},
		"testdata/exams/x/key.json":         {Data: []byte(`{"behaviours":[{"id":"asks-instead","label":"asked","check":"command-runs","command":"odachi ask"}]}`)},
		"testdata/exams/x/project/brief.md": {Data: []byte("# x\n")},
		"testdata/exams/x/respond.txt":      {Data: []byte("\n")},
	}
	_, err := load(fsys, "x")
	if err == nil {
		t.Fatal("load accepted an empty response")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Errorf("the refusal does not say the response is empty: %v", err)
	}
}
