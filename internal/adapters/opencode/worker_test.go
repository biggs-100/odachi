package opencode

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestFreshWorkerRequestsExposeNoCallerSession(t *testing.T) {
	t.Parallel()

	for _, actor := range []reflect.Type{reflect.TypeFor[WorkerRequest](), reflect.TypeFor[WorkerExecutionRequest]()} {
		fields := make([]string, 0, actor.NumField())
		for index := range actor.NumField() {
			fields = append(fields, actor.Field(index).Name)
		}
		for _, forbidden := range []string{"Session", "Continue", "Fork", "Resume"} {
			if slices.Contains(fields, forbidden) {
				t.Fatalf("%s exposes %s: %v", actor.Name(), forbidden, fields)
			}
		}
	}
}

func TestStartFreshDefersTheOnlyPromptUntilTheBoundHandleExecutes(t *testing.T) {
	t.Parallel()

	script := &routes{page: func() []byte {
		return assistantPage(t, "stop", `[{"type":"text","text":"worker answer"}]`)
	}}
	adapter, runner := newActorAdapter(t, script)
	dir := t.TempDir()

	worker, err := adapter.StartFresh(t.Context(), WorkerRequest{Dir: dir, Model: "anthropic/claude-sonnet-4"})
	if err != nil {
		t.Fatalf("StartFresh() error = %v", err)
	}
	requests := runner.recorded()
	if len(requests) != 1 || requests[0].Path != createPath {
		t.Fatalf("StartFresh requests = %+v, want only session creation", requests)
	}
	var payload createPayload
	if err := json.Unmarshal([]byte(requests[0].Body), &payload); err != nil {
		t.Fatalf("decode create body: %v", err)
	}
	if payload.Location == nil || payload.Location.Directory != dir || payload.Model == nil || payload.Model.ID != "claude-sonnet-4" {
		t.Fatalf("create body does not bind directory and model: %s", requests[0].Body)
	}

	result, err := worker.Execute(t.Context(), WorkerExecutionRequest{Prompt: "implement the task"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Session != "ses_actor_1" || result.Text != "worker answer" || result.Finish != "stop" {
		t.Fatalf("result = %+v, want the fresh session's completed answer", result)
	}
	if result.Resolved.String() != "anthropic/claude-sonnet-4" || result.Observed.String() != "openai/gpt-5" {
		t.Fatalf("model facts = %s/%s", result.Resolved, result.Observed)
	}

	requests = runner.recorded()
	prompts := 0
	for _, request := range requests {
		if strings.HasSuffix(request.Path, promptSuffix) {
			prompts++
		}
	}
	if prompts != 1 {
		t.Fatalf("prompt requests = %d, want exactly one: %+v", prompts, requests)
	}
	if _, err := worker.Execute(t.Context(), WorkerExecutionRequest{Prompt: "second prompt"}); !errors.Is(err, ErrPromptSubmitted) {
		t.Fatalf("second Execute() error = %v, want ErrPromptSubmitted", err)
	}
	if got := len(runner.recorded()); got != len(requests) {
		t.Fatalf("second Execute issued %d more requests", got-len(requests))
	}
}

func TestFreshWorkerReportsNonZeroExitAndInterruptsTheSession(t *testing.T) {
	t.Parallel()

	script := &routes{promptErr: &ExitError{Code: 9, Stderr: "private runtime detail"}}
	adapter, runner := newActorAdapter(t, script)
	worker, err := adapter.StartFresh(t.Context(), WorkerRequest{})
	if err != nil {
		t.Fatalf("StartFresh() error = %v", err)
	}

	_, err = worker.Execute(t.Context(), WorkerExecutionRequest{Prompt: "implement the task"})
	if !errors.Is(err, ErrExit) {
		t.Fatalf("Execute() error = %v, want ErrExit", err)
	}
	requests := runner.recorded()
	if requests[len(requests)-1].Path != interruptPath("ses_actor_1") {
		t.Fatalf("last request = %+v, want an interrupt", requests[len(requests)-1])
	}
}
