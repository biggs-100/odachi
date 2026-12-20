package flaky_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/flaky"
)

// TestParseReadsTheDocumentedShape: the file is a list of [[flaky]] tables,
// each with the test name and the reason it is quarantined. This is the shape
// odd/flaky.toml documents, and the one every test below builds on.
func TestParseReadsTheDocumentedShape(t *testing.T) {
	data := `# the quarantine list
[[flaky]]
test    = "TestClock"
because = "depends on the machine clock"

[[flaky]]
test = "TestNetwork"
because = "the runner has no network"
`
	got, err := flaky.Parse([]byte(data))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []flaky.Entry{
		{Test: "TestClock", Because: "depends on the machine clock"},
		{Test: "TestNetwork", Because: "the runner has no network"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Parse = %#v, want %#v", got, want)
	}
}

// TestParseAnEmptyFileDeclaresNothing: a missing file means no quarantine, so
// an empty one -or one with only the commented example- must mean the same and
// never an error.
func TestParseAnEmptyFileDeclaresNothing(t *testing.T) {
	for _, data := range []string{"", "# [[flaky]]\n# test = \"TestClock\"\n", "\n\n"} {
		got, err := flaky.Parse([]byte(data))
		if err != nil {
			t.Errorf("Parse(%q): %v", data, err)
		}
		if len(got) != 0 {
			t.Errorf("Parse(%q) = %#v, want no entries", data, got)
		}
	}
}

// TestParseNormalizesCRLF: the file is edited on every platform, and a Windows
// checkout must not turn every line into an unknown one.
func TestParseNormalizesCRLF(t *testing.T) {
	data := "[[flaky]]\r\ntest = \"TestClock\"\r\nbecause = \"clock\"\r\n"
	got, err := flaky.Parse([]byte(data))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got) != 1 || got[0].Test != "TestClock" {
		t.Errorf("Parse = %#v, want one TestClock entry", got)
	}
}

// TestParseReadsALiteralString: TOML's other string kind has no escapes, and a
// because written with it must read exactly like a basic one.
func TestParseReadsALiteralString(t *testing.T) {
	got, err := flaky.Parse([]byte("[[flaky]]\ntest = 'TestClock'\nbecause = 'C:\\temp is literal'\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []flaky.Entry{{Test: "TestClock", Because: "C:\\temp is literal"}}
	if !slices.Equal(got, want) {
		t.Errorf("Parse = %#v, want %#v", got, want)
	}
}

// TestParseRefusesWhatItCannotUnderstand: a typo that decoded in silence would
// quarantine nothing while the file looks like it declares something, so every
// line it does not recognize is an error naming the line.
func TestParseRefusesWhatItCannotUnderstand(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"an unknown key", "[[flaky]]\ntset = \"TestClock\"\n", "tset"},
		{"a key outside a table", "test = \"TestClock\"\n", "outside"},
		{"an unquoted value", "[[flaky]]\ntest = TestClock\n", "quoted"},
		{"an unknown table", "[[flak]]\ntest = \"TestClock\"\n", "flak"},
		{"a line that is not a pair", "[[flaky]]\nnonsense\n", "nonsense"},
		{"the same key twice", "[[flaky]]\ntest = \"TestClock\"\ntest = \"TestNetwork\"\n", "twice"},
		{"an unclosed basic string", "[[flaky]]\ntest = \"TestClock\n", "closed"},
		{"an unclosed literal string", "[[flaky]]\ntest = 'TestClock\n", "closed"},
		{"trailing garbage after a value", "[[flaky]]\ntest = \"TestClock\" extra\n", "unexpected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := flaky.Parse([]byte(tt.data))
			if err == nil {
				t.Fatalf("Parse(%q) = nil error, want one naming %q", tt.data, tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse error = %q, want it to name %q", err, tt.want)
			}
		})
	}
}

