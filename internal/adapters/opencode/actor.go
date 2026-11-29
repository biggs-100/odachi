package opencode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	grant "github.com/biggs-100/odachi/internal/domain/grant"
)

// Typed failures of the actor transport. They name what the caller can decide:
// a refused request, an answer that never arrived, an answer with no text, or an
// answer that finished for a reason other than stop. A runner, exit or context
// failure keeps the sentinel the fresh-session surface already owns.
var (
	ErrEmptyPrompt    = errors.New("opencode: actor prompt is empty")
	ErrInvalidPrompt  = errors.New("opencode: actor prompt is not valid UTF-8")
	ErrPromptTooLarge = errors.New("opencode: actor prompt body is over the argv bound")
	// ErrMissingAnswer is joined to a timeout or a cancellation whose poll never
	// saw an assistant message at all: the session answered with nothing.
	ErrMissingAnswer    = errors.New("opencode: the actor session produced no answer")
	ErrEmptyAnswer      = errors.New("opencode: the actor answer carries no text")
	ErrAnswerIncomplete = errors.New("opencode: the actor answer did not finish with stop")
)

const (
	promptMethod    = "POST"
	waitMethod      = "POST"
	messageMethod   = "GET"
	interruptMethod = "POST"

	sessionPathPrefix             = "/api/session/"
	experimentalSessionPathPrefix = "/api/experimental/session/"

	promptSuffix    = "/prompt"
	waitSuffix      = "/wait"
	messageSuffix   = "/message"
	interruptSuffix = "/interrupt"

	// messageQuery reads only the newest assistant page the documented route
	// offers. The adapter never pages backwards: a fresh session owes one answer,
	// and an older assistant message cannot be the reply to this prompt.
	messageQuery = "?type=assistant&order=desc&limit=1"

	// maxPromptBodyBytes is the documented byte bound of one encoded prompt body,
	// not of the raw prompt text. The body travels as one argv element, so the
	// bound is sized for the platform argument limit with room for the rest of the
	// invocation: a body over it is refused before a paid session is created.
	maxPromptBodyBytes = 24 << 10
	// maxAnswerBytes bounds one assistant page. The page holds a single message,
	// so a larger body is not the shape the adapter asked for.
	maxAnswerBytes = 4 << 20

	// assistantType is the message discriminator the query filters on.
	assistantType = "assistant"
	// answerStop is the only finish that means the answer is complete.
	answerStop = "stop"

	// defaultPollInterval is the pause between two polls when the wait call
	// returns before execution started. It is small enough to feel immediate and
	// large enough to keep the poll from becoming a busy loop.
	defaultPollInterval = 100 * time.Millisecond
	// interruptTimeout bounds the cleanup context of a timed-out or canceled
	// actor, so a dead server cannot hold the caller forever. It is independent
	// of the canceled context: the context's own cancellation is what it repairs.
	interruptTimeout = 5 * time.Second
)

// ActorRequest is one prompt for one fresh session. It has no session, continue,
// fork or resume field: the caller cannot name an existing session, so every
// invocation is a new actor.
type ActorRequest struct {
	// Dir binds the session location. Empty keeps the session at the server's
	// working directory; a non-empty value must be absolute.
	Dir string
	// Model asks the session for one explicit model identity, spelled
	// provider/name#variant. Empty is the documented default: OpenCode resolves
	// the model itself. The variant is effort metadata, not part of the identity.
	Model string
	// Prompt is the text submitted once to the session.
	Prompt string
}

// ActorResult is the observed answer of one fresh session, with both model facts
// a caller binds: the model the created session resolved to and the model the
// assistant message reported. A mismatch between them is the caller's to judge.
type ActorResult struct {
	Session  grant.SessionID
	Text     string
	Finish   string
	Resolved Model
	Observed Model
}

