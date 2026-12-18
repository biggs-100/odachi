package commandcode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"unicode/utf8"

	grant "github.com/biggs-100/odachi/internal/domain/grant"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// Typed failures at the runtime boundary. A caller decides what each one means
// for the grant; the adapter never stores authority.
var (
	ErrCanceled         = errors.New("commandcode: session was canceled")
	ErrTimeout          = errors.New("commandcode: session timed out")
	ErrExit             = errors.New("commandcode: the ACP process exited")
	ErrRequest          = errors.New("commandcode: could not run the ACP process")
	ErrMalformedOutput  = errors.New("commandcode: malformed ACP output")
	ErrMissingSession   = errors.New("commandcode: session identity is missing")
	ErrMalformedSession = errors.New("commandcode: session identity is malformed")
	ErrDuplicateSession = errors.New("commandcode: duplicate session identity")
	ErrMissingModel     = errors.New("commandcode: the resolved model is missing")
	ErrMalformedModel   = errors.New("commandcode: the resolved model is malformed")
	ErrAuthRequired     = errors.New("commandcode: authentication is required; run cmdc login in a terminal")
	ErrEmptyPrompt      = errors.New("commandcode: the prompt is empty")
	ErrInvalidPrompt    = errors.New("commandcode: the prompt is not valid UTF-8")
	ErrPromptTooLarge   = errors.New("commandcode: the prompt is over the bound")
	ErrPromptSubmitted  = errors.New("commandcode: this fresh session already submitted its prompt")
	ErrEmptyAnswer      = errors.New("commandcode: the answer carries no text")
	ErrAnswerIncomplete = errors.New("commandcode: the answer did not finish with end_turn")
)

const (
	// acpProtocolVersion is the only protocol version this client speaks.
	acpProtocolVersion = 1
	// maxLineBytes bounds one NDJSON message so a runaway server cannot exhaust
	// memory. A prompt is sent in one line, so the bound leaves room for it.
	maxLineBytes = 16 << 20
	// maxPromptBytes bounds the prompt text before it is encoded and spent.
	maxPromptBytes = 4 << 20
	// maxAnswerBytes bounds the answer a model may stream back, the same bound
	// the OpenCode adapter applies to one assistant message.
	maxAnswerBytes = 4 << 20
	// maxSessionLength mirrors the grant domain's session bound.
	maxSessionLength = 256

	methodInitialize     = "initialize"
	methodSessionNew     = "session/new"
	methodSessionPrompt  = "session/prompt"
	methodSessionSet     = "session/set_model"
	methodUpdate         = "session/update"
	methodPermission     = "session/request_permission"
	updateMessageChunk   = "agent_message_chunk"
	updateConfigOption   = "config_option_update"
	updateModelOptionID  = "model"
	updateModelCategory  = "model"
	answerEndTurn        = "end_turn"
	authRequiredCode     = -32000
	methodNotFoundCode   = -32601
	jsonRPCVersion       = "2.0"
	outcomeSelected      = "selected"
	outcomeCancelled     = "cancelled"
	permissionAllowOnce  = "allow_once"
	permissionAllowAll   = "allow_always"
	permissionRejectOnce = "reject_once"
	permissionRejectAll  = "reject_always"
)

// ToolKind is the ACP permission category the server reports for a tool call.
type ToolKind string

const (
	KindRead    ToolKind = "read"
	KindSearch  ToolKind = "search"
	KindEdit    ToolKind = "edit"
	KindExecute ToolKind = "execute"
	KindFetch   ToolKind = "fetch"
	KindThink   ToolKind = "think"
	KindOther   ToolKind = "other"
)

// Policy decides, before the model sees an outcome, which tool-call kinds a
// fresh session may use. The zero value allows nothing.
type Policy struct {
	allowed map[ToolKind]struct{}
}

// NewPolicy builds a policy that allows exactly the named kinds.
func NewPolicy(kinds ...ToolKind) Policy {
	allowed := make(map[ToolKind]struct{}, len(kinds))
	for _, kind := range kinds {
		allowed[kind] = struct{}{}
	}
	return Policy{allowed: allowed}
}

