package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// correctedBase is the full commit the short spelling "abc1234" names in
// the correction fixtures: what a correction seals when its predecessor
// judged against that spelling (0488).
var correctedBase = "abc1234" + strings.Repeat("5", 33)

// predecessorCommit is the commit that landed the predecessor's tree in
// the correction fixtures: the anchor from which a pre-fix verdict that
// stored the symbolic base "HEAD" is repaired (0488).
var predecessorCommit = strings.Repeat("9f", 20)

// predecessorParent is the parent of predecessorCommit: the commit the
// predecessor actually judged from, because its candidate tree landed in
// predecessorCommit and the base it compared against was that commit's
// parent (0488 F1). Sealing the anchor itself would name the feature's
// own first commit as the base.
var predecessorParent = strings.Repeat("4b", 20)

// rootAnchor is a root commit that landed a predecessor's tree: its
// predecessor judged from the empty tree, there being no parent (0488 F1).
var rootAnchor = strings.Repeat("1a", 20)

// branchTip is where a branch named deadbeef points today in the seal
// fixtures: the wrong-epoch answer a correction must never seal (0488 F2).
var branchTip = strings.Repeat("6c", 20)

// branchCommit is the full commit a branch spelling names in the seal
// fixtures: what an exec run sealed against the branch stores (0488).
var branchCommit = strings.Repeat("7d", 20)

// storedVerdictAt parses the verdict stored for one tree, failing the
// test when the run sealed nothing there.
func storedVerdictAt(t *testing.T, p *project, tree string) domainreview.Verdict {
	t.Helper()
	data, ok := p.files.files[storePath(tree)]
	if !ok {
		t.Fatalf("no verdict stored for %s", tree)
	}
	stored, err := domainreview.Parse(data)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	return stored
}

// TestAnExecVerdictSealsTheResolvedHeadCommitNeverTheSpelling: --base HEAD
// judged against the commit HEAD named when the run sealed, and the stored
// verdict says that commit - never the literal his later readers would
// resolve against a HEAD that has since moved (0488).
func TestAnExecVerdictSealsTheResolvedHeadCommitNeverTheSpelling(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: review.DefaultBase})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != headCommit {
		t.Errorf("base = %q, want the resolved commit %q, never the spelling %q", stored.Base, headCommit, review.DefaultBase)
	}
}

// TestAnAttachVerdictSealsTheResolvedHeadCommitNeverTheSpelling: the attach
// lane stamps the same resolved base an exec run does, because the file it
// stores is the verdict the gate reads (0488).
func TestAnAttachVerdictSealsTheResolvedHeadCommitNeverTheSpelling(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Base: review.DefaultBase, Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != headCommit {
		t.Errorf("base = %q, want the resolved commit %q, never the spelling %q", stored.Base, headCommit, review.DefaultBase)
	}
}

// TestABranchBaseSealsItsResolvedFullCommit: a base the human named as a
// branch stores the commit that branch pointed at when the run sealed, so
// the verdict still answers the same diff after the branch moves (0488).
// The open light document keeps the trailer lane closed, so the branch
// spelling is the base the seal resolves.
func TestABranchBaseSealsItsResolvedFullCommit(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.host.model = "host/default"
	p.git.resolved = map[string]string{"feat-branch": branchCommit}
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: "feat-branch"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != branchCommit {
		t.Errorf("base = %q, want the branch resolved to %q", stored.Base, branchCommit)
	}
}

// TestAShortShaBaseSealsItsResolvedFullCommit: two spellings of one commit
// are one base, and the verdict stores the long one so a reader comparing
// strings sees the commit check will compare against (0488).
func TestAShortShaBaseSealsItsResolvedFullCommit(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.host.model = "host/default"
	p.git.resolved = map[string]string{"abc1234": correctedBase}
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: "abc1234"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != correctedBase {
		t.Errorf("base = %q, want the short sha resolved to %q", stored.Base, correctedBase)
	}
}

// TestAnUnresolvableBaseRefusesTheSaveAndStoresNothing: a spelling that
// names no commit cannot be sealed as the literal either - storing it
// would plant the same loop one feature later - so the save refuses,
// naming the base, and writes no verdict (0488).
func TestAnUnresolvableBaseRefusesTheSaveAndStoresNothing(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.unresolved = map[string]bool{"nosuchref": true}
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "nosuchref", Attach: "veredicto.json"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"nosuchref", "does not name a commit", "I wrote nothing"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, said)
		}
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Error("a verdict was stored against a base that names no commit")
	}
}

