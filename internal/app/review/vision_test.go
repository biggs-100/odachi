package review_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
)

// lightBase is the commit a light feature started from: the document records it,
// and the review is asked about that same base.
const lightBase = "4c731875f8d24af429d3d0fc7991d42b234a995d"

// lightDocument is what `odachi start --light` writes: one requirement quoted and
// one step with the same words.
const lightDocument = `# three-tests-pin
Base: ` + lightBase + `
Light: yes

## Requirements (verbatim, from the user)
R1 · "three tests pin the light lane's refusals"

## Steps
- [ ] T1 · three tests pin the light lane's refusals   R1

## History
L1 · "three tests pin the light lane's refusals"
`

// TestALightFeatureIsJudgedAgainstItsOwnLine: a light feature writes no brief, so
// brief.md still carries the previous feature's vision. The review reads the
// document the gate would take and carries the requirement it quotes, naming the
// file it came from.
func TestALightFeatureIsJudgedAgainstItsOwnLine(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "three tests pin the light lane's refusals") {
		t.Errorf("the prompt does not carry the feature's own line:\n%s", result.Prompt)
	}
	if !strings.Contains(result.Prompt, "odd/tasks/0167-three-tests-pin.md") {
		t.Errorf("the prompt does not name the document the vision came from:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt carries the previous feature's brief:\n%s", result.Prompt)
	}
}

// TestAClosedLightFeatureIsStillJudgedAgainstItsLine: a feature whose steps are
// all checked still records the base it started from, and the review of that tree
// must read its line instead of the previous brief. Nothing in the lookup may ask
// how much of the work is done: closing a feature is what the gate judges, not
// what the reviewer is told.
func TestAClosedLightFeatureIsStillJudgedAgainstItsLine(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(
		strings.Replace(lightDocument, "- [ ] T1", "- [x] T1", 1))

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "three tests pin the light lane's refusals") {
		t.Errorf("the prompt does not carry the closed feature's own line:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt carries the previous feature's brief:\n%s", result.Prompt)
	}
}

// TestADocumentLessChangeIsJudgedAgainstItsTrailer: the change wrote no document,
// and brief.md still carries the previous feature's vision. The review reads the
// trailer from the commits of the range it judges, and says the diff is the record.
func TestADocumentLessChangeIsJudgedAgainstItsTrailer(t *testing.T) {
	p := newProject()
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "bring back the wait state on the pay button") {
		t.Errorf("the prompt does not carry the change's own line:\n%s", result.Prompt)
	}
	if !strings.Contains(result.Prompt, "the diff is the record") {
		t.Errorf("the prompt does not say the diff is the record:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt carries the previous feature's brief:\n%s", result.Prompt)
	}
}

// A trailer that is empty or names two different changes is refused by name: a
// review judged against a line the reader had to choose is a guess.
func TestAnAmbiguousTrailerIsRefusedByTheReview(t *testing.T) {
	p := newProject()
	p.git.messages = []string{
		"first\n\nOdachi-Change: one line\n",
		"second\n\nOdachi-Change: another line\n",
	}

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	for _, want := range []string{"one line", "another line"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("the refusal does not name %q: %s", want, result.Message)
		}
	}
	if p.git.candidateCalls != 0 {
		t.Errorf("the candidate was read %d times before the ambiguous trailer was refused", p.git.candidateCalls)
	}
}

