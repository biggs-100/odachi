package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// attachRefusedDeclaration attaches an answer the inspection refusal keeps:
// every row it owes is answered or not, but its declaration names paths the
// candidate does not change (or leaves a changed path out), so no verdict is
// sealed and the only way forward today is hand-editing the kept JSON.
func attachRefusedDeclaration(t *testing.T, p *project, answer string) string {
	t.Helper()
	p.host.model = "host/original"
	p.files.files[fullPath("veredicto.json")] = []byte(answer)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for an answer whose declaration is wrong (%s)", result.Code, result.Message)
	}
	if kept := keptAnswers(t, p); len(kept) != 1 {
		t.Fatalf("kept answers = %v, want the one the inspection refusal kept", kept)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Fatal("a verdict was sealed for an answer whose declaration is wrong")
	}
	return result.Message
}

// declarationOnlySeed covers both rows under reliability and declares one
// path too many: the rows are complete, the declaration is the only defect.
const declarationOnlySeed = `{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","b.go","c.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"},{"path":"b.go","lens":"reliability"}]}`

// TestFillExecCompletesAWrongDeclarationWithoutAMissingRow: a kept answer
// whose rows are complete but whose declaration names a path the candidate
// does not change is a fillable gap. One reviewer call re-asks only the
// declaration, the fill answer's declaration replaces the wrong one instead
// of unioning the foreign path forward, and the landing says so.
func TestFillExecCompletesAWrongDeclarationWithoutAMissingRow(t *testing.T) {
	p := fillProject()
	if message := attachRefusedDeclaration(t, p, declarationOnlySeed); !strings.Contains(message, "c.go") {
		t.Fatalf("the seed refusal does not name the foreign path: %q", message)
	}

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("commands = %v, want one fill call for the declaration", p.shell.commands)
	}
	for _, want := range []string{"## The inspection declaration", "c.go", "exactly the paths this candidate changes", "- a.go", "- b.go"} {
		if !strings.Contains(p.shell.input, want) {
			t.Errorf("the fill prompt does not carry %q:\n%s", want, p.shell.input)
		}
	}
	if strings.Contains(p.shell.input, "## Rows still missing") {
		t.Errorf("a declaration-only fill re-asks rows that are already covered:\n%s", p.shell.input)
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the completed verdict was not stored")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Inspection == nil {
		t.Fatal("the stored verdict lost the declaration")
	}
	if !slices.Equal(parsed.Inspection.Paths, []string{"a.go", "b.go"}) {
		t.Errorf("declaration = %v, want exactly the changed paths with the foreign one gone", parsed.Inspection.Paths)
	}
	covered := map[string]bool{}
	for _, pass := range parsed.Passes {
		covered[pass.Path+" ("+pass.Lens+")"] = true
	}
	if !covered["a.go (reliability)"] || !covered["b.go (reliability)"] {
		t.Errorf("the rows the kept answer already covered did not survive: passes = %v", parsed.Passes)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "the inspection declaration was replaced") {
		t.Errorf("the landing does not name the replaced declaration:\n%s", strings.Join(result.Lines, "\n"))
	}
	if kept := keptAnswers(t, p); len(kept) != 0 {
		t.Errorf("kept answers = %v, want none after the fill landed", kept)
	}
}

// TestPlainFillAsksOnlyForTheDeclarationWhenNoRowIsMissing: without --exec
// the fill prints the declaration question -- the changed paths, exactly --
// and stores nothing, runs nobody and leaves the kept answer untouched.
func TestPlainFillAsksOnlyForTheDeclarationWhenNoRowIsMissing(t *testing.T) {
	p := fillProject()
	attachRefusedDeclaration(t, p, declarationOnlySeed)
	keptBefore := keptAnswers(t, p)
	keptBytes := string(p.files.files[keptBefore[0]])

	result := p.run(review.Options{Fill: true})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "declaration") {
		t.Errorf("message = %q, want it to name the declaration as the gap", result.Message)
	}
	for _, want := range []string{"## The inspection declaration", "c.go", "exactly the paths this candidate changes", "- a.go", "- b.go"} {
		if !strings.Contains(result.Prompt, want) {
			t.Errorf("the plain fill prompt does not carry %q:\n%s", want, result.Prompt)
		}
	}
	if strings.Contains(result.Prompt, "## Rows still missing") {
		t.Errorf("the plain fill re-asks rows that are already covered:\n%s", result.Prompt)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "replaces nothing") {
		t.Errorf("the printed fill does not say it replaces nothing until answered:\n%s", strings.Join(result.Lines, "\n"))
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("plain --fill ran a reviewer: commands = %v", p.shell.commands)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("plain --fill stored a verdict")
	}
	if kept := keptAnswers(t, p); len(kept) != 1 || string(p.files.files[kept[0]]) != keptBytes {
		t.Errorf("kept answers = %v, want the original kept answer untouched", kept)
	}
}

