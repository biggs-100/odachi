// Package flaky reads odd/flaky.toml, the declared quarantine of flaky tests,
// and answers the two questions the gate asks about it: is the declaration well
// formed, and did a quarantined test run anyway.
//
// It decodes the documented subset of TOML with the standard library on
// purpose: the domain core may import only the standard library and sibling
// domain packages (the boundary guard in internal/archtest, ADR 0001), so the
// canonical TOML decoder cannot live here. Anything outside the documented
// shape is refused by name instead of decoded in silence.
package flaky

import (
	"fmt"
	"strconv"
	"strings"
)

// Entry is one declared quarantine: the Go test name and why it is quarantined.
type Entry struct {
	Test    string
	Because string
}

// Parse decodes odd/flaky.toml: a list of [[flaky]] tables, each holding a
// quoted test and because. An empty document declares nothing, which is what a
// missing file means too. Every other line is either a comment or an error
// naming it: a typo that decoded in silence would leave the file looking like a
// declaration that quarantines nothing.
func Parse(data []byte) ([]Entry, error) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

	type entryDoc struct {
		entry Entry
		keys  map[string]bool
	}
	var docs []entryDoc

	for number, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "[[flaky]]" {
			docs = append(docs, entryDoc{keys: map[string]bool{}})
			continue
		}
		if strings.HasPrefix(line, "[") {
			return nil, fmt.Errorf("line %d: %q is not a table this file knows; it holds one [[flaky]] per test", number+1, line)
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: %q is not a key = value pair or [[flaky]]", number+1, line)
		}
		key = strings.TrimSpace(key)
		if len(docs) == 0 {
			return nil, fmt.Errorf("line %d: %s is outside a [[flaky]] entry", number+1, key)
		}
		text, err := valueString(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("line %d: %s: %v", number+1, key, err)
		}

		doc := &docs[len(docs)-1]
		if doc.keys[key] {
			return nil, fmt.Errorf("line %d: %s is declared twice in one [[flaky]]", number+1, key)
		}
		doc.keys[key] = true
		switch key {
		case "test":
			doc.entry.Test = text
		case "because":
			doc.entry.Because = text
		default:
			return nil, fmt.Errorf("line %d: unknown key %q; an entry holds test and because", number+1, key)
		}
	}

	entries := make([]Entry, 0, len(docs))
	for _, doc := range docs {
		entries = append(entries, doc.entry)
	}
	return entries, nil
}

// valueString reads one TOML string, basic or literal, and refuses anything
// after it that is not a comment. The shape this file documents is strings
// only; arrays, numbers and multi-line strings are not part of it.
func valueString(value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("missing value")
	}
	switch value[0] {
	case '"':
		end := closingQuote(value, '"')
		if end < 0 {
			return "", fmt.Errorf("%q is not a closed quoted string", value)
		}
		text, err := strconv.Unquote(value[:end+1])
		if err != nil {
			return "", fmt.Errorf("%q is not a valid string: %v", value[:end+1], err)
		}
		return text, onlyComment(value[end+1:])
	case '\'':
		end := strings.IndexByte(value[1:], '\'')
		if end < 0 {
			return "", fmt.Errorf("%q is not a closed quoted string", value)
		}
		end++
		return value[1:end], onlyComment(value[end+1:])
	default:
		return "", fmt.Errorf("%q is not a quoted string", value)
	}
}

// closingQuote is the index of the quote that ends a basic string, skipping the
// escaped quotes inside it.
func closingQuote(value string, quote byte) int {
	escaped := false
	for i := 1; i < len(value); i++ {
		switch {
		case escaped:
			escaped = false
		case value[i] == '\\':
			escaped = true
		case value[i] == quote:
			return i
		}
	}
	return -1
}

// onlyComment permits what may follow a value on the same line: whitespace or a
// comment. Anything else is a second value the shape does not have.
func onlyComment(rest string) error {
	rest = strings.TrimSpace(rest)
	if rest == "" || strings.HasPrefix(rest, "#") {
		return nil
	}
	return fmt.Errorf("unexpected %q after the value", rest)
}

