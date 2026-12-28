package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// correctedTree is the tree a verdict judged before the fix: the tree --since
// names, and the bytes the correction measures its delta from.
const correctedTree = "1111111111111111111111111111111111111111"

// verdictFor seals one verdict the way a finished review leaves it: a reviewer, a
// base and the rows it answered. The store is keyed by tree, so a test seeds the
// predecessor by its tree.
func verdictFor(t *testing.T, tree, base string, lenses []string, passes ...domainreview.Pass) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Model:    "other/model",
		Lenses:   lenses,
		Passes:   passes,
	}, tree, base, now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	return string(domainreview.Render(sealed))
}

func TestACorrectionWithoutMovedLensStillRechecksAnActiveCodeFinding(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"internal/app/notas.txt"}
	p.git.diff = "diff --git a/internal/app/notas.txt b/internal/app/notas.txt\n--- a/internal/app/notas.txt\n+++ b/internal/app/notas.txt\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "internal/app/notas.txt": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"internal/app/notas.txt","lens":"readability"}],"inspection":{"status":"completed","paths":["internal/app/notas.txt"]}}`

	before, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Model:    "other/model",
		Lenses:   []string{"readability"},
		Findings: []domainreview.Finding{{
			Path: "a.go", Line: 3, Severity: domainreview.Warning, Lens: "readability", Causal: true, Why: "hallazgo activo de legibilidad", Blob: gitBlob,
		}},
	}, correctedTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.files.files[storePath(correctedTree)] = []byte(domainreview.Render(before))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("correction = %d: %s", result.Code, result.Message)
	}
	if len(p.shell.commands) == 0 {
		t.Fatal("the active finding lens was not paid when the moved path selected no lens")
	}
	if !strings.Contains(p.shell.input, "hallazgo activo de legibilidad") || strings.Contains(p.shell.input, "Passes preserved from that verdict (no active finding and no moved path touches them): readability") {
		t.Errorf("prompt misclassified the active readability lens:\n%s", p.shell.input)
	}
}