// TestParseKeepsAnInlineCommentOutOfTheValue: TOML allows a comment after a
// value, and a because that ends in "# see issue 12" must not carry it.
func TestParseKeepsAnInlineCommentOutOfTheValue(t *testing.T) {
	got, err := flaky.Parse([]byte("[[flaky]]\ntest = \"TestClock\" # the name\nbecause = \"clock\"\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got) != 1 || got[0].Test != "TestClock" {
		t.Errorf("Parse = %#v, want TestClock without the comment", got)
	}
}

// TestDeclaredProblemsNamesEveryBrokenEntry: the file is the human's
// declaration, but its shape is the tool's grammar. Each problem names the entry
// so the fix is a line, not a search.
func TestDeclaredProblemsNamesEveryBrokenEntry(t *testing.T) {
	tests := []struct {
		name    string
		entries []flaky.Entry
		want    []string
	}{
		{"a valid list", []flaky.Entry{{Test: "TestClock", Because: "clock"}}, nil},
		{"no test name", []flaky.Entry{{Because: "clock"}}, []string{"entry 1 has no test name"}},
		{"no reason", []flaky.Entry{{Test: "TestClock"}}, []string{"TestClock has no because"}},
		{"a duplicate", []flaky.Entry{{Test: "TestClock", Because: "a"}, {Test: "TestClock", Because: "b"}}, []string{"TestClock is declared twice"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flaky.DeclaredProblems(tt.entries)
			if !slices.Equal(got, tt.want) {
				t.Errorf("DeclaredProblems = %#v, want %#v", got, tt.want)
			}
		})
	}
}

// TestRanReadsPassAndFailAsHavingRun: the proof is the only evidence of what the
// suite did, and a quarantined test that shows a PASS or a FAIL line was not
// skipped. SKIP is the expected state and never counts.
func TestRanReadsPassAndFailAsHavingRun(t *testing.T) {
	entries := []flaky.Entry{{Test: "TestClock", Because: "clock"}, {Test: "TestNetwork", Because: "net"}}
	tests := []struct {
		name   string
		output string
		want   []string
	}{
		{"a pass line", "--- PASS: TestClock (0.02s)\n", []string{"TestClock"}},
		{"a fail line", "--- FAIL: TestNetwork (0.02s)\n", []string{"TestNetwork"}},
		{"a skip line is the expected state", "--- SKIP: TestClock (0.00s)\n", nil},
		{"both, in declaration order", "--- FAIL: TestNetwork (0.02s)\n--- PASS: TestClock (0.02s)\n", []string{"TestClock", "TestNetwork"}},
		{"the same test twice is named once", "--- PASS: TestClock (0.02s)\n--- PASS: TestClock (0.01s)\n", []string{"TestClock"}},
		{"no lines at all", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flaky.Ran(entries, tt.output)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Ran = %#v, want %#v", got, tt.want)
			}
		})
	}
}

// TestRanMatchesFullTokens: TestFoo must not match TestFoobar. The output names
// only the longer token, so a prefix match would be the one that made this pass.
func TestRanMatchesFullTokens(t *testing.T) {
	entries := []flaky.Entry{{Test: "TestFoo", Because: "flaky"}}

	got := flaky.Ran(entries, "--- PASS: TestFoobar (0.02s)\n")
	if len(got) != 0 {
		t.Errorf("Ran = %#v, want none: TestFoo is not TestFoobar", got)
	}
}

// TestRanCountsASubtestLineAsItsParent: go test names a subtest TestFoo/sub, so
// a declared parent is named by its child's verdict line.
func TestRanCountsASubtestLineAsItsParent(t *testing.T) {
	entries := []flaky.Entry{{Test: "TestFoo", Because: "flaky"}, {Test: "TestBar/sub", Because: "flaky"}}

	got := flaky.Ran(entries, "--- PASS: TestFoo/child (0.02s)\n--- PASS: TestBar/sub (0.02s)\n")
	want := []string{"TestFoo", "TestBar/sub"}
	if !slices.Equal(got, want) {
		t.Errorf("Ran = %#v, want %#v", got, want)
	}
}

// TestUnprovenNamesEveryDeclaredTestWithNoVerdict: without -v go test prints no
// per-test line, so a declared test leaves no evidence of its skip. Reporting it
// is the difference between "nothing ran" and "I cannot see whether it did".
func TestUnprovenNamesEveryDeclaredTestWithNoVerdict(t *testing.T) {
	entries := []flaky.Entry{{Test: "TestClock", Because: "clock"}, {Test: "TestNetwork", Because: "net"}}

	tests := []struct {
		name   string
		output string
		want   []string
	}{
		{"a non-verbose run prints no verdict", "ok  \tgithub.com/biggs-100/odachi\t0.02s\n", []string{"TestClock", "TestNetwork"}},
		{"a skip line is the promised state", "--- SKIP: TestClock (0.00s)\n", []string{"TestNetwork"}},
		{"a pass line is still a verdict", "--- PASS: TestClock (0.02s)\n--- FAIL: TestNetwork (0.02s)\n", nil},
		{"a subtest line names its parent", "--- SKIP: TestClock/sub (0.00s)\n--- SKIP: TestNetwork (0.00s)\n", nil},
		{"no output at all", "", []string{"TestClock", "TestNetwork"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flaky.Unproven(entries, tt.output)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Unproven = %#v, want %#v", got, tt.want)
			}
		})
	}
}

// TestRanIgnoresRunLinesAndOtherText: only the verdict lines say a test ran;
// a RUN line is printed before it, and a package error is not a test name.
func TestRanIgnoresRunLinesAndOtherText(t *testing.T) {
	entries := []flaky.Entry{{Test: "TestClock", Because: "clock"}}
	output := "=== RUN   TestClock\nok  \tgithub.com/biggs-100/odachi/internal/domain/flaky\t0.02s\n"
	if got := flaky.Ran(entries, output); len(got) != 0 {
		t.Errorf("Ran = %#v, want none: only PASS and FAIL say it ran", got)
	}
}
