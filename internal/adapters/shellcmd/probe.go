package shellcmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// ProbeOptions is one verifier or declared-check command. The runner builds the
// environment itself from an allowlist, runs the command in the frozen scratch,
// watches output and process-tree CPU, and writes a receipt beside the run.
type ProbeOptions struct {
	Dir            string
	Command        string
	Input          string
	TimeoutSeconds int
	FirstOutput    time.Duration
	Idle           time.Duration
	CPUPoll        time.Duration
	PassEnv        []string
	ReceiptPath    string
}

// ProbeReceipt is the evidence of one probe run. It records what ran, how it
// ended, whether the environment was cleaned, and the dependency roots the
// scratch receipt named.
type ProbeReceipt struct {
	Schema      int      `json:"schema"`
	Command     string   `json:"command"`
	ExitCode    int      `json:"exit_code"`
	Stop        string   `json:"stop"`
	Attempts    int      `json:"attempts"`
	CleanEnv    bool     `json:"clean_env"`
	CPUProgress bool     `json:"cpu_progress"`
	Linked      []string `json:"linked"`
	Missing     []string `json:"missing"`
}

// ProbeOutcome is what the caller receives from RunProbe.
type ProbeOutcome struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Stop     Stop
	Err      error
	Receipt  ProbeReceipt
}

// RunProbe runs one probe with a clean environment and a progress clock that
// counts both new output and process-tree CPU time. A stalled first attempt may
// be tried once more within the original total budget.
func RunProbe(opts ProbeOptions) ProbeOutcome {
	if opts.CPUPoll <= 0 {
		opts.CPUPoll = 250 * time.Millisecond
	}
	if strings.TrimSpace(opts.Dir) == "" {
		opts.Dir = "."
	}
	env, cleanupEnv, err := cleanProbeEnv(opts.Dir, opts.PassEnv)
	if err != nil {
		return ProbeOutcome{ExitCode: -1, Err: err}
	}
	defer cleanupEnv()

	deadline := time.Now().Add(time.Duration(opts.TimeoutSeconds) * time.Second)
	attempts := 0
	var last ProbeOutcome
	for {
		attempts++
		remaining := int(time.Until(deadline).Seconds())
		if remaining < 1 {
			remaining = 1
		}
		watchdog := Watchdog{FirstOutput: opts.FirstOutput, Idle: opts.Idle}
		stdout, stderr, exitCode, stop, cpuProgress, runErr := runProbeOnce(opts.Dir, opts.Command, opts.Input, remaining, env, watchdog, opts.CPUPoll)
		last = ProbeOutcome{Stdout: stdout, Stderr: stderr, ExitCode: exitCode, Stop: stop, Err: runErr, Receipt: ProbeReceipt{CPUProgress: cpuProgress}}
		if stop != StopSilence || attempts >= 2 || time.Until(deadline) <= time.Second {
			break
		}
	}
	last.Receipt = ProbeReceipt{
		Schema:      1,
		Command:     opts.Command,
		ExitCode:    last.ExitCode,
		Stop:        last.Stop.String(),
		Attempts:    attempts,
		CleanEnv:    true,
		CPUProgress: last.Receipt.CPUProgress,
		Linked:      scratchNames(opts.Dir, "linked"),
		Missing:     scratchNames(opts.Dir, "missing"),
	}
	if opts.ReceiptPath != "" {
		if err := writeProbeReceipt(opts.ReceiptPath, last.Receipt); err != nil && last.Err == nil {
			last.Err = err
		}
	}
	return last
}

