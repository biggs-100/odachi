package runtimeproof

// This file is the deterministic, opt-in Command Code ACP runtime-control
// harness. It is never wired to a verb: the ordinary CLI does not call it, and
// the test gate ODACHI_COMMANDCODE_RUNTIME_TEST=1 is what runs it. It builds a
// control ACP server in a temp directory, never starts the installed Command
// Code binary and never calls a live model.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/commandcode"
	"github.com/biggs-100/odachi/internal/adapters/fsx"
	grantapp "github.com/biggs-100/odachi/internal/app/grant"
	verifyapp "github.com/biggs-100/odachi/internal/app/verify"
	domaingrant "github.com/biggs-100/odachi/internal/domain/grant"
)

const commandCodeMethodLog = "methods.log"

// CommandCodeRuntimeProof is what the Command Code harness observed: how many
// times each grant spawned the ACP control, the sessions it received, whether a
// replay was refused without a spawn, the methods the control saw, the argv of
// every process, and the mutation refusal facts.
type CommandCodeRuntimeProof struct {
	SpawnsPerGrant  []int
	Sessions        []string
	ReplayRefused   bool
	ReplaySpawns    int
	MutationBefore  string
	MutationAfter   string
	MutationRefused bool
	MutationSealed  bool
	Argv            [][]string
	Methods         []string
}

// RunCommandCodeRuntimeProofs runs the freshness controls over the real Command
// Code adapter, a real durable grant store and a frozen candidate, with the
// control ACP server standing in for Command Code. It returns an error when a
// proof could not be observed; the caller asserts the facts in the proof.
func RunCommandCodeRuntimeProofs(ctx context.Context, control RuntimeControl, workRoot string) (CommandCodeRuntimeProof, error) {
	if strings.TrimSpace(control.Executable) == "" {
		return CommandCodeRuntimeProof{}, errors.New("the runtime control names no executable")
	}
	if strings.TrimSpace(workRoot) == "" {
		return CommandCodeRuntimeProof{}, errors.New("the runtime proof has no work directory")
	}
	if err := os.MkdirAll(workRoot, 0o755); err != nil {
		return CommandCodeRuntimeProof{}, fmt.Errorf("prepare the runtime proof work directory: %w", err)
	}

	source := filepath.Join(workRoot, "candidate")
	if err := writeRuntimeCandidate(source); err != nil {
		return CommandCodeRuntimeProof{}, err
	}

	store, err := grantapp.NewFileStore(filepath.Join(workRoot, "grant-store"))
	if err != nil {
		return CommandCodeRuntimeProof{}, err
	}
	service := grantapp.NewService(store)
	adapter := commandcode.New(commandcode.ExecRunner{Binary: control.Executable}, commandcode.PolicyVerifier)
	clock := &runtimeClock{now: time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)}
	freezer := &runtimeFreezer{source: source, root: filepath.Join(workRoot, "freezes")}

	request := verifyapp.ManagedVerify{
		Dir:      workRoot,
		Tree:     runtimeCandidateTree,
		Base:     runtimeCandidateBase,
		Runtime:  commandcodeRuntimeName,
		Model:    "control/planned",
		Verifier: "odachi-verify",
		Prompt:   "verify the frozen candidate",
	}
	deps := verifyapp.ManagedVerifyDeps{
		Freezer:   freezer,
		Grants:    service,
		Sessions:  commandCodeSessions{adapter: adapter},
		Executor:  commandCodeExecutor{adapter: adapter},
		Snapshots: runtimeSnapshots{},
		Clock:     clock,
	}

	proof := CommandCodeRuntimeProof{}
	var firstGrantID domaingrant.ID
	for run := 1; run <= 2; run++ {
		before, err := runtimeSpawnCount(control.logPath())
		if err != nil {
			return proof, err
		}
		result := verifyapp.RunManagedVerify(ctx, request, deps)
		if result.Code != verifyapp.CodeOK || result.Sealed == nil {
			return proof, fmt.Errorf("managed verify %d was refused: %s", run, result.Message)
		}
		after, err := runtimeSpawnCount(control.logPath())
		if err != nil {
			return proof, err
		}
		proof.SpawnsPerGrant = append(proof.SpawnsPerGrant, after-before)
		proof.Sessions = append(proof.Sessions, string(result.Sealed.Session))
		if run == 1 {
			firstGrantID = result.Sealed.Grant
		}
	}

	beforeReplay, err := runtimeSpawnCount(control.logPath())
	if err != nil {
		return proof, err
	}
	_, replayErr := service.Claim(ctx, firstGrantID)
	afterReplay, err := runtimeSpawnCount(control.logPath())
	if err != nil {
		return proof, err
	}
	proof.ReplayRefused = replayErr != nil
	proof.ReplaySpawns = afterReplay - beforeReplay
	if !proof.ReplayRefused {
		return proof, errors.New("replaying the completed grant was not refused")
	}

	mutating := &commandCodeMutatingExecutor{adapter: adapter}
	mutationDeps := deps
	mutationDeps.Executor = mutating
	beforeMutation, err := runtimeSpawnCount(control.logPath())
	if err != nil {
		return proof, err
	}
	mutation := verifyapp.RunManagedVerify(ctx, request, mutationDeps)
	afterMutation, err := runtimeSpawnCount(control.logPath())
	if err != nil {
		return proof, err
	}
	proof.SpawnsPerGrant = append(proof.SpawnsPerGrant, afterMutation-beforeMutation)
	proof.MutationBefore = mutating.before
	proof.MutationAfter = mutating.after
	proof.MutationRefused = mutation.Code != verifyapp.CodeOK && mutation.Sealed == nil
	proof.MutationSealed = mutation.Sealed != nil

	proof.Argv, err = runtimeSpawnArgv(control.logPath())
	if err != nil {
		return proof, err
	}
	proof.Methods, err = commandCodeMethods(control)
	if err != nil {
		return proof, err
	}
	return proof, nil
}