func TestACorrectionRunsActiveAndMovedLensesAndPreservesPriorPasses(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"risk"},{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`

	before, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Model:    "other/model",
		Lenses:   []string{"risk", "readability"},
		Findings: []domainreview.Finding{{
			Path: "a.go", Line: 3, Severity: domainreview.Warning, Lens: "risk", Causal: true, Why: "el aviso activo sobre a.go", Blob: gitBlob,
		}},
		Passes: []domainreview.Pass{{Path: "a.go", Lens: "readability", Blob: gitBlob}},
	}, correctedTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.files.files[storePath(correctedTree)] = []byte(domainreview.Render(before))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("correction = %d: %s", result.Code, result.Message)
	}
	prompt := p.shell.input
	if !strings.Contains(prompt, "Active findings from that verdict to re-verify:") || !strings.Contains(prompt, "el aviso activo sobre a.go") {
		t.Errorf("prompt does not name the active finding:\n%s", prompt)
	}
	if !strings.Contains(prompt, "Passes preserved from that verdict") || !strings.Contains(prompt, "readability") {
		t.Errorf("prompt does not name the preserved readability pass:\n%s", prompt)
	}
	if strings.Contains(prompt, "### readability") {
		t.Errorf("the untouched readability lens was paid again:\n%s", prompt)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("stored verdict: %v", err)
	}
	if !slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool {
		return pass.Path == "a.go" && pass.Lens == "readability" && pass.Blob == gitBlob
	}) {
		t.Errorf("prior readability pass was not preserved: %+v", stored.Passes)
	}
}

// TestACorrectionTakesTheTreeAPersonCopies is 0272: the store names a verdict by
// forty characters and the human copies the first eight from a listing; --since
// must resolve the prefix to the stored verdict instead of looking for a file that
// cannot exist.
func TestACorrectionTakesTheTreeAPersonCopies(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree[:8]})

	if result.Code != review.CodeOK {
		t.Fatalf("a prefix the store holds was refused: code = %d (%s)", result.Code, result.Message)
	}
	if len(p.git.corrections) == 0 || p.git.corrections[0] != correctedTree {
		t.Errorf("corrections = %v, want the delta measured from %s first", p.git.corrections, correctedTree)
	}
	if said := strings.Join(result.Lines, "\n"); !strings.Contains(said, correctedTree) {
		t.Errorf("the run does not say which tree it completed:\n%s", said)
	}
}

// TestACorrectionRefusesAPrefixThatNamesTwoVerdicts: completing the wrong answer is
// worse than asking for three more characters, so the run names what it found.
func TestACorrectionRefusesAPrefixThatNamesTwoVerdicts(t *testing.T) {
	const one = "abcdef1111111111111111111111111111111111"
	const two = "abcdef2222222222222222222222222222222222"
	p := newProject()
	p.files.files[storePath(one)] = []byte(verdictFor(t, one, "abc1234", []string{"reliability"}))
	p.files.files[storePath(two)] = []byte(verdictFor(t, two, "abc1234", []string{"reliability"}))

	result := p.run(review.Options{Since: "abcdef"})

	if result.Code == review.CodeOK {
		t.Fatal("an ambiguous prefix was resolved to one verdict")
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{one, two, "more characters"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, said)
		}
	}
}

// TestACorrectionSaysWhenNoVerdictStartsWithThePrefix: the old message said there
// was no verdict for the tree, which was false for a prefix the store could not
// spell; the new one says what it looked for and where the list is.
func TestACorrectionSaysWhenNoVerdictStartsWithThePrefix(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{Since: "999999"})

	if result.Code == review.CodeOK {
		t.Fatal("a prefix nobody carries was accepted")
	}
	if !strings.Contains(result.Message, "no verdict in this clone starts with 999999") {
		t.Errorf("the message does not say what it looked for: %q", result.Message)
	}
	if said := strings.Join(result.Lines, "\n"); !strings.Contains(said, "odachi review --all") {
		t.Errorf("the refusal does not name the listing:\n%s", said)
	}
}

// TestACorrectionReviewsOnlyWhatMoved: a fix after a verdict is a delta. The
// prompt is built from the paths and the diff since the tree the verdict named,
// the answer judges only those, and the stored verdict carries the predecessor's
// rows -so every path stays answered while the run paid for the fix alone.
func TestACorrectionReviewsOnlyWhatMoved(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	// The predecessor sealed the short spelling; the correction seals the
	// full commit it names (0488).
	p.git.resolved = map[string]string{"abc1234": correctedBase}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	if len(p.git.corrections) == 0 || p.git.corrections[0] != correctedTree {
		t.Errorf("corrections = %v, want one measured from %s first", p.git.corrections, correctedTree)
	}

	data, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatalf("no verdict stored for the corrected tree")
	}
	stored, err := domainreview.Parse(data)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if !slices.Contains(stored.Lenses, "reliability") {
		t.Errorf("lenses = %v, want the predecessor's lens carried", stored.Lenses)
	}
	if stored.Base != correctedBase {
		t.Errorf("base = %q, want the predecessor's base resolved to %s (0488)", stored.Base, correctedBase)
	}
	for _, path := range []string{"a.go", "b.go"} {
		answered := slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool {
			return pass.Path == path && strings.EqualFold(pass.Lens, "reliability")
		})
		if !answered {
			t.Errorf("the correction's verdict does not answer %s: %+v", path, stored.Passes)
		}
	}
}

// TestACorrectionUsesTheTreeReturnedWithItsDelta: a correction names the bytes its
// own snapshot measured. A worktree that changes immediately afterward cannot
// replace that identity through a second tree read.
func TestACorrectionUsesTheTreeReturnedWithItsDelta(t *testing.T) {
	const laterTree = "9999999999999999999999999999999999999999"
	p := correctionProject(t, correctedTree)
	p.git.tree = currentTree
	p.git.onCorrection = func() { p.git.tree = laterTree }
	p.files.files[storePath(currentTree)] = []byte(verdictFor(t, currentTree, "abc1234", []string{"reliability"}))

	result := p.run(review.Options{Since: correctedTree, Show: true})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want the verdict for the correction snapshot (%s)", result.Code, result.Message)
	}
	if said := result.Message + "\n" + strings.Join(result.Lines, "\n"); !strings.Contains(said, currentTree) {
		t.Errorf("the correction does not name its snapshot tree:\n%s", said)
	}
	if said := result.Message + "\n" + strings.Join(result.Lines, "\n"); strings.Contains(said, laterTree) {
		t.Errorf("the correction adopted a tree read after its delta:\n%s", said)
	}
}

// TestACorrectionWithNothingToCorrectRefuses: the bytes the verdict judged are the
// bytes that stand, and paying a reviewer for the same tree twice is the cost this
// flag exists to remove. The refusal says so and names the read that already has
// the answer.
func TestACorrectionWithNothingToCorrectRefuses(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = nil
	p.git.diff = ""
	p.shell.output = `{"findings":[]}`
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "HEAD", []string{"reliability"}))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "nothing changed since the verdict") {
		t.Errorf("message = %q, want the emptiness named", result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran for a tree that did not move: %v", p.shell.commands)
	}
}

// TestShowWithAnInvalidSinceRefusesInsteadOfAnsweringTheCurrentTree: with
// --since the show must surface the correction reference error; falling back to
// the current tree would answer about bytes nobody asked for.
func TestShowWithAnInvalidSinceRefusesInsteadOfAnsweringTheCurrentTree(t *testing.T) {
	p := correctionDeclarationProject(t)

	result := p.run(review.Options{Since: "ffffffffffffffffffffffffffffffffffffffff", Show: true})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for an unknown --since (%s)", result.Code, result.Message)
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	if strings.Contains(said, "there is no review for this tree") {
		t.Errorf("--show answered for the current tree despite the invalid --since:\n%s", said)
	}
	if !strings.Contains(said, "no verdict in this clone starts with") {
		t.Errorf("--show does not name the missing --since verdict:\n%s", said)
	}
}

// TestShowWithSincePricesOnlyTheDelta: --show beside --since names the delta's
// required lens (reliability), not the whole feature's four, and keeps --since in
// the next review command.
func TestShowWithSincePricesOnlyTheDelta(t *testing.T) {
	p := correctionDeclarationProject(t)

	result := p.run(review.Options{Since: correctedTree, Show: true})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for a tree with no verdict (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "required: reliability") {
		t.Errorf("--show --since does not price the correction delta:\n%s", lines)
	}
	if strings.Contains(lines, "required: risk, readability, reliability, resilience") {
		t.Errorf("--show --since still asks for the whole feature's four lenses:\n%s", lines)
	}
	if !strings.Contains(lines, "--since "+correctedTree) {
		t.Errorf("--show --since drops --since from the next command:\n%s", lines)
	}
}

// TestACorrectionNeedsTheVerdictItCompletes: a correction completes an answer this
// clone holds. Without that file there is nothing to complete, and the refusal says
// which tree it looked for instead of reviewing the whole candidate in silence.
func TestACorrectionNeedsTheVerdictItCompletes(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, correctedTree) {
		t.Errorf("message = %q, want the tree --since named", result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran without a verdict to complete: %v", p.shell.commands)
	}
}

// TestACorrectionDropsThePredecessorRowsAboutWhatMoved: the rows the predecessor
// earned about the paths the fix changed describe bytes nobody judged any more. They
// do not travel -the rule 0133 wrote for inheritance- because a receipt for old bytes
// counted as an answer is the gate vouching for a tree nobody read. The rows about
// the paths that did not move travel, and the fresh answer is the only word about the
// ones that did.
func TestACorrectionDropsThePredecessorRowsAboutWhatMoved(t *testing.T) {
	const oldBlob, newBlob = "1111111111111111111111111111111111111111", "2222222222222222222222222222222222222222"

	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": newBlob}
	// The predecessor sealed before the fix, against "HEAD": the correction
	// anchors it to the commit that landed its tree (0488).
	p.git.commitsByTree = map[string]string{correctedTree: predecessorCommit}
	p.git.parents = map[string]string{predecessorCommit: predecessorParent}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "HEAD", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob},
		domainreview.Pass{Path: "b.go", Lens: "reliability", Blob: oldBlob}))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, pass := range stored.Passes {
		if pass.Path == "b.go" && pass.Blob == oldBlob {
			t.Errorf("a clean row about the bytes the fix changed travelled: %+v", pass)
		}
	}
	if !slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool {
		return pass.Path == "b.go" && pass.Blob == newBlob
	}) {
		t.Errorf("the correction's own answer about b.go is missing: %+v", stored.Passes)
	}
	if !slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool {
		return pass.Path == "a.go" && pass.Blob == gitBlob
	}) {
		t.Errorf("the row about the path that did not move did not travel: %+v", stored.Passes)
	}
}

// TestACorrectionTurnsABlockerAboutMovedBytesIntoAFollowUp: the correction exists to
// clear a blocker. A finding that cites bytes the fix moved can neither keep blocking
// -nobody can read those bytes again- nor vanish, because dropping it would let a fix
// launder a reason not to ship. It travels as a follow-up: in the verdict, and not a
// verdict of its own.
func TestACorrectionTurnsABlockerAboutMovedBytesIntoAFollowUp(t *testing.T) {
	const oldBlob, newBlob = "3333333333333333333333333333333333333333", "4444444444444444444444444444444444444444"

	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo con el chequeo\n"
	p.git.blobs = map[string]string{"b.go": newBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`

	before, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Model:    "other/model",
		Lenses:   []string{"reliability"},
		Findings: []domainreview.Finding{{
			Path:     "b.go",
			Line:     3,
			Severity: domainreview.Blocker,
			Lens:     "reliability",
			Causal:   true,
			Why:      "the bytes dropped the error check",
			Blob:     oldBlob,
		}},
	}, correctedTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.git.commitsByTree = map[string]string{correctedTree: predecessorCommit}
	p.git.parents = map[string]string{predecessorCommit: predecessorParent}
	p.files.files[storePath(correctedTree)] = []byte(domainreview.Render(before))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want %q: a blocker about bytes the fix moved still blocks", stored.Verdict, domainreview.Approved)
	}
	var kept *domainreview.Finding
	for i, finding := range stored.Findings {
		if finding.Path == "b.go" {
			kept = &stored.Findings[i]
		}
	}
	if kept == nil {
		t.Fatalf("the blocker vanished instead of becoming a follow-up: %+v", stored.Findings)
		return
	}
	if kept.Causal {
		t.Errorf("the blocker still calls itself causal after the fix: %+v", *kept)
	}
}