// TestATrailerMovesReviewToItsMergeBaseBeforeTheCandidate: the fork point is
// resolved first, and the one snapshot uses it for both the diff and prompt base.
func TestATrailerMovesReviewToItsMergeBaseBeforeTheCandidate(t *testing.T) {
	p := newProject()
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}
	p.git.mergeBase = otherTree

	result := p.run(review.Options{Base: "origin/main", ChangeBase: "origin/main"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != otherTree {
		t.Errorf("candidate bases = %v, want only the merge-base %s", p.git.bases, otherTree)
	}
	if !strings.Contains(result.Prompt, "base "+otherTree) {
		t.Errorf("the prompt does not name the resolved base:\n%s", result.Prompt)
	}
}

// TestATrailerOnTheDefaultBranchIsRefusedBeforeTheCandidate: review shares
// check's branch boundary and refuses before Git can produce a misleading diff.
func TestATrailerOnTheDefaultBranchIsRefusedBeforeTheCandidate(t *testing.T) {
	p := newProject()
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}
	p.git.onDefault = true
	p.git.defaultBranch = "main"

	result := p.run(review.Options{Base: "origin/main", ChangeBase: "origin/main"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	if !strings.Contains(result.Message, "branch") || !strings.Contains(result.Message, "main") {
		t.Errorf("the refusal does not name the default branch: %q", result.Message)
	}
	if p.git.candidateCalls != 0 {
		t.Errorf("the candidate was read %d times before the branch refusal", p.git.candidateCalls)
	}
}

// A trailer never stands in for a document that is still open: `check` judges the
// document in that case, so the review must read the same vision or the two verbs
// answer different questions about one tree.
func TestATrailerDoesNotOverrideAnOpenDocument(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "three tests pin the light lane's refusals") {
		t.Errorf("the prompt does not carry the open document's line:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "bring back the wait state") {
		t.Errorf("the trailer overrode an open document:\n%s", result.Prompt)
	}
}

// A normal feature that is still open keeps its brief, whatever a commit in its
// range says: a trailer is the vision only when there is no open document.
func TestATrailerDoesNotOverrideAnOpenNormalFeature(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "a change that fits one line is written as one line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt does not carry brief.md:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "bring back the wait state") {
		t.Errorf("the trailer overrode an open feature's brief:\n%s", result.Prompt)
	}
}

// otherBase is the commit a document records when the review is asked about a
// different one: the gate never compares the two, and the review must not either.
const otherBase = "9b1e6c2a7f4d8e0b3c5a7d9e1f2b4c6d8e0f1a3b"

// TestATrailerDoesNotOverrideAnOpenDocumentAtAnotherBase: the candidate's base is
// not the base the document records, and `check` still judges the open document.
// The review asks the same question -the newest document, whatever its base- or a
// trailer stands in for the vision the gate uses (0182).
func TestATrailerDoesNotOverrideAnOpenDocumentAtAnotherBase(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase + `

## Requirements (verbatim, from the user)
R1 · "a change that fits one line is written as one line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt does not carry brief.md:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "bring back the wait state") {
		t.Errorf("the trailer overrode an open document at another base:\n%s", result.Prompt)
	}
}

// TestAClosedDocumentAtAnotherBaseStillLetsTheTrailerBeTheVision: the gate opens
// the trailer lane when the newest document is closed, and the document's base is
// not the question. A review that refused the trailer for every document present
// would be the same defect pointing the other way.
func TestAClosedDocumentAtAnotherBaseStillLetsTheTrailerBeTheVision(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase + `

## Requirements (verbatim, from the user)
R1 · "a change that fits one line is written as one line"

## Steps
- [x] T1 · the lane   R1
`)
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "bring back the wait state") {
		t.Errorf("the closed document at another base blocked the trailer:\n%s", result.Prompt)
	}
}

// TestADerivedDocBaseDoesNotReopenTheTrailerLane: with no origin the CLI
// closes the trailer lane (ChangeBase empty), and a plain review derives its
// base from the newest -closed- document. That derived base is nobody's
// typed word, so it must not be promoted into a change range: the candidate
// stays at the document base and the document's own line is the vision,
// exactly as check judges it. An explicit --base keeps the trailer lane
// (TestAClosedDocumentAtAnotherBaseStillLetsTheTrailerBeTheVision).
func TestADerivedDocBaseDoesNotReopenTheTrailerLane(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(
		strings.Replace(lightDocument, "- [ ] T1", "- [x] T1", 1))
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}
	p.git.mergeBase = otherBase

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a derived document base must not refuse as a trailer (%s)", result.Code, result.Message)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != lightBase {
		t.Errorf("candidate bases = %v, want only the document base %s: the trailer moved the candidate", p.git.bases, lightBase)
	}
	if !strings.Contains(result.Prompt, "three tests pin the light lane's refusals") {
		t.Errorf("the prompt does not carry the closed document's own line:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "bring back the wait state") {
		t.Errorf("a trailer the human never named took the vision:\n%s", result.Prompt)
	}
}

// unknownBase is a commit no document records: the run names it, so no document
// can be the one the gate would take for that feature base.
const unknownBase = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"

// twoFeatureBrief is one brief keeping a block per feature: 0166 started at
// otherBase and 0167 at lightBase, so the block a review carries says which
// document the run chose.
const twoFeatureBrief = `# turnos

## 0166 · a-line-that-can-close

## What must exist
- the previous feature's line

## 0167 · the-newer-feature

## What must exist
- the newer feature's line
`

// TestAnExplicitBaseSelectsItsOwnFeatureDocument: two features exist, and the run
// names the older one's base. The newest document belongs to the newer feature, so
// reviewing the older candidate against it judges those bytes against a requirement
// nobody wrote for them. The document whose Base is the one named supplies the
// brief block instead.
func TestAnExplicitBaseSelectsItsOwnFeatureDocument(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("brief.md")] = []byte(twoFeatureBrief)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase + `

## Requirements (verbatim, from the user)
R1 · "the previous feature's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Base: otherBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the previous feature's line") {
		t.Errorf("the prompt does not carry the older feature's block:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("the prompt carries the newer feature's block:\n%s", result.Prompt)
	}
}

// TestAnExplicitBaseNoDocumentRecordsFallsBackToTheNewest: a base that matches no
// document is not evidence that the newest one is wrong; it is a run whose feature
// wrote no document at that commit, and the newest document is the question the
// gate asks.
func TestAnExplicitBaseNoDocumentRecordsFallsBackToTheNewest(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("brief.md")] = []byte(twoFeatureBrief)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase + `

## Requirements (verbatim, from the user)
R1 · "the previous feature's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Base: unknownBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("the prompt does not carry the newest feature's block:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the previous feature's line") {
		t.Errorf("an unknown base selected an older feature's block:\n%s", result.Prompt)
	}
}

// TestTheDefaultBaseStillAsksTheNewestDocument: the default base is the newest
// document's recorded base (0488), so it must keep the newest-document rule. Two
// documents exist and neither records HEAD; the newer one is still the vision -
// and now also the base the candidate is judged from.
func TestTheDefaultBaseStillAsksTheNewestDocument(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("brief.md")] = []byte(twoFeatureBrief)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase + `

## Requirements (verbatim, from the user)
R1 · "the previous feature's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("the default base stopped asking the newest document:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the previous feature's line") {
		t.Errorf("the default base selected an older feature's block:\n%s", result.Prompt)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != lightBase {
		t.Errorf("candidate bases = %v, want only the newest document's base %s", p.git.bases, lightBase)
	}
}