// TestFillExecCompletesMissingRowsAndAWrongDeclarationTogether: when rows
// are missing and the declaration is wrong in the same kept answer, one fill
// prompt re-asks both -- the missing row and the declaration with exactly
// the changed paths -- and one answer completes both.
func TestFillExecCompletesMissingRowsAndAWrongDeclarationTogether(t *testing.T) {
	p := fillProject()
	seed := `{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","c.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`
	if message := attachRefusedDeclaration(t, p, seed); !strings.Contains(message, "b.go") {
		t.Fatalf("the seed refusal does not name the path left out: %q", message)
	}

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("commands = %v, want one fill call for rows and declaration", p.shell.commands)
	}
	for _, want := range []string{"b.go (reliability)", "## The inspection declaration", "exactly the paths this candidate changes"} {
		if !strings.Contains(p.shell.input, want) {
			t.Errorf("the fill prompt does not carry %q:\n%s", want, p.shell.input)
		}
	}
	// The prompt's own changed-paths block must name the same full list the
	// declaration section demands: a subset there teaches the reviewer to
	// declare a subset here, and routes straight back into the refusal.
	if !strings.Contains(p.shell.input, "## The changed paths\n- a.go\n- b.go\n") {
		t.Errorf("the prompt's changed-paths block is not the full candidate list:\n%s", p.shell.input)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Inspection == nil || !slices.Equal(parsed.Inspection.Paths, []string{"a.go", "b.go"}) {
		t.Errorf("declaration = %v, want exactly the changed paths", parsed.Inspection)
	}
	covered := map[string]bool{}
	for _, pass := range parsed.Passes {
		covered[pass.Path+" ("+pass.Lens+")"] = true
	}
	if !covered["a.go (reliability)"] || !covered["b.go (reliability)"] {
		t.Errorf("passes = %v, want the kept row and the filled row", parsed.Passes)
	}
}

// TestFillExecRepeatingTheWrongDeclarationRefusesNamingTheFill: a fill
// answer that declares the same foreign path again is refused by the same
// inspection validation, the merged answer becomes the kept one, and the
// next line names --fill again -- never the --attach loop that brought the
// declaration here.
func TestFillExecRepeatingTheWrongDeclarationRefusesNamingTheFill(t *testing.T) {
	p := fillProject()
	attachRefusedDeclaration(t, p, declarationOnlySeed)

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go","c.go"]},"findings":[]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "c.go") || !strings.Contains(result.Message, "does not change") {
		t.Errorf("message = %q, want it to name the foreign path", result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, `next: odachi review --fill --exec "<command>"`) {
		t.Errorf("the refusal does not name the fill command next:\n%s", lines)
	}
	if strings.Contains(lines, "next: odachi review --attach") {
		t.Errorf("the refusal loops back to --attach for a fillable defect:\n%s", lines)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed while the declaration still names c.go")
	}

	// The kept answer the refusal names is the merged one from this run:
	// it carries the frozen candidate's snapshot the attach never measured.
	found := false
	for _, kept := range keptAnswers(t, p) {
		parsed, err := domainreview.Parse(p.files.files[kept])
		if err != nil {
			t.Fatalf("the kept answer %s does not parse: %v", kept, err)
		}
		if parsed.Snapshot != "" && parsed.Inspection != nil && slices.Contains(parsed.Inspection.Paths, "c.go") {
			found = true
		}
	}
	if !found {
		t.Error("no kept answer is the merged fill answer with the wrong declaration")
	}
}