// TestACorrectionRemembersTheTreeItCompletes: the stored file says which verdict it
// completed, so a chain of corrections can be counted instead of guessed. Without
// it a third round looked exactly like the first (0296).
func TestACorrectionRemembersTheTreeItCompletes(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	data, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatalf("no verdict stored for the corrected tree")
	}
	stored, err := domainreview.Parse(data)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Corrects != correctedTree {
		t.Errorf("corrects = %q, want the tree it completes %s", stored.Corrects, correctedTree)
	}
}

// verdictCorrecting seals a verdict that says which one it completed: the link the
// walk follows. A chain is built by hand because the store is keyed by tree.
func verdictCorrecting(t *testing.T, tree, corrects string) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Lenses:   []string{"reliability"},
		Corrects: corrects,
	}, tree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// correctionProject is a candidate that moved one file, with the predecessor the
// run completes already in the store.
func correctionProject(t *testing.T, predecessor string) *project {
	t.Helper()

	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	p.files.files[storePath(predecessor)] = []byte(verdictFor(t, predecessor, "abc1234", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))
	return p
}

// TestAThirdCorrectionIsRefusedWithoutAReason: a correction costs a paid review, and
// a chain that keeps correcting is a loop nobody counted. The refusal names the tree,
// the rounds it holds and the flag that continues (0296).
func TestAThirdCorrectionIsRefusedWithoutAReason(t *testing.T) {
	const first = "2222222222222222222222222222222222222222"
	const second = "3333333333333333333333333333333333333333"

	p := correctionProject(t, second)
	p.files.files[storePath(first)] = []byte(verdictCorrecting(t, first, "4444444444444444444444444444444444444444"))
	p.files.files[storePath(second)] = []byte(verdictCorrecting(t, second, first))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: second})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for a third correction (%s)", result.Code, result.Message)
	}
	said := strings.Join(result.Lines, "\n") + result.Message
	if !strings.Contains(said, "third correction") || !strings.Contains(said, "--because") {
		t.Errorf("the refusal does not name what it is or the way out:\n%s", said)
	}
}

