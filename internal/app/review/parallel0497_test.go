package review_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// fillThreeLensProject is a four-lens candidate whose stored verdict paid
// only for risk: a fill owes the readability, reliability and resilience
// rows, in that call order.
func fillThreeLensProject(t *testing.T) *project {
	t.Helper()
	p := newFourLensProject(t)
	seedStoredVerdict(t, p, domainreview.Verdict{
		Reviewer: "agente",
		Models: map[string]string{
			domainreview.Risk:        "opencode-go/stored-risk",
			domainreview.Reliability: "opencode-go/stored-reliability",
		},
		Lenses: []string{domainreview.Risk, domainreview.Reliability},
		Passes: []domainreview.Pass{{Path: "auth/login.go", Blob: gitBlob, Lens: domainreview.Risk}},
		Inspection: &domainreview.Inspection{
			Status: domainreview.InspectionCompleted,
			Paths:  []string{"auth/login.go"},
		},
	})
	return p
}

// fillSupersetAnswer answers every row of the four-lens candidate, so one
// group's answer alone completes the tree however the calls interleave.
const fillSupersetAnswer = `{"inspection":{"status":"completed","paths":["auth/login.go"]},"findings":[],` +
	`"passes":[{"path":"auth/login.go","lens":"risk"},{"path":"auth/login.go","lens":"readability"},` +
	`{"path":"auth/login.go","lens":"reliability"},{"path":"auth/login.go","lens":"resilience"}]}`

// TestAFillExecRunsTheMissingLensGroupsAtOnce is R1 on the fill lane: a fill
// that owes rows under three lenses (the stored verdict paid only for risk on
// a candidate the evidence asks four lenses of) pays the three missing groups
// at the same time, bounded the same way an exec round is. The gate only opens
// once every call is in flight; a fill that re-asks its groups one at a time
// waits out the bound and the peak in flight says so.
func TestAFillExecRunsTheMissingLensGroupsAtOnce(t *testing.T) {
	p := fillThreeLensProject(t)

	const missingGroups = 3
	gate := newGate(missingGroups, 0, 600*time.Millisecond)
	shell := &roundShell{
		gate: gate,
		answer: func(lens string) (string, int, bool, error) {
			return fillSupersetAnswer, 0, false, nil
		},
	}
	p.host.model = "opencode-go/fill-session"

	result := p.runWithPorts(review.Options{Fill: true, Exec: "revisor"}, shell)
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if peak, unmet := gate.count(); peak != missingGroups || unmet != 0 {
		t.Fatalf("peak in flight = %d and %d calls waited out the bound, want the %d missing lens groups answering at once (calls = %v)",
			peak, unmet, missingGroups, shell.seen())
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the completed verdict was not stored")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, want := range []domainreview.Pass{
		{Path: "auth/login.go", Blob: gitBlob, Lens: domainreview.Risk},
		{Path: "auth/login.go", Blob: gitBlob, Lens: domainreview.Readability},
		{Path: "auth/login.go", Blob: gitBlob, Lens: domainreview.Reliability},
		{Path: "auth/login.go", Blob: gitBlob, Lens: domainreview.Resilience},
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
}

// TestTheStoredVerdictBytesDoNotDependOnWhichLensFinishesFirst: the same four
// answers landing in opposite completion orders store the same file. A round
// that processed its answers as they finished would file the findings in
// finish order, and two runs of one review would never be byte-comparable.
func TestTheStoredVerdictBytesDoNotDependOnWhichLensFinishesFirst(t *testing.T) {
	run := func(t *testing.T, delays map[string]time.Duration) []byte {
		t.Helper()
		p := newFourLensProject(t)
		shell := &roundShell{
			answer: func(lens string) (string, int, bool, error) {
				time.Sleep(delays[lens])
				return `{"findings":[{"path":"auth/login.go","line":1,"severity":"WARNING","lens":"` + lens +
					`","why":"seen by ` + lens + `"}],` +
					`"passes":[{"path":"auth/login.go","lens":"` + lens + `"}],` +
					`"inspection":{"status":"completed","paths":["auth/login.go"]}}`, 0, false, nil
			},
		}
		result := p.runWithPorts(review.Options{
			Exec:       "revisor --model {model}",
			LensModels: fourModels(),
		}, shell)
		if result.Code != review.CodeOK {
			t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
		}
		stored, ok := p.files.files[storePath(currentTree)]
		if !ok {
			t.Fatal("no verdict was stored")
		}
		return stored
	}

	forward := run(t, map[string]time.Duration{
		"risk": 0, "readability": 60 * time.Millisecond,
		"reliability": 120 * time.Millisecond, "resilience": 180 * time.Millisecond,
	})
	reverse := run(t, map[string]time.Duration{
		"risk": 180 * time.Millisecond, "readability": 120 * time.Millisecond,
		"reliability": 60 * time.Millisecond, "resilience": 0,
	})
	if !bytes.Equal(forward, reverse) {
		t.Fatalf("the stored verdict bytes depend on completion order:\n--- risk finishes first ---\n%s\n--- resilience finishes first ---\n%s", forward, reverse)
	}
}

// TestATimedOutLensLeavesTheAnswersTheOthersGaveAndNamesTheBudget: one unit
// that times out at the run's named budget stores the answers the other units
// paid for, counts them truthfully, and says which lens is still missing.
func TestATimedOutLensLeavesTheAnswersTheOthersGaveAndNamesTheBudget(t *testing.T) {
	p := newFourLensProject(t)
	shell := &roundShell{
		answer: func(lens string) (string, int, bool, error) {
			if lens == "risk" {
				return "", 0, true, nil
			}
			return cleanAnswer(lens), 0, false, nil
		},
	}

	result := p.runWithPorts(review.Options{
		Exec:       "revisor --model {model}",
		LensModels: fourModels(),
		Timeout:    7,
	}, shell)

	if result.Code == review.CodeOK {
		t.Fatalf("code = 0, want blocked: one lens timed out (%s)", result.Message)
	}
	for _, want := range []string{"did not finish in 7s", "saved 3 of 4", "missing risk", "partial, not final"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message = %q, want %q named", result.Message, want)
		}
	}
	if want := `next: odachi review --lens risk --timeout 7 --exec "<your reviewer command>"`; !slices.Contains(result.Lines, want) {
		t.Errorf("lines %v do not carry the runnable resume command %q", result.Lines, want)
	}
	riskCalls := 0
	for _, asked := range shell.seen() {
		if asked == "risk" {
			riskCalls++
		}
	}
	if riskCalls != 1 {
		t.Errorf("risk was asked %d time(s), want once at the named budget: calls = %v",
			riskCalls, shell.seen())
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the three answers that landed were not stored")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, lens := range []string{"readability", "reliability", "resilience"} {
		if !slices.Contains(parsed.Lenses, lens) {
			t.Errorf("lenses = %v, want %s: its answer was paid for", parsed.Lenses, lens)
		}
	}
	if slices.Contains(parsed.Lenses, "risk") {
		t.Errorf("lenses = %v, want no lens the timed-out reviewer never answered", parsed.Lenses)
	}
}

