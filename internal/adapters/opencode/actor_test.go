package opencode

import (
	"context"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// actorRunner is a handler-driven runtime edge: every call is recorded and the
// test decides the response, so a poll loop can change its page between calls.
type actorRunner struct {
	mu       sync.Mutex
	requests []Request
	handle   func(Request, int) ([]byte, error)
}

func (runner *actorRunner) Run(_ context.Context, request Request) ([]byte, error) {
	runner.mu.Lock()
	runner.requests = append(runner.requests, request)
	call := len(runner.requests)
	runner.mu.Unlock()
	return runner.handle(request, call)
}

func (runner *actorRunner) recorded() []Request {
	runner.mu.Lock()
	defer runner.mu.Unlock()
	return slices.Clone(runner.requests)
}

// routes is one scripted actor exchange. The page is read on every message
// fetch, so a test can answer empty first and finished later. A test that needs
// to observe a call (to cancel a context, for example) sets handle instead.
type routes struct {
	t            *testing.T
	create       []byte
	createErr    error
	prompt       []byte
	promptErr    error
	page         func() []byte
	waitErr      error
	interrupt    []byte
	interruptErr error
	handle       func(Request, int) ([]byte, error)
}

const (
	createOK    = `{"data":{"id":"ses_actor_1","model":{"providerID":"anthropic","id":"claude-sonnet-4"}}}`
	promptOK    = `{"data":{"id":"msg_inbox_1","type":"user"}}`
	interruptOK = `{"interrupted":true}`
	emptyPage   = `{"data":[],"cursor":{}}`

	// assistantModelField is the assistant message's own model, the fact the
	// adapter reports as observed. It is spelled as a JSON member so a test can
	// omit or corrupt exactly this field and nothing else.
	assistantModelField = `,"model":{"providerID":"openai","id":"gpt-5"}`

	newestMessagePath = "/api/session/ses_actor_1/message?type=assistant&order=desc&limit=1"
)

func (script *routes) answer(request Request, call int) ([]byte, error) {
	if script.handle != nil {
		return script.handle(request, call)
	}
	switch {
	case request.Method == "POST" && request.Path == "/api/session":
		return script.create, script.createErr
	case strings.HasSuffix(request.Path, "/prompt"):
		return script.prompt, script.promptErr
	case strings.HasSuffix(request.Path, "/wait"):
		return nil, script.waitErr
	case strings.Contains(request.Path, "/message?"):
		return script.page(), nil
	case strings.HasSuffix(request.Path, "/interrupt"):
		return script.interrupt, script.interruptErr
	default:
		script.t.Fatalf("unexpected actor request %s %s", request.Method, request.Path)
		return nil, nil
	}
}

func newActorAdapter(t *testing.T, script *routes) (*Adapter, *actorRunner) {
	t.Helper()
	if script.create == nil && script.createErr == nil {
		script.create = []byte(createOK)
	}
	if script.prompt == nil && script.promptErr == nil {
		script.prompt = []byte(promptOK)
	}
	if script.interrupt == nil && script.interruptErr == nil {
		script.interrupt = []byte(interruptOK)
	}
	runner := &actorRunner{handle: script.answer}
	adapter := New(runner)
	adapter.pollInterval = time.Millisecond
	return adapter, runner
}

// assistantPage spells one newest assistant message with the observed model. An
// empty finish omits the field, which is how an in-progress message is documented.
func assistantPage(t *testing.T, finish, content string) []byte {
	t.Helper()
	return assistantPageWithModel(t, finish, content, assistantModelField)
}

// assistantPageWithModel is assistantPage with the model member spelled by the
// test, so a missing or malformed model is the only difference under test.
func assistantPageWithModel(t *testing.T, finish, content, modelField string) []byte {
	t.Helper()
	finishField := ""
	if finish != "" {
		finishField = `,"finish":` + strconv.Quote(finish)
	}
	return []byte(`{"data":[{"id":"msg_answer_1","type":"assistant","content":` + content + finishField + modelField + `}],"cursor":{}}`)
}

func unfinishedPage(t *testing.T) []byte {
	t.Helper()
	return []byte(`{"data":[{"id":"msg_answer_1","type":"assistant","content":[{"type":"text","text":""}]` + assistantModelField + `}],"cursor":{}}`)
}

func TestRunNeverAcceptsACallerSession(t *testing.T) {
	actor := reflect.TypeFor[ActorRequest]()
	fields := make([]string, 0, actor.NumField())
	for index := range actor.NumField() {
		fields = append(fields, actor.Field(index).Name)
	}
	// Dir and Model are facts of the session the adapter creates; none of the
	// fields names an existing session, a continue, a fork or a resume.
	want := []string{"Dir", "Model", "Prompt"}
	if !slices.Equal(fields, want) {
		t.Fatalf("ActorRequest fields = %q, want %q", fields, want)
	}
}
