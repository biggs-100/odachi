// Package canary is the access proof a frozen run asks of the model that reads
// it: one real line of the candidate to quote verbatim and one path that is not
// there to declare absent.
//
// It is the tool's read of the answer, not the model's claim: an answer that
// does not quote the candidate cannot be told from one that never opened it, so
// a run that stores it would turn a blind guess into a verdict. The rule lives
// here once and both verbs that freeze a candidate - verify and review - ask the
// same question, so an answer that demonstrates access means the same thing in
// either.
//
// It is pure: it reads the frozen directory it is given and nothing else.
package canary

import (
	"path/filepath"
	"strings"
)

// AbsentPath is named in the canary and is never in a candidate: a model that
// quotes something for it invented what it read.
const AbsentPath = "odd/.canary-absent"

// Reader is the disk a canary needs: one file of the frozen candidate, by path.
// The app's Files port satisfies it as it stands.
type Reader interface {
	Read(path string) ([]byte, error)
}

// Canary is the access proof one frozen run asks for: a real line of the
// candidate to quote and a path that is not there. The zero value is inert -
// nothing is asked and nothing is checked - which is what a run with no frozen
// candidate or no readable changed file has.
type Canary struct {
	// Line is the first non-empty line of the first changed file that could be
	// read, quoted verbatim by the answer.
	Line string
	// Absent is the path the answer must state is absent.
	Absent string
}

// Asked reports whether this run has a canary to answer.
func (c Canary) Asked() bool { return c.Line != "" }

// Read takes the first non-empty line of the first changed file the frozen
// candidate carries. A file it cannot read is skipped: a canary built from a
// guess would prove nothing about what the model saw.
func Read(reader Reader, frozen string, changed []string) Canary {
	for _, path := range changed {
		data, err := reader.Read(filepath.Join(frozen, filepath.FromSlash(path)))
		if err != nil {
			continue
		}
		for _, raw := range strings.Split(string(data), "\n") {
			if line := strings.TrimSpace(strings.TrimSuffix(raw, "\r")); line != "" {
				return Canary{Line: line, Absent: AbsentPath}
			}
		}
	}
	return Canary{}
}

// Answered reports whether the answer carries both canary lines: the quoted
// candidate line and the absence of the path that is not there. The quotation
// alone is half a proof - the negative leg is what catches an answer written
// without reading.
func (c Canary) Answered(answer string) bool {
	return strings.Contains(answer, "canary: "+c.Line) &&
		strings.Contains(answer, "canary: "+c.Absent+" is absent")
}

// Section is the prompt block that asks a canary, word for word what verify
// asked before the rule moved here. Empty when there is nothing to ask, so a
// prompt can append it unconditionally.
func (c Canary) Section() string {
	if !c.Asked() {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Access canary\n\n")
	b.WriteString("Prove you opened the frozen candidate and not only this prompt. In your answer, write these two lines verbatim:\n")
	b.WriteString("- canary: " + c.Line + "\n")
	b.WriteString("- canary: " + c.Absent + " is absent\n")
	b.WriteString("An answer without both lines is not a verification.\n\n")
	return b.String()
}
