package commandcode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func stringPtr(value string) *string { return &value }

type acpConfig struct {
	SessionID          string
	Model              string
	ConfigModel        string
	PromptChunks       []string
	StopReason         string
	OmitStop           bool
	SetModelObserved   *string
	SetModelError      *rpcError
	NewSessionError    *rpcError
	InitializeProtocol *int
	MalformedAt        string
	ExitAt             string
	PromptHook         func(server *fakeACP, sessionID string) error
}

func (cfg acpConfig) handler() func(*fakeACP, string, json.RawMessage, json.RawMessage) error {
	return func(server *fakeACP, method string, id json.RawMessage, params json.RawMessage) error {
		if cfg.MalformedAt == method {
			return server.writeRaw("{not json}\n")
		}
		if cfg.ExitAt == method {
			return &fakeExit{Code: 7, Stderr: "boom"}
		}
		switch method {
		case methodInitialize:
			protocol := acpProtocolVersion
			if cfg.InitializeProtocol != nil {
				protocol = *cfg.InitializeProtocol
			}
			return server.respond(id, map[string]any{"protocolVersion": protocol})
		case methodSessionNew:
			if cfg.NewSessionError != nil {
				return server.respondError(id, cfg.NewSessionError.Code, cfg.NewSessionError.Message)
			}
			result := map[string]any{"sessionId": cfg.SessionID}
			if cfg.ConfigModel == "" || cfg.Model != "" {
				result["models"] = map[string]any{"currentModelId": cfg.Model}
			}
			if cfg.ConfigModel != "" {
				result["configOptions"] = []map[string]any{{
					"id": updateModelOptionID, "name": "Model", "category": updateModelCategory,
					"type": "select", "currentValue": cfg.ConfigModel,
				}}
			}
			return server.respond(id, result)
		case methodSessionSet:
			if cfg.SetModelError != nil {
				return server.respondError(id, cfg.SetModelError.Code, cfg.SetModelError.Message)
			}
			var request struct {
				SessionID string `json:"sessionId"`
				ModelID   string `json:"modelId"`
			}
			if err := json.Unmarshal(params, &request); err != nil {
				return err
			}
			if cfg.SetModelObserved != nil {
				if err := server.configModel(request.SessionID, *cfg.SetModelObserved); err != nil {
					return err
				}
			}
			return server.respond(id, map[string]any{})
		case methodSessionPrompt:
			var request struct {
				SessionID string `json:"sessionId"`
			}
			if err := json.Unmarshal(params, &request); err != nil {
				return err
			}
			if cfg.PromptHook != nil {
				if err := cfg.PromptHook(server, request.SessionID); err != nil {
					return err
				}
			}
			for _, chunk := range cfg.PromptChunks {
				if err := server.chunk(request.SessionID, chunk); err != nil {
					return err
				}
			}
			if cfg.OmitStop {
				return server.respond(id, map[string]any{})
			}
			stop := cfg.StopReason
			if stop == "" {
				stop = answerEndTurn
			}
			return server.respond(id, map[string]any{"stopReason": stop})
		default:
			return server.respondError(id, methodNotFoundCode, "unexpected method "+method)
		}
	}
}

func newWorker(t *testing.T, cfg acpConfig, policy Policy, request WorkerRequest) (*fakeRunner, *Worker, error) {
	t.Helper()
	runner := &fakeRunner{handler: cfg.handler()}
	adapter := New(runner, policy)
	if request.Dir == "" {
		request.Dir = t.TempDir()
	}
	worker, err := adapter.StartFresh(context.Background(), request)
	return runner, worker, err
}

func wantErr(t *testing.T, got error, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want errors.Is(_, %v)", got, want)
	}
}