// Run submits one prompt to one fresh session, waits for the agent to stop and
// returns the newest assistant answer with both model facts: the model the
// created session resolved to and the model its assistant message reported. An
// explicit request model is a request, not a guarantee: the create response still
// owns the resolved fact, and a resolved or observed difference from it stays the
// caller's to judge rather than a transport failure. It never accepts a caller
// session and never resumes, continues or forks: the only session it touches is
// the one it created. A failed request, a missing answer or an incomplete answer
// is a typed failure, and a run cut short after creation is interrupted so no
// paid session keeps executing without a reader.
func (adapter *Adapter) Run(ctx context.Context, request ActorRequest) (ActorResult, error) {
	if err := validateActorRequest(request); err != nil {
		return ActorResult{}, err
	}
	if adapter.runner == nil {
		return ActorResult{}, fmt.Errorf("%w: no runtime runner is configured", ErrRequest)
	}
	if err := ctx.Err(); err != nil {
		return ActorResult{}, classifyContext(err)
	}

	// The body is encoded and bounded first: an oversize or unencodable prompt
	// must not spend a session, and the create call is the first paid step.
	body, err := promptBody(request.Prompt)
	if err != nil {
		return ActorResult{}, err
	}

	session, err := adapter.createSession(ctx, request.Dir, request.Model)
	if err != nil {
		// Nothing was created, so there is nothing to interrupt.
		return ActorResult{}, err
	}

	accepted, err := adapter.runner.Run(ctx, Request{Method: promptMethod, Path: promptPath(session.ID), Body: body})
	if err != nil {
		return ActorResult{}, errors.Join(classifyRunError(ctx, err), adapter.interruptSession(ctx, session.ID))
	}
	// The prompt response carries no fact the adapter reads, but a truncated or
	// empty success is not the documented shape and may mean nothing was queued.
	if err := checkPromptAccepted(accepted); err != nil {
		return ActorResult{}, errors.Join(err, adapter.interruptSession(ctx, session.ID))
	}

	result, saw, err := adapter.pollAnswer(ctx, session.ID, session.Model)
	if err != nil {
		// A finished answer owes no cleanup: its verdict is the error. Every other
		// failure may still own a running agent, so it is interrupted.
		if errors.Is(err, ErrEmptyAnswer) || errors.Is(err, ErrAnswerIncomplete) {
			return ActorResult{}, err
		}
		if !saw && (errors.Is(err, ErrTimeout) || errors.Is(err, ErrCanceled)) {
			err = errors.Join(err, ErrMissingAnswer)
		}
		return ActorResult{}, errors.Join(err, adapter.interruptSession(ctx, session.ID))
	}
	return result, nil
}

// validateActorRequest refuses a prompt the runtime would have to guess about
// and a location the API cannot accept, before any request is spent. The encoded
// body is bounded in promptBody, where its real size is known.
func validateActorRequest(request ActorRequest) error {
	switch {
	case strings.TrimSpace(request.Prompt) == "":
		return ErrEmptyPrompt
	case request.Dir != "" && !filepath.IsAbs(request.Dir):
		return fmt.Errorf("%w: session directory %q is not absolute", ErrRequest, request.Dir)
	}
	return nil
}

func promptPath(id grant.SessionID) string {
	return sessionPathPrefix + string(id) + promptSuffix
}

func waitPath(id grant.SessionID) string {
	return experimentalSessionPathPrefix + string(id) + waitSuffix
}

func messagePath(id grant.SessionID) string {
	return sessionPathPrefix + string(id) + messageSuffix + messageQuery
}

func interruptPath(id grant.SessionID) string {
	return sessionPathPrefix + string(id) + interruptSuffix
}

// promptBody encodes the documented prompt payload. It carries one text field
// and nothing a caller could use to name a message, a session or a delivery.
//
// The text is validated as UTF-8 before encoding because json.Marshal would
// otherwise replace every invalid byte with U+FFFD and silently submit a prompt
// the caller never wrote. The bound is measured on the encoded body, not on the
// raw text: JSON expands a quote or a newline to two bytes and a control
// character to six, and the body crosses the OS as one argv element, so only the
// encoded size says whether the invocation fits.
func promptBody(prompt string) (string, error) {
	if !utf8.ValidString(prompt) {
		return "", ErrInvalidPrompt
	}
	raw, err := json.Marshal(promptPayload{Text: prompt})
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrRequest, err)
	}
	if len(raw) > maxPromptBodyBytes {
		return "", fmt.Errorf("%w: encoded body is %d bytes, over %d", ErrPromptTooLarge, len(raw), maxPromptBodyBytes)
	}
	return string(raw), nil
}

type promptPayload struct {
	Text string `json:"text"`
}

