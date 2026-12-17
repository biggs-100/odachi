package commandcode

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// Process is one running ACP server: the NDJSON stream on its stdin/stdout and
// its exit verdict. Wait is idempotent, so a reader that reached EOF and the
// cleanup path that closes the process both observe the same error.
type Process interface {
	io.ReadWriteCloser
	Wait() error
}

// Runner starts one ACP server in a directory. It exists so the adapter is
// testable against an in-memory server without spawning a real client.
type Runner interface {
	Start(ctx context.Context, dir string) (Process, error)
}

// ExitError reports that Command Code ran and exited non-zero.
type ExitError struct {
	Code   int
	Stderr string
}

func (err *ExitError) Error() string {
	return fmt.Sprintf("commandcode exited with code %d", err.Code)
}

// ExecRunner is the production runner: it invokes `cmdc acp` with the session
// directory as its working directory, so Command Code's own discovery and
// authentication stay owned by its CLI.
type ExecRunner struct {
	Binary string
}

// Start launches one ACP server. The extra context is canceled when the process
// is closed, so a finished or abandoned session never outlives its worker.
func (runner ExecRunner) Start(ctx context.Context, dir string) (Process, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	runCtx, cancel := context.WithCancel(ctx)
	command := exec.CommandContext(runCtx, runner.binary(), args()...)
	command.Dir = dir
	stdin, err := command.StdinPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("open commandcode stdin: %w", err)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("open commandcode stdout: %w", err)
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("run commandcode: %w", err)
	}
	return &execProcess{command: command, stdin: stdin, stdout: stdout, stderr: &stderr, cancel: cancel}, nil
}

// args is the exact argv the production runner passes: the ACP subcommand and
// nothing that could resume, continue or fork a session.
func args() []string { return []string{"acp"} }

func (runner ExecRunner) binary() string {
	if runner.Binary != "" {
		return runner.Binary
	}
	return "cmdc"
}

type execProcess struct {
	command *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	stderr  *bytes.Buffer
	cancel  context.CancelFunc
	once    sync.Once
	waitErr error
}

func (process *execProcess) Read(buffer []byte) (int, error) {
	return process.stdout.Read(buffer)
}

func (process *execProcess) Write(buffer []byte) (int, error) {
	return process.stdin.Write(buffer)
}

// Close cancels the process context and releases its pipes. The exit verdict is
// read through Wait.
func (process *execProcess) Close() error {
	process.cancel()
	_ = process.stdin.Close()
	_ = process.stdout.Close()
	return nil
}

// Wait waits once for the process and reports an exit code as *ExitError.
func (process *execProcess) Wait() error {
	process.once.Do(func() {
		err := process.command.Wait()
		if err == nil {
			return
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			process.waitErr = &ExitError{Code: exit.ExitCode(), Stderr: process.stderr.String()}
			return
		}
		process.waitErr = err
	})
	return process.waitErr
}
