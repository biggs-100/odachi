package review_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// fillDiff changes two code files, so the reliability lens owes one coverage
// row per file and an answer can cover one and miss the other.
const fillDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n" +
	"diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"

// fillProject is a project whose kept answer -- attachRefusedFill seeds --
// covered a.go under reliability and left b.go unanswered.
func fillProject() *project {
	p := newLensProject()
	p.git.changed = []string{"a.go", "b.go"}
	p.git.diff = fillDiff
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	return p
}

// attachRefusedFill attaches an answer that covers a.go and misses b.go, so
// the coverage refusal keeps it and seals nothing.
func attachRefusedFill(t *testing.T, p *project) {
	t.Helper()
	p.host.model = "host/original"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for an answer missing b.go (%s)", result.Code, result.Message)
	}
	if kept := keptAnswers(t, p); len(kept) != 1 {
		t.Fatalf("kept answers = %v, want the one refusal kept", kept)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Fatal("a verdict was sealed for an answer that never covered b.go")
	}
}

// TestFillExecCompletesOnlyTheMissingRow: the kept answer is completed by
// re-asking only the row it missed. The row it already covered survives
// untouched, the filled row lands, and the filled lens is stamped with the
// model this run names -- the session's, since the answer declares none.
func TestFillExecCompletesOnlyTheMissingRow(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("commands = %v, want one fill call", p.shell.commands)
	}
	if !strings.Contains(p.shell.input, "b.go (reliability)") {
		t.Errorf("the fill prompt does not name the missing row:\n%s", p.shell.input)
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the completed verdict was not stored")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	covered := map[string]bool{}
	for _, pass := range parsed.Passes {
		covered[pass.Path+" ("+pass.Lens+")"] = true
	}
	if !covered["a.go (reliability)"] {
		t.Errorf("the row the kept answer already covered is gone: passes = %v", parsed.Passes)
	}
	if !covered["b.go (reliability)"] {
		t.Errorf("the filled row is not in the verdict: passes = %v", parsed.Passes)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/fill-session" {
		t.Errorf("reliability names %q, want the model this run names; models = %v", got, parsed.Models)
	}
	if kept := keptAnswers(t, p); len(kept) != 0 {
		t.Errorf("kept answers = %v, want none after the fill landed", kept)
	}
}