// Allows reports whether kind is allowed. An empty or unknown kind is refused.
func (policy Policy) Allows(kind string) bool {
	if policy.allowed == nil {
		return false
	}
	_, ok := policy.allowed[ToolKind(kind)]
	return ok
}

// The three role policies the managed services install. A reviewer only reads
// and searches; a verifier also runs commands but never edits; a worker edits
// and runs inside its leased worktree. Everything else is refused.
var (
	PolicyReviewer = NewPolicy(KindRead, KindSearch)
	PolicyVerifier = NewPolicy(KindRead, KindSearch, KindExecute)
	PolicyWorker   = NewPolicy(KindRead, KindSearch, KindEdit, KindExecute)
)

// rpcError is the JSON-RPC error object ACP answers with.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (err *rpcError) Error() string {
	return fmt.Sprintf("ACP error %d: %s", err.Code, err.Message)
}

type incomingMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

type outgoingRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type outgoingResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result"`
}

type outgoingError struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Error   rpcError        `json:"error"`
}

type reply struct {
	result json.RawMessage
	err    *rpcError
	fatal  error
}

type configOption struct {
	ID           *string `json:"id"`
	Name         *string `json:"name"`
	Category     *string `json:"category"`
	CurrentValue *string `json:"currentValue"`
}

type modelState struct {
	CurrentModelID *string `json:"currentModelId"`
}

type newSessionResult struct {
	SessionID     *string        `json:"sessionId"`
	Models        *modelState    `json:"models"`
	ConfigOptions []configOption `json:"configOptions"`
}

type initializeResult struct {
	ProtocolVersion *int `json:"protocolVersion"`
}

type promptParams struct {
	SessionID string          `json:"sessionId"`
	Prompt    []promptContent `json:"prompt"`
}

type promptContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type promptResult struct {
	StopReason *string `json:"stopReason"`
}

type permissionParams struct {
	SessionID string `json:"sessionId"`
	ToolCall  *struct {
		ToolCallID *string `json:"toolCallId"`
		Title      *string `json:"title"`
		Kind       *string `json:"kind"`
	} `json:"toolCall"`
	Options []permissionOption `json:"options"`
}

type permissionOption struct {
	OptionID *string `json:"optionId"`
	Name     *string `json:"name"`
	Kind     *string `json:"kind"`
}

type permissionSelection struct {
	Outcome permissionOutcome `json:"outcome"`
}

type permissionOutcome struct {
	Outcome  string `json:"outcome"`
	OptionID string `json:"optionId,omitempty"`
}

type sessionUpdateParams struct {
	SessionID *string        `json:"sessionId"`
	Update    *sessionUpdate `json:"update"`
}

type sessionUpdate struct {
	SessionUpdate *string        `json:"sessionUpdate"`
	Content       *updateContent `json:"content"`
	ConfigOptions []configOption `json:"configOptions"`
}

type updateContent struct {
	Type *string `json:"type"`
	Text *string `json:"text"`
}

// conn is one ACP connection: one process, one fresh session, one JSON-RPC
// request at a time from this adapter plus the server's own requests and
// notifications. It never sends session/load, session/resume or continue.
type conn struct {
	proc   Process
	policy Policy

	writeMu sync.Mutex

	mu        sync.Mutex
	nextID    int64
	pending   map[int64]chan reply
	fatal     error
	failed    bool
	closed    sync.Once
	sessionID grant.SessionID
	resolved  Model
	model     Model

	promptActive bool
	promptText   strings.Builder
}

func newConn(proc Process, policy Policy) *conn {
	connection := &conn{
		proc:    proc,
		policy:  policy,
		pending: make(map[int64]chan reply),
	}
	go connection.readLoop()
	return connection
}