func TestFreshSessionRunsOnePromptAndClosesProcess(t *testing.T) {
	dir := t.TempDir()
	cfg := acpConfig{
		SessionID:    "sess-1",
		Model:        "deepseek/deepseek-v4.1-flash",
		PromptChunks: []string{"hello ", "world"},
	}
	runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{Dir: dir})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	if got := worker.Session(); got.ID != "sess-1" || got.Model.String() != cfg.Model {
		t.Fatalf("Session() = %+v, want sess-1 / %s", got, cfg.Model)
	}
	if dirs := runner.startedDirs(); len(dirs) != 1 || dirs[0] != dir {
		t.Fatalf("runner dirs = %v, want [%s]", dirs, dir)
	}

	result, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Text != "hello world" || result.Finish != answerEndTurn {
		t.Errorf("result = %+v, want hello world ending end_turn", result)
	}
	if result.Session != "sess-1" || result.Resolved.String() != cfg.Model || result.Observed.String() != cfg.Model {
		t.Errorf("result facts = %+v, want sess-1 / %s", result, cfg.Model)
	}

	server := runner.startedServers()[0]
	wantSequence := []string{methodInitialize, methodSessionNew, methodSessionPrompt}
	if got := server.callSequence(); !slices.Equal(got, wantSequence) {
		t.Errorf("call sequence = %v, want %v", got, wantSequence)
	}
	for _, forbidden := range []string{"session/load", "session/resume", "continue", "session/close"} {
		if server.methodCount(forbidden) != 0 {
			t.Errorf("adapter sent %q", forbidden)
		}
	}
	var newSession struct {
		Cwd string `json:"cwd"`
	}
	if err := json.Unmarshal(server.methodParams(methodSessionNew)[0], &newSession); err != nil {
		t.Fatalf("decode session/new params: %v", err)
	}
	if newSession.Cwd != dir {
		t.Errorf("session/new cwd = %q, want %q", newSession.Cwd, dir)
	}
	var prompt struct {
		SessionID string `json:"sessionId"`
		Prompt    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"prompt"`
	}
	if err := json.Unmarshal(server.methodParams(methodSessionPrompt)[0], &prompt); err != nil {
		t.Fatalf("decode session/prompt params: %v", err)
	}
	if prompt.SessionID != "sess-1" || len(prompt.Prompt) != 1 || prompt.Prompt[0].Type != "text" || prompt.Prompt[0].Text != "work" {
		t.Errorf("session/prompt params = %+v", prompt)
	}

	process := runner.startedProcesses()[0]
	if !process.closed.Load() {
		t.Error("the process was not closed after the prompt")
	}
	if err := worker.Close(); err != nil {
		t.Errorf("second Close = %v, want nil", err)
	}
}

func TestSetModelIsRequestedAndObserved(t *testing.T) {
	cfg := acpConfig{
		SessionID:        "sess-set",
		Model:            "default/model",
		SetModelObserved: stringPtr("subq/subq-savant-1.4"),
		PromptChunks:     []string{"done"},
	}
	runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{Model: "subq/subq-savant-1.4"})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	if got := worker.Session().Model.String(); got != "subq/subq-savant-1.4" {
		t.Errorf("Session().Model = %q, want the observed requested model", got)
	}
	result, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Resolved.String() != "default/model" || result.Observed.String() != "subq/subq-savant-1.4" {
		t.Errorf("models = %+v, want Resolved the creation model and Observed the selected model", result)
	}

	server := runner.startedServers()[0]
	if !slices.Contains(server.callSequence(), methodSessionSet) {
		t.Fatalf("session/set_model was not sent: %v", server.callSequence())
	}
	var setModel struct {
		SessionID string `json:"sessionId"`
		ModelID   string `json:"modelId"`
	}
	if err := json.Unmarshal(server.methodParams(methodSessionSet)[0], &setModel); err != nil {
		t.Fatalf("decode session/set_model params: %v", err)
	}
	if setModel.SessionID != "sess-set" || setModel.ModelID != "subq/subq-savant-1.4" {
		t.Errorf("session/set_model params = %+v", setModel)
	}
}

func TestPlannedAndObservedModelMismatchIsVisible(t *testing.T) {
	cfg := acpConfig{
		SessionID:    "sess-mismatch",
		Model:        "default/model",
		PromptChunks: []string{"done"},
	}
	_, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{Model: "subq/subq-savant-1.4"})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	if got := worker.Session().Model.String(); got != "default/model" {
		t.Errorf("Session().Model = %q, want the runtime's observed default", got)
	}
	result, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Observed.String() == "subq/subq-savant-1.4" {
		t.Errorf("a missing observation claimed the planned model: %+v", result)
	}
}

func TestResolvedModelComesFromConfigOptionsWhenModelsIsAbsent(t *testing.T) {
	cfg := acpConfig{
		SessionID:    "sess-config",
		ConfigModel:  "fallback/model",
		PromptChunks: []string{"ok"},
	}
	_, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	if got := worker.Session().Model.String(); got != "fallback/model" {
		t.Fatalf("Session().Model = %q, want the configOptions resolver fallback/model", got)
	}
}

func TestFreshSessionRefusals(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name    string
		cfg     acpConfig
		request WorkerRequest
		want    error
		check   func(t *testing.T, err error)
	}{
		{
			name: "missing session",
			cfg:  acpConfig{SessionID: "", Model: "m/x"},
			want: ErrMissingSession,
		},
		{
			name: "malformed session",
			cfg:  acpConfig{SessionID: "bad id!", Model: "m/x"},
			want: ErrMalformedSession,
		},
		{
			name: "missing model",
			cfg:  acpConfig{SessionID: "sess-missing-model"},
			want: ErrMissingModel,
		},
		{
			name: "malformed model",
			cfg:  acpConfig{SessionID: "sess-bad-model", Model: "bad model"},
			want: ErrMalformedModel,
		},
		{
			name: "auth required",
			cfg: acpConfig{
				SessionID:       "sess-auth",
				NewSessionError: &rpcError{Code: authRequiredCode, Message: "Not authenticated. Run `cmd login` in a terminal first."},
			},
			want: ErrAuthRequired,
		},
		{
			name: "malformed initialize output",
			cfg:  acpConfig{SessionID: "sess-mal", Model: "m/x", MalformedAt: methodInitialize},
			want: ErrMalformedOutput,
		},
		{
			name: "malformed session output",
			cfg:  acpConfig{SessionID: "sess-mal2", Model: "m/x", MalformedAt: methodSessionNew},
			want: ErrMalformedOutput,
		},
		{
			name: "process exits",
			cfg:  acpConfig{SessionID: "sess-exit", Model: "m/x", ExitAt: methodInitialize},
			want: ErrExit,
		},
		{
			name: "wrong protocol version",
			cfg:  acpConfig{SessionID: "sess-proto", Model: "m/x", InitializeProtocol: func() *int { v := 2; return &v }()},
			want: ErrMalformedOutput,
		},
		{
			name:    "relative directory",
			cfg:     acpConfig{SessionID: "sess-rel", Model: "m/x"},
			request: WorkerRequest{Dir: "relative/tree"},
			want:    ErrRequest,
		},
		{
			name:    "invalid planned model",
			cfg:     acpConfig{SessionID: "sess-plan", Model: "m/x"},
			request: WorkerRequest{Model: "bad model"},
			want:    ErrMalformedModel,
		},
		{
			name:    "unsupported planned model",
			cfg:     acpConfig{SessionID: "sess-unknown", Model: "m/x", SetModelError: &rpcError{Code: -32602, Message: "Unknown model: nope/nope"}},
			request: WorkerRequest{Model: "nope/nope"},
			want:    ErrRequest,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := test.request
			if request.Dir == "" {
				request.Dir = dir
			}
			_, worker, err := newWorker(t, test.cfg, PolicyWorker, request)
			if err == nil {
				if worker != nil {
					_ = worker.Close()
				}
				t.Fatal("StartFresh succeeded, want a refusal")
			}
			wantErr(t, err, test.want)
			if test.want == ErrExit {
				var exit *ExitError
				if !errors.As(err, &exit) || exit.Code != 7 || exit.Stderr != "boom" {
					t.Errorf("error = %v, want an ExitError with code 7 and stderr boom", err)
				}
			}
		})
	}

	runner := &fakeRunner{handler: acpConfig{SessionID: "sess-dup", Model: "m/x"}.handler()}
	adapter := New(runner, PolicyWorker)
	first, err := adapter.StartFresh(context.Background(), WorkerRequest{Dir: dir})
	if err != nil {
		t.Fatalf("first StartFresh: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	_, err = adapter.StartFresh(context.Background(), WorkerRequest{Dir: dir})
	wantErr(t, err, ErrDuplicateSession)
}

func TestNilRunnerIsRefused(t *testing.T) {
	adapter := New(nil, PolicyWorker)
	_, err := adapter.StartFresh(context.Background(), WorkerRequest{Dir: t.TempDir()})
	wantErr(t, err, ErrRequest)
}

func TestWrappedRunnerExitIsClassified(t *testing.T) {
	runner := &fakeRunner{startErr: fmt.Errorf("runner failed: %w", &ExitError{Code: 7, Stderr: "boom"})}
	adapter := New(runner, PolicyWorker)
	_, err := adapter.StartFresh(context.Background(), WorkerRequest{Dir: t.TempDir()})
	wantErr(t, err, ErrExit)
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != 7 || exit.Stderr != "boom" {
		t.Fatalf("error = %v, want a wrapped ExitError with code 7 and stderr boom", err)
	}
}

func TestSecondExecutionIsRefusedAndPromptIsSentOnce(t *testing.T) {
	cfg := acpConfig{SessionID: "sess-once", Model: "m/x", PromptChunks: []string{"ok"}}
	runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	if _, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"}); err != nil {
		t.Fatalf("first Execute: %v", err)
	}
	_, err = worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "again"})
	wantErr(t, err, ErrPromptSubmitted)
	if count := runner.startedServers()[0].methodCount(methodSessionPrompt); count != 1 {
		t.Errorf("session/prompt sent %d times, want 1", count)
	}
}

func TestPromptValidationHappensBeforeSubmission(t *testing.T) {
	cfg := acpConfig{SessionID: "sess-valid", Model: "m/x", PromptChunks: []string{"ok"}}
	runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	_, err = worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "  "})
	wantErr(t, err, ErrEmptyPrompt)
	_, err = worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "bad\xff"})
	wantErr(t, err, ErrInvalidPrompt)
	_, err = worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: strings.Repeat("a", maxPromptBytes+1)})
	wantErr(t, err, ErrPromptTooLarge)
	if count := runner.startedServers()[0].methodCount(methodSessionPrompt); count != 0 {
		t.Fatalf("an invalid prompt reached the runtime %d times", count)
	}
	if _, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "valid"}); err != nil {
		t.Fatalf("a valid prompt after validation refusals failed: %v", err)
	}
	if count := runner.startedServers()[0].methodCount(methodSessionPrompt); count != 1 {
		t.Errorf("session/prompt sent %d times, want 1", count)
	}
}

func TestCanceledContextSendsNothing(t *testing.T) {
	cfg := acpConfig{SessionID: "sess-cancel", Model: "m/x", PromptChunks: []string{"ok"}}
	runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = worker.Execute(ctx, WorkerExecutionRequest{Prompt: "work"})
	wantErr(t, err, ErrCanceled)
	if count := runner.startedServers()[0].methodCount(methodSessionPrompt); count != 0 {
		t.Errorf("a canceled run sent session/prompt %d times", count)
	}
	_ = worker.Close()
}

func TestPromptFailuresFailClosed(t *testing.T) {
	cases := []struct {
		name string
		cfg  acpConfig
		want error
	}{
		{
			name: "empty answer",
			cfg:  acpConfig{SessionID: "sess-empty", Model: "m/x"},
			want: ErrEmptyAnswer,
		},
		{
			name: "blank answer",
			cfg:  acpConfig{SessionID: "sess-blank", Model: "m/x", PromptChunks: []string{" \n "}},
			want: ErrEmptyAnswer,
		},
		{
			name: "cancelled stop",
			cfg:  acpConfig{SessionID: "sess-stop", Model: "m/x", PromptChunks: []string{"partial"}, StopReason: "cancelled"},
			want: ErrAnswerIncomplete,
		},
		{
			name: "max turns stop",
			cfg:  acpConfig{SessionID: "sess-turns", Model: "m/x", PromptChunks: []string{"partial"}, StopReason: "max_turn_requests"},
			want: ErrAnswerIncomplete,
		},
		{
			name: "missing stop",
			cfg:  acpConfig{SessionID: "sess-nostop", Model: "m/x", PromptChunks: []string{"answer"}, OmitStop: true},
			want: ErrMalformedOutput,
		},
		{
			name: "malformed line",
			cfg:  acpConfig{SessionID: "sess-raw", Model: "m/x", MalformedAt: methodSessionPrompt},
			want: ErrMalformedOutput,
		},
		{
			name: "process exits",
			cfg:  acpConfig{SessionID: "sess-prompt-exit", Model: "m/x", ExitAt: methodSessionPrompt},
			want: ErrExit,
		},
		{
			name: "malformed answer chunk",
			cfg: acpConfig{
				SessionID: "sess-chunk", Model: "m/x",
				PromptHook: func(server *fakeACP, sessionID string) error {
					return server.update(sessionID, map[string]any{
						"sessionUpdate": updateMessageChunk,
						"content":       map[string]any{"type": "text"},
					})
				},
			},
			want: ErrMalformedOutput,
		},
		{
			name: "answer over the bound",
			cfg:  acpConfig{SessionID: "sess-over", Model: "m/x", PromptChunks: []string{strings.Repeat("a", maxAnswerBytes+1)}},
			want: ErrMalformedOutput,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, worker, err := newWorker(t, test.cfg, PolicyWorker, WorkerRequest{})
			if err != nil {
				t.Fatalf("StartFresh: %v", err)
			}
			_, err = worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"})
			wantErr(t, err, test.want)
		})
	}
}

func TestPromptTimeoutIsBoundedAndClosesProcess(t *testing.T) {
	cfg := acpConfig{
		SessionID: "sess-timeout", Model: "m/x",
		PromptHook: func(server *fakeACP, _ string) error {
			buffer := make([]byte, 1)
			_, err := server.conn.Read(buffer)
			return err
		},
	}
	runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, err = worker.Execute(ctx, WorkerExecutionRequest{Prompt: "work"})
	wantErr(t, err, ErrTimeout)
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Errorf("timeout took %s, want it bounded by the context", elapsed)
	}
	if !runner.startedProcesses()[0].closed.Load() {
		t.Error("a timed-out process was left running")
	}
}

func TestPermissionPoliciesPerRole(t *testing.T) {
	kinds := []string{"read", "search", "edit", "execute", "fetch", "think", "other", "invented"}
	cases := []struct {
		name        string
		policy      Policy
		wantAllowed map[string]bool
		wantAnswers []string
	}{
		{
			name: "reviewer", policy: PolicyReviewer,
			wantAllowed: map[string]bool{"read": true, "search": true, "edit": false, "execute": false, "fetch": false, "think": false, "other": false, "invented": false},
		},
		{
			name: "verifier", policy: PolicyVerifier,
			wantAllowed: map[string]bool{"read": true, "search": true, "edit": false, "execute": true, "fetch": false, "think": false, "other": false, "invented": false},
		},
		{
			name: "worker", policy: PolicyWorker,
			wantAllowed: map[string]bool{"read": true, "search": true, "edit": true, "execute": true, "fetch": false, "think": false, "other": false, "invented": false},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			for kind, want := range test.wantAllowed {
				if got := test.policy.Allows(kind); got != want {
					t.Errorf("Allows(%q) = %v, want %v", kind, got, want)
				}
			}
			cfg := acpConfig{
				SessionID: "sess-perm-" + test.name, Model: "m/x", PromptChunks: []string{"ok"},
				PromptHook: func(server *fakeACP, sessionID string) error {
					for _, kind := range kinds {
						if _, err := server.askPermission(sessionID, kind); err != nil {
							return err
						}
					}
					return nil
				},
			}
			runner, worker, err := newWorker(t, cfg, test.policy, WorkerRequest{})
			if err != nil {
				t.Fatalf("StartFresh: %v", err)
			}
			if _, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"}); err != nil {
				t.Fatalf("Execute: %v", err)
			}
			var want []string
			for _, kind := range kinds {
				if test.wantAllowed[kind] {
					want = append(want, permissionAllowOnce)
				} else {
					want = append(want, permissionRejectOnce)
				}
			}
			got := runner.startedServers()[0].permissionAnswers()
			if !slices.Equal(got, want) {
				t.Errorf("permission answers = %v, want %v", got, want)
			}
		})
	}
}

func TestZeroPolicyDeniesEveryKind(t *testing.T) {
	var zero Policy
	for _, kind := range []string{"read", "search", "edit", "execute", ""} {
		if zero.Allows(kind) {
			t.Errorf("zero Policy allowed %q", kind)
		}
	}
}

func TestPermissionOptionFallbacksAndForeignSession(t *testing.T) {
	t.Run("allow_always and reject_always are selected when allow_once is absent", func(t *testing.T) {
		cfg := acpConfig{
			SessionID: "sess-fallback", Model: "m/x", PromptChunks: []string{"ok"},
			PromptHook: func(server *fakeACP, sessionID string) error {
				options := []map[string]any{
					{"optionId": permissionAllowAll, "name": "Always allow", "kind": permissionAllowAll},
					{"optionId": permissionRejectAll, "name": "Always reject", "kind": permissionRejectAll},
				}
				if _, err := server.askPermissionWith(sessionID, "edit", options); err != nil {
					return err
				}
				if _, err := server.askPermissionWith(sessionID, "fetch", options); err != nil {
					return err
				}
				return nil
			},
		}
		runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
		if err != nil {
			t.Fatalf("StartFresh: %v", err)
		}
		if _, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"}); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		want := []string{permissionAllowAll, permissionRejectAll}
		if got := runner.startedServers()[0].permissionAnswers(); !slices.Equal(got, want) {
			t.Errorf("answers = %v, want %v", got, want)
		}
	})

	t.Run("an allowed kind with no matching option is cancelled", func(t *testing.T) {
		cfg := acpConfig{
			SessionID: "sess-no-option", Model: "m/x", PromptChunks: []string{"ok"},
			PromptHook: func(server *fakeACP, sessionID string) error {
				options := []map[string]any{
					{"optionId": permissionRejectOnce, "name": "Reject", "kind": permissionRejectOnce},
				}
				_, err := server.askPermissionWith(sessionID, "edit", options)
				return err
			},
		}
		runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
		if err != nil {
			t.Fatalf("StartFresh: %v", err)
		}
		if _, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"}); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if got := runner.startedServers()[0].permissionAnswers(); !slices.Equal(got, []string{outcomeCancelled}) {
			t.Errorf("answers = %v, want cancelled", got)
		}
	})

	t.Run("a permission request for another session fails closed", func(t *testing.T) {
		cfg := acpConfig{
			SessionID: "sess-mine", Model: "m/x", PromptChunks: []string{"ok"},
			PromptHook: func(server *fakeACP, _ string) error {
				return server.writeLine(map[string]any{
					"jsonrpc": "2.0", "id": 700, "method": methodPermission,
					"params": map[string]any{
						"sessionId": "sess-other",
						"toolCall":  map[string]any{"toolCallId": "c1", "kind": "read"},
						"options": []map[string]any{
							{"optionId": permissionAllowOnce, "name": "Allow", "kind": permissionAllowOnce},
						},
					},
				})
			},
		}
		_, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
		if err != nil {
			t.Fatalf("StartFresh: %v", err)
		}
		_, err = worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"})
		wantErr(t, err, ErrMalformedOutput)
	})
}

func TestUnknownServerRequestIsRefused(t *testing.T) {
	var code atomic.Int64
	cfg := acpConfig{
		SessionID: "sess-unknown-request", Model: "m/x", PromptChunks: []string{"ok"},
		PromptHook: func(server *fakeACP, _ string) error {
			if err := server.writeLine(map[string]any{
				"jsonrpc": "2.0", "id": 900, "method": "fs/read_text_file",
				"params": map[string]any{"path": "/etc/passwd"},
			}); err != nil {
				return err
			}
			message, err := server.nextMessage()
			if err != nil {
				return err
			}
			if message.Error != nil {
				code.Store(int64(message.Error.Code))
			}
			return nil
		},
	}
	runner, worker, err := newWorker(t, cfg, PolicyWorker, WorkerRequest{})
	if err != nil {
		t.Fatalf("StartFresh: %v", err)
	}
	if _, err := worker.Execute(context.Background(), WorkerExecutionRequest{Prompt: "work"}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := code.Load(); got != methodNotFoundCode {
		t.Errorf("unknown server request reply code = %d, want %d", got, methodNotFoundCode)
	}
	if runner.startedServers()[0].methodCount(methodSessionPrompt) != 1 {
		t.Errorf("the prompt did not complete after refusing the unknown request")
	}
}

func TestConcurrentFreshSessionsAreDistinct(t *testing.T) {
	var counter atomic.Int64
	cfg := acpConfig{Model: "m/x"}
	base := cfg.handler()
	runner := &fakeRunner{handler: func(server *fakeACP, method string, id json.RawMessage, params json.RawMessage) error {
		if method == methodSessionNew {
			n := counter.Add(1)
			cfg.SessionID = fmt.Sprintf("sess-%d", n)
			return acpConfig{
				SessionID: cfg.SessionID, Model: "m/x",
			}.handler()(server, method, id, params)
		}
		return base(server, method, id, params)
	}}
	adapter := New(runner, PolicyWorker)
	dir := t.TempDir()
	first, err := adapter.StartFresh(context.Background(), WorkerRequest{Dir: dir})
	if err != nil {
		t.Fatalf("first StartFresh: %v", err)
	}
	second, err := adapter.StartFresh(context.Background(), WorkerRequest{Dir: dir})
	if err != nil {
		t.Fatalf("second StartFresh: %v", err)
	}
	if first.Session().ID == second.Session().ID {
		t.Fatalf("two fresh sessions share identity %q", first.Session().ID)
	}
	_ = first.Close()
	_ = second.Close()
}

func TestExecRunnerDefaultsToCMDCACP(t *testing.T) {
	var runner ExecRunner
	if got := runner.binary(); got != "cmdc" {
		t.Errorf("default binary = %q, want cmdc", got)
	}
	if got := args(); !slices.Equal(got, []string{"acp"}) {
		t.Errorf("argv = %v, want [acp]", got)
	}
	if got := (ExecRunner{Binary: "/tmp/control"}).binary(); got != "/tmp/control" {
		t.Errorf("override binary = %q", got)
	}
}