// TestAnEmptyTreePlaceholderBaseSealsUnchanged: the empty tree is already
// a resolved content sha - there is no commit to resolve it to - so both
// object-format spellings of the placeholder seal exactly as stamped,
// even where resolving them as commits would fail (0487, 0488).
func TestAnEmptyTreePlaceholderBaseSealsUnchanged(t *testing.T) {
	for _, placeholder := range []string{review.EmptyTree, emptyTreeSHA256} {
		p := newProject()
		p.host.model = "host/default"
		p.git.unresolved = map[string]bool{placeholder: true}
		p.git.blobs = map[string]string{"a.go": gitBlob}
		p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`

		result := p.run(review.Options{Exec: "revisor --model {model}", Base: placeholder})
		if result.Code != review.CodeOK {
			t.Fatalf("placeholder %s: code = %d, want 0 (%s)", placeholder, result.Code, result.Message)
		}
		if stored := storedVerdictAt(t, p, currentTree); stored.Base != placeholder {
			t.Errorf("placeholder %s: base = %q, want it sealed unchanged", placeholder, stored.Base)
		}
	}
}

// RepairedBase mirrors the port's repair over this fake's history (0488
// T2, correction F8): a symbolic spelling -a ref in refs, or not hex by
// shape- anchors to the parent of the commit that landed the tree (the
// lookups recorded in commitTrees/parentAsks, as the port calls that once
// recorded them), a root anchor repairs to the empty tree this fake
// answers, and any other spelling resolves as a sha.
func (g *fakeGit) RepairedBase(root, tree, base string) (string, bool) {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		return "", false
	}
	if g.IsEmptyTree(root, trimmed) {
		return trimmed, true
	}
	if g.refs[trimmed] || !sealHexShape(trimmed) {
		g.commitTrees = append(g.commitTrees, tree)
		anchor := g.commitsByTree[tree]
		if strings.TrimSpace(anchor) == "" {
			return "", false
		}
		g.parentAsks = append(g.parentAsks, anchor)
		if g.unreadableParents[anchor] {
			return "", false
		}
		if g.roots[anchor] {
			empty := g.emptyTreeAns
			if empty == "" {
				empty = review.EmptyTree
			}
			return strings.TrimSpace(empty), true
		}
		parent, ok := g.parents[anchor]
		if !ok || strings.TrimSpace(parent) == "" {
			return "", false
		}
		return strings.TrimSpace(parent), true
	}
	if len(trimmed) == 40 || len(trimmed) == 64 {
		return trimmed, true
	}
	resolved, err := g.Resolve(root, trimmed)
	if err != nil || strings.TrimSpace(resolved) == "" {
		return "", false
	}
	return strings.TrimSpace(resolved), true
}

// RepairedBase delegates through the flaky wrapper like every other port
// method it forwards.
func (g *flakyGit) RepairedBase(root, tree, base string) (string, bool) {
	return g.inner.RepairedBase(root, tree, base)
}

// sealHexShape reports whether a spelling is made only of hex characters,
// the shape a sha carries in full or abbreviated (0488).
func sealHexShape(s string) bool {
	if len(s) < 4 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

// correctionSealedProject is a correction run whose predecessor sealed
// before the sealing fix, carrying the symbolic base "HEAD".
func correctionSealedProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "HEAD", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))
	return p
}

// TestACorrectionFromAPreFixHeadBaseSealsTheAnchorsParentNeverTheAnchor:
// resolving the predecessor's stored "HEAD" today would name this run's
// HEAD - the wrong epoch. The correction anchors to the commit that
// landed the predecessor's tree and seals its PARENT: the predecessor
// judged parent..tree, and the anchor is the candidate's own first
// commit, so sealing the anchor would make check refuse the verdict for
// judging another diff (0488 F1).
func TestACorrectionFromAPreFixHeadBaseSealsTheAnchorsParentNeverTheAnchor(t *testing.T) {
	p := correctionSealedProject(t)
	p.git.commitsByTree = map[string]string{correctedTree: predecessorCommit}
	p.git.parents = map[string]string{predecessorCommit: predecessorParent}

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != predecessorParent {
		t.Errorf("base = %q, want the anchor's parent %q, never the anchor %q, today's HEAD %q or the spelling",
			stored.Base, predecessorParent, predecessorCommit, headCommit)
	}
	if stored.Corrects != correctedTree {
		t.Errorf("corrects = %q, want %s", stored.Corrects, correctedTree)
	}
	if !slices.Contains(p.git.commitTrees, correctedTree) {
		t.Errorf("commit lookups = %v, want the predecessor's tree %s among them", p.git.commitTrees, correctedTree)
	}
	if !slices.Contains(p.git.parentAsks, predecessorCommit) {
		t.Errorf("parent lookups = %v, want the anchor %s among them", p.git.parentAsks, predecessorCommit)
	}
}

// TestACorrectionFromARootAnchorSealsTheEmptyTreeItsPredecessorJudgedFrom:
// when the commit that landed the predecessor's tree is the repository's
// root, the predecessor judged empty..tree, and the empty tree this
// repository answers is the same judging origin - sealed as-is, from the
// port, never a typed constant (0488 F1).
func TestACorrectionFromARootAnchorSealsTheEmptyTreeItsPredecessorJudgedFrom(t *testing.T) {
	p := correctionSealedProject(t)
	p.git.commitsByTree = map[string]string{correctedTree: rootAnchor}
	p.git.roots = map[string]bool{rootAnchor: true}
	p.git.emptyTreeAns = emptyTreeSHA256

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != emptyTreeSHA256 {
		t.Errorf("base = %q, want this repository's empty tree %q", stored.Base, emptyTreeSHA256)
	}
}

// TestACorrectionWhoseAnchorParentIsUnreadableRefusesAndStoresNothing: a
// parent git cannot read is unknown, not a root and not the anchor -
// sealing any of those would name a base the predecessor never judged
// from. The save refuses, naming the predecessor base (0488 F1).
func TestACorrectionWhoseAnchorParentIsUnreadableRefusesAndStoresNothing(t *testing.T) {
	p := correctionSealedProject(t)
	p.git.commitsByTree = map[string]string{correctedTree: predecessorCommit}
	p.git.unreadableParents = map[string]bool{predecessorCommit: true}

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"HEAD", correctedTree, "could not be resolved", "I wrote nothing"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, said)
		}
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Error("a correction verdict was stored with an unreadable anchor parent as its base")
	}
}

// TestACorrectionFromAHexNamedRefAnchorsNeverResolvesToTheRefTip: a
// branch named deadbeef is all hex, but it is a ref, not a sha: resolving
// it today would seal the branch's current tip as the predecessor's
// base - the wrong epoch, silently. The correction probes the ref,
// treats the spelling as symbolic, and anchors by parent like HEAD
// (0488 F2).
func TestACorrectionFromAHexNamedRefAnchorsNeverResolvesToTheRefTip(t *testing.T) {
	p := correctionSealedProject(t)
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "deadbeef", []string{"reliability"},
		domainreview.Pass{Path: "a.go", Lens: "reliability", Blob: gitBlob}))
	p.git.refs = map[string]bool{"deadbeef": true}
	p.git.resolved = map[string]string{"deadbeef": branchTip}
	p.git.commitsByTree = map[string]string{correctedTree: predecessorCommit}
	p.git.parents = map[string]string{predecessorCommit: predecessorParent}

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != predecessorParent {
		t.Errorf("base = %q, want the anchor's parent %q, never the ref's tip %q", stored.Base, predecessorParent, branchTip)
	}
}

// TestACorrectionFromAShortShaPredecessorStillResolvesAsASha: a spelling
// that is not a ref and parses as hex names one commit in every epoch, so
// the correction resolves it like any seal and never anchors (0488 F2).
func TestACorrectionFromAShortShaPredecessorStillResolvesAsASha(t *testing.T) {
	p := correctionProject(t, correctedTree)
	p.git.resolved = map[string]string{"abc1234": correctedBase}

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != correctedBase {
		t.Errorf("base = %q, want the short sha resolved to %q", stored.Base, correctedBase)
	}
	if len(p.git.commitTrees) != 0 {
		t.Errorf("commit lookups = %v, want none: a sha predecessor is never anchored", p.git.commitTrees)
	}
}

// TestACorrectionWhosePredecessorBaseCannotBeAnchoredRefusesAndStoresNothing:
// with no commit carrying the predecessor's tree there is no epoch-safe
// commit to seal, and sealing the literal -or today's HEAD- would plant
// the loop again. The save refuses, naming the predecessor base, and
// writes no verdict (0488).
func TestACorrectionWhosePredecessorBaseCannotBeAnchoredRefusesAndStoresNothing(t *testing.T) {
	p := correctionSealedProject(t)

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"HEAD", correctedTree, "could not be resolved", "I wrote nothing"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, said)
		}
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Error("a correction verdict was stored with an unanchored base")
	}
}

// TestAFillSealsTheResolvedBaseThroughTheStoreLane: a fill completes the
// kept answer and saves through storeIn, so its verdict carries the
// resolved commit the fill run judged against, never the spelling (0488).
func TestAFillSealsTheResolvedBaseThroughTheStoreLane(t *testing.T) {
	p := fillProject()
	attachRefusedFill(t, p)

	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor", Base: "HEAD"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Base != headCommit {
		t.Errorf("base = %q, want the resolved commit %q, never the spelling", stored.Base, headCommit)
	}
}