func (connection *conn) readLoop() {
	scanner := bufio.NewScanner(connection.proc)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		if err := connection.handleLine(append([]byte(nil), line...)); err != nil {
			connection.fail(err)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		connection.fail(fmt.Errorf("%w: %w", ErrMalformedOutput, err))
		return
	}
	connection.fail(connection.classifyExit())
}

// classifyExit waits for the process verdict and maps it to the typed failure
// the caller reads. A clean exit before an answer is still an unexpected end.
func (connection *conn) classifyExit() error {
	waitErr := connection.proc.Wait()
	if waitErr == nil {
		return fmt.Errorf("%w: the ACP process ended before answering", ErrRequest)
	}
	var exit *ExitError
	if errors.As(waitErr, &exit) {
		return fmt.Errorf("%w: %w", ErrExit, exit)
	}
	if errors.Is(waitErr, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrTimeout, waitErr)
	}
	if errors.Is(waitErr, context.Canceled) {
		return fmt.Errorf("%w: %w", ErrCanceled, waitErr)
	}
	return fmt.Errorf("%w: %w", ErrRequest, waitErr)
}

// fail records the one fatal transport failure, wakes every waiting caller and
// releases the process. Once a connection fails it never answers again.
func (connection *conn) fail(err error) {
	connection.mu.Lock()
	if connection.failed {
		connection.mu.Unlock()
		return
	}
	connection.failed = true
	if connection.fatal == nil {
		connection.fatal = err
	}
	fatal := connection.fatal
	pending := connection.pending
	connection.pending = make(map[int64]chan reply)
	connection.mu.Unlock()

	for _, waiter := range pending {
		select {
		case waiter <- reply{fatal: fatal}:
		default:
		}
	}
	connection.release()
}

// release closes the process once. A failed read loop and a successful finish
// both call it; the process contract makes Close and Wait idempotent.
func (connection *conn) release() {
	connection.closed.Do(func() {
		_ = connection.proc.Close()
		_ = connection.proc.Wait()
	})
}

func (connection *conn) writeLine(line []byte) error {
	if len(line) > maxLineBytes {
		return fmt.Errorf("%w: one message is %d bytes, over %d", ErrRequest, len(line), maxLineBytes)
	}
	payload := append(append([]byte(nil), line...), '\n')
	connection.writeMu.Lock()
	defer connection.writeMu.Unlock()
	for len(payload) > 0 {
		written, err := connection.proc.Write(payload)
		if err != nil {
			return fmt.Errorf("%w: write to the runtime: %w", ErrRequest, err)
		}
		if written == 0 {
			return fmt.Errorf("%w: the runtime accepted no bytes", ErrRequest)
		}
		payload = payload[written:]
	}
	return nil
}

func (connection *conn) nextRequestID() int64 {
	connection.mu.Lock()
	defer connection.mu.Unlock()
	connection.nextID++
	return connection.nextID
}

func (connection *conn) call(ctx context.Context, method string, params any, out any) error {
	if err := ctx.Err(); err != nil {
		return classifyContext(err)
	}
	id := connection.nextRequestID()
	waiter := make(chan reply, 1)
	connection.mu.Lock()
	if connection.fatal != nil {
		err := connection.fatal
		connection.mu.Unlock()
		return err
	}
	connection.pending[id] = waiter
	connection.mu.Unlock()

	payload, err := json.Marshal(outgoingRequest{JSONRPC: jsonRPCVersion, ID: id, Method: method, Params: params})
	if err != nil {
		connection.forget(id)
		return fmt.Errorf("%w: %w", ErrRequest, err)
	}
	if err := connection.writeLine(payload); err != nil {
		connection.forget(id)
		return err
	}

	select {
	case <-ctx.Done():
		connection.forget(id)
		return classifyContext(ctx.Err())
	case answer := <-waiter:
		if answer.fatal != nil {
			return answer.fatal
		}
		if answer.err != nil {
			return classifyRPCError(method, answer.err)
		}
		if out == nil {
			return nil
		}
		if err := decodeStrict(answer.result, out); err != nil {
			return fmt.Errorf("%w: %s: %w", ErrMalformedOutput, method, err)
		}
		return nil
	}
}

