// Package shellcmd is the shell edge: it runs the proof command through the
// platform shell and reports stdout and stderr separately. A proof is what the
// command said and both streams belong in it; a reviewer's answer, on the other
// hand, is stdout only — mixing the streams is how a CLI banner poisons a JSON
// answer.
//
// The platform split lives in one file per platform: sh -c on Unix, cmd /c on
// Windows, and a refusal everywhere else (birth decision 11: refuse instead of
// degrade).
package shellcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// Watchdog bounds silence, not duration. FirstOutput is how long a command may
// run before its first byte; Idle is how long it may go quiet between bytes.
// Zero disables that clock. The total timeout still applies in both cases.
//
// A model that is slow but keeps writing is alive; one that stops writing has
// stopped working. A single total deadline cannot tell them apart.
type Watchdog struct {
	FirstOutput time.Duration
	Idle        time.Duration
}

const (
	// FirstOutputTimeout is how long a reviewer may stay silent before its first
	// byte. Two minutes is longer than a slow model's first token and shorter
	// than the ten-minute total deadline it replaces for a silent answer.
	FirstOutputTimeout = 120 * time.Second
	// IdleTimeout is how long a reviewer may go quiet between bytes.
	IdleTimeout = 120 * time.Second
)

// Stop names what ended a run. A boolean answers whether a run was cut; it
// cannot answer which clock cut it, and the two are different facts: silence
// says the command stopped writing, and the deadline says it did not fit its
// budget. The caller that pays for the command is the one that has to know.
type Stop int

const (
	// StopNone is a run that ended on its own: its exit code is the result.
	StopNone Stop = iota
	// StopDeadline is the total deadline expiring.
	StopDeadline
	// StopSilence is the silence clock firing before the total deadline.
	StopSilence
)

// TimedOut reports whether a clock stopped the run. It is what the entry points
// that answer with one boolean return, so their behavior does not change.
func (s Stop) TimedOut() bool { return s != StopNone }

// String spells the cause for a message or a test's failure.
func (s Stop) String() string {
	switch s {
	case StopNone:
		return "the command ended on its own"
	case StopDeadline:
		return "the total deadline"
	case StopSilence:
		return "the silence clock"
	default:
		return fmt.Sprintf("an unknown stop (%d)", int(s))
	}
}

// pingWriter tells someone that bytes arrived without changing what is written.
type pingWriter struct {
	io.Writer
	ping func()
}

func (w pingWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	w.ping()
	return n, err
}

// waitDelay bounds Wait after the process was killed or exited while a child
// still holds the output pipes. Without it a timeout can hang on the very
// command it was supposed to stop.
const waitDelay = 2 * time.Second

// promptToken is the placeholder a command uses to receive the prompt as a file
// path. It exists because shell quoting is not portable: `$(cat)` does not exist
// in cmd /c, and a reviewer that takes a file needs a path, not a stream.
const promptToken = "{prompt}"

// Quote spells one path the way this platform's shell needs it. It is how a
// caller that substitutes a path of its own - the review's {verdict} - gets the
// same spelling the adapter gives {prompt}.
func Quote(path string) string { return quotePath(path) }

// ErrUnsupported is returned on a platform with no known shell.
var ErrUnsupported = errors.New("cannot run commands on this platform: there is no known shell; run the proof by hand and pass it with odachi check --proof <file>")

// Run executes command through the platform shell in dir and reports its two
// streams, its exit code and whether the timeout expired.
//
// A non-zero exit is NOT an adapter error: it is the command's result, and the
// caller decides what a failing proof means. err is reserved for "this could
// not be run at all". A timeout returns timedOut true and a negative exit code.
func Run(dir, command string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error) {
	stdout, stderr, exitCode, stop, err := run(dir, command, "", timeoutSeconds, nil, Watchdog{})
	return stdout, stderr, exitCode, stop.TimedOut(), err
}

// RunStream is Run with a mirror: everything the command prints reaches w while
// it is being captured, so a human watching a proof sees the work instead of a
// silent terminal until the process ends. A nil w is Run exactly.
//
// The mirror sees both streams, in whatever order they arrive: it is a window,
// not the proof. The returned strings keep them apart, because a proof composes
// them and a reviewer reads its answer from stdout only. Two goroutines copy the
// streams, so w must be safe for concurrent use -the terminal is.
func RunStream(dir, command string, timeoutSeconds int, w io.Writer) (stdout, stderr string, exitCode int, timedOut bool, err error) {
	stdout, stderr, exitCode, stop, err := run(dir, command, "", timeoutSeconds, w, Watchdog{})
	return stdout, stderr, exitCode, stop.TimedOut(), err
}

