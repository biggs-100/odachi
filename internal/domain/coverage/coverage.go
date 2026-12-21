// Package coverage measures how much of a candidate's changed lines a Go cover
// profile says are exercised.
//
// The profile is the one `go test -coverprofile` writes: one instrumented block
// per line, with the range it covers and how many times that range ran. The diff
// is the candidate's, and only its added lines are the change under measure: a
// context line was already there and a removed line is no longer there.
//
// Nothing here reads disk or runs a command. The caller reads both inputs and
// decides what a percentage below a floor means; this package only measures.
package coverage

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Block is one instrumented range of a cover profile: the lines it spans and how
// many times it ran. A block with Count zero was never executed.
type Block struct {
	StartLine int
	EndLine   int
	Count     int
}

// Profile is a parsed cover profile: the instrumented blocks, by the file name
// the profile wrote -an import path, not a repository path.
type Profile map[string][]Block

// Parse reads a Go cover profile. The mode line is not a block, blank lines are
// ignored, and any other line that is not "file:range statements count" is
// refused: a silently skipped line would make the percentage describe less code
// than the command ran.
func Parse(data []byte) (Profile, error) {
	profile := Profile{}
	for number, raw := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		file, block, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("coverage profile line %d: %w", number+1, err)
		}
		profile[file] = append(profile[file], block)
	}
	return profile, nil
}

// parseLine reads one block: "file:startLine.startCol,endLine.endCol statements
// count". The file name is everything before the last colon of the range field,
// so a path that carries a colon still belongs to the range that follows it.
func parseLine(line string) (string, Block, error) {
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return "", Block{}, fmt.Errorf("%q is not \"file:range statements count\"", line)
	}

	colon := strings.LastIndex(fields[0], ":")
	if colon < 0 {
		return "", Block{}, fmt.Errorf("%q has no line range", fields[0])
	}
	file := fields[0][:colon]
	start, end, ok := strings.Cut(fields[0][colon+1:], ",")
	if !ok {
		return "", Block{}, fmt.Errorf("%q has no closing line", fields[0])
	}
	startLine, err := lineOf(start)
	if err != nil {
		return "", Block{}, err
	}
	endLine, err := lineOf(end)
	if err != nil {
		return "", Block{}, err
	}
	if _, err := strconv.Atoi(fields[1]); err != nil {
		return "", Block{}, fmt.Errorf("%q does not say how many statements: %w", fields[1], err)
	}
	count, err := strconv.Atoi(fields[2])
	if err != nil {
		return "", Block{}, fmt.Errorf("%q is not a run count: %w", fields[2], err)
	}
	return file, Block{StartLine: startLine, EndLine: endLine, Count: count}, nil
}

// lineOf reads the line from "line.column".
func lineOf(position string) (int, error) {
	line, _, _ := strings.Cut(position, ".")
	number, err := strconv.Atoi(line)
	if err != nil {
		return 0, fmt.Errorf("%q is not a line: %w", position, err)
	}
	return number, nil
}

// Diff is the added lines of a unified diff, by repository path.
type Diff map[string][]int