// TestAThirdCorrectionIsAllowedWithAReason: the human's reason is the exit, and it is
// written into the line the human reads -a waiver nobody can read is silence with
// paperwork- (0296).
func TestAThirdCorrectionIsAllowedWithAReason(t *testing.T) {
	const first = "2222222222222222222222222222222222222222"
	const second = "3333333333333333333333333333333333333333"

	p := correctionProject(t, second)
	p.files.files[storePath(first)] = []byte(verdictCorrecting(t, first, "4444444444444444444444444444444444444444"))
	p.files.files[storePath(second)] = []byte(verdictCorrecting(t, second, first))

	const why = "el blocker del pago sigue fallando despues de dos correcciones"
	result := p.run(review.Options{Exec: "revisor --model {model}", Since: second, Because: why})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 with a reason (%s)", result.Code, result.Message)
	}
	if said := strings.Join(result.Lines, "\n"); !strings.Contains(said, why) {
		t.Errorf("the run does not print the reason it was allowed by:\n%s", said)
	}
}

// TestASecondCorrectionNeedsNoReason: two rounds are the budget the method asks for,
// and demanding a reason there would make the waiver noise (0296).
func TestASecondCorrectionNeedsNoReason(t *testing.T) {
	const first = "2222222222222222222222222222222222222222"

	p := correctionProject(t, first)
	p.files.files[storePath(first)] = []byte(verdictCorrecting(t, first, "4444444444444444444444444444444444444444"))

	if result := p.run(review.Options{Exec: "revisor --model {model}", Since: first}); result.Code != review.CodeOK {
		t.Fatalf("the second correction = %d, want 0 (%s)", result.Code, result.Message)
	}
}

