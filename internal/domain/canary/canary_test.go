package canary

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// memoryReader is the smallest Reader a canary needs: what is in the map, and
// nothing else.
type memoryReader map[string]string

func (m memoryReader) Read(path string) ([]byte, error) {
	text, ok := m[path]
	if !ok {
		return nil, errors.New("no such file")
	}
	return []byte(text), nil
}

// TestReadQuotesTheFirstChangedFileItCanRead: the canary is one real line of the
// candidate, taken from the first changed file that exists, and a CRLF file
// answers the same line an LF one does.
func TestReadQuotesTheFirstChangedFileItCanRead(t *testing.T) {
	frozen := filepath.Join("root", "frozen")
	reader := memoryReader{
		filepath.Join(frozen, "server.go"): "\r\n\r\npackage probe\r\n\r\nfunc x() {}\r\n",
	}

	got := Read(reader, frozen, []string{"missing.go", "server.go"})

	if got.Line != "package probe" {
		t.Fatalf("Line = %q, want the first non-empty line", got.Line)
	}
	if got.Absent != AbsentPath {
		t.Fatalf("Absent = %q, want %q", got.Absent, AbsentPath)
	}
}

// TestReadIsEmptyWithoutAReadableFile: no candidate line to quote means no
// canary, and the run asks nothing instead of asking a guess.
func TestReadIsEmptyWithoutAReadableFile(t *testing.T) {
	if got := Read(memoryReader{}, "frozen", []string{"a.go"}); got.Asked() {
		t.Fatalf("canary = %+v, want none", got)
	}
}

// TestAnsweredNeedsBothLines: the quotation alone is half a proof - the
// negative leg is what catches an answer written without reading.
func TestAnsweredNeedsBothLines(t *testing.T) {
	c := Canary{Line: "package probe", Absent: AbsentPath}
	both := "notes:\ncanary: package probe\ncanary: " + AbsentPath + " is absent\n"
	if !c.Answered(both) {
		t.Fatal("an answer with both canary lines was not accepted")
	}

	for _, answer := range []string{
		"canary: package probe\n",
		"canary: " + AbsentPath + " is absent\n",
		"",
	} {
		if c.Answered(answer) {
			t.Errorf("answer %q was accepted without both canary lines", answer)
		}
	}
}

// TestSectionAsksBothLinesAndAnEmptyCanaryAsksNothing: the block names the two
// lines verbatim and is empty when there is nothing to ask, so a prompt can
// append it without a condition of its own.
func TestSectionAsksBothLinesAndAnEmptyCanaryAsksNothing(t *testing.T) {
	c := Canary{Line: "package probe", Absent: AbsentPath}
	section := c.Section()
	for _, want := range []string{
		"## Access canary",
		"In your answer, write these two lines verbatim",
		"canary: package probe",
		"canary: " + AbsentPath + " is absent",
		"An answer without both lines is not a verification.",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("the section does not carry %q:\n%s", want, section)
		}
	}
	// The review verdict has no notes field: asking for the lines there is
	// asking for an answer the schema refuses (0528).
	if strings.Contains(section, "in your notes") {
		t.Errorf("the section asks for a notes field the review verdict does not have:\n%s", section)
	}
	if got := (Canary{}).Section(); got != "" {
		t.Errorf("an empty canary asked %q, want nothing", got)
	}
}
