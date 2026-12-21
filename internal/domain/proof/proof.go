// Package proof owns the proof file format: the two header lines the tool
// writes and never a human, followed by the verbatim output of the command that
// produced them.
//
// # tree <worktree hash>
// # command <the command that was run>
// # fence <ref>            (optional: CI, the policy the gate obeyed)
// # model <provider/name>  (optional: the model of the session that ran it)
// # toolchain <go version> (optional: the Go toolchain that built odachi)
// # platform <GOOS/GOARCH> (optional: the platform the run happened on)
// # output
// <real output, stdout+stderr, verbatim>
//
// The output terminator is what makes the output verbatim: without it, a
// command whose first line is "# model x" would lose that line to the header
// parser. Older proofs without the line still parse; the ambiguity stays for
// those files only, because what is already written is not rewritten.
//
// A proof is only evidence if it says what it was produced from, so a file
// without the header is refused instead of guessed at. The format is pure
// string in, string out: this package reads no files and runs no commands.
package proof

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Headers are the exact prefixes of the lines every proof starts with. Fence is
// optional: it names the ref the fence came from when the gate ran in CI against
// a policy the candidate cannot edit. Exit and Timeout belong to the evidence of
// a failed run, which is not a proof.
const (
	TreeHeader    = "# tree "
	CommandHeader = "# command "
	FenceHeader   = "# fence "
	// ModelHeader names the session that ran the command. It is what makes a
	// self-review visible: the verdict carries the model that judged, and the
	// same name on both sides is one agent approving itself.
	ModelHeader = "# model "
	// ToolchainHeader names the Go toolchain that built odachi, the producer of
	// the run. It is runtime.Version() at the writer, and it does not measure the
	// `go` on PATH that the command itself may have used: a proof that cannot
	// say what built it is a green light nobody can reproduce, and one that
	// claimed to know the command's toolchain would be a green light that lies.
	ToolchainHeader = "# toolchain "
	// PlatformHeader names the operating system and architecture the run
	// happened on: a proof is a green run of one tree on one machine, and a
	// reader who cannot see which machine reads it as portable when it is not.
	PlatformHeader = "# platform "
	// CoversHeader names the requirements the run claims to prove. It is a claim
	// by the agent that ran the command, not evidence the command produced: the
	// suite does not know which requirement a test belongs to, and pretending it
	// does would put a certificate on a guess. It is optional, and a proof written
	// before it existed keeps proving its tree.
	CoversHeader = "# covers "
	// OutputHeader ends the headers. Everything after it is the command's
	// output, so a first line that looks like a header stays in the quotation.
	OutputHeader  = "# output"
	ExitHeader    = "# exit "
	TimeoutHeader = "# timed out"
	// FailedHeader starts the evidence of a failed run. It is not a variant of
	// TreeHeader: a failed file never matches the first line of a proof, so Parse
	// refuses it before it can read a tree out of it.
	FailedHeader = "# failed "
)

// ErrNoHeader means the file does not say which tree produced it.
var ErrNoHeader = errors.New(`it has no "# tree <hash>" header: I cannot know which tree it came from`)

// Proof is one recorded run: the tree it was produced from, the command that
// produced it, and the combined stdout+stderr exactly as it came out.
type Proof struct {
	Tree    string
	Command string
	// Fence is the ref the fence was read from, empty when the proof used the
	// worktree's own fence.
	Fence string
	// Model is the model of the session that ran the command, empty when there
	// was no agent to name (a human at a terminal, or CI).
	Model string
	// Toolchain is the Go toolchain that built odachi, empty when it was not
	// recorded (an old proof). It says nothing about the `go` the command used.
	Toolchain string
	// Platform is the GOOS/GOARCH the run happened on, empty when it was not
	// recorded (an old proof). It bounds what the proof proves: a green run on
	// one platform is not the suite green on the three the gate runs.
	Platform string
	// Covers is what the run claims to prove: the requirements the closing
	// feature declares. Empty is honest too, and an old proof reads as empty.
	Covers []string
	Output string
}

