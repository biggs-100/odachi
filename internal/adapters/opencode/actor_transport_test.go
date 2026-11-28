package opencode

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestRunCreatesOneEmptyBodySessionAndSubmitsThePromptOnce(t *testing.T) {
	request := ActorRequest{Prompt: "review this diff"}
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"done"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	result, err := adapter.Run(t.Context(), request)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Session != "ses_actor_1" {
		t.Fatalf("result.Session = %q, want ses_actor_1", result.Session)
	}
	if result.Text != "done" {
		t.Fatalf("result.Text = %q, want done", result.Text)
	}
	if result.Finish != "stop" {
		t.Fatalf("result.Finish = %q, want stop", result.Finish)
	}

	requests := runner.recorded()
	want := []string{
		"POST /api/session",
		"POST /api/session/ses_actor_1/prompt",
		"POST /api/experimental/session/ses_actor_1/wait",
		"GET " + newestMessagePath,
	}
	got := make([]string, 0, len(requests))
	for _, request := range requests {
		got = append(got, request.Method+" "+request.Path)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("actor requests = %q, want %q", got, want)
	}
	if requests[0].Body != "{}" {
		t.Fatalf("create body = %q, want the fixed empty object", requests[0].Body)
	}
	if requests[1].Body != `{"text":"review this diff"}` {
		t.Fatalf("prompt body = %q, want one text field", requests[1].Body)
	}
	if requests[2].Body != "" || requests[3].Body != "" {
		t.Fatalf("wait/message carried a body: %q %q", requests[2].Body, requests[3].Body)
	}
}

func TestRunEncodesThePromptAsJSON(t *testing.T) {
	prompt := "line one\nline \"two\" & <three>"
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"ok"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	if _, err := adapter.Run(t.Context(), ActorRequest{Prompt: prompt}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	var body struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(runner.recorded()[1].Body), &body); err != nil {
		t.Fatalf("prompt body is not JSON: %v", err)
	}
	if body.Text != prompt {
		t.Fatalf("prompt text round-tripped to %q, want %q", body.Text, prompt)
	}
}

func TestRunBindsTheDirectoryAsTheSessionLocation(t *testing.T) {
	dir := t.TempDir()
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"ok"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	if _, err := adapter.Run(t.Context(), ActorRequest{Dir: dir, Prompt: "work"}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	var body map[string]json.RawMessage
	create := runner.recorded()[0]
	if err := json.Unmarshal([]byte(create.Body), &body); err != nil {
		t.Fatalf("create body is not JSON: %v", err)
	}
	if len(body) != 1 {
		t.Fatalf("create body keys = %v, want just location", body)
	}
	var location struct {
		Directory string `json:"directory"`
	}
	if err := json.Unmarshal(body["location"], &location); err != nil {
		t.Fatalf("create location is not JSON: %v", err)
	}
	if location.Directory != dir {
		t.Fatalf("location.directory = %q, want %q", location.Directory, dir)
	}
}

func TestRunRefusesARelativeDirectoryWithoutStartingASession(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return nil }}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(t.Context(), ActorRequest{Dir: "leased/tree", Prompt: "work"})
	if !errors.Is(err, ErrRequest) {
		t.Fatalf("Run() error = %v, want ErrRequest", err)
	}
	if got := len(runner.recorded()); got != 0 {
		t.Fatalf("runner calls = %d, want none before validation", got)
	}
}

