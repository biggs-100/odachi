package opencode

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	grant "github.com/biggs-100/odachi/internal/domain/grant"
)

// ErrPromptSubmitted reports a second execution on one fresh worker handle. A
// handle owns one session and one prompt; replaying execution is never implicit.
var ErrPromptSubmitted = errors.New("opencode: this fresh worker already submitted its prompt")

// WorkerRequest binds one fresh session to a worktree and an optional planned
// model. It deliberately carries no existing session, continue, fork or resume
// identity, so StartFresh cannot reopen an actor that already ran.
type WorkerRequest struct {
	Dir   string
	Model string
}

// WorkerExecutionRequest is the single prompt a bound worker accepts. The
// session is held privately by Worker and cannot be selected by this request.
type WorkerExecutionRequest struct {
	Prompt string
}

// WorkerResult is the observed answer and both model facts of one fresh worker.
type WorkerResult struct {
	Session  grant.SessionID
	Text     string
	Finish   string
	Resolved Model
	Observed Model
}

// Worker is one created session waiting for its one prompt. Its identity and
// adapter are private; Execute is the only operation that reaches the runtime.
type Worker struct {
	adapter   *Adapter
	session   Session
	submitted atomic.Bool
}

// StartFresh creates and records one fresh session, then returns a bound handle
// without submitting a prompt. The caller can durably record the grant, session
// and pending attempt before it calls Execute.
func (adapter *Adapter) StartFresh(ctx context.Context, request WorkerRequest) (*Worker, error) {
	session, err := adapter.createSession(ctx, request.Dir, request.Model)
	if err != nil {
		return nil, err
	}
	return &Worker{adapter: adapter, session: session}, nil
}

// Session returns the fresh identity and resolved model observed at creation.
func (worker *Worker) Session() Session {
	if worker == nil {
		return Session{}
	}
	return worker.session
}

// Execute submits exactly one prompt to the handle's private fresh session and
// waits for its completed assistant answer. A second call is refused before any
// runtime request. Failures after submission interrupt the session with the same
// bounded cleanup contract as Adapter.Run.
func (worker *Worker) Execute(ctx context.Context, request WorkerExecutionRequest) (WorkerResult, error) {
	if worker == nil || worker.adapter == nil || worker.adapter.runner == nil {
		return WorkerResult{}, fmt.Errorf("%w: no runtime runner is configured", ErrRequest)
	}
	if err := validateActorRequest(ActorRequest{Prompt: request.Prompt}); err != nil {
		return WorkerResult{}, err
	}
	body, err := promptBody(request.Prompt)
	if err != nil {
		return WorkerResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return WorkerResult{}, classifyContext(err)
	}
	if worker.submitted.Swap(true) {
		return WorkerResult{}, ErrPromptSubmitted
	}

	accepted, err := worker.adapter.runner.Run(ctx, Request{Method: promptMethod, Path: promptPath(worker.session.ID), Body: body})
	if err != nil {
		return WorkerResult{}, errors.Join(classifyRunError(ctx, err), worker.adapter.interruptSession(ctx, worker.session.ID))
	}
	if err := checkPromptAccepted(accepted); err != nil {
		return WorkerResult{}, errors.Join(err, worker.adapter.interruptSession(ctx, worker.session.ID))
	}

	result, saw, err := worker.adapter.pollAnswer(ctx, worker.session.ID, worker.session.Model)
	if err != nil {
		if errors.Is(err, ErrEmptyAnswer) || errors.Is(err, ErrAnswerIncomplete) {
			return WorkerResult{}, err
		}
		if !saw && (errors.Is(err, ErrTimeout) || errors.Is(err, ErrCanceled)) {
			err = errors.Join(err, ErrMissingAnswer)
		}
		return WorkerResult{}, errors.Join(err, worker.adapter.interruptSession(ctx, worker.session.ID))
	}
	return WorkerResult(result), nil
}