// Render writes the canonical proof: tree, command, an optional fence ref, then
// the output verbatim. There is no timestamp and no absolute path, so two runs
// on the same tree with the same command produce the same bytes.
func Render(p Proof) string {
	var out strings.Builder
	out.WriteString(TreeHeader + p.Tree + "\n")
	out.WriteString(CommandHeader + p.Command + "\n")
	if p.Fence != "" {
		out.WriteString(FenceHeader + p.Fence + "\n")
	}
	if p.Model != "" {
		out.WriteString(ModelHeader + p.Model + "\n")
	}
	if p.Toolchain != "" {
		out.WriteString(ToolchainHeader + p.Toolchain + "\n")
	}
	if p.Platform != "" {
		out.WriteString(PlatformHeader + p.Platform + "\n")
	}
	if len(p.Covers) > 0 {
		out.WriteString(CoversHeader + strings.Join(p.Covers, " ") + "\n")
	}
	out.WriteString(OutputHeader + "\n")
	out.WriteString(p.Output)
	return out.String()
}

// RenderFailed writes the evidence of a run that did not pass: the tree and the
// command, an optional fence ref, then the exit code (or the timeout) and the
// output verbatim. It is not a proof —a proof is a green run— and its first line
// is `# failed <tree>`, which no proof starts with: Parse refuses it by
// construction, so the gate cannot read a failure as evidence of a pass.
func RenderFailed(p Proof, exitCode int, timedOut bool) string {
	var out strings.Builder
	out.WriteString(FailedHeader + p.Tree + "\n")
	out.WriteString(CommandHeader + p.Command + "\n")
	if p.Fence != "" {
		out.WriteString(FenceHeader + p.Fence + "\n")
	}
	if timedOut {
		out.WriteString(TimeoutHeader + "\n")
	} else {
		out.WriteString(ExitHeader + strconv.Itoa(exitCode) + "\n")
	}
	out.WriteString(OutputHeader + "\n")
	out.WriteString(p.Output)
	return out.String()
}

// Parse reads a proof file. Both header lines are required and must come first,
// in the canonical order; an optional "# fence <ref>" line may follow them. An
// old proof without the fence line keeps parsing: the candidate's own fence was
// the one it used. Everything after the headers is the output, byte for byte.
func Parse(text string) (Proof, error) {
	first, rest, ok := cutLine(text)
	if !ok || !strings.HasPrefix(first, TreeHeader) {
		return Proof{}, fmt.Errorf("proof: %w", ErrNoHeader)
	}

	second, output, ok := cutLine(rest)
	if !ok || !strings.HasPrefix(second, CommandHeader) {
		return Proof{}, fmt.Errorf(`proof: the file has "# tree" but not the "# command <the command>" header: I cannot tell which command produced the proof`)
	}

	fence := ""
	if line, rest, ok := cutLine(output); ok && strings.HasPrefix(line, FenceHeader) {
		fence = strings.TrimSpace(strings.TrimPrefix(line, FenceHeader))
		output = rest
	}

	// The terminator is optional: a proof written before it existed ends its
	// headers wherever they stop, and that file keeps its old reading.
	//
	// The one ambiguity is that file's. With no terminator, a first output line
	// that is exactly `# output` cannot be told from the header, so it is consumed.
	// It reaches only a proof written before 2026-10-25 -the terminator arrived
	// with 50cb850- and never one this version writes: the writer always writes
	// the terminator, so the command's line is the second one and survives. It
	// costs a line of the quotation, never the gate: validity is the tree, not the
	// text. Documented in docs/review-debt.md as accepted.
	//
	// A model line only exists in the format with the terminator. In an older
	// proof a line that looks like one is part of the output — the old writer
	// never wrote that header — and dropping it would corrupt the quotation.
	model := ""
	// The optional headers are consumed only when the next line is one the writer
	// may follow them with: an old proof whose output begins with a header-looking
	// line keeps its quotation, which is the reason the guard exists.
	if line, rest, ok := cutLine(output); ok && strings.HasPrefix(line, ModelHeader) && modelLeadsToOutput(rest) {
		model = strings.TrimSpace(strings.TrimPrefix(line, ModelHeader))
		output = rest
	}
	toolchain := ""
	if line, rest, ok := cutLine(output); ok && strings.HasPrefix(line, ToolchainHeader) && toolchainLeadsToOutput(rest) {
		toolchain = strings.TrimSpace(strings.TrimPrefix(line, ToolchainHeader))
		output = rest
	}
	platform := ""
	if line, rest, ok := cutLine(output); ok && strings.HasPrefix(line, PlatformHeader) && platformLeadsToOutput(rest) {
		platform = strings.TrimSpace(strings.TrimPrefix(line, PlatformHeader))
		output = rest
	}
	covers := []string{}
	if line, rest, ok := cutLine(output); ok && strings.HasPrefix(line, CoversHeader) && nextIsTheTerminator(rest) {
		covers = strings.Fields(strings.TrimSpace(strings.TrimPrefix(line, CoversHeader)))
		output = rest
	}
	if line, rest, ok := cutLine(output); ok && line == OutputHeader {
		output = rest
	}

	return Proof{
		Tree:      strings.TrimSpace(strings.TrimPrefix(first, TreeHeader)),
		Command:   strings.TrimSpace(strings.TrimPrefix(second, CommandHeader)),
		Fence:     fence,
		Model:     model,
		Toolchain: toolchain,
		Platform:  platform,
		Covers:    covers,
		Output:    output,
	}, nil
}