// pollAnswer waits for the session's agent and reads the newest assistant page
// until an answer finished. saw reports whether any assistant message was seen,
// so a timeout can say the answer never arrived instead of guessing.
func (adapter *Adapter) pollAnswer(ctx context.Context, id grant.SessionID, resolved Model) (ActorResult, bool, error) {
	interval := adapter.pollInterval
	if interval <= 0 {
		interval = defaultPollInterval
	}
	saw := false
	for {
		if err := ctx.Err(); err != nil {
			return ActorResult{}, saw, classifyContext(err)
		}
		// The wait route returns at once when the session is idle, so it cannot be
		// the only gate: everything is re-read from the message page below.
		if _, err := adapter.runner.Run(ctx, Request{Method: waitMethod, Path: waitPath(id)}); err != nil {
			return ActorResult{}, saw, classifyRunError(ctx, err)
		}
		answer, err := adapter.newestAnswer(ctx, id)
		if err != nil {
			return ActorResult{}, saw, err
		}
		if answer != nil {
			saw = true
			if answer.done {
				result, err := answer.result(id, resolved)
				return result, saw, err
			}
		}
		if err := sleepContext(ctx, interval); err != nil {
			return ActorResult{}, saw, classifyContext(err)
		}
	}
}

// newestAnswer fetches the newest assistant page and validates it completely.
func (adapter *Adapter) newestAnswer(ctx context.Context, id grant.SessionID) (*assistantAnswer, error) {
	out, err := adapter.runner.Run(ctx, Request{Method: messageMethod, Path: messagePath(id)})
	if err != nil {
		return nil, classifyRunError(ctx, err)
	}
	return parseNewestAssistant(out)
}

// assistantAnswer is one validated assistant message: whether it finished, with
// which documented finish, the text parts in the order the model wrote them, and
// the model the message itself reported.
type assistantAnswer struct {
	finish string
	done   bool
	texts  []string
	model  Model
}

// result applies the answer contract: only stop is complete, and no text is an
// answer with no text. Both model facts travel back so the caller can compare the
// session's resolved model with the one the answer reported.
func (answer *assistantAnswer) result(id grant.SessionID, resolved Model) (ActorResult, error) {
	if answer.finish != answerStop {
		return ActorResult{}, fmt.Errorf("%w: the assistant finished with %q", ErrAnswerIncomplete, answer.finish)
	}
	text := strings.Join(answer.texts, "\n")
	if strings.TrimSpace(text) == "" {
		return ActorResult{}, ErrEmptyAnswer
	}
	return ActorResult{
		Session:  id,
		Text:     text,
		Finish:   answer.finish,
		Resolved: resolved,
		Observed: answer.model,
	}, nil
}

// messagesEnvelope is the documented message page: {"data":[...],"cursor":{...}}.
type messagesEnvelope struct {
	Data *[]messagePayload `json:"data"`
}

// messagePayload is the part of one documented message the answer needs. The
// page also carries fields this adapter never reads (time, cost, tokens), so
// unknown members are tolerated while the answer's own shape is validated.
type messagePayload struct {
	Type    *string        `json:"type"`
	Content *[]contentPart `json:"content"`
	Finish  *string        `json:"finish"`
	Model   *modelRef      `json:"model"`
}

type contentPart struct {
	Type *string `json:"type"`
	Text *string `json:"text"`
}

// parseNewestAssistant validates the page and returns its newest message, or nil
// when the session has produced no assistant message yet. A message without a
// finish is in progress and stays a wait.
func parseNewestAssistant(out []byte) (*assistantAnswer, error) {
	if len(out) > maxAnswerBytes {
		return nil, fmt.Errorf("%w: the message page is %d bytes, over %d", ErrMalformedOutput, len(out), maxAnswerBytes)
	}
	if err := checkStrictJSON(out); err != nil {
		return nil, err
	}

	var envelope messagesEnvelope
	if err := json.Unmarshal(out, &envelope); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedOutput, err)
	}
	if envelope.Data == nil {
		return nil, fmt.Errorf("%w: the message page carries no data array", ErrMalformedOutput)
	}
	if len(*envelope.Data) == 0 {
		return nil, nil
	}

	message := (*envelope.Data)[0]
	if message.Type == nil || *message.Type != assistantType {
		return nil, fmt.Errorf("%w: the newest message is not an assistant message", ErrMalformedOutput)
	}
	if message.Finish != nil && !validFinish(*message.Finish) {
		return nil, fmt.Errorf("%w: unknown assistant finish %q", ErrMalformedOutput, *message.Finish)
	}
	// The content shape is validated before the model. A page that is malformed
	// in both must name the content defect: running the model gate first would
	// reject a missing model and mask the part this adapter cannot read.
	texts, err := textParts(message.Content)
	if err != nil {
		return nil, err
	}
	// The message's own model is the observed fact. It is validated with the same
	// parser as the session's, so a missing or unsafe identity fails the page
	// instead of returning an answer no caller can bind to a model.
	model, err := parseModel(message.Model)
	if err != nil {
		return nil, fmt.Errorf("%w: the assistant message model: %w", ErrMalformedOutput, err)
	}

	answer := &assistantAnswer{texts: texts, model: model}
	if message.Finish != nil {
		answer.finish = *message.Finish
		answer.done = true
	}
	return answer, nil
}

