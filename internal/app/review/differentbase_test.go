package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// repayBaseOne and repayBaseTwo are two resolved commits a stored verdict
// may have judged from and a rerun may name instead (0488 T4): different
// commits, neither the fake's HEAD nor an empty-tree placeholder.
var (
	repayBaseOne = strings.Repeat("1b", 20)
	repayBaseTwo = strings.Repeat("2c", 20)
)

// seededAtBase stores a reliability verdict for the current tree at one
// resolved base: paid by `draws` answers and holding a warning at line 3,
// so a rerun's union is visible against what the new draw adds.
func seededAtBase(t *testing.T, p *project, base string, draws int) {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "revisor",
		Lenses:   []string{"reliability"},
		Draws:    map[string]int{"reliability": draws},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
		Findings: []domainreview.Finding{{
			Path: "a.go", Line: 3, Severity: domainreview.Warning,
			Causal: true, Why: "the old base saw it", Lens: "reliability",
		}},
	}, currentTree, base, now)
	if err != nil {
		t.Fatalf("sealing the verdict this tree already holds: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)
}

// TestADifferentBaseRerunPaysSealsTheNewBaseAndKeepsTheOldRows: a verdict
// sealed at the wrong base blocks today's rerun with "--runs 1 pays
// nothing", and the only exit was deleting the store file by hand. A
// different base is another judging question: the run pays, the old rows
// stay (union, never laundered), the count grows, and the stored verdict
// seals the base the new draw judged from (0488).
func TestADifferentBaseRerunPaysSealsTheNewBaseAndKeepsTheOldRows(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	seededAtBase(t, p, repayBaseOne, 1)
	p.shell.output = warningDraw(5, "the new base saw it")

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: repayBaseTwo})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a different base pays (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Errorf("reviewer calls = %d, want the one draw the invocation asked for", len(p.shell.commands))
	}
	stored := filedVerdict(t, p)
	if stored.Base != repayBaseTwo {
		t.Errorf("base = %q, want the new resolved base %q", stored.Base, repayBaseTwo)
	}
	var lines []int
	for _, finding := range stored.Findings {
		lines = append(lines, finding.Line)
	}
	if !slices.Contains(lines, 3) || !slices.Contains(lines, 5) {
		t.Errorf("findings at lines %v, want the old row (3) unioned with the new draw's (5)", lines)
	}
	if got := stored.DrawsFor("reliability"); got != 2 {
		t.Errorf("draws = %d, want the stored draw plus the one this invocation paid", got)
	}
}

// TestADifferentBaseRerunPaysEveryDrawTheInvocationAsks: at a new base the
// old base's payment counts for nothing toward --runs - asking for three
// pays three answers, not the two a same-base top-up would owe (0488).
func TestADifferentBaseRerunPaysEveryDrawTheInvocationAsks(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	seededAtBase(t, p, repayBaseOne, 1)
	p.shell.output = oneAnswer

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: repayBaseTwo, Runs: 3})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 3 {
		t.Errorf("reviewer calls = %d, want the three draws the invocation asked for", len(p.shell.commands))
	}
	stored := filedVerdict(t, p)
	if stored.Base != repayBaseTwo {
		t.Errorf("base = %q, want %q", stored.Base, repayBaseTwo)
	}
	if got := stored.DrawsFor("reliability"); got != 4 {
		t.Errorf("draws = %d, want the stored one plus the three this invocation paid", got)
	}
}

// TestASameBaseRerunStillRefusesPaysNothing: same resolved base, same
// question - the pays-nothing refusal and its --runs form are unchanged
// (0488).
func TestASameBaseRerunStillRefusesPaysNothing(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	seededAtBase(t, p, repayBaseOne, 1)
	p.shell.output = oneAnswer

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: repayBaseOne, Runs: 1})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("reviewer calls = %v, want none at the same base", p.shell.commands)
	}
	said := strings.Join(append([]string{result.Message}, result.Lines...), "\n")
	for _, want := range []string{"pays nothing", "next: odachi review --base " + repayBaseOne + " --runs 2"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, said)
		}
	}
}