// nextIsTheTerminator answers whether the text starts with the line that ends the
// headers: a coverage line is the last one the writer puts before it.
func nextIsTheTerminator(text string) bool {
	line, _, ok := cutLine(text)
	return ok && line == OutputHeader
}

// modelLeadsToOutput answers whether the model line may be consumed: the writer
// puts it before the toolchain line, the coverage line or the terminator, and
// nothing else.
func modelLeadsToOutput(text string) bool {
	line, rest, ok := cutLine(text)
	if !ok {
		return false
	}
	if line == OutputHeader {
		return true
	}
	if strings.HasPrefix(line, ToolchainHeader) {
		return toolchainLeadsToOutput(rest)
	}
	if strings.HasPrefix(line, PlatformHeader) {
		return platformLeadsToOutput(rest)
	}
	return strings.HasPrefix(line, CoversHeader) && nextIsTheTerminator(rest)
}

// toolchainLeadsToOutput answers whether the toolchain line may be consumed: the
// writer puts it before the platform line, the coverage line or the terminator,
// and nothing else.
func toolchainLeadsToOutput(text string) bool {
	line, rest, ok := cutLine(text)
	if !ok {
		return false
	}
	if line == OutputHeader {
		return true
	}
	if strings.HasPrefix(line, PlatformHeader) {
		return platformLeadsToOutput(rest)
	}
	return strings.HasPrefix(line, CoversHeader) && nextIsTheTerminator(rest)
}

// platformLeadsToOutput answers whether the platform line may be consumed: the
// writer puts it before the coverage line or the terminator, and nothing else.
func platformLeadsToOutput(text string) bool {
	line, rest, ok := cutLine(text)
	if !ok {
		return false
	}
	if line == OutputHeader {
		return true
	}
	return strings.HasPrefix(line, CoversHeader) && nextIsTheTerminator(rest)
}

// Matches reports whether the proof was produced from this exact tree. An empty
// hash never matches: an unknown tree is not the same tree.
func (p Proof) Matches(treeHash string) bool {
	return treeHash != "" && p.Tree == treeHash
}

// LastLine is the last non-empty line of the output: what the human needs to
// read when the command failed.
func (p Proof) LastLine() string {
	lines := strings.Split(p.Output, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(strings.TrimSuffix(lines[i], "\r")); line != "" {
			return line
		}
	}
	return ""
}

// cutLine splits the first line from the rest. The terminator is not part of the
// line; a CRLF file reports the same header as an LF file. ok is false when the
// text has no line at all.
func cutLine(text string) (line, rest string, ok bool) {
	if text == "" {
		return "", "", false
	}
	index := strings.IndexByte(text, '\n')
	if index < 0 {
		return strings.TrimSuffix(text, "\r"), "", true
	}
	return strings.TrimSuffix(text[:index], "\r"), text[index+1:], true
}