const commandcodeRuntimeName = "commandcode"

// commandCodeSessions turns the fresh-only Command Code adapter into the
// verifier's session boundary with the frozen directory and planned model.
type commandCodeSessions struct {
	adapter *commandcode.Adapter
}

func (sessions commandCodeSessions) CreateFreshSession(ctx context.Context, request verifyapp.VerifierSessionRequest) (verifyapp.VerifierSession, error) {
	session, err := sessions.adapter.CreateFreshSession(ctx, commandcode.SessionRequest{Dir: request.Dir, Model: request.Model})
	if err != nil {
		return verifyapp.VerifierSession{}, err
	}
	return verifyapp.VerifierSession{ID: session.ID, Model: session.Model.String()}, nil
}

// commandCodeExecutor sends the verifier prompt to the fresh session the
// service bound and reports the ACP answer.
type commandCodeExecutor struct {
	adapter *commandcode.Adapter
}

func (executor commandCodeExecutor) Execute(ctx context.Context, request verifyapp.VerifierExecutionRequest) (verifyapp.VerifierExecution, error) {
	result, err := executor.adapter.ExecuteSession(ctx, commandcode.ExecuteRequest{Session: request.Session, Prompt: request.Prompt})
	if err != nil {
		var exit *commandcode.ExitError
		if errors.Is(err, commandcode.ErrExit) && errors.As(err, &exit) {
			return verifyapp.VerifierExecution{Output: result.Text, ExitCode: exit.Code}, err
		}
		return verifyapp.VerifierExecution{Output: result.Text}, err
	}
	return verifyapp.VerifierExecution{Output: result.Text, ExitCode: 0}, nil
}

// commandCodeMutatingExecutor changes the frozen candidate before running the
// ACP prompt, so the proof shows the verifier's refusal to seal moved bytes.
type commandCodeMutatingExecutor struct {
	adapter *commandcode.Adapter
	before  string
	after   string
}

func (executor *commandCodeMutatingExecutor) Execute(ctx context.Context, request verifyapp.VerifierExecutionRequest) (verifyapp.VerifierExecution, error) {
	before, err := fsx.Snapshot(request.Dir)
	if err != nil {
		return verifyapp.VerifierExecution{}, err
	}
	target := filepath.Join(request.Dir, "internal", "candidate.txt")
	if err := os.WriteFile(target, []byte("mutated candidate\n"), 0o644); err != nil {
		return verifyapp.VerifierExecution{}, err
	}
	after, err := fsx.Snapshot(request.Dir)
	if err != nil {
		return verifyapp.VerifierExecution{}, err
	}
	executor.before, executor.after = before, after
	result, execErr := executor.adapter.ExecuteSession(ctx, commandcode.ExecuteRequest{Session: request.Session, Prompt: request.Prompt})
	if execErr != nil {
		return verifyapp.VerifierExecution{Output: result.Text}, execErr
	}
	return verifyapp.VerifierExecution{Output: result.Text, ExitCode: 0}, nil
}

// commandCodeMethods reads the method names the control recorded.
func commandCodeMethods(control RuntimeControl) ([]string, error) {
	path := filepath.Join(filepath.Dir(control.Executable), commandCodeMethodLog)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read the runtime method log: %w", err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\n"), nil
}

// BuildCommandCodeControl writes and builds the deterministic ACP control server
// in dir. It compiles one stdlib-only program with an isolated module, so the
// harness never depends on the repository's module graph or on an installed
// Command Code binary.
func BuildCommandCodeControl(ctx context.Context, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("prepare the runtime control directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module odachi-commandcode-control\n\ngo 1.20\n"), 0o644); err != nil {
		return "", fmt.Errorf("write the control module: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(commandCodeControlProgram), 0o644); err != nil {
		return "", fmt.Errorf("write the control program: %w", err)
	}
	executable := filepath.Join(dir, "commandcode-acp-control")
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	command := exec.CommandContext(ctx, "go", "build", "-o", executable, ".")
	command.Dir = dir
	command.Env = append(os.Environ(), "GO111MODULE=on", "GOWORK=off", "CGO_ENABLED=0", "GOFLAGS=")
	if output, err := command.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build the Command Code control executable: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return executable, nil
}

