package review_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// correctionDeclarationProject seeds the 0051 situation: the feature candidate
// changes a.go and b.go, the predecessor verdict already answered a.go under
// reliability, and the fix moved only b.go since those bytes.
func correctionDeclarationProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"a.go", "b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.correctionPaths = map[string][]string{
		correctedTree: {"b.go"},
		"abc1234":     {"a.go", "b.go"},
	}
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234",
		[]string{"reliability"},
		domainreview.Pass{Path: "a.go", Blob: gitBlob, Lens: "reliability"}))
	return p
}

// TestACorrectionAcceptsInheritedLensesWithoutBecause: a correction that
// attaches an answer covering the predecessor's lenses as well as the delta owes
// no --because: those lenses are inherited, not a scope a person asked to widen.
// The old refusal printed an empty "--lens" the caller never passed.
func TestACorrectionAcceptsInheritedLensesWithoutBecause(t *testing.T) {
	p := correctionDeclarationProject(t)
	all := []string{domainreview.Risk, domainreview.Readability, domainreview.Reliability, domainreview.Resilience}
	passes := make([]domainreview.Pass, 0, len(all))
	for _, lens := range all {
		passes = append(passes, domainreview.Pass{Path: "a.go", Blob: gitBlob, Lens: lens})
	}
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234", all, passes...))
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","lenses":["risk","readability","reliability","resilience"],"inspection":{"status":"completed","paths":["b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"risk"},{"path":"b.go","lens":"readability"},{"path":"b.go","lens":"reliability"},{"path":"b.go","lens":"resilience"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 carried lenses accepted without --because (%s)", result.Code, result.Message)
	}
	if strings.Contains(result.Message, "--lens  adds") {
		t.Errorf("the refusal names an empty --lens flag: %s", result.Message)
	}
}

// TestACorrectionAcceptsADeclarationOfTheWholeCandidate: the correction prompt
// shows only the moved paths, but a reviewer that declares every changed path
// of the candidate has described this tree, not invented paths. The gate must
// accept it instead of calling the unchanged paths foreign.
func TestACorrectionAcceptsADeclarationOfTheWholeCandidate(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Inspection == nil || !slices.Equal(stored.Inspection.Paths, []string{"a.go", "b.go"}) {
		t.Errorf("inspection = %+v, want both changed paths", stored.Inspection)
	}
	if stored.Corrects != correctedTree {
		t.Errorf("Corrects = %q, want %q", stored.Corrects, correctedTree)
	}
}

// TestACorrectionAcceptsADeclarationOfOnlyTheMovedPaths: the prompt is about
// what moved, so a reviewer that declares exactly the delta is answering the
// question it was asked. The predecessor verdict already answers the rest.
func TestACorrectionAcceptsADeclarationOfOnlyTheMovedPaths(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Inspection == nil || !slices.Equal(stored.Inspection.Paths, []string{"b.go"}) {
		t.Errorf("inspection = %+v, want the moved path only", stored.Inspection)
	}
}

