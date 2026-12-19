package review_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// docsCarryProject is a candidate whose delta from the predecessor is documents
// only: the paths and diff the evidence classification reads ask for no lens
// (0488 T3).
func docsCarryProject(t *testing.T) *project {
	t.Helper()

	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"docs/guia.md"}
	p.git.diff = "diff --git a/docs/guia.md b/docs/guia.md\n--- a/docs/guia.md\n+++ b/docs/guia.md\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob, "docs/guia.md": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	return p
}

// seedCarryPredecessor seals one verdict under correctedTree and stores it the
// way a finished review left it, answering the rendered bytes for comparison.
func seedCarryPredecessor(t *testing.T, p *project, verdict domainreview.Verdict, base string) string {
	t.Helper()

	sealed, err := domainreview.Seal(verdict, correctedTree, base, now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	rendered := string(domainreview.Render(sealed))
	p.files.files[storePath(correctedTree)] = []byte(rendered)
	return rendered
}

// approvedPredecessor is the verdict a finished feature review left: approved,
// one lens paid twice, under a model of its own, with a snapshot of the bytes
// it judged.
func approvedPredecessor() domainreview.Verdict {
	return domainreview.Verdict{
		Reviewer: "before",
		Model:    "other/model",
		Lenses:   []string{"reliability"},
		Draws:    map[string]int{"reliability": 2},
		Snapshot: strings.Repeat("b", 64),
		Passes:   []domainreview.Pass{{Path: "a.go", Lens: "reliability", Blob: gitBlob}},
	}
}

// TestADocumentsOnlyCarryStoresThePredecessorsVerdictWithoutPayingALens: a
// --since correction over a documents-only delta completes the predecessor
// instead of refusing for a lens nobody owes (0488 T3). The stored verdict for
// the new tree is the predecessor's under the new tree: same base, lenses,
// draws and model, sealed with the current candidate's snapshot.
func TestADocumentsOnlyCarryStoresThePredecessorsVerdictWithoutPayingALens(t *testing.T) {
	p := docsCarryProject(t)
	before := seedCarryPredecessor(t, p, approvedPredecessor(), correctedBase)

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a documents-only correction carries (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran for a carry: %v, want none paid", p.shell.commands)
	}
	if got := string(p.files.files[storePath(correctedTree)]); got != before {
		t.Error("the predecessor verdict was rewritten: stored verdicts are never rewritten")
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want the predecessor's %q", stored.Verdict, domainreview.Approved)
	}
	if stored.Base != correctedBase {
		t.Errorf("base = %q, want the predecessor's resolved base %q", stored.Base, correctedBase)
	}
	if !slices.Contains(stored.Lenses, "reliability") {
		t.Errorf("lenses = %v, want the predecessor's carried", stored.Lenses)
	}
	if stored.Draws["reliability"] != 2 {
		t.Errorf("draws = %v, want the predecessor's two draws carried", stored.Draws)
	}
	if stored.Model != "other/model" {
		t.Errorf("model = %q, want the predecessor's attribution carried", stored.Model)
	}
	if !slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool {
		return pass.Path == "a.go" && pass.Lens == "reliability" && pass.Blob == gitBlob
	}) {
		t.Errorf("passes = %+v, want the predecessor's row carried", stored.Passes)
	}
	if stored.Snapshot != frozenSnapshot {
		t.Errorf("snapshot = %q, want the current candidate's %q, never the predecessor's", stored.Snapshot, frozenSnapshot)
	}
	if stored.Corrects != "" {
		t.Errorf("corrects = %q, want none: the predecessor completed nothing", stored.Corrects)
	}

	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"completed the verdict of " + correctedTree, currentTree, correctedBase, "documents only", "no lens was paid"} {
		if !strings.Contains(said, want) {
			t.Errorf("the carry line does not say %q:\n%s", want, said)
		}
	}
}