// TestAnAbbreviatedDocumentBaseStillMatchesTheFullHash: `odachi start` records the
// short hash git printed, and a human may name the full one. A unique abbreviation
// is the same commit, not a guess; no other document may share it.
func TestAnAbbreviatedDocumentBaseStillMatchesTheFullHash(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("brief.md")] = []byte(twoFeatureBrief)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase[:7] + `

## Requirements (verbatim, from the user)
R1 · "the previous feature's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Base: otherBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the previous feature's line") {
		t.Errorf("the abbreviated base did not select its document:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("the prompt carries the newer feature's block:\n%s", result.Prompt)
	}
}

// TestAnAmbiguousBasePrefixFallsBackToTheNewest: two documents record commits
// that share the prefix the run names, so the prefix points at both. A guess
// between them would judge the candidate against a feature nobody chose, and the
// newest document is the answer the gate already had.
func TestAnAmbiguousBasePrefixFallsBackToTheNewest(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("brief.md")] = []byte(twoFeatureBrief)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: abc1234aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa

## Requirements (verbatim, from the user)
R1 · "the previous feature's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: abc1234bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Base: "abc1234"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("an ambiguous prefix did not fall back to the newest document:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the previous feature's line") {
		t.Errorf("an ambiguous prefix selected a feature by guess:\n%s", result.Prompt)
	}
}

// TestAShortBasePrefixFallsBackToTheNewest: six characters are not the
// abbreviation git prints, so the run keeps the newest document.
func TestAShortBasePrefixFallsBackToTheNewest(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("brief.md")] = []byte(twoFeatureBrief)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase + `

## Requirements (verbatim, from the user)
R1 · "the previous feature's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Base: otherBase[:6]})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("a short prefix did not fall back to the newest document:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the previous feature's line") {
		t.Errorf("a short prefix selected an older feature's block:\n%s", result.Prompt)
	}
}

// TestACorrectionAsksTheDocumentItsPredecessorJudged: a correction belongs to the
// feature its verdict judged, and the newest document may be a later feature. The
// vision comes from the predecessor's base, not from the newest document the gate
// would take for a new run.
func TestACorrectionAsksTheDocumentItsPredecessorJudged(t *testing.T) {
	p := newProject()
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, otherBase, []string{"risk"}))
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "a change that fits one line is written as one line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.git.messages = []string{"the wait state\n\nOdachi-Change: bring back the wait state on the pay button\n"}

	result := p.run(review.Options{Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "bring back the wait state") {
		t.Errorf("a newer open document took the vision from the corrected change:\n%s", result.Prompt)
	}
}

// TestALightFeatureIsJudgedAgainstItsOwnLineOnTheDefaultBase: `odachi review`
// with no --base judges from the document's recorded base (0488), and the
// newest document is the question the gate asks, so a light feature's line
// is the vision (0182) and its base is the candidate's base.
func TestALightFeatureIsJudgedAgainstItsOwnLineOnTheDefaultBase(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)

	result := p.run(review.Options{Base: review.DefaultBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "three tests pin the light lane's refusals") {
		t.Errorf("the prompt does not carry the light feature's line on the default base:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt carries the previous feature's brief:\n%s", result.Prompt)
	}
	if len(p.git.bases) != 1 || p.git.bases[0] != lightBase {
		t.Errorf("candidate bases = %v, want only the document's base %s", p.git.bases, lightBase)
	}
}

// TestANormalFeatureStillCarriesItsBrief: a feature with a brief is judged exactly
// as before, whatever its task document says.
func TestANormalFeatureStillCarriesItsBrief(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "a change that fits one line is written as one line"

## Steps
- [ ] T1 · the lane   R1
`)

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt does not carry brief.md:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "a change that fits one line is written as one line") {
		t.Errorf("the prompt carries the task document instead of the brief:\n%s", result.Prompt)
	}
}

// TestAMultiBlockBriefCarriesOnlyTheCurrentFeatureBlock: a brief that accumulated
// one block per feature grows without bound, and handing the reviewer every
// feature's words is the cost this cut removes. The prompt carries the block of
// the feature being reviewed, and nothing older.
func TestAMultiBlockBriefCarriesOnlyTheCurrentFeatureBlock(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("brief.md")] = []byte(`# turnos

## 0166 · a-line-that-can-close

## What must exist
- the previous feature's line

## Done when
- the previous feature closes

## 0167 · three-tests-pin

## What must exist
- reservar turnos for the pinned lane

## Done when
- the pinned lane is reviewed
`)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the previous feature's line"

## Steps
- [x] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(`# three-tests-pin
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "three tests pin the light lane's refusals"

## Steps
- [ ] T1 · three tests pin the light lane's refusals   R1
`)

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "reservar turnos for the pinned lane") {
		t.Errorf("the prompt does not carry the current feature's block:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the previous feature's line") {
		t.Errorf("the prompt carries a previous feature's block:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the previous feature closes") {
		t.Errorf("the prompt carries a previous feature's Done-when block:\n%s", result.Prompt)
	}
}

// TestACorrectionCarriesThePredecessorFeatureBriefBlock: a correction belongs to
// the feature its verdict judged, and the brief block comes from that feature's
// base, not from the newest open one.
func TestACorrectionCarriesThePredecessorFeatureBriefBlock(t *testing.T) {
	p := newProject()
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, otherBase, []string{"risk"}))
	p.files.files[fullPath("brief.md")] = []byte(`# turnos

## 0166 · a-line-that-can-close

## What must exist
- the predecessor's line

## 0167 · the-newer-feature

## What must exist
- the newer feature's line
`)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase + `

## Requirements (verbatim, from the user)
R1 · "the predecessor's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the predecessor's line") {
		t.Errorf("the prompt does not carry the predecessor's block:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("the prompt carries a newer feature's block:\n%s", result.Prompt)
	}
}