// commandCodeControlProgram is the deterministic stand-in for the Command Code
// ACP server. It reads NDJSON JSON-RPC from stdin, answers initialize,
// session/new, session/set_model and session/prompt, and records its argv,
// methods and sessions beside itself.
const commandCodeControlProgram = `package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) != 1 || args[0] != "acp" {
		fail("unexpected argv: " + strings.Join(args, " "))
	}
	executable, err := os.Executable()
	if err != nil {
		fail(err.Error())
	}
	base := filepath.Dir(executable)
	if err := appendLine(filepath.Join(base, "spawns.log"), mustJSON(args)); err != nil {
		fail(err.Error())
	}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 8<<20)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()
	write := func(message map[string]any) error {
		line, err := json.Marshal(message)
		if err != nil {
			return err
		}
		if _, err := writer.Write(append(line, '\n')); err != nil {
			return err
		}
		return writer.Flush()
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var message struct {
			JSONRPC string          ` + "`json:\"jsonrpc\"`" + `
			ID      json.RawMessage ` + "`json:\"id\"`" + `
			Method  string          ` + "`json:\"method\"`" + `
			Params  json.RawMessage ` + "`json:\"params\"`" + `
		}
		if err := json.Unmarshal([]byte(line), &message); err != nil {
			fail("malformed request: " + err.Error())
		}
		if message.Method == "" {
			continue
		}
		if err := appendLine(filepath.Join(base, "methods.log"), message.Method); err != nil {
			fail(err.Error())
		}
		switch message.Method {
		case "initialize":
			if err := write(map[string]any{
				"jsonrpc": "2.0", "id": message.ID,
				"result": map[string]any{"protocolVersion": 1, "agentInfo": map[string]any{"name": "commandcode-control", "version": "0"}},
			}); err != nil {
				fail(err.Error())
			}
		case "session/new":
			count, err := nextCount(filepath.Join(base, "counter"))
			if err != nil {
				fail(err.Error())
			}
			id := fmt.Sprintf("cc_ses_%d", count)
			model := fmt.Sprintf("control/model-%d", count)
			if err := write(map[string]any{
				"jsonrpc": "2.0", "id": message.ID,
				"result": map[string]any{
					"sessionId": id,
					"models": map[string]any{
						"currentModelId":  model,
						"availableModels": []map[string]any{{"modelId": model, "name": model}},
					},
				},
			}); err != nil {
				fail(err.Error())
			}
		case "session/set_model":
			var params struct {
				SessionID string ` + "`json:\"sessionId\"`" + `
				ModelID   string ` + "`json:\"modelId\"`" + `
			}
			if err := json.Unmarshal(message.Params, &params); err != nil {
				fail(err.Error())
			}
			if err := write(map[string]any{
				"jsonrpc": "2.0", "method": "session/update",
				"params": map[string]any{
					"sessionId": params.SessionID,
					"update": map[string]any{
						"sessionUpdate": "config_option_update",
						"configOptions": []map[string]any{{
							"id": "model", "name": "Model", "category": "model", "type": "select", "currentValue": params.ModelID,
						}},
					},
				},
			}); err != nil {
				fail(err.Error())
			}
			if err := write(map[string]any{"jsonrpc": "2.0", "id": message.ID, "result": map[string]any{}}); err != nil {
				fail(err.Error())
			}
		case "session/prompt":
			var params struct {
				SessionID string ` + "`json:\"sessionId\"`" + `
			}
			if err := json.Unmarshal(message.Params, &params); err != nil {
				fail(err.Error())
			}
			if err := write(map[string]any{
				"jsonrpc": "2.0", "method": "session/update",
				"params": map[string]any{
					"sessionId": params.SessionID,
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": "verified\n"},
					},
				},
			}); err != nil {
				fail(err.Error())
			}
			if err := write(map[string]any{
				"jsonrpc": "2.0", "id": message.ID,
				"result": map[string]any{"stopReason": "end_turn"},
			}); err != nil {
				fail(err.Error())
			}
		case "session/load", "session/resume", "session/continue", "continue":
			fail("forbidden method: " + message.Method)
		default:
			if err := write(map[string]any{
				"jsonrpc": "2.0", "id": message.ID,
				"error": map[string]any{"code": -32601, "message": "unexpected method " + message.Method},
			}); err != nil {
				fail(err.Error())
			}
		}
	}
	if err := scanner.Err(); err != nil {
		fail(err.Error())
	}
}

func mustJSON(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		fail(err.Error())
	}
	return string(raw)
}

func appendLine(path, line string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	_, err = file.Write([]byte(line + "\n"))
	return err
}

func nextCount(path string) (int, error) {
	count := 0
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		text := strings.TrimSpace(string(data))
		if text != "" {
			count, err = strconv.Atoi(text)
			if err != nil {
				return 0, err
			}
		}
	case !os.IsNotExist(err):
		return 0, err
	}
	count++
	if err := os.WriteFile(path, []byte(strconv.Itoa(count)), 0o600); err != nil {
		return 0, err
	}
	return count, nil
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(2)
}
`