// TestAShortShaSpellingOfTheStoredBaseIsTheSameBase: spellings never
// decide - a short sha naming the stored commit is the same judging
// question, so the rerun still refuses instead of paying again (0488).
func TestAShortShaSpellingOfTheStoredBaseIsTheSameBase(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("odd/tasks/0167-three-tests-pin.md")] = []byte(lightDocument)
	p.git.resolved = map[string]string{"abc1234": repayBaseOne}
	seededAtBase(t, p, repayBaseOne, 1)
	p.shell.output = oneAnswer

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: "abc1234", Runs: 1})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked: a short spelling of the stored base is the same base (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("reviewer calls = %v, want none", p.shell.commands)
	}
}

// TestAPreFixHeadVerdictRerunAtItsRepairedBaseIsTheSameQuestion: a verdict
// sealed before the resolved-base fix stores the literal "HEAD"; its
// repaired base is the parent of the commit that landed its tree.
// Re-running --base at that parent is the same question (refused), and
// --base anywhere else is a new one (pays) (0488).
func TestAPreFixHeadVerdictRerunAtItsRepairedBaseIsTheSameQuestion(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.commitsByTree = map[string]string{currentTree: predecessorCommit}
	p.git.parents = map[string]string{predecessorCommit: predecessorParent}
	seededAtBase(t, p, "HEAD", 1)
	p.shell.output = oneAnswer

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: predecessorParent, Runs: 1})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked: the repaired HEAD base is the same question (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("reviewer calls = %v, want none", p.shell.commands)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "pays nothing") {
		t.Errorf("the refusal does not say it pays nothing:\n%s", strings.Join(result.Lines, "\n"))
	}
}

// TestAPreFixHeadVerdictRerunAtAnotherBasePays: the same pre-fix verdict
// re-run --base at a commit that is not its repaired base is a new
// judging question - it pays and seals the new base, no store file
// deleted by hand (0488).
func TestAPreFixHeadVerdictRerunAtAnotherBasePays(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.git.commitsByTree = map[string]string{currentTree: predecessorCommit}
	p.git.parents = map[string]string{predecessorCommit: predecessorParent}
	seededAtBase(t, p, "HEAD", 1)
	p.shell.output = warningDraw(5, "the new base saw it")

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: repayBaseTwo, Runs: 1})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a base other than the repaired one pays (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Errorf("reviewer calls = %d, want one", len(p.shell.commands))
	}
	if stored := filedVerdict(t, p); stored.Base != repayBaseTwo {
		t.Errorf("base = %q, want the new resolved base %q", stored.Base, repayBaseTwo)
	}
}

// TestEmptyTreePlaceholdersOfEitherFormatAreTheSameBase: the empty tree
// seals in sha1 and sha256 spellings; by tree identity they are one base,
// so a rerun naming the other format's placeholder still refuses (0488).
func TestEmptyTreePlaceholdersOfEitherFormatAreTheSameBase(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	seededAtBase(t, p, review.EmptyTree, 1)
	p.shell.output = oneAnswer

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: emptyTreeSHA256, Runs: 1})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked: both placeholders name the empty tree (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("reviewer calls = %v, want none", p.shell.commands)
	}
}

// TestADifferentBaseAtMaxRunsStillPaysThroughTheExecForm: a lens holding
// MaxRuns draws at the old base refuses every same-base rerun - but a
// different base is a new question, and naming it pays: MaxRuns caps one
// invocation's --runs, not the count accumulated across bases (0488).
func TestADifferentBaseAtMaxRunsStillPaysThroughTheExecForm(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	seededAtBase(t, p, repayBaseOne, review.MaxRuns)
	p.shell.output = oneAnswer

	result := p.run(review.Options{
		Exec: "revisor --model {model}", Base: repayBaseTwo, Lens: "reliability", Runs: 1,
	})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a different base at MaxRuns pays (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Errorf("reviewer calls = %d, want one", len(p.shell.commands))
	}
	stored := filedVerdict(t, p)
	if stored.Base != repayBaseTwo {
		t.Errorf("base = %q, want %q", stored.Base, repayBaseTwo)
	}
	if got := stored.DrawsFor("reliability"); got != review.MaxRuns+1 {
		t.Errorf("draws = %d, want the ceiling plus the one draw the new-base invocation paid", got)
	}
}