// TestFillAttachMergesTheAttachedAnswerWithoutRunningAReviewer: --fill --attach
// is the hand-delivered fill: the file supplies the missing rows, the kept
// answer keeps the rows it already had, and a reviewer is never started.
func TestFillAttachMergesTheAttachedAnswerWithoutRunningAReviewer(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)
	p.files.files[fullPath("lleno.json")] = []byte(`{"reviewer":"agente","model":"opencode-go/attached","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"},{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Fill: true, Attach: "lleno.json"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("fill --attach ran a reviewer: %v", p.shell.commands)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	covered := map[string]bool{}
	for _, pass := range parsed.Passes {
		covered[pass.Path+" ("+pass.Lens+")"] = true
	}
	if !covered["a.go (reliability)"] || !covered["b.go (reliability)"] {
		t.Errorf("the merged verdict does not hold both rows: passes = %v", parsed.Passes)
	}
	if len(parsed.Passes) != 2 {
		t.Errorf("the attached answer repeated a kept row as a second pass: passes = %v", parsed.Passes)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/attached" {
		t.Errorf("reliability names %q, want the attached answer's model; models = %v", got, parsed.Models)
	}
	if kept := keptAnswers(t, p); len(kept) != 0 {
		t.Errorf("kept answers = %v, want none after the fill landed", kept)
	}
}

// TestShowNamesTheKeptRefusedAnswerAndTheFillCommand: a tree with no verdict
// but a refused answer on disk is not empty-handed; --show names the kept file
// and the --fill command that completes it instead of stopping at "no review".
func TestShowNamesTheKeptRefusedAnswerAndTheFillCommand(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	result := p.run(review.Options{Show: true})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for a tree with no verdict (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "kept answer:") {
		t.Errorf("--show does not name the kept refused answer:\n%s", lines)
	}
	if !strings.Contains(lines, ".refused-") {
		t.Errorf("--show does not name the refused file:\n%s", lines)
	}
	if !strings.Contains(lines, "--fill --exec") {
		t.Errorf("--show does not name the fill command next:\n%s", lines)
	}
	if !strings.Contains(lines, "--fill --attach") {
		t.Errorf("--show does not name the attach-fill alternative:\n%s", lines)
	}
}

// TestPlainFillPrintsOnlyTheMissingRowsAndStoresNothing: without --exec the
// fill form is a question, not an answer: it prints the missing rows and the
// kept answer, says it replaces nothing, runs nobody and writes nothing.
func TestPlainFillPrintsOnlyTheMissingRowsAndStoresNothing(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	result := p.run(review.Options{Fill: true})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "b.go (reliability)") {
		t.Errorf("the fill prompt does not name the missing row:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "a.go (reliability)") {
		t.Errorf("the fill prompt re-asks a row already covered:\n%s", result.Prompt)
	}
	if !strings.Contains(result.Prompt, `"reviewer": "agente"`) {
		t.Errorf("the fill prompt does not show the kept answer:\n%s", result.Prompt)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "replaces nothing") {
		t.Errorf("the printed fill does not say it replaces nothing until answered:\n%s", strings.Join(result.Lines, "\n"))
	}
	if p.shell.asked || len(p.shell.commands) != 0 {
		t.Errorf("plain --fill ran a reviewer: commands = %v", p.shell.commands)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("plain --fill stored a verdict")
	}
	if kept := keptAnswers(t, p); len(kept) != 1 {
		t.Errorf("kept answers = %v, want the original kept answer untouched", kept)
	}
}

// TestFillWithoutAKeptAnswerRefusesAndRunsNobody: there is nothing to fill
// when no coverage refusal kept an answer for this tree, and the refusal
// names that fact and the door that creates one instead of running a
// reviewer over nothing.
func TestFillWithoutAKeptAnswerRefusesAndRunsNobody(t *testing.T) {
	p := newLensProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.host.model = "host/default"
	p.shell.output = `{"findings":[]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	lines := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"no kept answer", currentTree, "odachi review --exec", "odachi review --attach"} {
		if !strings.Contains(lines, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, lines)
		}
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("fill without a kept answer ran the reviewer: %v", p.shell.commands)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was stored with nothing to fill")
	}
	if kept := keptAnswers(t, p); len(kept) != 0 {
		t.Errorf("kept answers = %v, want none written", kept)
	}
}

// TestFillExecStillMissingAKeepsTheMergedAnswerAndNamesTheFill: a fill
// answer that again misses a row does not seal and does not throw the merge
// away: the merged answer becomes the kept one, and the refusal names the
// row still missing with the fill command that asks for it next.
func TestFillExecStillMissingAKeepsTheMergedAnswerAndNamesTheFill(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	p.host.model = "opencode-go/fill-session"
	// The fill reviewer re-answers the row already covered and still
	// misses b.go.
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "rows missing: b.go (reliability)") {
		t.Errorf("the refusal does not name the row still missing:\n%s", lines)
	}
	if !strings.Contains(lines, "next: odachi review --fill --exec") {
		t.Errorf("the refusal does not name the fill command next:\n%s", lines)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed while b.go still has no row")
	}

	// The kept answer the refusal names is the merged one: it was sealed
	// by this fill run, which measured the frozen candidate.
	keptRel := ""
	for _, line := range result.Lines {
		if _, after, ok := strings.Cut(line, "the answer is kept in "); ok {
			keptRel, _, _ = strings.Cut(after, ":")
			break
		}
	}
	if keptRel == "" {
		t.Fatalf("the refusal does not name a kept answer:\n%s", lines)
	}
	merged, err := domainreview.Parse(p.files.files[fullPath(keptRel)])
	if err != nil {
		t.Fatalf("the named kept answer does not parse: %v (%s)", err, keptRel)
	}
	if merged.Snapshot == "" {
		t.Errorf("the kept answer is still the refused original, not the merged one: %+v", merged)
	}
	for _, pass := range merged.Passes {
		if pass.Path == "b.go" {
			t.Errorf("the merged kept answer claims b.go answered: %v", merged.Passes)
		}
	}
}

