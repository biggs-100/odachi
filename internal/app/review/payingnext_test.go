package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestCompleteVerdictRerunNextNamesTheRunsThatPaysAnotherDraw: re-running
// over a complete verdict refuses, and the next line is the command that
// pays one more draw — the count the file holds plus one — not a bare
// --show that only reads what is already paid for.
func TestCompleteVerdictRerunNextNamesTheRunsThatPaysAnotherDraw(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[storePath(currentTree)] = domainreview.Render(drawsVerdict(t, 1))

	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 1})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked (%s)", result.Code, result.Message)
	}
	want := `next: odachi review --runs 2 --exec "<your reviewer command>"`
	if !slices.Contains(result.Lines, want) {
		t.Errorf("lines %v do not carry %q", result.Lines, want)
	}
	for _, line := range result.Lines {
		if strings.Contains(line, "next: odachi review --show") {
			t.Errorf("line %q still sends the human to --show instead of the paying command", line)
		}
	}
}

// TestASecondVerdictNextNamesTheCommandThatPaysAgain: a second verdict over
// an answered lens is refused, and its next line names the draw that pays
// again — one more than the file holds — instead of bare --show.
func TestASecondVerdictNextNamesTheCommandThatPaysAgain(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("primero.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)
	p.files.files[fullPath("segundo.json")] = []byte(`{"reviewer":"otro","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	if first := p.run(review.Options{Attach: "primero.json"}); first.Code != review.CodeOK {
		t.Fatalf("the first attach failed: %s", first.Message)
	}
	second := p.run(review.Options{Attach: "segundo.json"})

	if second.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for a second verdict (%s)", second.Code, second.Message)
	}
	want := `next: odachi review --runs 2 --exec "<your reviewer command>"`
	if !slices.Contains(second.Lines, want) {
		t.Errorf("lines %v do not carry %q", second.Lines, want)
	}
}

// TestAlreadyStoredWithAMissingLensNextNamesThatLens: when the stored
// verdict does not cover a lens this tree requires, the refusal's next line
// names the command that pays that lens — the first missing one — instead
// of bare --show.
func TestAlreadyStoredWithAMissingLensNextNamesThatLens(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"auth/session.go"}
	p.git.diff = "diff --git a/auth/session.go b/auth/session.go\n--- a/auth/session.go\n+++ b/auth/session.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.files.files[fullPath("segundo.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	seeded, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"reliability"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(seeded)

	got := p.run(review.Options{Attach: "segundo.json"})

	if got.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for a verdict over an answered lens (%s)", got.Code, got.Message)
	}
	want := `next: odachi review --lens risk,readability,resilience --exec "<your reviewer command>"`
	if !slices.Contains(got.Lines, want) {
		t.Errorf("lines %v do not carry %q", got.Lines, want)
	}
}

// TestShowOnACompleteVerdictNamesTheRepayCommand: --show on a tree whose
// verdict is complete offers the exact command that pays another draw, but as
// an optional line, never as the required next command: the verdict already
// answers the tree (0547).
func TestShowOnACompleteVerdictNamesTheRepayCommand(t *testing.T) {
	p := newProject()
	p.files.files[storePath(currentTree)] = domainreview.Render(drawsVerdict(t, 1))

	result := p.run(review.Options{Show: true})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	want := `optional: one more draw: odachi review --runs 2 --exec "<your reviewer command>"`
	if !slices.Contains(result.Lines, want) {
		t.Errorf("lines %v do not carry the optional re-pay command %q", result.Lines, want)
	}
	for _, line := range result.Lines {
		if strings.HasPrefix(line, "next: odachi review --runs") {
			t.Errorf("a complete verdict still presents another draw as next: %q", line)
		}
	}
}

// TestCompleteVerdictRerunNextCarriesTheInvokedBaseAndTimeout: the draw a
// complete-verdict rerun names is computed from what the file holds, but the
// rest of the command is the run the human actually invoked -a non-default
// --base and the --timeout they named travel with it, or the copied command
// judges another diff (or waits the default) and pays again (0486 correction).
func TestCompleteVerdictRerunNextCarriesTheInvokedBaseAndTimeout(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[storePath(currentTree)] = domainreview.Render(drawsVerdict(t, 1))

	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 1, Base: "abc1234", Timeout: 42})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked (%s)", result.Code, result.Message)
	}
	want := `next: odachi review --base abc1234 --runs 2 --timeout 42 --exec "<your reviewer command>"`
	if !slices.Contains(result.Lines, want) {
		t.Errorf("lines %v do not carry %q", result.Lines, want)
	}
}

// TestAlreadyStoredNextCarriesBaseAndTimeoutInTheLensBranch: when the owed
// answer is a missing lens, the next line still carries this run's flags -the
// non-default --base and the --timeout it named- or the copied command judges
// another diff and pays for the same wait again. (--runs belongs to the lens
// branch too when a run asked for more than one draw; no public lane reaches
// that composition, so payingnext_internal_test.go pins it.)
func TestAlreadyStoredNextCarriesBaseRunsAndTimeoutInTheLensBranch(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"auth/session.go"}
	p.git.diff = "diff --git a/auth/session.go b/auth/session.go\n--- a/auth/session.go\n+++ b/auth/session.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.files.files[fullPath("segundo.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	seeded, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"reliability"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(seeded)

	got := p.run(review.Options{Attach: "segundo.json", Base: "abc1234", Timeout: 42})

	if got.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked for a verdict over an answered lens (%s)", got.Code, got.Message)
	}
	want := `next: odachi review --base abc1234 --lens risk,readability,resilience --timeout 42 --exec "<your reviewer command>"`
	if !slices.Contains(got.Lines, want) {
		t.Errorf("lines %v do not carry %q", got.Lines, want)
	}
}

// TestShowOnACompleteVerdictCarriesTheInvokedBaseAndTimeout: --show is where
// the human decides whether to pay again, so its repay line carries the flags
// this invocation named -and seals no base when the run named only the
// default, because a base nobody named is a diff nobody asked to judge.
func TestShowOnACompleteVerdictCarriesTheInvokedBaseAndTimeout(t *testing.T) {
	p := newProject()
	p.files.files[storePath(currentTree)] = domainreview.Render(drawsVerdict(t, 1))

	result := p.run(review.Options{Show: true, Base: "abc1234", Timeout: 42})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	want := `optional: one more draw: odachi review --base abc1234 --runs 2 --timeout 42 --exec "<your reviewer command>"`
	if !slices.Contains(result.Lines, want) {
		t.Errorf("lines %v do not carry %q", result.Lines, want)
	}

	defaulted := p.run(review.Options{Show: true, Base: "HEAD"})
	plain := `optional: one more draw: odachi review --runs 2 --exec "<your reviewer command>"`
	if !slices.Contains(defaulted.Lines, plain) {
		t.Errorf("lines %v do not carry the unadorned %q for a default base", defaulted.Lines, plain)
	}
}

// TestShowWithMissingLensesCarriesTheInvokedFlags: the parenthesized command
// the missing-lenses line names carries this run's base and timeout too.
func TestShowWithMissingLensesCarriesTheInvokedFlags(t *testing.T) {
	p := newLensProject()
	p.files.files[storePath(currentTree)] = []byte(storedVerdict(t, "claude", nil))

	result := p.run(review.Options{Show: true, Base: "abc1234", Timeout: 42})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	want := `(odachi review --base abc1234 --lens reliability --timeout 42 --exec "<your reviewer command>")`
	if !strings.Contains(strings.Join(result.Lines, "\n"), want) {
		t.Errorf("lines %v do not name %q", result.Lines, want)
	}
}

// TestShowWithMissingLensesNamesTheExecForm: the missing-lenses line --show
// prints already names the lens to pay; it carries the exec form too, or
// the command it hands over stores no verdict.
func TestShowWithMissingLensesNamesTheExecForm(t *testing.T) {
	p := newLensProject()
	p.files.files[storePath(currentTree)] = []byte(storedVerdict(t, "claude", nil))

	result := p.run(review.Options{Show: true})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	want := `(odachi review --lens reliability --exec "<your reviewer command>")`
	if !strings.Contains(strings.Join(result.Lines, "\n"), want) {
		t.Errorf("lines %v do not name %q", result.Lines, want)
	}
}