// ParseDiff reads a unified diff and keeps the new-file line number of every
// added line. The hunk header says where the new file starts and how many lines
// of it the hunk carries, so the hunk is followed by its own count instead of by
// guessing where it ends; a "+++" line inside a hunk is content, not a header.
func ParseDiff(text string) Diff {
	out := Diff{}
	file := ""
	newLine, remaining := 0, 0
	inHunk := false

	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSuffix(raw, "\r")
		if inHunk {
			switch {
			case strings.HasPrefix(line, `\`):
				// "\ No newline at end of file" is a note, not a line.
				continue
			case strings.HasPrefix(line, "+"):
				out[file] = append(out[file], newLine)
				newLine++
				remaining--
			case strings.HasPrefix(line, "-"):
				// A removed line leaves the new file's numbering alone.
			default:
				// A context line exists in both files.
				newLine++
				remaining--
			}
			if remaining <= 0 {
				inHunk = false
			}
			continue
		}

		switch {
		case strings.HasPrefix(line, "+++ "):
			file = diffPath(strings.TrimPrefix(line, "+++ "))
		case strings.HasPrefix(line, "@@ "):
			start, count, ok := hunkRange(line)
			if ok {
				newLine, remaining, inHunk = start, count, count > 0
			}
		}
	}
	return out
}

// diffPath reads the path a "+++" header names: git writes "b/" in front of it,
// a tab may carry a timestamp after it, and a deletion names /dev/null.
func diffPath(raw string) string {
	field := strings.TrimSpace(raw)
	if tab := strings.IndexByte(field, '\t'); tab >= 0 {
		field = field[:tab]
	}
	field = strings.ReplaceAll(field, `\`, "/")
	field = strings.Trim(field, `"`)
	if field == "/dev/null" {
		return ""
	}
	field = strings.TrimPrefix(field, "b/")
	field = strings.TrimPrefix(field, "./")
	return field
}

// hunkRange reads the new-file side of "@@ -a,b +c,d @@": where it starts and how
// many lines it carries.
func hunkRange(line string) (start, count int, ok bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 || !strings.HasPrefix(fields[2], "+") {
		return 0, 0, false
	}
	first, second, hasCount := strings.Cut(strings.TrimPrefix(fields[2], "+"), ",")
	start, err := strconv.Atoi(first)
	if err != nil {
		return 0, 0, false
	}
	count = 1
	if hasCount {
		count, err = strconv.Atoi(second)
		if err != nil {
			return 0, 0, false
		}
	}
	return start, count, true
}

// Position is one changed line: the file it is in and its number.
type Position struct {
	File string
	Line int
}

// Measurement is what one profile says about one diff: how many changed lines
// the profile instruments, how many of those ran, and which did not.
type Measurement struct {
	Executable int
	Covered    int
	Uncovered  []Position
}

// Percent is the covered share of the executable changed lines. A diff with
// nothing to execute is fully covered: there is no uncovered line to fail.
func (m Measurement) Percent() float64 {
	if m.Executable == 0 {
		return 100
	}
	return float64(m.Covered) * 100 / float64(m.Executable)
}

// Measure answers which added lines the profile instruments and which of those
// ran. A line outside every block is not executable and is not counted; a line
// inside a block is covered when that block's count is positive.
func Measure(profile Profile, diff Diff) Measurement {
	var measured Measurement
	for _, file := range slices.Sorted(maps.Keys(diff)) {
		blocks := blocksFor(profile, file)
		lines := slices.Sorted(slices.Values(diff[file]))
		for _, line := range lines {
			block, ok := blockAt(blocks, line)
			if !ok {
				continue
			}
			measured.Executable++
			if block.Count > 0 {
				measured.Covered++
				continue
			}
			measured.Uncovered = append(measured.Uncovered, Position{File: file, Line: line})
		}
	}
	return measured
}

// blocksFor gathers one repository file's blocks from a profile that names it
// by a longer import path, in line order so a lookup is deterministic.
func blocksFor(profile Profile, file string) []Block {
	var blocks []Block
	for path, fileBlocks := range profile {
		if sameFile(path, file) {
			blocks = append(blocks, fileBlocks...)
		}
	}
	slices.SortFunc(blocks, func(one, other Block) int {
		if one.StartLine != other.StartLine {
			return one.StartLine - other.StartLine
		}
		return one.EndLine - other.EndLine
	})
	return blocks
}

// sameFile reports whether the profile's path and the diff's path name one file:
// equal, or the shorter one the tail of the longer at a path boundary. The
// boundary is what keeps "elsewhere/checks.go" from matching "checks.go".
func sameFile(profilePath, diffPath string) bool {
	one := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(profilePath), `\`, "/"), "./")
	other := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(diffPath), `\`, "/"), "./")
	if other == "" {
		return false
	}
	return one == other || strings.HasSuffix(one, "/"+other)
}

// blockAt finds the instrumented block a line falls in. Blocks are sorted by
// start, so the search stops at the first one that begins after the line.
func blockAt(blocks []Block, line int) (Block, bool) {
	for _, block := range blocks {
		if block.StartLine > line {
			break
		}
		if line <= block.EndLine {
			return block, true
		}
	}
	return Block{}, false
}