// TestACorrectionSelectsItsDocumentByAbbreviation: the predecessor named the
// full hash while its document recorded the short one git printed. The
// correction asks the same document by the same prefix rule the explicit base
// uses, instead of comparing the two spellings byte for byte.
func TestACorrectionSelectsItsDocumentByAbbreviation(t *testing.T) {
	p := newProject()
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, otherBase, []string{"risk"}))
	p.files.files[fullPath("brief.md")] = []byte(`# turnos

## 0166 · a-line-that-can-close

## What must exist
- the predecessor's line

## 0167 · the-newer-feature

## What must exist
- the newer feature's line
`)
	p.files.files[fullPath("odd/tasks/0166-a-line-that-can-close.md")] = []byte(`# a-line-that-can-close
Base: ` + otherBase[:7] + `

## Requirements (verbatim, from the user)
R1 · "the predecessor's line"

## Steps
- [ ] T1 · the lane   R1
`)
	p.files.files[fullPath("odd/tasks/0167-the-newer-feature.md")] = []byte(`# the-newer-feature
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "the newer feature's line"

## Steps
- [ ] T1 · the newer lane   R1
`)

	result := p.run(review.Options{Since: correctedTree})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "the predecessor's line") {
		t.Errorf("the abbreviated correction base did not select its document:\n%s", result.Prompt)
	}
	if strings.Contains(result.Prompt, "the newer feature's line") {
		t.Errorf("the correction fell back to the whole brief:\n%s", result.Prompt)
	}
}

// TestANormalFeatureWithNoNumberedBlockFallsBackToTheWholeBrief: a brief written
// before the numbered blocks still judges a normal feature, so a missing block is
// not a missing vision.
func TestANormalFeatureWithNoNumberedBlockFallsBackToTheWholeBrief(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(`# three-tests-pin
Base: ` + lightBase + `

## Requirements (verbatim, from the user)
R1 · "three tests pin the light lane's refusals"

## Steps
- [ ] T1 · three tests pin the light lane's refusals   R1
`)

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Prompt, "reservar turnos") {
		t.Errorf("the prompt does not carry the whole brief:\n%s", result.Prompt)
	}
	if !strings.Contains(result.Prompt, "Listo cuando") {
		t.Errorf("the prompt carries only part of a brief with no numbered block:\n%s", result.Prompt)
	}
}

// TestATaskDocumentThatCannotBeReadIsNamed: a failed read is not an absence. The
// review says which document it could not read instead of falling back to a brief
// it did not judge this feature against.
func TestATaskDocumentThatCannotBeReadIsNamed(t *testing.T) {
	p := newProject()
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.files.failRead = func(path string) error {
		if strings.HasSuffix(path, "0167-three-tests-pin.md") {
			return errors.New("access denied")
		}
		return nil
	}

	result := p.run(review.Options{Base: lightBase})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want %d (%s)", result.Code, review.CodeBlocked, result.Message)
	}
	if !strings.Contains(result.Message, "0167-three-tests-pin.md") {
		t.Errorf("message %q does not name the document that could not be read", result.Message)
	}
}