// TestAFillStoredBytesDoNotDependOnWhichGroupFinishesFirst is the fill twin
// of the exec determinism test: the same three answers landing in opposite
// completion orders merge in call order and store the same file.
func TestAFillStoredBytesDoNotDependOnWhichGroupFinishesFirst(t *testing.T) {
	run := func(t *testing.T, delays map[string]time.Duration) []byte {
		t.Helper()
		p := fillThreeLensProject(t)
		shell := &roundShell{
			answer: func(lens string) (string, int, bool, error) {
				time.Sleep(delays[lens])
				// Each group's answer is its own: the finding names the lens
				// that was asked and says so in its sentence, so merging in
				// finish order would file the findings in a different order
				// and store different bytes. An identical superset answer
				// from every group would dedupe to one order-insensitive
				// merge and could not catch that (031901cf).
				return `{"findings":[{"path":"auth/login.go","line":1,"severity":"WARNING","lens":"` + lens +
					`","why":"seen by ` + lens + `"}],` +
					`"passes":[{"path":"auth/login.go","lens":"` + lens + `"}],` +
					`"inspection":{"status":"completed","paths":["auth/login.go"]}}`, 0, false, nil
			},
		}
		p.host.model = "opencode-go/fill-session"
		result := p.runWithPorts(review.Options{Fill: true, Exec: "revisor"}, shell)
		if result.Code != review.CodeOK {
			t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
		}
		stored, ok := p.files.files[storePath(currentTree)]
		if !ok {
			t.Fatal("the completed verdict was not stored")
		}
		return stored
	}

	forward := run(t, map[string]time.Duration{
		"readability": 0, "reliability": 60 * time.Millisecond, "resilience": 120 * time.Millisecond,
	})
	reverse := run(t, map[string]time.Duration{
		"readability": 120 * time.Millisecond, "reliability": 60 * time.Millisecond, "resilience": 0,
	})
	if !bytes.Equal(forward, reverse) {
		t.Fatalf("the filled verdict bytes depend on completion order:\n--- readability finishes first ---\n%s\n--- resilience finishes first ---\n%s", forward, reverse)
	}
}

// TestAFillWhoseFirstGroupFailsKeepsTheKeptAnswerAndPaysTheRest: processing
// stays in call order, so the first group's failure refuses with nothing
// merged and the kept answer named as staying — while the later groups, paid
// at the same time, are not merged over a refusal. The stored verdict keeps
// its seed bytes.
func TestAFillWhoseFirstGroupFailsKeepsTheKeptAnswerAndPaysTheRest(t *testing.T) {
	p := fillThreeLensProject(t)
	seed := p.files.files[storePath(currentTree)]

	shell := &roundShell{
		answer: func(lens string) (string, int, bool, error) {
			if lens == "readability" {
				return "boom: the model did not answer", 1, false, nil
			}
			return fillSupersetAnswer, 0, false, nil
		},
	}
	p.host.model = "opencode-go/fill-session"

	result := p.runWithPorts(review.Options{Fill: true, Exec: "revisor"}, shell)
	if result.Code == review.CodeOK {
		t.Fatalf("code = 0, want blocked: the first fill group failed (%s)", result.Message)
	}
	if !strings.Contains(result.Message, "did not give a fill answer: the reviewer exited with code 1") {
		t.Errorf("message = %q, want the exited-with-code-1 fill refusal", result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	for _, want := range []string{"the kept answer stays in", "no fill answer was merged"} {
		if !strings.Contains(lines, want) {
			t.Errorf("lines = %q, want %q named", lines, want)
		}
	}
	if asked := shell.seen(); len(asked) != 3 {
		t.Errorf("calls = %v, want all three groups paid at once even though the first failed", asked)
	}
	if got := p.files.files[storePath(currentTree)]; !bytes.Equal(got, seed) {
		t.Errorf("the stored verdict was rewritten by a refused fill:\n%s", got)
	}
}
