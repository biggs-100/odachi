package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// attachInspection attaches one answer to the seeded candidate and returns the
// result. Every test here asks the same question: what did the answer say it
// read, and does that match the tree it judges.
func attachInspection(t *testing.T, p *project, answer string) review.Result {
	t.Helper()
	// Attribution is not this helper's question: the session names a model, so
	// an unnamed answer is stamped and reaches the inspection refusal it is
	// attached to test (0485 T3 made unattributed attaches save-time refusals).
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(answer)
	return p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
}

// TestAttachRefusesAnAnswerThatNeverSaysWhatItRead: the row is complete, the
// declaration is absent, and the answer is not sealed. This is the case that was
// sealed twice: a caller cannot answer a question only the reviewer can.
func TestAttachRefusesAnAnswerThatNeverSaysWhatItRead(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}

	result := attachInspection(t, p, `{"reviewer":"agente","findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "inspection") {
		t.Errorf("message = %q, want the field the answer is missing", result.Message)
	}
	if !strings.Contains(result.Message, "no verdict was written") {
		t.Errorf("message = %q, want the promise that nothing was sealed", result.Message)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed for an answer that never declared what it read")
	}
}

// TestAttachNamesWhatTheDeclarationLeftOut: a reviewer that read one of two
// changed files says so, and the refusal repeats the path it left out. The
// caller learns which question went unanswered, not that something did.
func TestAttachNamesWhatTheDeclarationLeftOut(t *testing.T) {
	p := newProject()
	p.git.changed = []string{"a.go", "b.go"}
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}

	result := attachInspection(t, p, `{"reviewer":"agente","findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`)

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "b.go") {
		t.Errorf("message = %q, want the changed path the declaration left out", result.Message)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed for a declaration that left a changed path out")
	}
}

// TestAttachRefusesADeclarationThatNamesAPathNobodyChanged: an inspection is an
// account of this candidate. A path the candidate does not change was not there
// to read, so the answer describes a tree this store does not hold.
func TestAttachRefusesADeclarationThatNamesAPathNobodyChanged(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}

	result := attachInspection(t, p, `{"reviewer":"agente","findings":[],"inspection":{"status":"completed","paths":["a.go","notas/x.md"]}}`)

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "notas/x.md") {
		t.Errorf("message = %q, want the path nobody changed", result.Message)
	}
}

// TestAttachEchoesAnInspectionTheReviewerCouldNotComplete: "unavailable" is the
// honest answer, and it is still not a verdict. The refusal repeats the reviewer's
// reason, so the human reads what happened instead of inventing it.
func TestAttachEchoesAnInspectionTheReviewerCouldNotComplete(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}

	result := attachInspection(t, p, `{"reviewer":"agente","findings":[],"inspection":{"status":"unavailable","paths":[],"reason":"the reviewer timed out before it read a.go"}}`)

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "the reviewer timed out before it read a.go") {
		t.Errorf("message = %q, want the reviewer's own reason", result.Message)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed for a reviewer that could not read the candidate")
	}
}