// TestAnAttachAtADifferentBaseMergesAndSealsTheAttachedBase: attaching an
// answer judged from another base over a stored verdict is a new judging
// question, not a collision - the answer merges (old rows stand) and the
// stored verdict seals the attached base (0488).
func TestAnAttachAtADifferentBaseMergesAndSealsTheAttachedBase(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	seededAtBase(t, p, repayBaseOne, 1)
	p.files.files[fullPath("segundo.json")] = []byte(
		`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":5,"severity":"WARNING","lens":"reliability","causal":true,"why":"the attach saw it"}],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "segundo.json", Base: repayBaseTwo})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a different-base attach merges (%s)", result.Code, result.Message)
	}
	stored := filedVerdict(t, p)
	if stored.Base != repayBaseTwo {
		t.Errorf("base = %q, want the attached resolved base %q", stored.Base, repayBaseTwo)
	}
	var lines []int
	for _, finding := range stored.Findings {
		lines = append(lines, finding.Line)
	}
	if !slices.Contains(lines, 3) || !slices.Contains(lines, 5) {
		t.Errorf("findings at lines %v, want the stored row unioned with the attached one", lines)
	}
	if got := stored.DrawsFor("reliability"); got != 2 {
		t.Errorf("draws = %d, want the stored draw plus the attached answer", got)
	}
}

// TestAnAttachAtTheStoredBaseStillCollides: at the same base an attached
// answer over an answered lens is still the double payment the store
// refuses, with the --runs form that pays another draw (0488).
func TestAnAttachAtTheStoredBaseStillCollides(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	seededAtBase(t, p, repayBaseOne, 1)
	p.files.files[fullPath("segundo.json")] = []byte(
		`{"reviewer":"outro","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Attach: "segundo.json", Base: repayBaseOne})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for a second verdict at the same base (%s)", result.Code, result.Message)
	}
	said := strings.Join(result.Lines, "\n")
	if !strings.Contains(said, "next: odachi review --base "+repayBaseOne+" --runs 2") {
		t.Errorf("the refusal does not name the paying form at this base:\n%s", said)
	}
}

// TestAFillOnACompleteVerdictAtADifferentBaseNamesThatBase: fill only
// completes missing rows, so a complete verdict still refuses - but at a
// different base the lens re-pay it names must carry that base, or the
// copied command judges the old question again; at MaxRuns draws the
// form is the lens re-pay, never a bare --show (0488).
func TestAFillOnACompleteVerdictAtADifferentBaseNamesThatBase(t *testing.T) {
	p := fillProject()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agente",
		Models:   map[string]string{domainreview.Reliability: "opencode-go/stored-model"},
		Lenses:   []string{domainreview.Reliability},
		Draws:    map[string]int{domainreview.Reliability: review.MaxRuns},
		Passes: []domainreview.Pass{
			{Path: "a.go", Blob: gitBlob, Lens: domainreview.Reliability},
			{Path: "b.go", Blob: gitBlob, Lens: domainreview.Reliability},
		},
		Inspection: &domainreview.Inspection{
			Status: domainreview.InspectionCompleted,
			Paths:  []string{"a.go", "b.go"},
		},
	}, currentTree, repayBaseOne, now)
	if err != nil {
		t.Fatalf("sealing the complete verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)
	p.host.model = "opencode-go/fill-session"

	result := p.run(review.Options{Fill: true, Exec: "revisor", Base: repayBaseTwo})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked: fill on a complete verdict refuses (%s)", result.Code, result.Message)
	}
	said := strings.Join(result.Lines, "\n")
	want := "next: odachi review --base " + repayBaseTwo + " --lens reliability --exec"
	if !strings.Contains(said, want) {
		t.Errorf("the next line does not name the different-base re-pay %q:\n%s", want, said)
	}
	if strings.Contains(said, "next: odachi review --show") {
		t.Errorf("the next line degenerates to --show:\n%s", said)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("fill on a complete verdict ran the reviewer: %v", p.shell.commands)
	}
}

// TestShowAtMaxRunsUnderADifferentBaseNamesTheLensRepay: --show on a
// complete verdict at the draws ceiling names no paying form today; under
// a different base it names the lens re-pay at that base - the command
// TestADifferentBaseAtMaxRunsStillPaysThroughTheExecForm proves pays
// (0488).
func TestShowAtMaxRunsUnderADifferentBaseNamesTheLensRepay(t *testing.T) {
	p := newProject()
	seededAtBase(t, p, repayBaseOne, review.MaxRuns)

	result := p.run(review.Options{Show: true, Base: repayBaseTwo})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	want := `optional: judge this base: odachi review --base ` + repayBaseTwo + ` --lens reliability --exec "<your reviewer command>"`
	if !slices.Contains(result.Lines, want) {
		t.Errorf("lines %v do not carry %q", result.Lines, want)
	}
}