// assertFeatureBase pins the base the feature-wide read asked for. The merged
// verdict is measured against the feature's base, and the fake answers every base
// alike: without this row a run that read the whole repository against the empty
// tree instead would pass every correction test while refusing every correction.
func assertFeatureBase(t *testing.T, p *project) {
	t.Helper()
	want := []string{"abc1234"}
	if !slices.Equal(p.git.bases, want) {
		t.Errorf("feature candidate asked with bases %v, want %v: the merged verdict is measured against the feature base", p.git.bases, want)
	}
}

// TestACorrectionRefusesAnUnchangedPathMissingTheDeclaredRiskRow is the correction
// half of the shared contract: the verdict a correction stores answers the whole
// feature, so a lens the commits declared has to cover the paths the fix did not
// touch. The delta is the only thing this run pays for, but the merged verdict is
// what check reads - and a hole there is a refusal after the call was paid for.
func TestACorrectionRefusesAnUnchangedPathMissingTheDeclaredRiskRow(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	// The feature changed a.go too: the fix touched only b.go, and a.go is the
	// path whose declared-risk row the predecessor never wrote.
	p.git.featurePaths = []string{"a.go", "b.go"}
	p.git.featureDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.git.messages = []string{"share the pool\n\nRisk: concurrency - the workers share the channel\n"}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"},{"path":"b.go","lens":"resilience"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked: a.go has no resilience row (%s)", result.Code, result.Message)
	}
	assertFeatureBase(t, p)
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"a.go", "resilience"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, said)
		}
	}
	// A lens that landed before the gap is paid for, so it stays; what must never
	// happen is a stored verdict that claims a row the merged answer does not have.
	if data, ok := p.files.files[storePath(currentTree)]; ok {
		stored, err := domainreview.Parse(data)
		if err != nil {
			t.Fatalf("the stored verdict does not parse: %v", err)
		}
		for _, pass := range stored.Passes {
			if pass.Path == "a.go" && pass.Lens == "resilience" {
				t.Errorf("the stored verdict claims a.go/resilience, the row this run refused")
			}
		}
	}
}

// TestACorrectionSplitByModelDoesNotRefuseItsFirstUnit: a correction is paid in
// units -one per lens model, or one per part of a prompt that does not fit- and
// each unit answers only the rows it was asked for. The feature-wide coverage is
// the final unit's question: refusing the first unit for a row a later unit will
// answer pays for a review and throws the answer away.
func TestACorrectionSplitByModelDoesNotRefuseItsFirstUnit(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"b.go": gitBlob}
	// The feature's commit declared a risk: the merged verdict owes reliability
	// and resilience for b.go, and each unit answers one of them.
	p.git.messages = []string{"share the pool\n\nRisk: concurrency - the workers share the channel\n"}
	p.shell.script = []fakeAnswer{
		{output: `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`},
		{output: `{"findings":[],"passes":[{"path":"b.go","lens":"resilience"}],"inspection":{"status":"completed","paths":["b.go"]}}`},
	}
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234", []string{"reliability"},
		domainreview.Pass{Path: "b.go", Lens: "reliability", Blob: gitBlob}))

	result := p.run(review.Options{
		Exec:       "revisor --model {model}",
		Since:      correctedTree,
		LensModels: map[string]string{"resilience": "sharp/model"},
	})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: the first unit was refused for a row the second answers (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 2 {
		t.Fatalf("commands = %v, want one run per lens model", p.shell.commands)
	}
	assertFeatureBase(t, p)

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, lens := range []string{"reliability", "resilience"} {
		if !slices.Contains(stored.Lenses, lens) {
			t.Errorf("lenses = %v, want %s: the merged verdict answers both", stored.Lenses, lens)
		}
	}
}

