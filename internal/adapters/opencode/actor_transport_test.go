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

// createBodyOf decodes the recorded create call into its documented members, so
// a test names one member without restating the others.
func createBodyOf(t *testing.T, requests []Request) map[string]json.RawMessage {
	t.Helper()
	if len(requests) == 0 {
		t.Fatal("the actor sent no request")
	}
	if requests[0].Method != "POST" || requests[0].Path != "/api/session" {
		t.Fatalf("first request = %s %s, want the create call", requests[0].Method, requests[0].Path)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal([]byte(requests[0].Body), &body); err != nil {
		t.Fatalf("create body %q is not JSON: %v", requests[0].Body, err)
	}
	return body
}

// createModel is the documented model member of the create request, decoded with
// pointers so a test can tell an omitted variant from an empty one.
type createModel struct {
	ProviderID *string `json:"providerID"`
	ID         *string `json:"id"`
	Variant    *string `json:"variant"`
}

func TestRunSendsAnExplicitModelOverride(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"ok"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	if _, err := adapter.Run(t.Context(), ActorRequest{Model: "anthropic/claude-sonnet-4", Prompt: "work"}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	const want = `{"model":{"providerID":"anthropic","id":"claude-sonnet-4"}}`
	if got := runner.recorded()[0].Body; got != want {
		t.Fatalf("create body = %q, want %q", got, want)
	}
}

func TestRunSendsTheOverrideAndTheLocationInOneCreateBody(t *testing.T) {
	dir := t.TempDir()
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"ok"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	if _, err := adapter.Run(t.Context(), ActorRequest{Dir: dir, Model: "anthropic/claude-sonnet-4", Prompt: "work"}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	body := createBodyOf(t, runner.recorded())
	if len(body) != 2 {
		t.Fatalf("create body keys = %v, want location and model", body)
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
	var model createModel
	if err := json.Unmarshal(body["model"], &model); err != nil {
		t.Fatalf("create model is not JSON: %v", err)
	}
	if model.ProviderID == nil || *model.ProviderID != "anthropic" {
		t.Fatalf("model.providerID = %v, want anthropic", model.ProviderID)
	}
	if model.ID == nil || *model.ID != "claude-sonnet-4" {
		t.Fatalf("model.id = %v, want claude-sonnet-4", model.ID)
	}
	if model.Variant != nil {
		t.Fatalf("model.variant = %q, want it omitted", *model.Variant)
	}
}

func TestRunEncodesTheModelVariantAsAnEffort(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"ok"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	if _, err := adapter.Run(t.Context(), ActorRequest{Model: "opencode-go/kimi-k3.1-pro#high", Prompt: "work"}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	const want = `{"model":{"providerID":"opencode-go","id":"kimi-k3.1-pro","variant":"high"}}`
	if got := runner.recorded()[0].Body; got != want {
		t.Fatalf("create body = %q, want %q", got, want)
	}
}

func TestRunRefusesAMalformedModelOverrideWithoutStartingASession(t *testing.T) {
	cases := map[string]struct {
		model string
		want  error
	}{
		"no provider separator": {"claude-sonnet-4", ErrMalformedModel},
		"empty provider":        {"/claude-sonnet-4", ErrMalformedModel},
		"empty model":           {"anthropic/", ErrMalformedModel},
		"empty variant":         {"anthropic/claude-sonnet-4#", ErrMalformedModel},
		"second variant":        {"anthropic/claude-sonnet-4#high#low", ErrMalformedModel},
		"shell code":            {"anthropic/claude-sonnet-4; rm -rf /", ErrMalformedModel},
		"an inner space":        {"anthropic/claude sonnet", ErrMalformedModel},
		"no identity at all":    {"   ", ErrMissingModel},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			script := &routes{t: t, page: func() []byte { return nil }}
			adapter, runner := newActorAdapter(t, script)

			_, err := adapter.Run(t.Context(), ActorRequest{Model: test.model, Prompt: "work"})
			if !errors.Is(err, test.want) {
				t.Fatalf("Run() error = %v, want %v", err, test.want)
			}
			if got := len(runner.recorded()); got != 0 {
				t.Fatalf("runner calls = %d, want none before the model is validated", got)
			}
		})
	}
}

func TestRunKeepsASessionModelThatDiffersFromTheOverride(t *testing.T) {
	// The override is a request. The create response still owns the resolved
	// fact, and the assistant still owns the observed one; neither mismatch is a
	// failure for the transport to decide.
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"ok"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	result, err := adapter.Run(t.Context(), ActorRequest{Model: "google/gemini-3", Prompt: "work"})
	if err != nil {
		t.Fatalf("Run() error = %v, want the mismatch to stay non-blocking", err)
	}
	if got, want := result.Resolved, (Model{Provider: "anthropic", ID: "claude-sonnet-4"}); got != want {
		t.Fatalf("result.Resolved = %q, want the session's model %q", got, want)
	}
	if got, want := result.Observed, (Model{Provider: "openai", ID: "gpt-5"}); got != want {
		t.Fatalf("result.Observed = %q, want the answer's model %q", got, want)
	}
	if body := createBodyOf(t, runner.recorded()); string(body["model"]) == "" {
		t.Fatal("create body carried no model override")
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
