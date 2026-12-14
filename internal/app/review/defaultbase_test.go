package review_test

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// defaultBaseDiff changes a.go and f.go: f.go stands for the path an
// intermediate commit landed mid-feature, so a default review judged from
// HEAD would not ask about it at all (0488).
const defaultBaseDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n" +
	"diff --git a/f.go b/f.go\n--- a/f.go\n+++ b/f.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"

// openFeatureProject is a project with the light feature's document open at
// lightBase and two changed code paths.
func openFeatureProject() *project {
	p := newLensProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.git.changed = []string{"a.go", "f.go"}
	p.git.diff = defaultBaseDiff
	p.git.blobs = map[string]string{"a.go": gitBlob, "f.go": gitBlob}
	return p
}

// TestADefaultReviewJudgesFromTheOpenFeatureBase: with no --base, an open
// feature document's recorded Base is the base the candidate is judged
// from, so a path committed mid-feature validates its declaration and owes
// its coverage rows (0488).
func TestADefaultReviewJudgesFromTheOpenFeatureBase(t *testing.T) {
	p := openFeatureProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go","f.go"]},"passes":[{"path":"a.go","lens":"reliability"},{"path":"f.go","lens":"reliability"}]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: declaring the committed path must validate (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != lightBase {
		t.Errorf("candidate bases = %v, want only the document base %s", p.git.bases, lightBase)
	}
	stored := filedVerdict(t, p)
	if stored.Base != lightBase {
		t.Errorf("base = %q, want the document base %q sealed resolved", stored.Base, lightBase)
	}
	if !slices.Contains(stored.Inspection.Paths, "f.go") {
		t.Errorf("inspection paths = %v, want the committed path declared", stored.Inspection.Paths)
	}
}

// TestAnExplicitHeadBaseOverridesTheDocumentDefault: --base HEAD typed is
// the human's word, marker and all: the candidate excludes what the
// intermediate commits landed, and the verdict seals HEAD's commit (0488).
func TestAnExplicitHeadBaseOverridesTheDocumentDefault(t *testing.T) {
	p := openFeatureProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go","f.go"]},"passes":[{"path":"a.go","lens":"reliability"},{"path":"f.go","lens":"reliability"}]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: review.DefaultBase, BaseExplicit: true})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != review.DefaultBase {
		t.Errorf("candidate bases = %v, want only the typed HEAD %s", p.git.bases, review.DefaultBase)
	}
	if stored := filedVerdict(t, p); stored.Base != headCommit {
		t.Errorf("base = %q, want HEAD resolved to %q, never the document base", stored.Base, headCommit)
	}
}

// TestADefaultReviewJudgesFromTheClosedFeatureBase: a closed newest
// document still records the base its feature started from, and the
// closing verdict is judged against that feature diff (0488).
func TestADefaultReviewJudgesFromTheClosedFeatureBase(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(
		strings.Replace(lightDocument, "- [ ] T1", "- [x] T1", 1))

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != lightBase {
		t.Errorf("candidate bases = %v, want only the closed document's base %s", p.git.bases, lightBase)
	}
}

// TestADefaultReviewWithoutADocumentStillJudgesFromHead: no document
// records a base, so the default stays HEAD exactly as it was (0488).
func TestADefaultReviewWithoutADocumentStillJudgesFromHead(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != review.DefaultBase {
		t.Errorf("candidate bases = %v, want only HEAD %s", p.git.bases, review.DefaultBase)
	}
}

// TestADefaultReviewWithABaselessDocumentStillJudgesFromHead: a document
// that records no Base gives the default nothing to judge from (0488).
func TestADefaultReviewWithABaselessDocumentStillJudgesFromHead(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(`# three-tests-pin

## Requirements (verbatim, from the user)
R1 · "three tests pin the light lane's refusals"

## Steps
- [ ] T1 · three tests pin the light lane's refusals   R1
`)

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != review.DefaultBase {
		t.Errorf("candidate bases = %v, want only HEAD %s", p.git.bases, review.DefaultBase)
	}
}

// TestADefaultReviewJudgesFromAnEmptyTreeDocumentBase: a commit-less
// project records the empty tree as its document base, and judging from
// it is the semantics 0487 sealed -the doc default keeps it (0488).
func TestADefaultReviewJudgesFromAnEmptyTreeDocumentBase(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(
		strings.Replace(lightDocument, lightBase, review.EmptyTree, 1))

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != review.EmptyTree {
		t.Errorf("candidate bases = %v, want only the empty tree %s", p.git.bases, review.EmptyTree)
	}
}

// TestADefaultReviewWithAnUnreadableDocumentRefusesBeforeTheCandidate: a
// document that cannot be read records no base the run may trust, and an
// unknown base is not HEAD: the run refuses by name before any candidate is
// read, with the same words the vision lane gave this failure -never
// judging against a guessed HEAD candidate or a brief nobody chose (0488,
// flipped by correction F3: the fallback this test first pinned could seal
// a verdict against the wrong question in lanes that ask no vision).
func TestADefaultReviewWithAnUnreadableDocumentRefusesBeforeTheCandidate(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.files.failRead = func(path string) error {
		if strings.HasSuffix(path, "0167-three-tests-pin.md") {
			return errors.New("access denied")
		}
		return nil
	}

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	if !strings.Contains(result.Message, "0167-three-tests-pin.md") {
		t.Errorf("message %q does not name the document that could not be read", result.Message)
	}
	if len(p.git.bases) != 0 {
		t.Errorf("candidate bases = %v, want none read before the refusal", p.git.bases)
	}
}