// TestACorrectionRefusesWhenItsFinalUnitLeavesTheFeatureUncovered: deferring the
// merged coverage to the final unit does not weaken it. The units that landed
// answer the delta, and the last one still owes the unchanged path the declared
// risk named - so the run is refused and names the row.
func TestACorrectionRefusesWhenItsFinalUnitLeavesTheFeatureUncovered(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	// The feature changed a.go too, and its declared risk owes a.go resilience;
	// the delta only reaches b.go, so no unit can answer that row.
	p.git.featurePaths = []string{"a.go", "b.go"}
	p.git.featureDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.git.messages = []string{"share the pool\n\nRisk: concurrency - the workers share the channel\n"}
	p.shell.script = []fakeAnswer{
		{output: `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`},
		{output: `{"findings":[],"passes":[{"path":"b.go","lens":"resilience"}],"inspection":{"status":"completed","paths":["b.go"]}}`},
	}
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))

	result := p.run(review.Options{
		Exec:       "revisor --model {model}",
		Since:      correctedTree,
		LensModels: map[string]string{"resilience": "sharp/model"},
	})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked: a.go has no resilience row (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 2 {
		t.Fatalf("commands = %v, want both units to have run before the refusal", p.shell.commands)
	}
	assertFeatureBase(t, p)
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"a.go", "resilience"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, said)
		}
	}
}

// TestACorrectionMeasuresACarriedRowAgainstTheFeatureRoot: a correction pays for
// its delta but completes the feature. A carried blocker about a path the feature
// introduced -even one this delta never touched- keeps blocking, because the root
// range still names it. A blocker about a path the feature never introduced
// travels as a follow-up. Measuring against the delta instead would turn a
// standing blocker into a follow-up the moment the fix touched another file.
func TestACorrectionMeasuresACarriedRowAgainstTheFeatureRoot(t *testing.T) {
	const outside = "c.go"

	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	// The feature's root range touched a.go and b.go; this correction only b.go.
	p.git.correctionPaths = map[string][]string{
		"abc1234":     {"a.go", "b.go"},
		correctedTree: {"b.go"},
	}
	p.git.featurePaths = []string{"a.go", "b.go"}
	p.git.featureDiff = "diff --git a/a.go a/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob, outside: gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`

	before, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "before",
		Model:    "other/model",
		Lenses:   []string{"reliability"},
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 3, Severity: domainreview.Blocker, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
			{Path: outside, Line: 7, Severity: domainreview.Blocker, Causal: true, Why: "cobra dos veces", Blob: gitBlob, Lens: "reliability"},
		},
	}, correctedTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.files.files[storePath(correctedTree)] = []byte(domainreview.Render(before))

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	inside := findingOn(stored, "a.go")
	if inside == nil || !inside.Causal {
		t.Errorf("findings = %+v, want the blocker about a path the feature introduced to keep blocking", stored.Findings)
	}
	follow := findingOn(stored, outside)
	if follow == nil || follow.Causal {
		t.Errorf("findings = %+v, want the blocker about a path the feature never introduced carried as a follow-up", stored.Findings)
	}
	if stored.Verdict != domainreview.ChangesRequested {
		t.Errorf("verdict = %q, want %q: the root-range blocker still blocks", stored.Verdict, domainreview.ChangesRequested)
	}
}

// findingOn answers the row about path, or nil when the verdict carries none.
func findingOn(verdict domainreview.Verdict, path string) *domainreview.Finding {
	for i, finding := range verdict.Findings {
		if finding.Path == path {
			return &verdict.Findings[i]
		}
	}
	return nil
}