// textParts keeps the text parts in order and ignores reasoning and tool parts,
// which are not the answer. An unknown part is a shape this adapter cannot read.
func textParts(content *[]contentPart) ([]string, error) {
	if content == nil {
		return nil, nil
	}
	texts := make([]string, 0, len(*content))
	for _, part := range *content {
		if part.Type == nil {
			return nil, fmt.Errorf("%w: a content part carries no type", ErrMalformedOutput)
		}
		switch *part.Type {
		case "text":
			if part.Text == nil {
				return nil, fmt.Errorf("%w: a text part carries no text", ErrMalformedOutput)
			}
			texts = append(texts, *part.Text)
		case "reasoning", "tool":
			// Not the answer: the call's text, if any, is not what the model said.
		default:
			return nil, fmt.Errorf("%w: unknown content part %q", ErrMalformedOutput, *part.Type)
		}
	}
	return texts, nil
}

// validFinish is the documented finish enum. A value outside it is malformed, not
// a verdict: only a documented finish can say why the answer stopped.
func validFinish(finish string) bool {
	switch finish {
	case "stop", "length", "tool-calls", "content-filter", "error", "unknown":
		return true
	default:
		return false
	}
}

// checkPromptAccepted refuses an empty or truncated prompt response. The inbox
// item itself is not read; its presence is what proves a message was admitted.
func checkPromptAccepted(out []byte) error {
	if err := checkStrictJSON(out); err != nil {
		return err
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(out, &envelope); err != nil {
		return fmt.Errorf("%w: %w", ErrMalformedOutput, err)
	}
	if len(envelope.Data) == 0 || string(envelope.Data) == "null" {
		return fmt.Errorf("%w: the prompt response carries no inbox item", ErrMalformedOutput)
	}
	return nil
}

// interruptSession stops the session's agent with a bounded cleanup context. It
// runs even though the caller's context is already canceled; that cancellation is
// the reason it runs. A failure is returned so the caller can join it, never
// swallowed, and never replaces the original error.
func (adapter *Adapter) interruptSession(ctx context.Context, id grant.SessionID) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), interruptTimeout)
	defer cancel()

	out, err := adapter.runner.Run(cleanup, Request{Method: interruptMethod, Path: interruptPath(id)})
	if err != nil {
		return fmt.Errorf("opencode: interrupt session %s: %w", id, classifyInterruptError(err))
	}
	if err := checkInterruptAccepted(out); err != nil {
		return fmt.Errorf("opencode: interrupt session %s: %w", id, err)
	}
	return nil
}

// classifyInterruptError marks a failed cleanup as an opencode exit, but never
// as a timeout or a cancellation: the cleanup's own deadline must not overwrite
// the reason the actor was abandoned.
func classifyInterruptError(err error) error {
	if exit, ok := errors.AsType[*ExitError](err); ok {
		return fmt.Errorf("%w: %w", ErrExit, exit)
	}
	return err
}

// checkInterruptAccepted requires the documented interrupt response, so a
// malformed body is reported as an interrupt that could not be proven.
func checkInterruptAccepted(out []byte) error {
	if err := checkStrictJSON(out); err != nil {
		return err
	}
	var response struct {
		Interrupted *bool `json:"interrupted"`
	}
	if err := json.Unmarshal(out, &response); err != nil {
		return fmt.Errorf("%w: %w", ErrMalformedOutput, err)
	}
	if response.Interrupted == nil {
		return fmt.Errorf("%w: the interrupt response carries no interrupted flag", ErrMalformedOutput)
	}
	return nil
}

// sleepContext waits for the poll interval or the context, whichever comes first.
func sleepContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
