package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestAnAttachedModelThatIsNotAnIdentifierIsRefused: a model replaces {model}
// inside a reviewer command, so a display name with spaces is not one. Attach
// refuses it before anything is written, naming the shape, because a verdict that
// stored it would make every later correction die on the lens table (0184).
func TestAnAttachedModelThatIsNotAnIdentifierIsRefused(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","model":"DeepSeek V4.1 Flash","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	for _, want := range []string{"DeepSeek V4.1 Flash", "identifier", "provider/name#variant"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("the refusal does not carry %q: %s", want, result.Message)
		}
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Errorf("a verdict with a model that is not an identifier was stored")
	}
}

// TestAttachStampsTheNamedModelIntoEveryLensAnswerThatOmitsIt: --model names
// who judged an attached answer too, not only the command --exec runs. The
// answer says nobody judged it; the run names the model, and the stored
// verdict says so per lens instead of leaving the gate to refuse it later.
func TestAttachStampsTheNamedModelIntoEveryLensAnswerThatOmitsIt(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json", Model: "opencode-go/stamped-model"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("an attach with --model stored no verdict")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/stamped-model" {
		t.Errorf("reliability names %q, want the model --model named; models = %v", got, parsed.Models)
	}
}

// TestAttachStampsTheSessionModelWhenTheFlagNamesNone: without --model the
// stamp is the session's model, resolved as --exec resolves it — the Host port
// here, ODACHI_MODEL and then the session in production. A named session is
// enough to attribute the answer; nothing has to be retyped by hand.
func TestAttachStampsTheSessionModelWhenTheFlagNamesNone(t *testing.T) {
	p := newProject()
	p.host.model = "opencode-go/session-model"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/session-model" {
		t.Errorf("reliability names %q, want the session's model; models = %v", got, parsed.Models)
	}
}

// TestAttachWithoutAnyModelToNameIsRefusedAndStoresNothing: an answer that
// omits its model and a run that cannot name one — no flag, no session — is
// refused at save time, not stored unattributed for check to refuse later.
// The refusal names the lens, says the answer does not say who judged it, and
// gives the remedy that stamps it.
func TestAttachWithoutAnyModelToNameIsRefusedAndStoresNothing(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	for _, want := range []string{
		domainreview.Reliability,
		"does not say who judged it",
		"odachi review --attach veredicto.json --model",
		"ODACHI_MODEL",
	} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("the refusal does not carry %q: %s", want, result.Message)
		}
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Errorf("an unattributed verdict was stored")
	}
}

// TestAttachNeverOverwritesAModelTheAnswerDeclares: the stamp fills a silence,
// it does not correct a declaration. An answer that names its own model keeps
// it even when --model names another one.
func TestAttachNeverOverwritesAModelTheAnswerDeclares(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","model":"opencode-go/declared-model","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json", Model: "opencode-go/stamped-model"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Model != "opencode-go/declared-model" {
		t.Errorf("model = %q, want the model the answer declared", parsed.Model)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/declared-model" {
		t.Errorf("reliability names %q, want the model the answer declared", got)
	}
}

// TestAttachStampsOnlyTheLensThatOmitsItsModel: different judges stay honest.
// A lens with its own declared model keeps it; the lens the answer left
// unnamed gets the stamp — and no single model is invented for both.
func TestAttachStampsOnlyTheLensThatOmitsItsModel(t *testing.T) {
	p := newLensProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","models":{"risk":"opencode-go/risk-model"},"inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Lens: "risk", Because: "the test adds a lens", Model: "opencode-go/stamped-model"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Models[domainreview.Risk]; got != "opencode-go/risk-model" {
		t.Errorf("risk names %q, want the model its answer declared; models = %v", got, parsed.Models)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/stamped-model" {
		t.Errorf("reliability names %q, want the model --model named; models = %v", got, parsed.Models)
	}
	if parsed.Model != "" {
		t.Errorf("model = %q, want empty: no single model judged both lenses", parsed.Model)
	}
}

// TestAttachWithAModelThatIsNotAnIdentifierIsRefused: --model beside --attach
// is checked like the model's own declaration, before anything is written: a
// display name with spaces cannot be stamped into a verdict.
func TestAttachWithAModelThatIsNotAnIdentifierIsRefused(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","model":"opencode-go/declared-model","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json", Model: "Deep Seek"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	if !strings.Contains(result.Message, "identifier") {
		t.Errorf("the refusal does not carry %q: %s", "identifier", result.Message)
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Errorf("a verdict was stored for a --model that is not an identifier")
	}
}

// TestAnAttachedModelThatIsAnIdentifierIsStored: the refusal must not refuse a
// model the tool could substitute. The identifier is what the prompt asks the
// reviewer to write, and the stored verdict keeps it (0184).
func TestAnAttachedModelThatIsAnIdentifierIsStored(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","model":"opencode-go/deepseek-v4.1-flash","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatalf("an attach with an identifier stored no verdict")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Model != "opencode-go/deepseek-v4.1-flash" {
		t.Errorf("model = %q, want the identifier the answer named", parsed.Model)
	}
}