// TestADocumentsOnlyCarryNeedsNoExecCommand: the carry is not a paid review,
// so the bare --since form stores it too instead of printing a prompt that
// asks for no lens (0488 T3).
func TestADocumentsOnlyCarryNeedsNoExecCommand(t *testing.T) {
	p := docsCarryProject(t)
	seedCarryPredecessor(t, p, approvedPredecessor(), correctedBase)

	result := p.run(review.Options{Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if result.Prompt != "" {
		t.Errorf("a prompt was printed for a carry:\n%s", result.Prompt)
	}
	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.Approved || stored.Base != correctedBase {
		t.Errorf("stored = %+v, want the approved predecessor carried under %q", stored, correctedBase)
	}
}

// TestADocumentsOnlyCarryKeepsAChangesRequestedVerdictBlocking: a carry moves
// a verdict between trees, it does not judge again - so a predecessor asking
// for changes arrives asking for changes, blockers standing (0488 T3).
func TestADocumentsOnlyCarryKeepsAChangesRequestedVerdictBlocking(t *testing.T) {
	p := docsCarryProject(t)
	p.shell.output = `{"findings":[],"passes":[{"path":"docs/guia.md","lens":"reliability"}],"inspection":{"status":"completed","paths":["docs/guia.md"]}}`
	p.git.correctionPaths = map[string][]string{correctedBase: {"a.go", "docs/guia.md"}}
	verdict := approvedPredecessor()
	verdict.Findings = []domainreview.Finding{{
		Path:     "a.go",
		Line:     3,
		Severity: domainreview.Blocker,
		Lens:     "reliability",
		Causal:   true,
		Why:      "the bytes dropped the error check",
		Blob:     gitBlob,
	}}
	seedCarryPredecessor(t, p, verdict, correctedBase)

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: the carry stores (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Errorf("the active finding's lens should be rechecked once: %v", p.shell.commands)
	}
	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.ChangesRequested {
		t.Errorf("verdict = %q, want %q: a documents-only carry laundered a blocker into approval", stored.Verdict, domainreview.ChangesRequested)
	}
	blocker := findingOn(stored, "a.go")
	if blocker == nil || !blocker.Blocks() {
		t.Errorf("findings = %+v, want the predecessor's blocker still blocking", stored.Findings)
	}
}

// TestADocumentsCarrySealsTheRepairedParentNeverHEAD: a pre-fix predecessor
// sealed the literal "HEAD"; the carry seals the commit that base judged from
// - the parent of the commit that landed its tree - never the spelling, which
// today names the chore itself (0488 T3, T1 machinery).
func TestADocumentsCarrySealsTheRepairedParentNeverHEAD(t *testing.T) {
	p := docsCarryProject(t)
	seedCarryPredecessor(t, p, approvedPredecessor(), "HEAD")
	p.git.commitsByTree = map[string]string{correctedTree: predecessorCommit}
	p.git.parents = map[string]string{predecessorCommit: predecessorParent}

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != predecessorParent {
		t.Errorf("base = %q, want the repaired parent %q, never %q, the anchor %q or today's HEAD %q",
			stored.Base, predecessorParent, "HEAD", predecessorCommit, headCommit)
	}
}

// TestADocumentsOnlyCarryRefusesWhenThePredecessorVerdictIsMissing: a carry
// completes an answer this clone holds; without that file there is nothing to
// carry, and the refusal names the tree --since asked for (0488 T3).
func TestADocumentsOnlyCarryRefusesWhenThePredecessorVerdictIsMissing(t *testing.T) {
	p := docsCarryProject(t)

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, correctedTree) {
		t.Errorf("message = %q, want the tree --since named", result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran without a verdict to carry: %v", p.shell.commands)
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Error("a verdict was stored for a carry with no predecessor")
	}
}

// TestADocumentsOnlyCarrySeenTwiceRefusesToRewriteTheStoredVerdict: the store
// is immutable, so running the carry again reports the verdict this tree
// already holds instead of sealing a second one over it (0488 T3).
func TestADocumentsOnlyCarrySeenTwiceRefusesToRewriteTheStoredVerdict(t *testing.T) {
	p := docsCarryProject(t)
	seedCarryPredecessor(t, p, approvedPredecessor(), correctedBase)

	first := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if first.Code != review.CodeOK {
		t.Fatalf("first carry: code = %d (%s)", first.Code, first.Message)
	}
	stored := string(p.files.files[storePath(currentTree)])

	second := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if second.Code != review.CodeBlocked {
		t.Fatalf("second carry: code = %d, want 1 (%s)", second.Code, second.Message)
	}
	if !strings.Contains(second.Message, "already has a verdict") {
		t.Errorf("message = %q, want the stored verdict named", second.Message)
	}
	if got := string(p.files.files[storePath(currentTree)]); got != stored {
		t.Error("the second carry rewrote the stored verdict")
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran for a carry: %v, want none paid", p.shell.commands)
	}
}

// TestADocumentsOnlyCarryDoesNotBurnACorrectionRound: the carry inherits the
// predecessor's Corrects link instead of adding one, because moving a verdict
// over documents is not a judging round - so a chain holding one real
// correction still holds one after its chore, and the next real correction
// needs no --because (0488 T3).
func TestADocumentsOnlyCarryDoesNotBurnACorrectionRound(t *testing.T) {
	const olderTree = "2222222222222222222222222222222222222222"

	p := docsCarryProject(t)
	p.files.files[storePath(olderTree)] = []byte(verdictFor(t, olderTree, correctedBase, []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))
	verdict := approvedPredecessor()
	verdict.Corrects = olderTree
	seedCarryPredecessor(t, p, verdict, correctedBase)

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("carry: code = %d, want 0 (%s)", result.Code, result.Message)
	}
	carried := storedVerdictAt(t, p, currentTree)
	if carried.Corrects != olderTree {
		t.Errorf("corrects = %q, want the predecessor's link %q inherited, not its tree %q added",
			carried.Corrects, olderTree, correctedTree)
	}

	// The next real correction is the second round, not the third: with the
	// carry not counted it needs no --because, and it pays its reviewer. The
	// code fix moves the tree, as bytes that moved do.
	const fixedTree = "5b2d8e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3"
	p.git.tree = fixedTree
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"

	correction := p.run(review.Options{Exec: "revisor --model {model}", Since: currentTree})
	if correction.Code != review.CodeOK {
		t.Fatalf("the correction after the carry: code = %d, want 0 with no reason demanded (%s)", correction.Code, correction.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Errorf("commands = %v, want the one paid review of the code delta", p.shell.commands)
	}
	stored := storedVerdictAt(t, p, fixedTree)
	if stored.Corrects != currentTree {
		t.Errorf("corrects = %q, want the tree the real correction completes %q", stored.Corrects, currentTree)
	}
}

// TestACarryFailureNamesTheFrozenCopyThatStayed: ArchiveRun already copied
// the worktree before measuring fails, so a cleanup failure on the way out
// leaves that copy behind. The refusal names the leftover the way the
// success path does - "I wrote nothing" must not hide a copy that stayed
// (0488 correction F5).
func TestACarryFailureNamesTheFrozenCopyThatStayed(t *testing.T) {
	p := docsCarryProject(t)
	seedCarryPredecessor(t, p, approvedPredecessor(), correctedBase)
	discardErr := errors.New("cannot remove the frozen run: still in use")
	p.git.discardErr = discardErr
	p.git.snapshotErr = errors.New("the frozen candidate cannot be read")
	p.git.snapshotFailNow = true

	result := p.run(review.Options{Since: correctedTree})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d for a carry whose frozen candidate cannot be measured (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	if n := countLine(result.Lines, cleanupLine(p.git.run, discardErr)); n != 1 {
		t.Errorf("Lines = %q, want exactly one cleanup line %q beside the refusal", result.Lines, cleanupLine(p.git.run, discardErr))
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Error("a verdict was stored for a carry that refused")
	}
}
