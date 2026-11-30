package opencode

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRunStopsPollingWhenTheContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	script := &routes{t: t, page: func() []byte { return []byte(emptyPage) }}
	script.handle = func(request Request, call int) ([]byte, error) {
		switch {
		case request.Method == "POST" && request.Path == "/api/session":
			return []byte(createOK), nil
		case strings.HasSuffix(request.Path, "/prompt"):
			return []byte(promptOK), nil
		case strings.HasSuffix(request.Path, "/wait"):
			return nil, nil
		case strings.Contains(request.Path, "/message?"):
			cancel()
			return []byte(emptyPage), nil
		case strings.HasSuffix(request.Path, "/interrupt"):
			return []byte(interruptOK), nil
		}
		t.Fatalf("unexpected actor request %s %s", request.Method, request.Path)
		return nil, nil
	}
	runner := &actorRunner{handle: script.answer}
	adapter := New(runner)
	adapter.pollInterval = time.Millisecond

	_, err := adapter.Run(ctx, ActorRequest{Prompt: "work"})
	if !errors.Is(err, ErrCanceled) {
		t.Fatalf("Run() error = %v, want ErrCanceled", err)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want it to wrap context.Canceled", err)
	}

	want := []string{
		"POST /api/session",
		"POST /api/session/ses_actor_1/prompt",
		"POST /api/experimental/session/ses_actor_1/wait",
		"GET " + newestMessagePath,
		"POST /api/session/ses_actor_1/interrupt",
	}
	requests := runner.recorded()
	got := make([]string, 0, len(requests))
	for _, request := range requests {
		got = append(got, request.Method+" "+request.Path)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("actor requests = %q, want %q", got, want)
	}
}

func TestRunReportsATimeoutAndAMissingAnswerWhenNoneArrives(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	script := &routes{t: t, page: func() []byte { return []byte(emptyPage) }}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(ctx, ActorRequest{Prompt: "work"})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("Run() error = %v, want ErrTimeout", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run() error = %v, want it to wrap context.DeadlineExceeded", err)
	}
	if !errors.Is(err, ErrMissingAnswer) {
		t.Fatalf("Run() error = %v, want ErrMissingAnswer joined to the timeout", err)
	}
	requests := runner.recorded()
	if got := requests[len(requests)-1]; !strings.HasSuffix(got.Path, "/interrupt") {
		t.Fatalf("last request = %s %s, want a cleanup interrupt", got.Method, got.Path)
	}
}

func TestRunJoinsAnInterruptFailureToTheOriginalError(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	script := &routes{t: t, interruptErr: &ExitError{Code: 3, Stderr: "cannot interrupt"}}
	script.handle = func(request Request, call int) ([]byte, error) {
		switch {
		case request.Method == "POST" && request.Path == "/api/session":
			return []byte(createOK), nil
		case strings.HasSuffix(request.Path, "/prompt"):
			return []byte(promptOK), nil
		case strings.HasSuffix(request.Path, "/wait"):
			return nil, nil
		case strings.Contains(request.Path, "/message?"):
			cancel()
			return []byte(emptyPage), nil
		case strings.HasSuffix(request.Path, "/interrupt"):
			return nil, script.interruptErr
		}
		t.Fatalf("unexpected actor request %s %s", request.Method, request.Path)
		return nil, nil
	}
	runner := &actorRunner{handle: script.answer}
	adapter := New(runner)
	adapter.pollInterval = time.Millisecond

	_, err := adapter.Run(ctx, ActorRequest{Prompt: "work"})
	if !errors.Is(err, ErrCanceled) {
		t.Fatalf("Run() error = %v, want the original ErrCanceled", err)
	}
	if !errors.Is(err, ErrExit) {
		t.Fatalf("Run() error = %v, want the interrupt failure joined", err)
	}
}

func TestRunFailsClosedWithoutARunner(t *testing.T) {
	adapter := New(nil)
	if _, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"}); !errors.Is(err, ErrRequest) {
		t.Fatalf("Run() error = %v, want ErrRequest", err)
	}
}

func TestRunDoesNotInterruptWhenSessionCreationFails(t *testing.T) {
	script := &routes{t: t, createErr: &ExitError{Code: 9, Stderr: "no server"}, page: func() []byte { return nil }}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if !errors.Is(err, ErrExit) {
		t.Fatalf("Run() error = %v, want ErrExit", err)
	}
	requests := runner.recorded()
	if len(requests) != 1 {
		t.Fatalf("runner calls = %d, want only the failed create", len(requests))
	}
	if requests[0].Path != "/api/session" {
		t.Fatalf("request = %s %s, want the session create", requests[0].Method, requests[0].Path)
	}
}
