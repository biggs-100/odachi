package opencode

import (
	"errors"
	"strings"
	"testing"
)

func TestRunReportsAnEmptyAnswer(t *testing.T) {
	cases := map[string]string{
		"no parts":       `[]`,
		"empty text":     `[{"type":"text","text":""}]`,
		"blank text":     `[{"type":"text","text":"   "}]`,
		"reasoning only": `[{"type":"reasoning","text":"thinking"}]`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", content) }}
			adapter, runner := newActorAdapter(t, script)

			_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
			if !errors.Is(err, ErrEmptyAnswer) {
				t.Fatalf("Run() error = %v, want ErrEmptyAnswer", err)
			}
			for _, request := range runner.recorded() {
				if strings.HasSuffix(request.Path, "/interrupt") {
					t.Fatalf("a finished empty answer interrupted the session")
				}
			}
		})
	}
}

func TestRunReportsAnIncompleteFinish(t *testing.T) {
	script := &routes{t: t, page: func() []byte {
		return assistantPage(t, "length", `[{"type":"text","text":"partial"}]`)
	}}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if !errors.Is(err, ErrAnswerIncomplete) {
		t.Fatalf("Run() error = %v, want ErrAnswerIncomplete", err)
	}
	if !strings.Contains(err.Error(), "length") {
		t.Fatalf("Run() error = %v, want the finish named", err)
	}
	for _, request := range runner.recorded() {
		if strings.HasSuffix(request.Path, "/interrupt") {
			t.Fatalf("a finished incomplete answer interrupted the session")
		}
	}
}

func TestRunRejectsEmptyAndOversizePrompts(t *testing.T) {
	cases := map[string]struct {
		prompt string
		want   error
	}{
		"empty":                       {"", ErrEmptyPrompt},
		"whitespace only":             {" \n\t", ErrEmptyPrompt},
		"over the encoded body bound": {strings.Repeat("a", encodedBodyBound+1), ErrPromptTooLarge},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			script := &routes{t: t, page: func() []byte { return nil }}
			adapter, runner := newActorAdapter(t, script)

			_, err := adapter.Run(t.Context(), ActorRequest{Prompt: test.prompt})
			if !errors.Is(err, test.want) {
				t.Fatalf("Run() error = %v, want %v", err, test.want)
			}
			if got := len(runner.recorded()); got != 0 {
				t.Fatalf("runner calls = %d, want none before validation", got)
			}
		})
	}
}

// encodedBodyBound mirrors the documented argv-safe bound of one encoded prompt
// body. The JSON body is {"text":"..."}, so a prompt of plain ASCII costs its
// own length plus eleven bytes of framing.
const encodedBodyBound = 24 << 10

func promptAtEncodedBodyLength(t *testing.T, length int) string {
	t.Helper()
	const framing = len(`{"text":""}`) // 11 bytes around the escaped text
	if length < framing {
		t.Fatalf("encoded body length %d is under the %d framing bytes", length, framing)
	}
	return strings.Repeat("a", length-framing)
}

func TestRunAcceptsAPromptAtTheExactEncodedBodyBound(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return assistantPage(t, "stop", `[{"type":"text","text":"ok"}]`) }}
	adapter, runner := newActorAdapter(t, script)

	prompt := promptAtEncodedBodyLength(t, encodedBodyBound)
	if _, err := adapter.Run(t.Context(), ActorRequest{Prompt: prompt}); err != nil {
		t.Fatalf("Run() error = %v, want the bound to be inclusive", err)
	}
	if got := len(runner.recorded()[1].Body); got != encodedBodyBound {
		t.Fatalf("prompt body = %d bytes, want exactly %d", got, encodedBodyBound)
	}
}

func TestRunRefusesAnEncodedPromptBodyOverTheArgvBound(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return nil }}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(t.Context(), ActorRequest{Prompt: promptAtEncodedBodyLength(t, encodedBodyBound+1)})
	if !errors.Is(err, ErrPromptTooLarge) {
		t.Fatalf("Run() error = %v, want ErrPromptTooLarge", err)
	}
	if got := len(runner.recorded()); got != 0 {
		t.Fatalf("runner calls = %d, want none: an oversize body must not create a session", got)
	}
}

func TestRunBoundsControlCharacterExpansionByEncodedSize(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return nil }}
	adapter, runner := newActorAdapter(t, script)

	// One control character encodes as six bytes, so a prompt far under the raw
	// bound still crosses the encoded bound. The check must read the encoded body.
	prompt := "a" + strings.Repeat("\x01", 5000)
	if len(prompt) >= encodedBodyBound {
		t.Fatalf("prompt is %d raw bytes, the expansion case must stay under the raw bound", len(prompt))
	}
	_, err := adapter.Run(t.Context(), ActorRequest{Prompt: prompt})
	if !errors.Is(err, ErrPromptTooLarge) {
		t.Fatalf("Run() error = %v, want ErrPromptTooLarge from the encoded size", err)
	}
	if got := len(runner.recorded()); got != 0 {
		t.Fatalf("runner calls = %d, want none before the body bound", got)
	}
}

