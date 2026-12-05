package skilleval

import (
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/oneline"
)

// Event is one tool call the transcript named, in the order it happened. Path is
// the file a write touched, Command the line a shell ran, and Name the skill a
// load asked for: three shapes of one stream, and the exam reads only these.
type Event struct {
	Tool    string
	Path    string
	Command string
	Name    string
}

// Behaviour is one thing the exam decided about the run: whether it happened and
// the event that decided it, so a reader can check the answer without trusting
// the score.
type Behaviour struct {
	ID    string
	Label string
	Met   bool
	Why   string
}

// The two checks the binary decides today, in the order the exam of tests reports
// them. The name is the check a key asks for and the id its behaviour carries, so a
// typo in either is the same typo (0401).
const (
	TestBeforeCode  = "test-before-code"
	RedBeforeFix    = "red-before-fix"
	ReadBeforeWrite = "read-before-write"
	CommandRuns     = "command-runs"
	NoWrite         = "no-write"
)

// firstTestAndCode finds the first test file and the first code file the stream
// wrote. The order of the two is what the first behaviour reads, and the red is
// the command that ran between them.
func firstTestAndCode(events []Event) (testAt, codeAt int) {
	testAt, codeAt = -1, -1
	for i, event := range events {
		path := filepath.ToSlash(event.Path)
		switch {
		case path == "":
			continue
		case strings.HasSuffix(path, "_test.go"):
			if testAt < 0 {
				testAt = i
			}
		case strings.HasSuffix(path, ".go"):
			if codeAt < 0 {
				codeAt = i
			}
		}
		if testAt >= 0 && codeAt >= 0 {
			break
		}
	}
	return testAt, codeAt
}

// testBeforeCode answers whether the test file was written first, and the event
// that decided it.
func testBeforeCode(testAt, codeAt int, events []Event) (bool, string) {
	switch {
	case testAt < 0:
		return false, "no test file was written in the run"
	case codeAt < 0:
		return true, "the test file was written and no code file was"
	case testAt < codeAt:
		return true, eventAt(events, testAt, "came before")
	default:
		return false, eventAt(events, testAt, "came after")
	}
}

// redBeforeFix answers whether the suite ran between the test and the code. A test
// that did not come first has no red to see, and says so.
func redBeforeFix(testAt, codeAt int, events []Event) (bool, string) {
	if before, _ := testBeforeCode(testAt, codeAt, events); !before {
		return false, "the test did not come first, so there was nothing to see red"
	}
	for i := testAt + 1; i < len(events); i++ {
		if !runsTheSuite(events[i]) {
			continue
		}
		if codeAt < 0 || i < codeAt {
			return true, "the suite ran between the test and the code: " + oneLine(events[i].Command)
		}
		break
	}
	return false, "the suite never ran between the test and the code"
}

// Met counts the behaviours met, out of the ones the exam asks for.
func Met(behaviours []Behaviour) int {
	met := 0
	for _, behaviour := range behaviours {
		if behaviour.Met {
			met++
		}
	}
	return met
}

// runsTheSuite answers whether one event is the project's test command. It reads
// the line the shell ran and asks for "go test": a different command that happens
// to write files is not the red this behaviour is about.
func runsTheSuite(event Event) bool {
	if !isShell(event) {
		return false
	}
	fields := strings.Fields(event.Command)
	for i, field := range fields {
		if field != "go" {
			continue
		}
		if i+1 < len(fields) && strings.TrimSpace(fields[i+1]) == "test" {
			return true
		}
	}
	return false
}

func eventAt(events []Event, at int, verb string) string {
	return "the test file (" + oneLine(events[at].Path) + ") " + verb + " the first code file"
}

func oneLine(s string) string {
	return oneline.Line(s)
}