// RunInput is Run for a command that needs something to work on: the input is
// written to a temporary file, that file is the command's stdin, and every
// {prompt} in the command is replaced by the file's path, quoted for the shell.
//
// Both delivery channels come from the same file on purpose. stdin is the
// natural pipe for a command that reads one, and the path is what an agent CLI
// that takes a file needs. A file, not a pipe, feeds stdin: a command that
// ignores its input then cannot block the caller by leaving the buffer full.
//
// It carries the model silence budgets (FirstOutputTimeout, IdleTimeout), so a
// caller such as `odachi skills eval` cuts a silently stalled client early.
// Review --exec has its own lane without a silence clock: RunInputNoSilence.
func RunInput(dir, command, input string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error) {
	return RunInputWithLimits(dir, command, input, timeoutSeconds, defaultInputWatchdog())
}

// defaultInputWatchdog is the silence policy for callers that want a stalled
// process cut before the total deadline.
func defaultInputWatchdog() Watchdog {
	return Watchdog{FirstOutput: FirstOutputTimeout, Idle: IdleTimeout}
}

// RunInputNoSilence is RunInput with no silence clock: a reviewer CLI that waits
// on a remote model prints nothing until the whole answer is ready, and cutting
// it after two minutes silent kills a call that was working. The total timeout
// is the only stop this lane has; the verifier's probe owns its own budget.
func RunInputNoSilence(dir, command, input string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error) {
	return RunInputWithLimits(dir, command, input, timeoutSeconds, noSilenceWatchdog())
}

// noSilenceWatchdog is the review lane's silence policy: none. It is a function
// of its own so the policy is named and pinned by a test.
func noSilenceWatchdog() Watchdog { return Watchdog{} }

// RunInputWithLimits is RunInput with explicit silence clocks; a zero Watchdog
// disables them. RunInput applies the model defaults, RunInputNoSilence disables
// both clocks, and Run and RunStream never pass a watchdog: a proof command such
// as go test may stay silent for the whole of its total deadline and still be
// working.
func RunInputWithLimits(dir, command, input string, timeoutSeconds int, watchdog Watchdog) (stdout, stderr string, exitCode int, timedOut bool, err error) {
	stdout, stderr, exitCode, stop, err := run(dir, command, input, timeoutSeconds, nil, watchdog)
	return stdout, stderr, exitCode, stop.TimedOut(), err
}

// RunInputStopped is RunInput with the cause carried out of the adapter: the
// two clocks are named apart, and the silence budgets are the caller's numbers
// instead of the hidden defaults. It is the form a verb uses when the sentence
// it prints depends on which clock fired; a caller that only branches on "was
// it cut" keeps RunInput and pays nothing.
func RunInputStopped(dir, command, input string, timeoutSeconds int, firstOutput, idle time.Duration) (stdout, stderr string, exitCode int, stop Stop, err error) {
	return run(dir, command, input, timeoutSeconds, nil, Watchdog{FirstOutput: firstOutput, Idle: idle})
}