func runProbeOnce(dir, command, input string, timeoutSeconds int, env []string, watchdog Watchdog, poll time.Duration) (string, string, int, Stop, bool, error) {
	stdin, prepared, cleanup, err := prepareInput(command, input)
	if err != nil {
		return "", "", 0, StopNone, false, err
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()
	watchCtx, cancelWatch := context.WithCancel(ctx)
	defer cancelWatch()
	cmd, err := newCommand(watchCtx, dir, prepared)
	if err != nil {
		return "", "", 0, StopNone, false, err
	}
	if len(env) > 0 {
		cmd.Env = env
	}
	cmd.Cancel = func() error { return killTree(cmd) }
	cmd.Stdin = stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = waitDelay

	var stalled atomic.Bool
	activity := make(chan struct{}, 1)
	ping := func() {
		select {
		case activity <- struct{}{}:
		default:
		}
	}
	cmd.Stdout = pingWriter{Writer: cmd.Stdout, ping: ping}
	cmd.Stderr = pingWriter{Writer: cmd.Stderr, ping: ping}

	if err := cmd.Start(); err != nil {
		return "", "", 0, StopNone, false, fmt.Errorf("could not run the command: %w", err)
	}
	stopWatcher := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		first := watchdog.FirstOutput > 0
		wait := watchdog.FirstOutput
		if !first {
			wait = watchdog.Idle
		}
		if wait <= 0 {
			return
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
				stalled.Store(true)
				cancelWatch()
				return
			case <-stopWatcher:
				return
			}
		}
	}()
	stopCPU := make(chan struct{})
	var cpuAdvanced atomic.Bool
	go func() {
		ticker := time.NewTicker(poll)
		defer ticker.Stop()
		last := processTreeCPU(cmd.Process.Pid)
		for {
			select {
			case <-ticker.C:
				now := processTreeCPU(cmd.Process.Pid)
				switch {
				case now > last:
					last = now
					cpuAdvanced.Store(true)
					// CPU growth is work: a child compiling or thinking in
					// silence is alive, and the silence clock counts it.
					ping()
				case now < last:
					// A child exited and its CPU left the tree's sum; reset the
					// baseline without counting that drop as progress.
					last = now
				}
			case <-stopCPU:
				return
			}
		}
	}()
	waitErr := cmd.Wait()
	close(stopWatcher)
	<-watcherDone
	close(stopCPU)
	if ctx.Err() != nil {
		return stdout.String(), stderr.String(), -1, StopDeadline, cpuAdvanced.Load(), nil
	}
	if stalled.Load() {
		return stdout.String(), stderr.String(), -1, StopSilence, cpuAdvanced.Load(), nil
	}
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			return stdout.String(), stderr.String(), exitErr.ExitCode(), StopNone, cpuAdvanced.Load(), nil
		}
		return stdout.String(), stderr.String(), -1, StopNone, cpuAdvanced.Load(), fmt.Errorf("could not run the command: %w", waitErr)
	}
	return stdout.String(), stderr.String(), 0, StopNone, cpuAdvanced.Load(), nil
}

// cleanProbeEnv is the allowlisted environment one probe runs with. HOME and
// temp point at a private scratch; the parent's secrets and unrelated variables
// never reach the command, while toolchain roots and Windows system roots keep
// installed tools resolvable.
func cleanProbeEnv(dir string, pass []string) ([]string, func(), error) {
	home, err := os.MkdirTemp("", "odachi-probe-home-")
	if err != nil {
		return nil, func() {}, err
	}
	tmp := filepath.Join(home, "tmp")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		_ = os.RemoveAll(home)
		return nil, func() {}, err
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}
	allow := map[string]bool{
		"path": true, "goroot": true, "gopath": true, "gomodcache": true, "gocache": true,
		"rustup_home": true, "cargo_home": true, "java_home": true, "gradle_user_home": true,
		"deno_dir": true, "pub_cache": true, "gem_home": true, "gem_path": true,
		"rbenv_root": true, "pyenv_root": true, "volta_home": true, "asdf_data_dir": true,
		"mise_data_dir": true, "node_compile_cache": true,
		"systemroot": true, "windir": true, "comspec": true, "pathext": true, "systemdrive": true,
		"programfiles": true, "programfiles(x86)": true, "programw6432": true,
		"commonprogramfiles": true, "commonprogramfiles(x86)": true, "commonprogramw6432": true,
		"programdata": true, "localappdata": true, "appdata": true, "xdg_cache_home": true,
		"xdg_config_home": true, "xdg_data_home": true,
		"golangci_lint_cache": true,
	}
	for _, name := range pass {
		if name = strings.TrimSpace(name); name != "" {
			allow[strings.ToLower(name)] = true
		}
	}
	env := []string{
		"HOME=" + home,
		"USERPROFILE=" + home,
		"TMPDIR=" + tmp,
		"TMP=" + tmp,
		"TEMP=" + tmp,
		"NODE_COMPILE_CACHE=" + filepath.Join(tmp, "node-compile-cache"),
		"NO_UPDATE_NOTIFIER=1",
		"PWD=" + absDir,
	}
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || !allow[strings.ToLower(key)] {
			continue
		}
		env = append(env, key+"="+value)
	}
	return env, func() { _ = os.RemoveAll(home) }, nil
}

func scratchNames(dir, key string) []string {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(dir), ".odachi-scratch.json"))
	if err != nil {
		return nil
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	var out []string
	switch key {
	case "linked":
		var links []struct {
			Path string `json:"path"`
		}
		if json.Unmarshal(raw[key], &links) == nil {
			for _, link := range links {
				out = append(out, link.Path)
			}
		}
	case "missing":
		_ = json.Unmarshal(raw[key], &out)
	}
	return out
}

func writeProbeReceipt(path string, receipt ProbeReceipt) error {
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".probe-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		// Windows rename refuses an existing destination; replacing the named
		// receipt is the point, so remove it and rename once more.
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			return err
		}
		return os.Rename(name, path)
	}
	return nil
}
