package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/biggs-100/odachi/internal/app/start"
)

// TerminalInterview is the Interview adapter: it prints one question block (the
// question, its why in two or three lines, and the options) and reads one answer
// line.
type TerminalInterview struct {
	in  *bufio.Reader
	out io.Writer
}

// NewTerminalInterview wraps the reader and writer the command already holds.
func NewTerminalInterview(in io.Reader, out io.Writer) *TerminalInterview {
	return &TerminalInterview{in: bufio.NewReader(in), out: out}
}

// Ask shows the block and returns the raw line. The question and its why are
// never split into two messages: the why is the teaching, not a follow-up. The
// lines after the first are indented under "why: " so the block still reads as
// one piece.
func (t *TerminalInterview) Ask(q start.Question) (string, error) {
	_, _ = fmt.Fprintf(t.out, "\n? %s\n", q.Text)
	if q.Why != "" {
		why := strings.Split(q.Why, "\n")
		_, _ = fmt.Fprintf(t.out, "  why: %s\n", why[0])
		for _, line := range why[1:] {
			_, _ = fmt.Fprintf(t.out, "       %s\n", line)
		}
	}
	if len(q.Options) > 0 {
		_, _ = fmt.Fprintf(t.out, "  options: %s\n", strings.Join(q.Options, ", "))
	}
	_, _ = fmt.Fprint(t.out, "> ")

	line, err := t.in.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return "", fmt.Errorf("the input ended before the answer")
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// Say shows one line: a retry, a warning, or the batched answers block.
func (t *TerminalInterview) Say(line string) error {
	_, err := fmt.Fprintln(t.out, line)
	return err
}
