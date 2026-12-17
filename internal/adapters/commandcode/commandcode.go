// Package commandcode is the fresh-only Command Code runtime edge. It speaks the
// Agent Client Protocol over stdio with `cmdc acp`: initialize once, create one
// fresh session with session/new, optionally select the planned model with
// session/set_model, submit one prompt with session/prompt and close the process.
// It never sends session/load, session/resume or a continue input; every managed
// invocation owns a distinct session identity and the model the runtime reports.
package commandcode

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	grant "github.com/biggs-100/odachi/internal/domain/grant"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// Model is the model identity the runtime reported for the session.
type Model struct {
	ID string
}

// String spells the observed model the way a grant records it.
func (model Model) String() string { return model.ID }

// Session is the fresh runtime fact the adapter reports to its caller.
type Session struct {
	ID    grant.SessionID
	Model Model
}

// Adapter creates fresh Command Code sessions over the injected runner boundary.
// It keeps the policy every session's permission requests are answered with and
// the set of session identities already reported, so a duplicate is refused.
type Adapter struct {
	runner Runner
	policy Policy
	mu     sync.Mutex
	seen   map[string]struct{}
}

// New builds an adapter over the supplied runner and permission policy. The
// runner is the only edge that spawns Command Code, so tests inject a fake ACP
// server and never start a live model.
func New(runner Runner, policy Policy) *Adapter {
	return &Adapter{runner: runner, policy: policy, seen: make(map[string]struct{})}
}

// WorkerRequest binds one fresh session to an absolute directory and an optional
// planned model. It has no session, continue, fork or resume field.
type WorkerRequest struct {
	Dir   string
	Model string
}

// WorkerExecutionRequest is the single prompt a bound worker accepts. The
// session is held privately by Worker and cannot be selected by this request.
type WorkerExecutionRequest struct {
	Prompt string
}

// WorkerResult is the observed answer and model facts of one fresh worker.
type WorkerResult struct {
	Session  grant.SessionID
	Text     string
	Finish   string
	Resolved Model
	Observed Model
}

// Worker is one fresh session waiting for its one prompt. Its connection is
// private; Execute is the only operation that reaches the model, and a second
// call is refused before any runtime request.
type Worker struct {
	adapter    *Adapter
	connection *conn
	session    Session
	submitted  atomic.Bool
	closeOnce  sync.Once
}

// StartFresh creates one fresh session in request.Dir and returns a bound
// handle without submitting a prompt. The caller can durably record the grant,
// session and pending attempt before Execute; a handle that is never executed
// must be closed so its process does not outlive the caller.
func (adapter *Adapter) StartFresh(ctx context.Context, request WorkerRequest) (*Worker, error) {
	if adapter == nil || adapter.runner == nil {
		return nil, fmt.Errorf("%w: no runtime runner is configured", ErrRequest)
	}
	if strings.TrimSpace(request.Dir) == "" || !filepath.IsAbs(request.Dir) {
		return nil, fmt.Errorf("%w: session directory %q is not absolute", ErrRequest, request.Dir)
	}
	planned := ""
	if strings.TrimSpace(request.Model) != "" {
		normalized, err := domainreview.NormalizeModel(request.Model)
		if err != nil || normalized == "" {
			return nil, fmt.Errorf("%w: %v", ErrMalformedModel, err)
		}
		planned = normalized
	}
	if err := ctx.Err(); err != nil {
		return nil, classifyContext(err)
	}

	process, err := adapter.runner.Start(ctx, request.Dir)
	if err != nil {
		return nil, classifyStartError(ctx, err)
	}
	connection := newConn(process, adapter.policy)
	fail := func(err error) (*Worker, error) {
		connection.release()
		return nil, err
	}

	if err := connection.initialize(ctx); err != nil {
		return fail(err)
	}
	id, _, err := connection.newSession(ctx, request.Dir)
	if err != nil {
		return fail(err)
	}
	if err := adapter.record(id); err != nil {
		return fail(err)
	}
	if planned != "" {
		if err := connection.setModel(ctx, planned); err != nil {
			return fail(err)
		}
	}
	session := Session{ID: id, Model: connection.currentModel()}
	return &Worker{
		adapter:    adapter,
		connection: connection,
		session:    session,
	}, nil
}

func classifyStartError(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return classifyContext(ctxErr)
	}
	var exit *ExitError
	if err == nil {
		return nil
	}
	if isExitError(err, &exit) {
		return fmt.Errorf("%w: %w", ErrExit, exit)
	}
	return fmt.Errorf("%w: %w", ErrRequest, err)
}

func isExitError(err error, target **ExitError) bool {
	exit, ok := err.(*ExitError)
	if ok {
		*target = exit
	}
	return ok
}

func (adapter *Adapter) record(id grant.SessionID) error {
	adapter.mu.Lock()
	defer adapter.mu.Unlock()
	if _, duplicate := adapter.seen[string(id)]; duplicate {
		return fmt.Errorf("%w: %s", ErrDuplicateSession, id)
	}
	adapter.seen[string(id)] = struct{}{}
	return nil
}

// Session returns the fresh identity and resolved model observed at creation.
func (worker *Worker) Session() Session {
	if worker == nil {
		return Session{}
	}
	return worker.session
}

// Close releases the process of a handle that was never executed or whose
// execution failed. It is idempotent.
func (worker *Worker) Close() error {
	if worker == nil {
		return nil
	}
	worker.closeOnce.Do(func() {
		if worker.connection != nil {
			worker.connection.release()
		}
	})
	return nil
}

// Execute submits exactly one prompt to the handle's fresh session and waits
// for its completed end_turn answer. A second call is refused before any
// runtime request. The process is closed whether the prompt succeeds or fails.
func (worker *Worker) Execute(ctx context.Context, request WorkerExecutionRequest) (WorkerResult, error) {
	if worker == nil || worker.adapter == nil || worker.connection == nil {
		return WorkerResult{}, fmt.Errorf("%w: no runtime session is bound", ErrRequest)
	}
	if err := validatePrompt(request.Prompt); err != nil {
		return WorkerResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return WorkerResult{}, classifyContext(err)
	}
	if worker.submitted.Swap(true) {
		return WorkerResult{}, ErrPromptSubmitted
	}

	result, err := worker.connection.prompt(ctx, request.Prompt)
	_ = worker.Close()
	if err != nil {
		return WorkerResult{}, err
	}
	return result, nil
}