// TestAttachStoresAVerdictThatDeclaresWhatItRead: the declaration travels into
// the stored file, because the next reader - a person or a gate - has to be able
// to see what the verdict claims it covered.
func TestAttachStoresAVerdictThatDeclaresWhatItRead(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}

	result := attachInspection(t, p, `{"reviewer":"agente","findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Inspection == nil {
		t.Fatal("the stored verdict lost the declaration")
	}
	if parsed.Inspection.Status != domainreview.InspectionCompleted || !slices.Equal(parsed.Inspection.Paths, []string{"a.go"}) {
		t.Errorf("inspection = %+v, want completed over a.go", *parsed.Inspection)
	}
}

// TestShowForecastNamesTheDrawsAndTheModelEachRequiredLensWouldPay: --show is
// the price of the review read before paying it. The lenses are the ones this
// tree requires, the count is the default one draw when --runs was not given,
// and the model is the project's assignment. Asking costs no reviewer: the
// shell stays empty, and a model already declared never probes the session.
func TestShowForecastNamesTheDrawsAndTheModelEachRequiredLensWouldPay(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	models := map[string]string{"reliability": "cheap/model"}

	shown := p.run(review.Options{Show: true, LensModels: models})
	if len(p.shell.commands) != 0 {
		t.Fatalf("the forecast started a reviewer: %v", p.shell.commands)
	}
	probes := 0
	forecast := review.ForecastModelLines(shown.Lines, 0, "", models, func() string {
		probes++
		return p.host.model
	})

	joined := strings.Join(forecast, "\n")
	if !strings.Contains(joined, "model reliability: cheap/model (1 draw)") {
		t.Errorf("the forecast does not name the lens, its model and its one draw:\n%s", joined)
	}
	if probes != 0 {
		t.Errorf("the session was probed %d times for a model odd/review.toml already declared", probes)
	}
}

// TestShowForecastFlagModelWinsAndCountsTheDrawsTyped: what the human typed
// for this one forecast outranks the project's table for every lens, and the
// count they typed is the count each lens would pay.
func TestShowForecastFlagModelWinsAndCountsTheDrawsTyped(t *testing.T) {
	probes := 0
	forecast := review.ForecastModelLines(
		[]string{"model reliability: cheap/model", "model risk: the reviewer command decides"},
		3, "flag/model", map[string]string{"risk": "project/model"},
		func() string { probes++; return "host/default" },
	)

	joined := strings.Join(forecast, "\n")
	for _, want := range []string{"model reliability: flag/model (3 draws)", "model risk: flag/model (3 draws)"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the forecast does not say %q:\n%s", want, joined)
		}
	}
	if probes != 0 {
		t.Errorf("the session was probed %d times though --model declared the model", probes)
	}
}

// TestShowForecastFallsBackToTheSessionModelOnce: with no flag and no project
// assignment the session's model is the last resort - the same order the exec
// path resolves - and two lenses ask the host once, not once per lens.
func TestShowForecastFallsBackToTheSessionModelOnce(t *testing.T) {
	probes := 0
	forecast := review.ForecastModelLines(
		[]string{"model reliability: the reviewer command decides", "model risk: the reviewer command decides"},
		2, "", nil,
		func() string { probes++; return "host/default" },
	)

	joined := strings.Join(forecast, "\n")
	for _, want := range []string{"model reliability: host/default (2 draws)", "model risk: host/default (2 draws)"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the forecast does not say %q:\n%s", want, joined)
		}
	}
	if probes != 1 {
		t.Errorf("the session was probed %d times, want once for the whole forecast", probes)
	}
}

// TestShowForecastSaysSessionModelWhenNobodyDeclaredOne: when no model is
// declared anywhere the line says so in those words instead of inventing a
// name nobody will pay for.
func TestShowForecastSaysSessionModelWhenNobodyDeclaredOne(t *testing.T) {
	forecast := review.ForecastModelLines(
		[]string{"model reliability: the reviewer command decides"},
		0, "", nil, func() string { return "" },
	)

	if got, want := forecast[0], "model reliability: session model (1 draw)"; got != want {
		t.Errorf("forecast line = %q, want %q", got, want)
	}
}

// TestShowForecastLeavesLinesThatAreNotThePlanAlone: only the model-plan lines
// are rewritten. A passive tree prints no plan and keeps every line it had,
// and a line that merely starts with the word model is not a lens plan.
func TestShowForecastLeavesLinesThatAreNotThePlanAlone(t *testing.T) {
	lines := []string{"none is due: documents only", "modeling a.go: nothing here", "models: 3"}
	got := review.ForecastModelLines(lines, 4, "", nil, func() string { return "host/default" })

	if !slices.Equal(got, lines) {
		t.Errorf("forecast = %v, want the lines untouched: %v", got, lines)
	}
}