func (connection *conn) forget(id int64) {
	connection.mu.Lock()
	delete(connection.pending, id)
	connection.mu.Unlock()
}

func classifyRPCError(method string, err *rpcError) error {
	if err.Code == authRequiredCode {
		return fmt.Errorf("%w: %s", ErrAuthRequired, err.Message)
	}
	return fmt.Errorf("%w: %s: %w", ErrRequest, method, err)
}

func classifyContext(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrTimeout, err)
	}
	return fmt.Errorf("%w: %w", ErrCanceled, err)
}

func decodeStrict(data []byte, out any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(out); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after the JSON value")
	}
	return nil
}

func (connection *conn) handleLine(line []byte) error {
	var message incomingMessage
	if err := decodeStrict(line, &message); err != nil {
		return fmt.Errorf("%w: %w", ErrMalformedOutput, err)
	}
	if message.JSONRPC != jsonRPCVersion {
		return fmt.Errorf("%w: jsonrpc is %q, want %q", ErrMalformedOutput, message.JSONRPC, jsonRPCVersion)
	}
	hasID := hasMessageID(message.ID)
	if message.Method != "" {
		if hasID {
			return connection.handleServerRequest(message.ID, message.Method, message.Params)
		}
		return connection.handleNotification(message.Method, message.Params)
	}
	if !hasID {
		return fmt.Errorf("%w: response without an id", ErrMalformedOutput)
	}
	var id int64
	if err := json.Unmarshal(message.ID, &id); err != nil {
		return fmt.Errorf("%w: response id is not a number: %w", ErrMalformedOutput, err)
	}
	connection.mu.Lock()
	waiter, ok := connection.pending[id]
	if ok {
		delete(connection.pending, id)
	}
	connection.mu.Unlock()
	if !ok {
		// A late answer to a canceled call is not a protocol failure.
		return nil
	}
	if message.Error != nil {
		waiter <- reply{err: message.Error}
		return nil
	}
	if len(message.Result) == 0 {
		return fmt.Errorf("%w: response %d carries no result", ErrMalformedOutput, id)
	}
	waiter <- reply{result: message.Result}
	return nil
}

func hasMessageID(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	trimmed := strings.TrimSpace(string(raw))
	return trimmed != "" && trimmed != "null"
}

func (connection *conn) handleServerRequest(id json.RawMessage, method string, params json.RawMessage) error {
	if method != methodPermission {
		payload, err := json.Marshal(outgoingError{
			JSONRPC: jsonRPCVersion,
			ID:      id,
			Error:   rpcError{Code: methodNotFoundCode, Message: "Method not found: " + method},
		})
		if err != nil {
			return fmt.Errorf("%w: %w", ErrMalformedOutput, err)
		}
		return connection.writeLine(payload)
	}

	var request permissionParams
	if err := decodeStrict(params, &request); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrMalformedOutput, methodPermission, err)
	}
	currentSession := connection.currentSessionID()
	if request.SessionID != "" && currentSession != "" && grant.SessionID(request.SessionID) != currentSession {
		return fmt.Errorf("%w: permission request names another session %q", ErrMalformedOutput, request.SessionID)
	}
	kind := ""
	if request.ToolCall != nil && request.ToolCall.Kind != nil {
		kind = *request.ToolCall.Kind
	}
	allow := connection.policy.Allows(kind)
	outcome := permissionOutcome{Outcome: outcomeCancelled}
	if option := pickPermissionOption(request.Options, allow); option != "" {
		outcome = permissionOutcome{Outcome: outcomeSelected, OptionID: option}
	}
	payload, err := json.Marshal(outgoingResponse{
		JSONRPC: jsonRPCVersion,
		ID:      id,
		Result:  permissionSelection{Outcome: outcome},
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrMalformedOutput, err)
	}
	return connection.writeLine(payload)
}