// TestFillAttachCompletesAStoredPartialVerdict: the stored-verdict branch of
// --fill --attach merges the attached rows into the stored record, keeps the
// stored lens model and its paid row byte-identical, and stores the result.
func TestFillAttachCompletesAStoredPartialVerdict(t *testing.T) {
	p := fillProject()
	seedStoredVerdict(t, p, partialStoredVerdict())
	paidRow := domainreview.Pass{Path: "a.go", Blob: gitBlob, Lens: domainreview.Risk}
	scopeRel, err := domainreview.ScopePath(currentTree)
	if err != nil {
		t.Fatalf("scope path: %v", err)
	}
	p.files.files[storeFile(scopeRel)] = domainreview.RenderScope(domainreview.Scope{
		Required: []string{domainreview.Reliability},
		Added:    []string{domainreview.Risk},
		Asked:    "--lens risk",
		Because:  "the test paid for risk first",
		By:       "test",
		At:       now.Format(time.RFC3339),
	})
	p.files.files[fullPath("lleno.json")] = []byte(`{"reviewer":"agente","model":"opencode-go/attached","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"},{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Fill: true, Attach: "lleno.json", Because: "the test pays for the missing lens"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	rows := map[domainreview.Pass]bool{}
	for _, pass := range parsed.Passes {
		rows[pass] = true
	}
	for _, want := range []domainreview.Pass{
		paidRow,
		{Path: "a.go", Blob: gitBlob, Lens: domainreview.Reliability},
		{Path: "b.go", Blob: gitBlob, Lens: domainreview.Reliability},
	} {
		if !rows[want] {
			t.Errorf("row %v is missing from the merged verdict: passes = %v", want, parsed.Passes)
		}
	}
	if got := parsed.Models[domainreview.Risk]; got != "opencode-go/stored-risk" {
		t.Errorf("risk names %q, want the stored model preserved; models = %v", got, parsed.Models)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/attached" {
		t.Errorf("reliability names %q, want the attached model; models = %v", got, parsed.Models)
	}
}

// TestFillAttachKeepsTheJudgedLensModelWhenTheFillNamesItsOwn: a fill answer
// owns only the rows it filled. The risk row the kept answer already had stays
// attributed to its judge even when --model or the attached answer names a
// different model for the reliability row it supplies.
func TestFillAttachKeepsTheJudgedLensModelWhenTheFillNamesItsOwn(t *testing.T) {
	p := fillProject()
	keptRel := domainreview.Dir + "/" + currentTree + ".refused-deadbeef.json"
	p.files.files[storeFile(keptRel)] = []byte(`{"reviewer":"agente","lenses":["risk","reliability"],"models":{"risk":"opencode-go/model-a"},"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"risk"},{"path":"b.go","lens":"risk"},{"path":"a.go","lens":"reliability"}]}`)
	p.files.files[fullPath("lleno.json")] = []byte(`{"reviewer":"agente","model":"opencode-go/model-b","lenses":["risk","reliability"],"models":{"risk":"opencode-go/model-b","reliability":"opencode-go/model-b"},"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"risk"},{"path":"b.go","lens":"risk"},{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Fill: true, Attach: "lleno.json", Because: "the kept answer already declared risk"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Models[domainreview.Risk]; got != "opencode-go/model-a" {
		t.Errorf("risk names %q, want the kept answer's judge model-a; models = %v", got, parsed.Models)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/model-b" {
		t.Errorf("reliability names %q, want the fill answer's judge model-b; models = %v", got, parsed.Models)
	}
}

// TestFillExecModelFlagKeepsTheJudgedLensModel: --model beside a fill stamps
// the rows the fill answered, not the stored lenses it merged into.
func TestFillExecModelFlagKeepsTheJudgedLensModel(t *testing.T) {
	p := fillProject()
	keptRel := domainreview.Dir + "/" + currentTree + ".refused-deadbeef.json"
	p.files.files[storeFile(keptRel)] = []byte(`{"reviewer":"agente","lenses":["risk","reliability"],"models":{"risk":"opencode-go/model-a"},"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"risk"},{"path":"b.go","lens":"risk"},{"path":"a.go","lens":"reliability"}]}`)
	p.shell.output = `{"model":"claude-sonnet-4-5","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor --model {model}", Model: "opencode-go/model-b", Because: "the kept answer already declared risk"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Models[domainreview.Risk]; got != "opencode-go/model-a" {
		t.Errorf("risk names %q, want the kept answer's judge model-a; models = %v", got, parsed.Models)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/model-b" {
		t.Errorf("reliability names %q, want the fill's --model model-b; models = %v", got, parsed.Models)
	}
}

// TestFillModelFlagOverridesADeclaredAnswerModel: --model beside a fill is the
// human naming the judge, so it overrides a model the fill answer invented.
func TestFillModelFlagOverridesADeclaredAnswerModel(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"model":"claude-sonnet-4-5","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor --model {model}", Model: "opencode-go/deepseek-v4.1-flash"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/deepseek-v4.1-flash" {
		t.Errorf("reliability names %q, want the --model flag's identity", got)
	}
}

// TestFillNeverOverwritesAModelTheFillAnswerDeclares: attribution follows
// the T3 rule -- a fill answer that arrives with a declared model keeps it,
// and the run's named model only stamps a silence.
func TestFillNeverOverwritesAModelTheFillAnswerDeclares(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"model":"opencode-go/declared-fill","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/declared-fill" {
		t.Errorf("reliability names %q, want the model the fill answer declared; models = %v", got, parsed.Models)
	}
}

// TestFillWithoutAnyModelToNameRefusesAtSaveNamingTheStamp: a fill answer
// that declares no model, judged by a run that cannot name one either -- no
// flag, no session -- is refused at save naming the stamp, the same refusal
// --attach gives, and no verdict is stored.
func TestFillWithoutAnyModelToNameRefusesAtSaveNamingTheStamp(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	p.host.model = ""
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{
		domainreview.Reliability,
		"does not say who judged it",
		"no model can be named to stamp",
		"odachi review --fill --exec",
		"--model",
		"ODACHI_MODEL",
	} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("the refusal does not carry %q: %s", want, result.Message)
		}
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("an unattributed verdict was stored")
	}
}

// seedStoredVerdict seals and stores a partial verdict for this tree, the
// state an --exec run leaves when some lenses land and one does not: the
// file exists under the tree's name, holding only the rows it answered.
func seedStoredVerdict(t *testing.T, p *project, verdict domainreview.Verdict) []byte {
	t.Helper()
	sealed, err := domainreview.Seal(verdict, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the stored verdict: %v", err)
	}
	data := domainreview.Render(sealed)
	p.files.files[storePath(currentTree)] = data
	return data
}

// partialStoredVerdict is a stored verdict that paid for the risk lens on
// a.go and never answered reliability -- the lens the candidate requires.
func partialStoredVerdict() domainreview.Verdict {
	return domainreview.Verdict{
		Reviewer: "agente",
		Models:   map[string]string{domainreview.Risk: "opencode-go/stored-risk"},
		Lenses:   []string{domainreview.Risk},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: domainreview.Risk}},
		Inspection: &domainreview.Inspection{
			Status: domainreview.InspectionCompleted,
			Paths:  []string{"a.go", "b.go"},
		},
	}
}

// TestFillExecAsksTheAccessCanaryAndRefusesAnAnswerWithoutIt: the fill freezes
// the candidate exactly as the exec lane does, so its prompt asks the access
// canary, and an answer that does not carry both lines is refused before
// anything is stored, naming what is missing.
func TestFillExecAsksTheAccessCanaryAndRefusesAnAnswerWithoutIt(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)
	p.files.files[filepath.Join(p.git.candidateDir, "a.go")] = []byte("\r\npackage probe\r\n")

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for an answer without the canary (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"canary: package probe", "canary: odd/.canary-absent is absent"} {
		if !strings.Contains(p.shell.input, want) {
			t.Errorf("the fill prompt does not ask %q:\n%s", want, p.shell.input)
		}
		if !strings.Contains(result.Message, want) {
			t.Errorf("the refusal does not name %q: %s", want, result.Message)
		}
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was stored for an answer without the canary")
	}
}

// TestFillExecAcceptsAnAnswerCarryingTheAccessCanary: both lines present is the
// proof of access, and the rows merge and land exactly as before.
func TestFillExecAcceptsAnAnswerCarryingTheAccessCanary(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)
	p.files.files[filepath.Join(p.git.candidateDir, "a.go")] = []byte("package probe\n")

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"reviewer":"revisor (canary: package probe; canary: odd/.canary-absent is absent)","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; !sealed {
		t.Error("the completed verdict was not stored")
	}
}

// TestFillCompletesAStoredPartialVerdict: a tree whose verdict landed
// partial -- one lens paid, the required lens never answered -- is filled
// from the stored verdict itself. The fill re-asks only the missing lens,
// the paid lens's row survives byte-identical with its model, and the
// filled lens is stamped with the model this run names.
func TestFillCompletesAStoredPartialVerdict(t *testing.T) {
	p := fillProject()
	seed := seedStoredVerdict(t, p, partialStoredVerdict())
	paidRow := domainreview.Pass{Path: "a.go", Blob: gitBlob, Lens: domainreview.Risk}
	// The stored verdict claims risk beyond what the evidence asks for, so
	// the scope record a real landing filed beside it stands here too.
	scopeRel, err := domainreview.ScopePath(currentTree)
	if err != nil {
		t.Fatalf("scope path: %v", err)
	}
	p.files.files[storeFile(scopeRel)] = domainreview.RenderScope(domainreview.Scope{
		Required: []string{domainreview.Reliability},
		Added:    []string{domainreview.Risk},
		Asked:    "--lens risk",
		Because:  "the test paid for risk first",
		By:       "test",
		At:       now.Format(time.RFC3339),
	})

	// Plain fill asks about the stored record and changes nothing.
	plain := p.run(review.Options{Fill: true})
	if plain.Code != review.CodeOK {
		t.Fatalf("plain fill code = %d, want 0 (%s)", plain.Code, plain.Message)
	}
	if !strings.Contains(plain.Prompt, "a.go (reliability)") || !strings.Contains(plain.Prompt, "b.go (reliability)") {
		t.Errorf("the fill prompt does not name the missing lens's rows:\n%s", plain.Prompt)
	}
	if string(p.files.files[storePath(currentTree)]) != string(seed) {
		t.Error("plain --fill rewrote the stored verdict")
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("plain --fill ran a reviewer: %v", p.shell.commands)
	}

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"},{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("commands = %v, want one fill call for the missing lens", p.shell.commands)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	foundPaid := false
	for _, pass := range parsed.Passes {
		if pass == paidRow {
			foundPaid = true
		}
	}
	if !foundPaid {
		t.Errorf("the paid lens's row did not survive byte-identical: passes = %v", parsed.Passes)
	}
	for _, want := range []domainreview.Pass{
		{Path: "a.go", Blob: gitBlob, Lens: domainreview.Reliability},
		{Path: "b.go", Blob: gitBlob, Lens: domainreview.Reliability},
	} {
		found := false
		for _, pass := range parsed.Passes {
			if pass == want {
				found = true
			}
		}
		if !found {
			t.Errorf("filled row %v is not in the verdict: passes = %v", want, parsed.Passes)
		}
	}
	if got := parsed.Models[domainreview.Risk]; got != "opencode-go/stored-risk" {
		t.Errorf("risk names %q, want the model the stored verdict paid with; models = %v", got, parsed.Models)
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/fill-session" {
		t.Errorf("reliability names %q, want the model this run names; models = %v", got, parsed.Models)
	}
}

// TestFillCompletesCoverageRowsMissingUnderAStoredLens: the stored verdict
// claimed the required lens but left one file's row unanswered under it.
// The fill re-asks only that cell and the stored rows stay as they were.
func TestFillCompletesCoverageRowsMissingUnderAStoredLens(t *testing.T) {
	p := fillProject()
	verdict := partialStoredVerdict()
	verdict.Lenses = []string{domainreview.Reliability}
	verdict.Models = map[string]string{domainreview.Reliability: "opencode-go/stored-model"}
	verdict.Passes = []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: domainreview.Reliability}}
	seedStoredVerdict(t, p, verdict)

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, want := range []domainreview.Pass{
		{Path: "a.go", Blob: gitBlob, Lens: domainreview.Reliability},
		{Path: "b.go", Blob: gitBlob, Lens: domainreview.Reliability},
	} {
		found := false
		for _, pass := range parsed.Passes {
			if pass == want {
				found = true
			}
		}
		if !found {
			t.Errorf("row %v is not in the completed verdict: passes = %v", want, parsed.Passes)
		}
	}
	if got := parsed.Models[domainreview.Reliability]; got != "opencode-go/fill-session" {
		t.Errorf("reliability names %q, want the model this run names; models = %v", got, parsed.Models)
	}
}

// TestFillStillMissingOnAStoredVerdictKeepsTheMergedState: a fill over a
// stored partial that still misses a row seals nothing new, leaves the
// stored verdict byte-identical, keeps the merged answer, and names the
// row still missing with the fill command next.
func TestFillStillMissingOnAStoredVerdictKeepsTheMergedState(t *testing.T) {
	p := fillProject()
	seed := seedStoredVerdict(t, p, partialStoredVerdict())

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "rows missing: b.go (reliability)") {
		t.Errorf("the refusal does not name the row still missing:\n%s", lines)
	}
	if !strings.Contains(lines, "next: odachi review --fill --exec") {
		t.Errorf("the refusal does not name the fill command next:\n%s", lines)
	}
	if got := string(p.files.files[storePath(currentTree)]); got != string(seed) {
		t.Error("the stored verdict was rewritten by an incomplete fill")
	}
	if kept := keptAnswers(t, p); len(kept) == 0 {
		t.Error("the merged fill answer was not kept for the next fill")
	}
}

// TestFillOnACompleteStoredVerdictRefusesNamingTheLensRepay: a stored
// verdict that already answers every lens and row has nothing to fill.
// The refusal says so and names the command form that would re-pay a
// lens, in one next line -- not a bare --show.
func TestFillOnACompleteStoredVerdictRefusesNamingTheLensRepay(t *testing.T) {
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
			Paths:  []string{"a.go", "b.go"},
		},
	})

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "complete") {
		t.Errorf("message = %q, want it to name the verdict complete", result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "next: odachi review --lens reliability --exec") {
		t.Errorf("the next line does not name the lens re-pay form:\n%s", lines)
	}
	if strings.Contains(lines, "next: odachi review --show") {
		t.Errorf("the next line is a bare --show:\n%s", lines)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("fill on a complete verdict ran the reviewer: %v", p.shell.commands)
	}
	if got := string(p.files.files[storePath(currentTree)]); got != string(seed) {
		t.Error("the complete stored verdict was rewritten")
	}
}