// DeclaredProblems names every entry the declaration gets wrong: no test name,
// no reason, or the same test twice. Each line names the entry, so the fix is a
// line in the file and not a search through it.
func DeclaredProblems(entries []Entry) []string {
	var problems []string
	seen := make(map[string]bool, len(entries))
	for index, entry := range entries {
		test := strings.TrimSpace(entry.Test)
		if test == "" {
			problems = append(problems, fmt.Sprintf("entry %d has no test name", index+1))
			continue
		}
		if strings.TrimSpace(entry.Because) == "" {
			problems = append(problems, test+" has no because")
		}
		if seen[test] {
			problems = append(problems, test+" is declared twice")
		}
		seen[test] = true
	}
	return problems
}

// Ran names the quarantined tests the proof output shows running, in the order
// the file declares them. A test ran when its verdict line is `--- PASS: name`
// or `--- FAIL: name`; `--- SKIP: name` is the expected state of a quarantined
// test and is not a run. A subtest line counts as its parent -go test prints
// TestFoo/sub- and names match as full tokens, so TestFoo never matches
// TestFoobar.
//
// The answer is only as complete as the command's verbosity: without -v, go
// test prints no PASS line for a passing test, so a quarantined test that ran
// green can stay invisible in the proof. This reads what the proof kept; it
// does not try to make the proof louder.
func Ran(entries []Entry, output string) []string {
	order, found := readVerdicts(entries, output)
	return filter(order, func(test string) bool { return found[test].ran })
}

// Unproven names the declared tests the proof shows no verdict for, in the
// order the file declares them. A quarantine is the promise that the test is
// skipped, and a skip is only visible when the command printed its verdict:
// without -v go test prints no per-test line at all, so a declared test that
// neither ran nor was skipped leaves no evidence either way. Ran reads a run;
// this reads the silence, and the gate asks both.
//
// A verdict line counts for a test when it names it, or names a subtest of it
// (TestFoo/sub counts for TestFoo), the same token rule Ran uses.
func Unproven(entries []Entry, output string) []string {
	order, found := readVerdicts(entries, output)
	return filter(order, func(test string) bool { return !found[test].seen })
}

// verdict is what the proof output says about one declared test: at least one
// verdict line names it, and one of them is a run rather than a skip.
type verdict struct {
	seen bool
	ran  bool
}

// readVerdicts is the one walk over the proof output. It keeps the declared
// tests in file order and, for each, what the output said about it: a verdict
// line counts for a test when it names it, or names a subtest of it (TestFoo/sub
// counts for TestFoo), and only PASS or FAIL is a run -SKIP is the state a
// quarantine asks for. Both readers ask this map, so the token rule cannot drift
// between them.
func readVerdicts(entries []Entry, output string) ([]string, map[string]verdict) {
	declared := make(map[string]bool, len(entries))
	var order []string
	for _, entry := range entries {
		test := strings.TrimSpace(entry.Test)
		if test == "" || declared[test] {
			continue
		}
		declared[test] = true
		order = append(order, test)
	}

	found := make(map[string]verdict, len(order))
	for _, line := range strings.Split(output, "\n") {
		name, kind, ok := verdictLine(line)
		if !ok {
			continue
		}
		test := ""
		if declared[name] {
			test = name
		} else if parent, _, cut := strings.Cut(name, "/"); cut && declared[parent] {
			// A subtest line names its parent before the slash.
			test = parent
		}
		if test == "" {
			continue
		}
		at := found[test]
		at.seen = true
		if kind != "SKIP" {
			at.ran = true
		}
		found[test] = at
	}
	return order, found
}

// filter keeps the tests of order that keep answers true, preserving the order.
func filter(order []string, keep func(string) bool) []string {
	var out []string
	for _, test := range order {
		if keep(test) {
			out = append(out, test)
		}
	}
	return out
}

// verdictLine reads the test name and the verdict out of a verdict line: PASS,
// FAIL or SKIP. Any other line answers false.
func verdictLine(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	for _, prefix := range []struct{ text, kind string }{
		{"--- PASS: ", "PASS"},
		{"--- FAIL: ", "FAIL"},
		{"--- SKIP: ", "SKIP"},
	} {
		rest, ok := strings.CutPrefix(line, prefix.text)
		if !ok {
			continue
		}
		if fields := strings.Fields(rest); len(fields) > 0 {
			return fields[0], prefix.kind, true
		}
		return "", "", false
	}
	return "", "", false
}