func pickPermissionOption(options []permissionOption, allow bool) string {
	wanted := []string{permissionRejectOnce, permissionRejectAll}
	if allow {
		wanted = []string{permissionAllowOnce, permissionAllowAll}
	}
	for _, want := range wanted {
		for _, option := range options {
			if option.OptionID == nil {
				continue
			}
			if option.Kind != nil && *option.Kind == want {
				return *option.OptionID
			}
		}
	}
	for _, want := range wanted {
		for _, option := range options {
			if option.OptionID != nil && *option.OptionID == want {
				return *option.OptionID
			}
		}
	}
	return ""
}

func (connection *conn) handleNotification(method string, params json.RawMessage) error {
	if method != methodUpdate {
		return nil
	}
	var update sessionUpdateParams
	if err := decodeStrict(params, &update); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrMalformedOutput, methodUpdate, err)
	}
	currentSession := connection.currentSessionID()
	if update.SessionID != nil && currentSession != "" && grant.SessionID(*update.SessionID) != currentSession {
		return fmt.Errorf("%w: update names another session %q", ErrMalformedOutput, *update.SessionID)
	}
	if update.Update == nil || update.Update.SessionUpdate == nil {
		return fmt.Errorf("%w: session update carries no kind", ErrMalformedOutput)
	}
	switch *update.Update.SessionUpdate {
	case updateMessageChunk:
		if update.Update.Content == nil || update.Update.Content.Type == nil || *update.Update.Content.Type != "text" || update.Update.Content.Text == nil {
			return fmt.Errorf("%w: an agent message chunk carries no text", ErrMalformedOutput)
		}
		connection.mu.Lock()
		if connection.promptActive {
			if connection.promptText.Len()+len(*update.Update.Content.Text) > maxAnswerBytes {
				connection.mu.Unlock()
				return fmt.Errorf("%w: the answer is over %d bytes", ErrMalformedOutput, maxAnswerBytes)
			}
			connection.promptText.WriteString(*update.Update.Content.Text)
		}
		connection.mu.Unlock()
	case updateConfigOption:
		model, found, err := modelFromConfigOptions(update.Update.ConfigOptions)
		if err != nil {
			return err
		}
		if found {
			connection.mu.Lock()
			connection.model = model
			connection.mu.Unlock()
		}
	default:
		// Tool calls, thoughts, usage and command catalog updates are not the
		// answer: a reader is forward-compatible with a server that adds them.
	}
	return nil
}

func modelFromConfigOptions(options []configOption) (Model, bool, error) {
	for _, option := range options {
		isModel := (option.ID != nil && *option.ID == updateModelOptionID) ||
			(option.Category != nil && *option.Category == updateModelCategory)
		if !isModel {
			continue
		}
		if option.CurrentValue == nil || strings.TrimSpace(*option.CurrentValue) == "" {
			return Model{}, true, ErrMissingModel
		}
		normalized, err := domainreview.NormalizeModel(*option.CurrentValue)
		if err != nil || normalized == "" {
			return Model{}, true, fmt.Errorf("%w: %v", ErrMalformedModel, err)
		}
		return Model{ID: normalized}, true, nil
	}
	return Model{}, false, nil
}

func (connection *conn) initialize(ctx context.Context) error {
	params := map[string]any{
		"protocolVersion":    acpProtocolVersion,
		"clientCapabilities": map[string]any{},
	}
	var result initializeResult
	if err := connection.call(ctx, methodInitialize, params, &result); err != nil {
		return err
	}
	if result.ProtocolVersion == nil || *result.ProtocolVersion != acpProtocolVersion {
		return fmt.Errorf("%w: protocolVersion is not %d", ErrMalformedOutput, acpProtocolVersion)
	}
	return nil
}

