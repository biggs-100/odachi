package commandcode

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
)

// fakeExit makes the fake ACP server end with a non-zero exit verdict.
type fakeExit struct {
	Code   int
	Stderr string
}

func (exit *fakeExit) Error() string { return "fake ACP server exit" }

// fakeACP is one in-memory ACP server behind a net.Pipe. It records every
// client method in order, answers with JSON-RPC lines and can ask the client
// for a permission while a prompt is in flight.
type fakeACP struct {
	conn      net.Conn
	scanner   *bufio.Scanner
	writeMu   sync.Mutex
	mu        sync.Mutex
	calls     []string
	params    map[string][]json.RawMessage
	answers   []string
	nextAskID int64
}

func (server *fakeACP) record(method string, params json.RawMessage) {
	server.mu.Lock()
	server.calls = append(server.calls, method)
	server.params[method] = append(server.params[method], append(json.RawMessage(nil), params...))
	server.mu.Unlock()
}

func (server *fakeACP) methodCount(method string) int {
	server.mu.Lock()
	defer server.mu.Unlock()
	return len(server.params[method])
}

func (server *fakeACP) methodParams(method string) []json.RawMessage {
	server.mu.Lock()
	defer server.mu.Unlock()
	return append([]json.RawMessage(nil), server.params[method]...)
}

func (server *fakeACP) callSequence() []string {
	server.mu.Lock()
	defer server.mu.Unlock()
	return append([]string(nil), server.calls...)
}

func (server *fakeACP) permissionAnswers() []string {
	server.mu.Lock()
	defer server.mu.Unlock()
	return append([]string(nil), server.answers...)
}

func (server *fakeACP) writeLine(payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return server.writeRaw(string(raw) + "\n")
}

func (server *fakeACP) writeRaw(line string) error {
	server.writeMu.Lock()
	defer server.writeMu.Unlock()
	_, err := server.conn.Write([]byte(line))
	return err
}

