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
	live   map[string]*liveSession
}

type liveSession struct {
	connection *conn
	session    Session
}

// New builds an adapter over the supplied runner and permission policy. The
// runner is the only edge that spawns Command Code, so tests inject a fake ACP
// server and never start a live model.
func New(runner Runner, policy Policy) *Adapter {
	return &Adapter{
		runner: runner,
		policy: policy,
		seen:   make(map[string]struct{}),
		live:   make(map[string]*liveSession),
	}
}

// SessionRequest is what a fresh non-worker session binds at creation: the
// frozen candidate directory the runtime is confined to and the planned model.
// It has no existing-session, continue, resume or fork input.
type SessionRequest struct {
	Dir   string
	Model string
}

// ExecuteRequest names the fresh session Go bound and the single prompt it
// receives. It cannot name a session that was never created in this adapter.
type ExecuteRequest struct {
	Session grant.SessionID
	Prompt  string
}

// ExecuteResult is the observed answer of one non-worker session.
type ExecuteResult struct {
	Text     string
	Finish   string
	Resolved Model
	Observed Model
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
	connection, session, err := adapter.openFresh(ctx, request)
	if err != nil {
		return nil, err
	}
	return &Worker{
		adapter:    adapter,
		connection: connection,
		session:    session,
	}, nil
}

// CreateFreshSession creates one fresh review/verify session for the frozen
// directory and planned model. The live process is kept in this adapter until
// ExecuteSession consumes it once or CloseSession discards it.
func (adapter *Adapter) CreateFreshSession(ctx context.Context, request SessionRequest) (Session, error) {
	connection, session, err := adapter.openFresh(ctx, WorkerRequest{Dir: request.Dir, Model: request.Model})
	if err != nil {
		return Session{}, err
	}
	adapter.mu.Lock()
	adapter.live[string(session.ID)] = &liveSession{connection: connection, session: session}
	adapter.mu.Unlock()
	return session, nil
}

// ExecuteSession submits the one prompt to the live fresh session Go bound and
// releases its process whether the prompt succeeds or fails.
func (adapter *Adapter) ExecuteSession(ctx context.Context, request ExecuteRequest) (ExecuteResult, error) {
	if err := validatePrompt(request.Prompt); err != nil {
		return ExecuteResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return ExecuteResult{}, classifyContext(err)
	}
	key := string(request.Session)
	adapter.mu.Lock()
	live, ok := adapter.live[key]
	if ok {
		delete(adapter.live, key)
	}
	adapter.mu.Unlock()
	if !ok {
		return ExecuteResult{}, fmt.Errorf("%w: no live fresh session %q", ErrRequest, request.Session)
	}
	answer, err := live.connection.prompt(ctx, request.Prompt)
	live.connection.release()
	if err != nil {
		return ExecuteResult{}, err
	}
	return ExecuteResult{
		Text: answer.Text, Finish: answer.Finish,
		Resolved: answer.Resolved, Observed: answer.Observed,
	}, nil
}

// CloseSession discards a live fresh session that was never executed.
func (adapter *Adapter) CloseSession(id grant.SessionID) {
	key := string(id)
	adapter.mu.Lock()
	live, ok := adapter.live[key]
	if ok {
		delete(adapter.live, key)
	}
	adapter.mu.Unlock()
	if ok {
		live.connection.release()
	}
}

func (adapter *Adapter) openFresh(ctx context.Context, request WorkerRequest) (*conn, Session, error) {
	if adapter == nil || adapter.runner == nil {
		return nil, Session{}, fmt.Errorf("%w: no runtime runner is configured", ErrRequest)
	}
	if strings.TrimSpace(request.Dir) == "" || !filepath.IsAbs(request.Dir) {
		return nil, Session{}, fmt.Errorf("%w: session directory %q is not absolute", ErrRequest, request.Dir)
	}
	planned := ""
	if strings.TrimSpace(request.Model) != "" {
		normalized, err := domainreview.NormalizeModel(request.Model)
		if err != nil || normalized == "" {
			return nil, Session{}, fmt.Errorf("%w: %v", ErrMalformedModel, err)
		}
		planned = normalized
	}
	if err := ctx.Err(); err != nil {
		return nil, Session{}, classifyContext(err)
	}

	process, err := adapter.runner.Start(ctx, request.Dir)
	if err != nil {
		return nil, Session{}, classifyStartError(ctx, err)
	}
	connection := newConn(process, adapter.policy)
	fail := func(err error) (*conn, Session, error) {
		connection.release()
		return nil, Session{}, err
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
	return connection, Session{ID: id, Model: connection.currentModel()}, nil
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