func (connection *conn) newSession(ctx context.Context, dir string) (grant.SessionID, Model, error) {
	params := map[string]any{
		"cwd":        dir,
		"mcpServers": []any{},
	}
	var result newSessionResult
	if err := connection.call(ctx, methodSessionNew, params, &result); err != nil {
		return "", Model{}, err
	}
	if result.SessionID == nil || strings.TrimSpace(*result.SessionID) == "" {
		return "", Model{}, ErrMissingSession
	}
	id := grant.SessionID(*result.SessionID)
	if !validSessionID(id) {
		return "", Model{}, ErrMalformedSession
	}
	model, found, err := modelFromNewSession(result)
	if err != nil {
		return "", Model{}, err
	}
	if !found {
		return "", Model{}, ErrMissingModel
	}
	connection.mu.Lock()
	connection.sessionID = id
	connection.resolved = model
	connection.model = model
	connection.mu.Unlock()
	return id, model, nil
}

func modelFromNewSession(result newSessionResult) (Model, bool, error) {
	if result.Models != nil && result.Models.CurrentModelID != nil && strings.TrimSpace(*result.Models.CurrentModelID) != "" {
		normalized, err := domainreview.NormalizeModel(*result.Models.CurrentModelID)
		if err != nil || normalized == "" {
			return Model{}, true, fmt.Errorf("%w: %v", ErrMalformedModel, err)
		}
		return Model{ID: normalized}, true, nil
	}
	return modelFromConfigOptions(result.ConfigOptions)
}

func (connection *conn) setModel(ctx context.Context, model string) error {
	params := map[string]any{
		"sessionId": string(connection.currentSessionID()),
		"modelId":   model,
	}
	return connection.call(ctx, methodSessionSet, params, nil)
}

func (connection *conn) prompt(ctx context.Context, text string) (WorkerResult, error) {
	connection.mu.Lock()
	connection.promptActive = true
	connection.promptText.Reset()
	connection.mu.Unlock()
	defer func() {
		connection.mu.Lock()
		connection.promptActive = false
		connection.mu.Unlock()
	}()

	sessionID := connection.currentSessionID()
	params := promptParams{
		SessionID: string(sessionID),
		Prompt:    []promptContent{{Type: "text", Text: text}},
	}
	var result promptResult
	if err := connection.call(ctx, methodSessionPrompt, params, &result); err != nil {
		return WorkerResult{}, err
	}
	if result.StopReason == nil || strings.TrimSpace(*result.StopReason) == "" {
		return WorkerResult{}, fmt.Errorf("%w: the prompt result carries no stopReason", ErrMalformedOutput)
	}
	if *result.StopReason != answerEndTurn {
		return WorkerResult{}, fmt.Errorf("%w: the answer finished with %q", ErrAnswerIncomplete, *result.StopReason)
	}

	connection.mu.Lock()
	answer := connection.promptText.String()
	resolved := connection.resolved
	observed := connection.model
	connection.mu.Unlock()
	if strings.TrimSpace(answer) == "" {
		return WorkerResult{}, ErrEmptyAnswer
	}
	return WorkerResult{
		Session:  sessionID,
		Text:     answer,
		Finish:   answerEndTurn,
		Resolved: resolved,
		Observed: observed,
	}, nil
}

func validSessionID(id grant.SessionID) bool {
	if len(id) == 0 || len(id) > maxSessionLength {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.', r == ':':
		default:
			return false
		}
	}
	return true
}

func validatePrompt(prompt string) error {
	switch {
	case !utf8.ValidString(prompt):
		return ErrInvalidPrompt
	case strings.TrimSpace(prompt) == "":
		return ErrEmptyPrompt
	case len(prompt) > maxPromptBytes:
		return fmt.Errorf("%w: %d bytes, over %d", ErrPromptTooLarge, len(prompt), maxPromptBytes)
	default:
		return nil
	}
}

func (connection *conn) currentModel() Model {
	connection.mu.Lock()
	defer connection.mu.Unlock()
	return connection.model
}

func (connection *conn) currentSessionID() grant.SessionID {
	connection.mu.Lock()
	defer connection.mu.Unlock()
	return connection.sessionID
}