func TestRunRefusesAPromptThatIsNotUTF8(t *testing.T) {
	script := &routes{t: t, page: func() []byte { return nil }}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "valid\xff\xfe"})
	if !errors.Is(err, ErrInvalidPrompt) {
		t.Fatalf("Run() error = %v, want ErrInvalidPrompt", err)
	}
	if got := len(runner.recorded()); got != 0 {
		t.Fatalf("runner calls = %d, want none: invalid text must not reach the runtime", got)
	}
}

func TestRunFailsClosedOnMalformedMessagePages(t *testing.T) {
	cases := map[string]struct {
		page string
		// contentOnly marks a well formed message whose only defect is the
		// content parts. The observed model is spelled on purpose so the failure
		// must come from the part under test, never from the model gate.
		contentOnly bool
		// want names the branch that must reject the page, so the case proves
		// which textParts arm fired and not only that some part failed.
		want string
	}{
		"not json":               {page: `not-json`},
		"truncated":              {page: `{"data":`},
		"trailing data":          {page: `{"data":[],"cursor":{}}{}`},
		"duplicate key":          {page: `{"data":[{"id":"a","id":"b","type":"assistant","content":[],"finish":"stop"}],"cursor":{}}`},
		"no data array":          {page: `{"cursor":{}}`},
		"null data":              {page: `{"data":null,"cursor":{}}`},
		"foreign message":        {page: `{"data":[{"id":"msg_1","type":"user"}],"cursor":{}}`},
		"no message type":        {page: `{"data":[{"id":"msg_1","content":[]}],"cursor":{}}`},
		"text part without text": {page: `{"data":[{"type":"assistant","content":[{"type":"text"}]` + assistantModelField + `}],"cursor":{}}`, contentOnly: true, want: "a text part carries no text"},
		"part without type":      {page: `{"data":[{"type":"assistant","content":[{"text":"x"}]` + assistantModelField + `}],"cursor":{}}`, contentOnly: true, want: "a content part carries no type"},
		"unknown part":           {page: `{"data":[{"type":"assistant","content":[{"type":"audio","text":"x"}]` + assistantModelField + `}],"cursor":{}}`, contentOnly: true, want: `unknown content part "audio"`},
		// The content defect and a missing model in the same page must still name
		// the content part: a malformed page is rejected on its own shape, never
		// masked by the model gate that runs after it.
		"unknown part without model": {page: `{"data":[{"type":"assistant","content":[{"type":"audio","text":"x"}]}],"cursor":{}}`, contentOnly: true, want: `unknown content part "audio"`},
		"unknown finish":             {page: `{"data":[{"type":"assistant","content":[],"finish":"paused"}],"cursor":{}}`},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			script := &routes{t: t, page: func() []byte { return []byte(test.page) }}
			adapter, runner := newActorAdapter(t, script)

			_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
			if !errors.Is(err, ErrMalformedOutput) {
				t.Fatalf("Run() error = %v, want ErrMalformedOutput", err)
			}
			if test.contentOnly && (errors.Is(err, ErrMissingModel) || errors.Is(err, ErrMalformedModel)) {
				t.Fatalf("Run() error = %v, want the content part rejected, not the model gate", err)
			}
			if test.want != "" && !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Run() error = %v, want the message to name %q", err, test.want)
			}
			requests := runner.recorded()
			if got := requests[len(requests)-1]; !strings.HasSuffix(got.Path, "/interrupt") {
				t.Fatalf("last request = %s %s, want a cleanup interrupt", got.Method, got.Path)
			}
		})
	}
}

func TestRunFailsClosedOnAMalformedPromptResponse(t *testing.T) {
	script := &routes{t: t, prompt: []byte(``), page: func() []byte { return nil }}
	adapter, runner := newActorAdapter(t, script)

	_, err := adapter.Run(t.Context(), ActorRequest{Prompt: "work"})
	if !errors.Is(err, ErrMalformedOutput) {
		t.Fatalf("Run() error = %v, want ErrMalformedOutput", err)
	}
	requests := runner.recorded()
	if got := requests[len(requests)-1]; !strings.HasSuffix(got.Path, "/interrupt") {
		t.Fatalf("last request = %s %s, want a cleanup interrupt", got.Method, got.Path)
	}
}
