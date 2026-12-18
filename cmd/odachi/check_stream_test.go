package main

import (
	"bytes"
	"github.com/biggs-100/odachi/internal/cli"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// blockedWriter is a stream nobody drains: the first write never returns. It is
// the shape of the bug -a check --run whose stderr is captured by a caller that
// reads it only at the end- without needing a real pipe.
type blockedWriter struct {
	release <-chan struct{}
}

func (w blockedWriter) Write(p []byte) (int, error) {
	<-w.release
	return len(p), nil
}

// TestCheckRunFinishesWhenStderrIsNotDrained: the command's output is a courtesy
// for a human at a terminal, and the proof keeps both streams. A writer that is
// not a terminal cannot take it: a pipe nobody reads blocks the command, and the
// run then waits for its own timeout and leaves the child behind.
func TestCheckRunFinishesWhenStderrIsNotDrained(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	seedProject(t, dir)

	release := make(chan struct{})
	defer close(release)

	var out bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- runIn(dir, []string{"check", "--run", "echo hola"}, strings.NewReader(""), &out, blockedWriter{release: release})
	}()

	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("code = %d, want 0 (stdout: %q)", code, out.String())
		}
	// The property is that a stream nobody drains does not block the run, not that
	// the run is fast: this check builds a repository and runs the gate, and under
	// the whole suite on a loaded runner ten seconds measured the machine. A real
	// deadlock still fails here, because the writer only unblocks at the end of the
	// test (0333, the class 0327 paid once for the watchdog).
	case <-time.After(60 * time.Second):
		t.Fatal("check --run did not finish: a stderr nobody drains blocked the command")
	}
}

// TestCheckRunWiresProgressToStderr: the CLI wires the progress writer to
// stderr even when stderr is a buffer, so the start line is captured. The
// ordering against the command output is pinned by
// TestProofRunEmitsStartAndHeartbeat in app/check.
func TestCheckRunWiresProgressToStderr(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	seedProject(t, dir)
	var out, errOut bytes.Buffer

	code := runIn(dir, []string{"check", "--run", "echo hola"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, want 0 (stdout: %q, stderr: %q)", code, out.String(), errOut.String())
	}
	if !strings.Contains(errOut.String(), `proof: running "echo hola"`) {
		t.Errorf("stderr = %q, want the visible progress line", errOut.String())
	}
}

// TestTheGateStreamsOnlyToATerminal is the decision itself: a buffer, a discard
// writer and a regular file lose nothing, because the proof is what keeps the
// bytes; only a character device receives the live copy.
func TestTheGateStreamsOnlyToATerminal(t *testing.T) {
	if got := cli.StreamTarget(&bytes.Buffer{}); got != nil {
		t.Fatalf("cli.StreamTarget(buffer) = %T, want nil: a buffer is not a terminal", got)
	}
	if got := cli.StreamTarget(io.Discard); got != nil {
		t.Fatalf("cli.StreamTarget(io.Discard) = %T, want nil", got)
	}
	file, err := os.CreateTemp(t.TempDir(), "stream")
	if err != nil {
		t.Fatalf("temp file: %v", err)
	}
	defer func() { _ = file.Close() }()
	if got := cli.StreamTarget(file); got != nil {
		t.Fatalf("cli.StreamTarget(regular file) = %T, want nil: only a character device is a terminal", got)
	}

	if devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0); err == nil {
		defer func() { _ = devNull.Close() }()
		if got := cli.StreamTarget(devNull); got == nil {
			t.Fatalf("cli.StreamTarget(character device) = nil, want the writer: a terminal receives the live copy")
		}
	}
}