func TestRunReportsTheResolvedAndObservedModels(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"done"}]`) }}
	adapter, _ := newActorAdapter(t, script)

	result, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	resolved, observed := Model{Provider: "anthropic", ID: "claude-sonnet-4"}, Model{Provider: "openai", ID: "gpt-5"}
	if result.Resolved != resolved {
		t.Fatalf("result.Resolved = %q, want %q", result.Resolved, resolved)
	}
	if result.Observed != observed {
		t.Fatalf("result.Observed = %q, want %q", result.Observed, observed)
	}
}

func TestRunRefusesAnAssistantMessageWithNoModel(t *testing.T) {
	script := &routes{t: t, page: func() []byte {
		return assistantPageWithModel(t, "stop", `[{"type":"text","text":"done"}]`, "")
	}}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if !errors.Is(err, ErrMalformedOutput) {
		t.Fatalf("Run() error = %v, want ErrMalformedOutput", err)
	}
	if !errors.Is(err, ErrMissingModel) {
		t.Fatalf("Run() error = %v, want the missing model named", err)
	}
	requests := runner.recorded()
	if got := requests[len(requests)-1]; !strings.HasSuffix(got.Path, "/interrupt") {
		t.Fatalf("last request = %s %s, want a cleanup interrupt", got.Method, got.Path)
	}
}

func TestRunRefusesAMalformedAssistantModel(t *testing.T) {
	cases := map[string]string{
		"empty provider":    `,"model":{"providerID":"","id":"gpt-5"}`,
		"missing id":        `,"model":{"providerID":"openai"}`,
		"unsafe identifier": `,"model":{"providerID":"openai","id":"gpt 5"}`,
	}
	for name, model := range cases {
		t.Run(name, func(t *testing.T) {
			script := &routes{t: t, page: func() []byte {
				return assistantPageWithModel(t, "stop", `[{"type":"text","text":"done"}]`, model)
			}}
			adapter, _ := newActorAdapter(t, script)

			_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
			if !errors.Is(err, ErrMalformedOutput) {
				t.Fatalf("Run() error = %v, want ErrMalformedOutput", err)
			}
			if !errors.Is(err, ErrMalformedModel) {
				t.Fatalf("Run() error = %v, want the malformed model named", err)
			}
		})
	}
}

func TestRunKeepsPollingWhenTheFirstWaitReturnsIdle(t *testing.T) {
	fetches := 0
	script := &routes{t: t, page: func() []byte {
		fetches++
		if fetches == 1 {
			return []byte(emptyPage)
		}
		return assistantPage(t, "stop", `[{"type":"text","text":"late answer"}]`)
	}}
	adapter, runner := newActorAdapter(t, script)

	result, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Text != "late answer" {
		t.Fatalf("result.Text = %q, want the answer from the second poll", result.Text)
	}

	requests := runner.recorded()
	want := []string{
		"POST /api/session",
		"POST /api/session/ses_actor_1/prompt",
		"POST /api/experimental/session/ses_actor_1/wait",
		"GET " + newestMessagePath,
		"POST /api/experimental/session/ses_actor_1/wait",
		"GET " + newestMessagePath,
	}
	got := make([]string, 0, len(requests))
	for _, request := range requests {
		got = append(got, request.Method+" "+request.Path)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("actor requests = %q, want %q", got, want)
	}
}

func TestRunWaitsForAnUnfinishedAssistantMessage(t *testing.T) {
	fetches := 0
	script := &routes{t: t, page: func() []byte {
		fetches++
		if fetches == 1 {
			return unfinishedPage(t)
		}
		return assistantPage(t, "stop", `[{"type":"text","text":"finished"}]`)
	}}
	adapter, runner := newActorAdapter(t, script)

	result, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Text != "finished" {
		t.Fatalf("result.Text = %q, want finished", result.Text)
	}
	if got := len(runner.recorded()); got != 6 {
		t.Fatalf("runner calls = %d, want 6 with two polls", got)
	}
}

func TestRunJoinsTextPartsInOrder(t *testing.T) {
	script := &routes{t: t, page: func() []byte {
		return assistantPage(t, "stop", `[{"type":"text","text":"first"},{"type":"reasoning","text":"hidden"},{"type":"text","text":"second"}]`)
	}}
	adapter, _ := newActorAdapter(t, script)

	result, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Text != "first\nsecond" {
		t.Fatalf("result.Text = %q, want %q", result.Text, "first\nsecond")
	}
}