func (server *fakeACP) respond(id json.RawMessage, result any) error {
	return server.writeLine(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func (server *fakeACP) respondError(id json.RawMessage, code int, message string) error {
	return server.writeLine(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   map[string]any{"code": code, "message": message},
	})
}

func (server *fakeACP) notify(method string, params any) error {
	return server.writeLine(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

func (server *fakeACP) update(sessionID, update any) error {
	return server.notify(methodUpdate, map[string]any{"sessionId": sessionID, "update": update})
}

func (server *fakeACP) chunk(sessionID, text string) error {
	return server.update(sessionID, map[string]any{
		"sessionUpdate": updateMessageChunk,
		"content":       map[string]any{"type": "text", "text": text},
	})
}

func (server *fakeACP) configModel(sessionID, model string) error {
	return server.update(sessionID, map[string]any{
		"sessionUpdate": updateConfigOption,
		"configOptions": []map[string]any{{
			"id": updateModelOptionID, "name": "Model", "category": updateModelCategory,
			"type": "select", "currentValue": model,
		}},
	})
}

type serverMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

func (server *fakeACP) nextMessage() (serverMessage, error) {
	if !server.scanner.Scan() {
		if err := server.scanner.Err(); err != nil {
			return serverMessage{}, err
		}
		return serverMessage{}, errors.New("connection closed")
	}
	var message serverMessage
	if err := json.Unmarshal(server.scanner.Bytes(), &message); err != nil {
		return serverMessage{}, err
	}
	return message, nil
}

// askPermission sends session/request_permission and waits for the client's
// answer, returning the selected option id or "cancelled".
func (server *fakeACP) askPermission(sessionID, kind string) (string, error) {
	options := []map[string]any{
		{"optionId": permissionAllowOnce, "name": "Allow once", "kind": permissionAllowOnce},
		{"optionId": permissionRejectOnce, "name": "Reject", "kind": permissionRejectOnce},
	}
	return server.askPermissionWith(sessionID, kind, options)
}

func (server *fakeACP) askPermissionWith(sessionID, kind string, options []map[string]any) (string, error) {
	server.mu.Lock()
	server.nextAskID++
	id := server.nextAskID
	server.mu.Unlock()
	err := server.writeLine(map[string]any{
		"jsonrpc": "2.0", "id": id, "method": methodPermission,
		"params": map[string]any{
			"sessionId": sessionID,
			"toolCall": map[string]any{
				"toolCallId": fmt.Sprintf("call-%d", id),
				"title":      "tool " + kind,
				"kind":       kind,
			},
			"options": options,
		},
	})
	if err != nil {
		return "", err
	}
	for {
		message, err := server.nextMessage()
		if err != nil {
			return "", err
		}
		if message.Method != "" {
			continue
		}
		var answerID int64
		if err := json.Unmarshal(message.ID, &answerID); err != nil || answerID != int64(id) {
			continue
		}
		if message.Error != nil {
			return "", message.Error
		}
		var result permissionSelection
		if err := json.Unmarshal(message.Result, &result); err != nil {
			return "", err
		}
		if result.Outcome.Outcome != outcomeSelected {
			server.mu.Lock()
			server.answers = append(server.answers, result.Outcome.Outcome)
			server.mu.Unlock()
			return result.Outcome.Outcome, nil
		}
		server.mu.Lock()
		server.answers = append(server.answers, result.Outcome.OptionID)
		server.mu.Unlock()
		return result.Outcome.OptionID, nil
	}
}

type fakeProcess struct {
	conn      net.Conn
	done      chan struct{}
	waitErr   error
	closed    atomic.Bool
	waitCalls atomic.Int32
}

func (process *fakeProcess) Read(buffer []byte) (int, error)  { return process.conn.Read(buffer) }
func (process *fakeProcess) Write(buffer []byte) (int, error) { return process.conn.Write(buffer) }
func (process *fakeProcess) Close() error {
	process.closed.Store(true)
	return process.conn.Close()
}
func (process *fakeProcess) Wait() error {
	process.waitCalls.Add(1)
	<-process.done
	return process.waitErr
}

type fakeRunner struct {
	mu        sync.Mutex
	dirs      []string
	servers   []*fakeACP
	processes []*fakeProcess
	handler   func(server *fakeACP, method string, id json.RawMessage, params json.RawMessage) error
	startErr  error
}

func (runner *fakeRunner) Start(ctx context.Context, dir string) (Process, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if runner.startErr != nil {
		return nil, runner.startErr
	}
	client, serverConn := net.Pipe()
	process := &fakeProcess{conn: client, done: make(chan struct{})}
	server := &fakeACP{
		conn:    serverConn,
		scanner: bufio.NewScanner(serverConn),
		params:  make(map[string][]json.RawMessage),
	}
	server.scanner.Buffer(make([]byte, 0, 64*1024), 16<<20)
	runner.mu.Lock()
	runner.dirs = append(runner.dirs, dir)
	runner.servers = append(runner.servers, server)
	runner.processes = append(runner.processes, process)
	handler := runner.handler
	runner.mu.Unlock()

	go func() {
		defer close(process.done)
		defer func() { _ = serverConn.Close() }()
		for {
			message, err := server.nextMessage()
			if err != nil {
				return
			}
			if message.Method == "" {
				continue
			}
			server.record(message.Method, message.Params)
			if handler == nil {
				continue
			}
			if err := handler(server, message.Method, message.ID, message.Params); err != nil {
				var exit *fakeExit
				if errors.As(err, &exit) {
					process.waitErr = &ExitError{Code: exit.Code, Stderr: exit.Stderr}
				}
				return
			}
		}
	}()
	return process, nil
}

func (runner *fakeRunner) startedDirs() []string {
	runner.mu.Lock()
	defer runner.mu.Unlock()
	return append([]string(nil), runner.dirs...)
}

func (runner *fakeRunner) startedServers() []*fakeACP {
	runner.mu.Lock()
	defer runner.mu.Unlock()
	return append([]*fakeACP(nil), runner.servers...)
}

func (runner *fakeRunner) startedProcesses() []*fakeProcess {
	runner.mu.Lock()
	defer runner.mu.Unlock()
	return append([]*fakeProcess(nil), runner.processes...)
}