// run is the one implementation: the entry points differ only in the input they
// prepare, the mirror they write to and whether the cause stays a boolean.
func run(dir, command, input string, timeoutSeconds int, mirror io.Writer, watchdog Watchdog) (stdout, stderr string, exitCode int, stop Stop, err error) {
	if strings.TrimSpace(command) == "" {
		return "", "", 0, StopNone, errors.New("there is no command to run: pass one with odachi check --run \"<command>\"")
	}
	if timeoutSeconds <= 0 {
		return "", "", 0, StopNone, errors.New("the timeout must be greater than zero seconds")
	}

	stdin, prepared, cleanup, err := prepareInput(command, input)
	if err != nil {
		return "", "", 0, StopNone, err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()
	// The parent keeps the total deadline. The child is what the silence clock
	// cancels, so either clock kills the same process tree through cmd.Cancel.
	watchCtx, cancelSilence := context.WithCancel(ctx)
	defer cancelSilence()

	cmd, err := newCommand(watchCtx, dir, prepared)
	if err != nil {
		return "", "", 0, StopNone, err
	}
	// The context's default cancel ends the shell alone; the work is its
	// children. A timeout that leaves a `go test` writing to a pipe nobody reads
	// is not a timeout.
	cmd.Cancel = func() error { return killTree(cmd) }
	cmd.Stdin = stdin

	// Each stream in its own buffer: the proof composes both, the reviewer reads
	// its answer from stdout, and neither has to guess what the other meant. The
	// mirror, when there is one, is the same bytes on their way to a human: it
	// changes nothing about what is returned.
	var outBuf, errBuf bytes.Buffer
	var outWriter, errWriter io.Writer = &outBuf, &errBuf
	if mirror != nil {
		outWriter = io.MultiWriter(&outBuf, mirror)
		errWriter = io.MultiWriter(&errBuf, mirror)
	}

	var silent atomic.Bool
	if watchdog.FirstOutput > 0 || watchdog.Idle > 0 {
		activity := make(chan struct{}, 1)
		ping := func() {
			select {
			case activity <- struct{}{}:
			default:
			}
		}
		outWriter = pingWriter{Writer: outWriter, ping: ping}
		errWriter = pingWriter{Writer: errWriter, ping: ping}
		stop := make(chan struct{})
		defer close(stop)
		go func() {
			first := watchdog.FirstOutput > 0
			wait := watchdog.FirstOutput
			if !first {
				wait = watchdog.Idle
			}
			timer := time.NewTimer(wait)
			defer timer.Stop()
			for {
				select {
				case <-activity:
					if !timer.Stop() {
						select {
						case <-timer.C:
						default:
						}
					}
					timer.Reset(watchdog.Idle)
				case <-timer.C:
					silent.Store(true)
					cancelSilence()
					return
				case <-stop:
					return
				}
			}
		}()
	}
	cmd.Stdout = outWriter
	cmd.Stderr = errWriter
	cmd.WaitDelay = waitDelay

	runErr := cmd.Run()
	stdout = outBuf.String()
	stderr = errBuf.String()

	if ctx.Err() != nil {
		// The total deadline expired: the process was killed, and the partial
		// output is what the command had said so far.
		return stdout, stderr, -1, StopDeadline, nil
	}
	if silent.Load() {
		// The silence clock fired first. It is the same "the run was cut" the
		// older entry points answer, with a different reason behind it.
		return stdout, stderr, -1, StopSilence, nil
	}

	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			return stdout, stderr, exitErr.ExitCode(), StopNone, nil
		}
		return stdout, stderr, -1, StopNone, fmt.Errorf("could not run the command: %w", runErr)
	}

	return stdout, stderr, 0, StopNone, nil
}

// sessionEnv is the host's session identity: the variable a client exports to
// the whole process tree it starts. It is a literal here, not a shared constant,
// because the shell edge must not depend on the adapter that reads a model from it.
const sessionEnv = "OPENCODE_SESSION_ID"

// childEnv is the environment one command runs with: the parent's, minus the
// session that started it, with PWD naming the directory the command runs in.
//
// Every subprocess used to inherit the session's PWD, and PWD is a path to the
// checkout that started the session: that is how a draw -meant to be its own
// root- could name the project it was drawn from. The fix lives here, in one
// place, so both shells hand the child the same environment.
//
// Names are compared without case because Windows environment names are
// case-insensitive; Abs keeps PWD a real path even when the caller passed "." or "".
func childEnv(dir string) []string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	env := make([]string, 0, len(os.Environ())+1)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "PWD") || strings.EqualFold(key, sessionEnv) {
			continue
		}
		env = append(env, entry)
	}
	return append(env, "PWD="+dir)
}

// prepareInput writes the input to a temporary file and returns it opened as the
// command's stdin, the command with every token replaced by its quoted path, and
// the cleanup that removes the directory afterwards.
//
// With no input nothing is written and no token is replaced: a command that asks
// for a prompt it was not given keeps its literal text instead of being pointed
// at a file that does not exist.
func prepareInput(command, input string) (stdin *os.File, prepared string, cleanup func(), err error) {
	if input == "" {
		return nil, command, func() {}, nil
	}

	dir, err := os.MkdirTemp("", "odachi-prompt-")
	if err != nil {
		return nil, "", func() {}, fmt.Errorf("could not prepare the prompt in a temporary file: %w", err)
	}
	cleanup = func() { _ = os.RemoveAll(dir) }

	path := filepath.Join(dir, "prompt.md")
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		return nil, "", cleanup, fmt.Errorf("could not write the prompt to a temporary file: %w", err)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, "", cleanup, fmt.Errorf("could not open the temporary prompt: %w", err)
	}
	cleanup = func() {
		_ = file.Close()
		_ = os.RemoveAll(dir)
	}

	return file, strings.ReplaceAll(command, promptToken, quotePath(path)), cleanup, nil
}