// TestFillExecOmittingTheDeclarationKeepsTheRowsAndRefusesNamingTheFill: a
// fill answer with no declaration leaves the kept declaration standing, so
// the rows it filled merge into the kept answer but the inspection refusal
// persists -- naming the path left out and --fill as the next step, pinned
// exactly.
func TestFillExecOmittingTheDeclarationKeepsTheRowsAndRefusesNamingTheFill(t *testing.T) {
	p := fillProject()
	seed := `{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","c.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`
	attachRefusedDeclaration(t, p, seed)

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "leaves 1 changed path") || !strings.Contains(result.Message, "b.go") {
		t.Errorf("message = %q, want it to name the path the declaration leaves out", result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !slices.Contains(result.Lines, `next: odachi review --fill --exec "<command>"`) {
		t.Errorf("the exact next line is not the fill command:\n%s", lines)
	}
	if strings.Contains(lines, "next: odachi review --attach") {
		t.Errorf("the refusal loops back to --attach for a fillable defect:\n%s", lines)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed while the declaration is still wrong")
	}

	// The rows the fill paid for merged into the kept answer even though
	// the declaration refused the store.
	found := false
	for _, kept := range keptAnswers(t, p) {
		parsed, err := domainreview.Parse(p.files.files[kept])
		if err != nil {
			t.Fatalf("the kept answer %s does not parse: %v", kept, err)
		}
		for _, pass := range parsed.Passes {
			if pass.Path == "b.go" && pass.Lens == domainreview.Reliability {
				found = true
			}
		}
	}
	if !found {
		t.Error("the filled b.go row was not merged into the kept answer")
	}
}

// TestFillExecCompletesAStoredVerdictWithAWrongDeclaration: the stored lane
// detects the same defect. A stored verdict whose rows are complete but
// whose declaration names a foreign path has something to fill; the fill
// answer's declaration replaces it in the stored record too, instead of the
// store merge unioning the foreign path back in.
func TestFillExecCompletesAStoredVerdictWithAWrongDeclaration(t *testing.T) {
	p := fillProject()
	seed := seedStoredVerdict(t, p, domainreview.Verdict{
		Reviewer: "agente",
		Models:   map[string]string{domainreview.Reliability: "opencode-go/stored-model"},
		Lenses:   []string{domainreview.Reliability},
		Passes: []domainreview.Pass{
			{Path: "a.go", Blob: gitBlob, Lens: domainreview.Reliability},
			{Path: "b.go", Blob: gitBlob, Lens: domainreview.Reliability},
		},
		Inspection: &domainreview.Inspection{
			Status: domainreview.InspectionCompleted,
			Paths:  []string{"a.go", "b.go", "c.go"},
		},
	})

	plain := p.run(review.Options{Fill: true})
	if plain.Code != review.CodeOK {
		t.Fatalf("plain fill code = %d, want 0 (%s)", plain.Code, plain.Message)
	}
	for _, want := range []string{"## The inspection declaration", "c.go", "exactly the paths this candidate changes"} {
		if !strings.Contains(plain.Prompt, want) {
			t.Errorf("the plain fill prompt does not carry %q:\n%s", want, plain.Prompt)
		}
	}
	if got := string(p.files.files[storePath(currentTree)]); got != string(seed) {
		t.Error("plain --fill rewrote the stored verdict")
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("plain --fill ran a reviewer: %v", p.shell.commands)
	}

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("commands = %v, want one fill call for the declaration", p.shell.commands)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Inspection == nil || !slices.Equal(parsed.Inspection.Paths, []string{"a.go", "b.go"}) {
		t.Errorf("declaration = %v, want exactly the changed paths with the foreign one gone", parsed.Inspection)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "the inspection declaration was replaced") {
		t.Errorf("the landing does not name the replaced declaration:\n%s", strings.Join(result.Lines, "\n"))
	}
}

// TestFillExecDeclarationOnlyCarriesTheFlagModel: the declaration-only call
// is not a lens group, but it still resolves its model the way one does --
// the --model flag this run was given wins over the session's model, instead
// of the zero group silently substituting the session model for the pinned
// one (or refusing with advice to pass the flag already passed).
func TestFillExecDeclarationOnlyCarriesTheFlagModel(t *testing.T) {
	p := fillProject()
	attachRefusedDeclaration(t, p, declarationOnlySeed)

	p.host.model = "host/session-model"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor --model {model}", Model: "provider/model"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("commands = %v, want one fill call for the declaration", p.shell.commands)
	}
	if p.shell.commands[0] != "revisor --model provider/model" {
		t.Errorf("command = %q, want the --model flag substituted, not the session model", p.shell.commands[0])
	}
}

// TestFillExecDeclarationOnlyFallsBackToTheSessionModel: with no --model
// flag, the declaration-only call names the session's model in its {model}
// placeholder, exactly as a lens group would.
func TestFillExecDeclarationOnlyFallsBackToTheSessionModel(t *testing.T) {
	p := fillProject()
	attachRefusedDeclaration(t, p, declarationOnlySeed)

	p.host.model = "host/session-model"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor --model {model}"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 || p.shell.commands[0] != "revisor --model host/session-model" {
		t.Errorf("commands = %v, want the session model substituted into {model}", p.shell.commands)
	}
}

// TestFillExecDeclarationOnlyWithoutAnyModelRefusesNamingThePlaceholder: a
// declaration-only call whose command asks for {model} while neither the
// flag nor the session can name one is refused before the reviewer starts,
// with the existing refusal that says how to name a model.
func TestFillExecDeclarationOnlyWithoutAnyModelRefusesNamingThePlaceholder(t *testing.T) {
	p := fillProject()
	attachRefusedDeclaration(t, p, declarationOnlySeed)

	p.host.model = ""
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor --model {model}"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"{model}", "no model is known", "--model", "the reviewer was not started"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message = %q, want it to carry %q", result.Message, want)
		}
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer was started with no model to substitute: %v", p.shell.commands)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was stored by a fill that never named its model")
	}
}
