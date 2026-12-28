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

// TestAttachModelOverridesAModelTheAnswerDeclares: --model is the human's
// statement of which model judged the answer, so it overrides a contradicting
// declaration instead of letting an invented name into the receipt.
func TestAttachModelOverridesAModelTheAnswerDeclares(t *testing.T) {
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
	if parsed.Model != "opencode-go/stamped-model" {
		t.Errorf("model = %q, want the model --model named", parsed.Model)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/stamped-model" {
		t.Errorf("reliability names %q, want the model --model named", got)
	}
	if got := parsed.ModelSources[domainreview.Reliability]; got != domainreview.SourceFlag {
		t.Errorf("reliability source = %q, want the flag", got)
	}
}

// TestAttachModelOverridesEveryLensModel: with --model one judge is named for
// every lens the answer covers, so two contradictory per-lens names do not
// survive the human's flag.
func TestAttachModelOverridesEveryLensModel(t *testing.T) {
	p := newLensProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","models":{"risk":"opencode-go/risk-model"},"inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Lens: "risk", Because: "the test names the judge", Model: "opencode-go/stamped-model"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, lens := range []string{domainreview.Risk, domainreview.Reliability} {
		if got := parsed.Models[lens]; got != "opencode-go/stamped-model" {
			t.Errorf("%s names %q, want the flag's model; models = %v", lens, got, parsed.Models)
		}
	}
	if parsed.Model != "opencode-go/stamped-model" {
		t.Errorf("model = %q, want the flag's single model; models = %v", parsed.Model, parsed.Models)
	}
}

// TestAttachUnknownModelIsTreatedAsOmittedAndStamped: a placeholder such as
// "unknown" is not an attribution; the session stamps the answer over it.
func TestAttachUnknownModelIsTreatedAsOmittedAndStamped(t *testing.T) {
	p := newProject()
	p.host.model = "opencode-go/session-model"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","model":"unknown","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Model != "" {
		t.Errorf("model = %q, want empty: unknown is not kept and per-lens attribution carries the judge", parsed.Model)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/session-model" {
		t.Errorf("reliability names %q, want the session's model", got)
	}
}

// TestAttachRefusesAPlaceholderFlagModel: naming "unknown" as --model is still
// naming nobody; the save is refused and nothing is stored.
func TestAttachRefusesAPlaceholderFlagModel(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json", Model: "unknown"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for --model unknown (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "not a model identity") {
		t.Errorf("the refusal does not explain the placeholder: %s", result.Message)
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Errorf("a verdict was stored with --model unknown")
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