// TestACorrectionDeclarationRefusalNamesFillWithSince: re-attaching the kept
// incomplete answer can only fail again. The refusal must hand over the fill
// command that re-asks only the declaration, and must keep --since so the fill
// stays on the correction lane.
func TestACorrectionDeclarationRefusalNamesFillWithSince(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	want := `next: odachi review --since ` + correctedTree + ` --fill --exec "<command>"`
	if !strings.Contains(lines, want) {
		t.Errorf("the refusal does not name %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "next: odachi review --attach") {
		t.Errorf("the refusal sends the human back to the incomplete answer:\n%s", lines)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed for a declaration that left a moved path out")
	}
}

// TestFillCompletesACorrectionDeclaration: --fill --since re-asks only the
// inspection declaration for the moved paths, replaces the incomplete one and
// stores the correction with its predecessor's rows carried.
func TestFillCompletesACorrectionDeclaration(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)
	if refused := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree}); refused.Code != review.CodeBlocked {
		t.Fatalf("the seed was not refused: %d (%s)", refused.Code, refused.Message)
	}

	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"findings":[]}`
	result := p.run(review.Options{Fill: true, Exec: "revisor", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("fill = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("reviewer calls = %d, want one declaration fill", len(p.shell.commands))
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Corrects != correctedTree {
		t.Errorf("Corrects = %q, want %q", stored.Corrects, correctedTree)
	}
	if stored.Inspection == nil || !slices.Equal(stored.Inspection.Paths, []string{"b.go"}) {
		t.Errorf("inspection = %+v, want the filled moved-path declaration", stored.Inspection)
	}
	if !slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool {
		return pass.Path == "a.go" && pass.Lens == "reliability"
	}) {
		t.Errorf("the predecessor's a.go pass was not carried: %+v", stored.Passes)
	}
}

// TestACorrectionFillPromptNamesTheWholeAllowedSet: the fill declaration
// section of a correction must ask for the same declaration the gate accepts --
// every moved path required, the whole candidate allowed, moved-only allowed
// -- instead of the non-correction wording that listed only the moved delta and
// demanded exactly that list (0547).
func TestACorrectionFillPromptNamesTheWholeAllowedSet(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)
	if refused := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree}); refused.Code != review.CodeBlocked {
		t.Fatalf("the seed was not refused: %d (%s)", refused.Code, refused.Message)
	}

	result := p.run(review.Options{Fill: true, Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("fill = %d, want 0 (%s)", result.Code, result.Message)
	}
	prompt := result.Prompt
	if !strings.Contains(prompt, "## The inspection declaration") {
		t.Fatalf("the fill prompt does not ask for the declaration:\n%s", prompt)
	}
	if !strings.Contains(prompt, "Every path under \"The changed paths\" must be listed") {
		t.Errorf("the fill declaration does not say the moved paths are required:\n%s", prompt)
	}
	if !strings.Contains(prompt, "listing the whole candidate's changed paths is also accepted") {
		t.Errorf("the fill declaration does not admit the whole candidate:\n%s", prompt)
	}
	if strings.Contains(prompt, "exactly the paths this candidate changes -- every changed path, and no other path") {
		t.Errorf("the fill declaration keeps the non-correction wording that contradicts the gate:\n%s", prompt)
	}
	section := prompt[strings.Index(prompt, "## The inspection declaration"):]
	if !strings.Contains(section, "- a.go\n") || !strings.Contains(section, "- b.go\n") {
		t.Errorf("the fill declaration does not list the allowed paths a.go and b.go:\n%s", section)
	}
	if !strings.Contains(prompt, "## The changed paths\n- b.go\n") {
		t.Errorf("the prompt's changed-paths block is not the moved delta:\n%s", prompt)
	}
}

// TestACorrectionFillKeepsTheWholeMovedDeltaInItsPathList: when only a row is
// missing in a correction fill, "## The changed paths" must still name every
// moved path, not just the missing row's path: the correction paragraph says
// declaring exactly that list is accepted, and the gate requires the whole
// moved delta (0547).
func TestACorrectionFillKeepsTheWholeMovedDeltaInItsPathList(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.git.changed = []string{"a.go", "b.go", "c.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.correctionPaths = map[string][]string{
		correctedTree: {"b.go", "c.go"},
		"abc1234":     {"a.go", "b.go", "c.go"},
	}
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob, "c.go": gitBlob}
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234",
		[]string{"reliability"},
		domainreview.Pass{Path: "a.go", Blob: gitBlob, Lens: "reliability"},
		domainreview.Pass{Path: "b.go", Blob: gitBlob, Lens: "reliability"}))
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["b.go","c.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)
	if refused := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree}); refused.Code != review.CodeBlocked {
		t.Fatalf("the seed was not refused: %d (%s)", refused.Code, refused.Message)
	}

	result := p.run(review.Options{Fill: true, Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("fill = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "## The changed paths\n- b.go\n- c.go\n") {
		t.Errorf("the correction fill prompt narrows the changed paths to the missing row:\n%s", result.Prompt)
	}
	if !strings.Contains(result.Prompt, "- c.go (reliability)") {
		t.Errorf("the fill prompt does not ask for the missing row:\n%s", result.Prompt)
	}
}

// TestACorrectionAcceptsADeclarationWhenAFixRevertsAPath: a path that was
// changed before and is reverted by the fix no longer appears in the candidate's
// diff against its root base, but it is exactly what the correction judged. The
// allowed set is the union of the root range, the moved delta and the predecessor
// declaration, so a valid declaration exists.
func TestACorrectionAcceptsADeclarationWhenAFixRevertsAPath(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"a.go", "c.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.correctionPaths = map[string][]string{
		correctedTree: {"a.go"},
		"abc1234":     {"c.go"},
	}
	p.git.blobs = map[string]string{"a.go": gitBlob, "c.go": gitBlob}
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234",
		[]string{"reliability"},
		domainreview.Pass{Path: "a.go", Blob: gitBlob, Lens: "reliability"},
		domainreview.Pass{Path: "c.go", Blob: gitBlob, Lens: "reliability"}))
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","c.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"},{"path":"c.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
}

// TestACorrectionAcceptsADeclarationFromItsPredecessor: a correction's stored
// verdict is the union with its predecessor, so a path the predecessor declared
// is legitimate in the declaration even when the current root range and delta no
// longer name it (0547).
func TestACorrectionAcceptsADeclarationFromItsPredecessor(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"a.go", "c.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.correctionPaths = map[string][]string{
		correctedTree: {"a.go"},
		"abc1234":     {"c.go"},
	}
	p.git.blobs = map[string]string{"a.go": gitBlob, "c.go": gitBlob, "old.go": gitBlob}
	predecessor, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Model:    "other/model",
		Lenses:   []string{"reliability"},
		Passes: []domainreview.Pass{
			{Path: "a.go", Blob: gitBlob, Lens: "reliability"},
			{Path: "c.go", Blob: gitBlob, Lens: "reliability"},
			{Path: "old.go", Blob: gitBlob, Lens: "reliability"},
		},
		Inspection: &domainreview.Inspection{
			Status: domainreview.InspectionCompleted,
			Paths:  []string{"a.go", "old.go"},
		},
	}, correctedTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.files.files[storePath(correctedTree)] = domainreview.Render(predecessor)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","c.go","old.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
}

// TestACorrectionFillKeepsTheWholeCandidateDeclarationAccepted: a kept
// correction answer that declares the whole candidate must not be told its
// declaration is foreign. The fill lane validates declarations with the same
// allowed set as storeIn, so it asks only for the missing row.
func TestACorrectionFillKeepsTheWholeCandidateDeclarationAccepted(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[]}`)
	if refused := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree}); refused.Code != review.CodeBlocked {
		t.Fatalf("the seed answer was not refused for its missing row: %d (%s)", refused.Code, refused.Message)
	}

	result := p.run(review.Options{Fill: true, Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("fill = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "b.go (reliability)") {
		t.Errorf("the fill prompt does not ask for the missing row:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "## The inspection declaration") {
		t.Errorf("the fill prompt re-asks a declaration that already describes the correction:\n%s", result.Prompt)
	}
}

// TestACorrectionFillRefusalKeepsSinceInTheNextCommand: a fill that runs on
// the correction lane and is refused again must print a next command that still
// carries --since; otherwise copying it silently leaves the correction lane.
func TestACorrectionFillRefusalKeepsSinceInTheNextCommand(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["b.go"]},"findings":[],"passes":[]}`)
	if refused := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree}); refused.Code != review.CodeBlocked {
		t.Fatalf("the seed answer was not refused for its missing row: %d (%s)", refused.Code, refused.Message)
	}

	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"findings":[]}`
	result := p.run(review.Options{Fill: true, Exec: "revisor", Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("fill = %d, want blocked for the still-missing row (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	want := `next: odachi review --since ` + correctedTree + ` --fill --exec "<command>"`
	if !strings.Contains(lines, want) {
		t.Errorf("the refusal does not keep --since in %q:\n%s", want, lines)
	}
}

// TestACorrectionUnreadableAnswerKeepsSinceInAttachCommand: when a correction's
// reviewer returns bytes odachi cannot parse, the kept answer is named with an
// attach command that keeps --since; otherwise the next declaration is compared
// against the whole candidate and the correction loop returns (0547).
func TestACorrectionUnreadableAnswerKeepsSinceInAttachCommand(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.shell.output = "no json here"

	result := p.run(review.Options{Exec: "revisor", Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for an unreadable answer (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	want := "odachi review --since " + correctedTree + " --attach "
	if !strings.Contains(lines, want) {
		t.Errorf("the kept answer's attach command does not keep --since %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "next: odachi review --attach ") {
		t.Errorf("the correction lane lost --since in the attach command:\n%s", lines)
	}
}

// TestACorrectionPartialRunKeepsSinceInTheNextReview: when a correction lands
// one lens and another does not answer, the continuation must still carry
// --since; a copied bare command would re-judge the whole candidate and lose
// the correction merge (0547).
func TestACorrectionPartialRunKeepsSinceInTheNextReview(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.shell.perLens = map[string]fakeAnswer{
		"risk":        {output: `{"findings":[],"passes":[{"path":"b.go","lens":"risk"}],"inspection":{"status":"completed","paths":["b.go"]}}`},
		"reliability": {output: "no json here"},
	}

	result := p.run(review.Options{
		Exec:    "revisor",
		Since:   correctedTree,
		Lens:    "risk,reliability",
		Because: "the test asks both lenses",
	})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "--since "+correctedTree) {
		t.Errorf("the continuation lost --since %s:\n%s", correctedTree, lines)
	}
}

// TestACorrectionFillPropagatesARootPathFailureBeforePaying: when reading the
// correction's root range fails, --fill refuses with that error before starting
// the reviewer; a silent fallback to the delta would misjudge a whole-candidate
// declaration and spend an answer (0547).
func TestACorrectionFillPropagatesARootPathFailureBeforePaying(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["b.go"]},"findings":[],"passes":[]}`)
	if refused := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree}); refused.Code != review.CodeBlocked {
		t.Fatalf("the seed answer was not refused for its missing row: %d (%s)", refused.Code, refused.Message)
	}

	p.git.correctionErr = map[string]error{"abc1234": errors.New("root base unreadable")}
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"findings":[]}`
	result := p.run(review.Options{Fill: true, Exec: "revisor", Since: correctedTree})

	if result.Code != review.CodeBlocked {
		t.Fatalf("fill = %d, want blocked (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the fill started a reviewer despite the root-range failure: %v", p.shell.commands)
	}
	if !strings.Contains(result.Message, "root base unreadable") {
		t.Errorf("the refusal does not name the root-range failure: %q", result.Message)
	}
}

// TestACorrectionFillNamesTheRepayAtTheCorrectionDelta: fillFromStored's
// re-pay hint for a stored verdict judged at another base must stay on the
// correction lane: it names --since, and never adds --base, which the CLI
// refuses beside --since (0547).
func TestACorrectionFillNamesTheRepayAtTheCorrectionDelta(t *testing.T) {
	p := correctionDeclarationProject(t)
	stored, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agente",
		Model:    "host/default",
		Lenses:   []string{"reliability"},
		Passes: []domainreview.Pass{
			{Path: "a.go", Blob: gitBlob, Lens: "reliability"},
			{Path: "b.go", Blob: gitBlob, Lens: "reliability"},
		},
		Inspection: &domainreview.Inspection{
			Status: domainreview.InspectionCompleted,
			Paths:  []string{"a.go", "b.go"},
		},
	}, currentTree, "oldbase", now)
	if err != nil {
		t.Fatalf("sealing the stored verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(stored)

	result := p.run(review.Options{Fill: true, Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("fill = %d, want blocked with nothing to fill (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	want := `next: odachi review --since ` + correctedTree + ` --lens reliability --exec "<command>"`
	if !strings.Contains(lines, want) {
		t.Errorf("the re-pay hint does not keep the correction context %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "odachi review --base ") {
		t.Errorf("the re-pay hint adds --base beside --since:\n%s", lines)
	}
}

// TestACorrectionFillWithoutKeptAnswerKeepsSince: when there is no kept answer
// to fill, the two suggested doors -review again and attach- both keep --since
// on a correction (0547).
func TestACorrectionFillWithoutKeptAnswerKeepsSince(t *testing.T) {
	p := correctionDeclarationProject(t)

	result := p.run(review.Options{Fill: true, Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("fill = %d, want blocked with no kept answer (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	for _, want := range []string{
		"odachi review --since " + correctedTree + ` --exec "<command>"`,
		"odachi review --since " + correctedTree + " --attach <file>",
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("the no-kept-answer refusal does not name %q:\n%s", want, lines)
		}
	}
}

// TestACorrectionPromptTellsHowToAttachInCorrectionMode: the prompt is printed
// by odachi review --since and attached later by the human. Its own notes must
// say to keep --since on attach; otherwise the gate compares the delta
// declaration with the whole candidate.
func TestACorrectionPromptTellsHowToAttachInCorrectionMode(t *testing.T) {
	p := correctionDeclarationProject(t)

	result := p.run(review.Options{Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("prompt = %d, want 0 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	want := "odachi review --since " + correctedTree + " --attach"
	if !strings.Contains(lines, want) {
		t.Errorf("the prompt notes do not name %q:\n%s", want, lines)
	}
}