// TestAnExplicitEmptyBaseStillJudgesAgainstNothing: --base "" is the
// human saying "against nothing"; the document default must not override
// the empty spelling (0488).
func TestAnExplicitEmptyBaseStillJudgesAgainstNothing(t *testing.T) {
	p := openFeatureProject()

	result := p.run(review.Options{Base: ""})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != review.EmptyTree {
		t.Errorf("candidate bases = %v, want only the empty tree %s", p.git.bases, review.EmptyTree)
	}
}

// TestADefaultAttachJudgesFromTheOpenFeatureBase: the attach lane
// validates its answer against the same default candidate the exec lane
// freezes, so a declaration naming the committed path validates (0488).
func TestADefaultAttachJudgesFromTheOpenFeatureBase(t *testing.T) {
	p := openFeatureProject()
	p.host.model = "host/original"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","f.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"},{"path":"f.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != lightBase {
		t.Errorf("candidate bases = %v, want only the document base %s", p.git.bases, lightBase)
	}
	if stored := filedVerdict(t, p); stored.Base != lightBase {
		t.Errorf("base = %q, want the document base %q sealed resolved", stored.Base, lightBase)
	}
}

// TestADefaultShowPricesFromTheOpenFeatureBase: --show prices the next
// review against the candidate the default would judge, committed paths
// included (0488).
func TestADefaultShowPricesFromTheOpenFeatureBase(t *testing.T) {
	p := openFeatureProject()

	result := p.run(review.Options{Show: true, Base: review.DefaultBase})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d for a tree with no verdict (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != lightBase {
		t.Errorf("candidate bases = %v, want only the document base %s", p.git.bases, lightBase)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), domainreview.Reliability) {
		t.Errorf("show lines do not price the %s lens:\n%s", domainreview.Reliability, strings.Join(result.Lines, "\n"))
	}
}

// TestAnAttachRefusesWhenTheTaskFolderCannotBeRead: an unreadable task
// folder is not "no document": the attach lane asks no vision question, so
// it used to fall back to HEAD, validate against the HEAD delta and seal a
// verdict that cannot cover the feature. The folder failure refuses the
// attach by name and stores nothing (0488 correction F3).
func TestAnAttachRefusesWhenTheTaskFolderCannotBeRead(t *testing.T) {
	p := newProject()
	p.host.model = "host/original"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.files.failList = func(path string) error {
		if strings.Contains(filepath.ToSlash(path), "odd/tasks") {
			return errors.New("permission denied")
		}
		return nil
	}
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Base: review.DefaultBase})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d: an attach over an unreadable task folder must refuse (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n")
	if !strings.Contains(said, "odd/tasks") {
		t.Errorf("the refusal does not name the unreadable task folder:\n%s", said)
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Error("a verdict was stored against a guessed HEAD base")
	}
	if len(p.git.bases) != 0 {
		t.Errorf("candidate bases = %v, want none read before the refusal", p.git.bases)
	}
}

// TestAShowDoesNotPriceAgainstHeadWhenTheTaskFolderCannotBeRead: --show
// prices the next review from the default candidate; with the task folder
// unreadable that candidate cannot be resolved, so pricing against a guessed
// HEAD delta would quote lenses for a question nobody will judge. The
// candidate is never read and no price is printed (0488 correction F3).
func TestAShowDoesNotPriceAgainstHeadWhenTheTaskFolderCannotBeRead(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.files.failList = func(path string) error {
		if strings.Contains(filepath.ToSlash(path), "odd/tasks") {
			return errors.New("permission denied")
		}
		return nil
	}

	result := p.run(review.Options{Show: true, Base: review.DefaultBase})

	if len(p.git.bases) != 0 {
		t.Errorf("candidate bases = %v, want none read: --show priced against a guessed base", p.git.bases)
	}
	lines := strings.Join(result.Lines, "\n")
	if strings.Contains(lines, "required: ") {
		t.Errorf("--show printed a lens price resolved against a guessed base:\n%s", lines)
	}
}

// TestADefaultFillKeepsTheStoredVerdictsBase: a fill completes the stored
// verdict, so its candidate is the base that verdict sealed -never the
// document default re-derived for this run (0488).
func TestADefaultFillKeepsTheStoredVerdictsBase(t *testing.T) {
	p := fillProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer:   "agente",
		Models:     map[string]string{domainreview.Reliability: "host/original"},
		Lenses:     []string{domainreview.Reliability},
		Passes:     []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: domainreview.Reliability}},
		Inspection: &domainreview.Inspection{Status: domainreview.InspectionCompleted, Paths: []string{"a.go", "b.go"}},
	}, currentTree, repayBaseOne, now)
	if err != nil {
		t.Fatalf("sealing the stored verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)
	p.host.model = "opencode-go/fill-session"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`

	result := p.run(review.Options{Fill: true, Exec: "revisor", Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != repayBaseOne {
		t.Errorf("candidate bases = %v, want only the stored verdict's base %s", p.git.bases, repayBaseOne)
	}
	if stored := filedVerdict(t, p); stored.Base != repayBaseOne {
		t.Errorf("base = %q, want the stored verdict's base %q kept", stored.Base, repayBaseOne)
	}
}
