package verify

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// memoryFiles is the smallest Files a canary needs: what is in the map, and
// nothing else.
type memoryFiles map[string]string

func (m memoryFiles) Exists(path string) (bool, error) {
	_, ok := m[path]
	return ok, nil
}

func (m memoryFiles) Read(path string) ([]byte, error) {
	text, ok := m[path]
	if !ok {
		return nil, errors.New("no such file")
	}
	return []byte(text), nil
}

func (m memoryFiles) Write(path string, data []byte) error {
	m[path] = string(data)
	return nil
}

// TestReadCanaryQuotesTheFirstChangedFileItCanRead: the canary is one real line
// of the candidate, taken from the first changed file that exists, and a CRLF
// file answers the same line an LF one does.
func TestReadCanaryQuotesTheFirstChangedFileItCanRead(t *testing.T) {
	frozen := filepath.Join("root", "frozen")
	files := memoryFiles{
		filepath.Join(frozen, "server.go"): "\r\n\r\npackage probe\r\n\r\nfunc x() {}\r\n",
	}

	got := readCanary(files, frozen, []string{"missing.go", "server.go"})

	if got.line != "package probe" {
		t.Fatalf("line = %q, want the first non-empty line", got.line)
	}
	if got.absent != absentPath {
		t.Fatalf("absent = %q, want %q", got.absent, absentPath)
	}
}

// TestReadCanaryIsEmptyWithoutAReadableFile: no candidate line to quote means no
// canary, and the run asks nothing instead of asking a guess.
func TestReadCanaryIsEmptyWithoutAReadableFile(t *testing.T) {
	if got := readCanary(memoryFiles{}, "frozen", []string{"a.go"}); got.asked() {
		t.Fatalf("canary = %+v, want none", got)
	}
}

// TestCanaryAnsweredNeedsBothLines: the quotation alone is half a proof - the
// negative leg is what catches a verifier that answers without reading.
func TestCanaryAnsweredNeedsBothLines(t *testing.T) {
	c := canary{line: "package probe", absent: absentPath}
	both := "notes:\ncanary: package probe\ncanary: " + absentPath + " is absent\n"
	if !canaryAnswered(both, c) {
		t.Fatal("an answer with both canary lines was not accepted")
	}

	for _, answer := range []string{
		"canary: package probe\n",
		"canary: " + absentPath + " is absent\n",
		"",
	} {
		if canaryAnswered(answer, c) {
			t.Errorf("answer %q was accepted without both canary lines", answer)
		}
	}
}

// TestTheFrozenPromptAsksTheCanaryAndTheBareOneDoesNot: the canary belongs to
// the run that reads a frozen candidate; the bare form prints a prompt nobody
// can answer it from.
func TestTheFrozenPromptAsksTheCanaryAndTheBareOneDoesNot(t *testing.T) {
	c := canary{line: "package probe", absent: absentPath}

	frozen := prompt(Options{}, "tree", "the/frozen", c)
	if !strings.Contains(frozen, "canary: package probe") || !strings.Contains(frozen, "canary: "+absentPath+" is absent") {
		t.Fatalf("the frozen prompt does not ask the canary:\n%s", frozen)
	}
	if bare := Prompt(Options{}, "tree"); strings.Contains(bare, "Access canary") {
		t.Fatal("the bare prompt asks a canary nobody can answer")
	}
}
