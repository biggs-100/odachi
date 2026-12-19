package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
)

// redactDiagnostic cleans one line of human or JSON diagnostic output:
// credential-shaped values become [redacted] while actionable file paths stay
// intact. Raw proof, prompts and command output never pass through this boundary.
func redactDiagnostic(text string) string { return sensitive.RedactCredentials(text) }

func redactDiagnostics(lines []string) []string {
	if lines == nil {
		return nil
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = redactDiagnostic(line)
	}
	return out
}

type Outcome struct {
	Code    int
	Message string
	Lines   []string
	Profile string
	Task    string
	Files   []string
	// Voice is the profile in force at the printing boundary. It has no JSON
	// tag and never reaches the payload: it only picks the human language for
	// start and level (0359).
	Voice string
}

// ReportOutcome prints the result and returns the exit code. Machine output is
// JSON; human output is the block the verb built, on stderr when the run is
// blocked.
func ReportOutcome(o Outcome, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		files := o.Files
		if files == nil {
			files = []string{}
		}
		payload := struct {
			Code    int      `json:"code"`
			Message string   `json:"message"`
			Lines   []string `json:"lines,omitempty"`
			Profile string   `json:"profile,omitempty"`
			Task    string   `json:"task,omitempty"`
			Files   []string `json:"files"`
		}{
			Code:    o.Code,
			Message: redactDiagnostic(o.Message),
			Lines:   redactDiagnostics(o.Lines),
			Profile: o.Profile,
			Task:    o.Task,
			Files:   files,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return o.Code
	}

	if o.Code == start.CodeOK {
		for _, line := range VoiceLines(o.Voice, HumanLines(o)) {
			_, _ = fmt.Fprintln(stdout, line)
		}
		return o.Code
	}
	_, _ = fmt.Fprintln(stderr, "odachi: "+VoiceLine(o.Voice, redactDiagnostic(o.Message)))
	return o.Code
}

// HumanLines is the block a human reads: whatever the verb listed, or the one
// line it reported when the verb has no block.
func HumanLines(o Outcome) []string {
	if len(o.Lines) > 0 {
		return redactDiagnostics(o.Lines)
	}
	return []string{redactDiagnostic(o.Message)}
}
