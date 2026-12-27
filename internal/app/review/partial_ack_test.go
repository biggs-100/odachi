package review_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

func TestPartialVerdictHasNoAckAndNamesEveryMissingLens(t *testing.T) {
	p := newProject()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agent",
		Lenses:   nil,
		Ack:      &domainreview.Acknowledgement{Token: "deadbeef"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)

	shown := p.run(review.Options{Show: true, Lens: "risk"})
	if shown.Code != review.CodeOK {
		t.Fatalf("show code = %d (%s)", shown.Code, shown.Message)
	}
	lines := strings.Join(shown.Lines, "\n")
	if strings.Contains(lines, "ack: pending") {
		t.Errorf("a partial verdict still offers an ack:\n%s", lines)
	}
	if shown.Ack != "" {
		t.Errorf("a partial verdict exposed token %q", shown.Ack)
	}
	if !strings.Contains(lines, "--lens risk,reliability") {
		t.Errorf("the next command does not name both missing lenses:\n%s", lines)
	}

	acked := p.run(review.Options{Ack: "deadbeef"})
	if acked.Code == review.CodeOK {
		t.Fatalf("a partial verdict was acknowledged: %s", acked.Message)
	}
	for _, want := range []string{"partial", "reliability"} {
		if !strings.Contains(acked.Message, want) {
			t.Errorf("ack refusal = %q, want %q", acked.Message, want)
		}
	}
}

func TestPartialAckFailsClosedWhenTheWorktreeCannotBeRead(t *testing.T) {
	p := newProject()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agent",
		Lenses:   nil,
		Ack:      &domainreview.Acknowledgement{Token: "deadbeef"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)
	p.git.candidateErr = errors.New("candidate unavailable")

	acked := p.run(review.Options{Ack: "deadbeef"})
	if acked.Code == review.CodeOK {
		t.Fatalf("ack succeeded without reading the worktree: %s", acked.Message)
	}
	if !strings.Contains(acked.Message, "could not read") {
		t.Errorf("refusal = %q, want the worktree read failure", acked.Message)
	}
	stored, _ := domainreview.Parse(p.files.files[storePath(currentTree)])
	if stored.Ack == nil || stored.Ack.At != "" {
		t.Errorf("ack mutated the stored partial verdict: %+v", stored.Ack)
	}
}

func TestAStoredPartialApprovalCarriesNoAckToken(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.perLens = map[string]fakeAnswer{
		"risk":        {output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}]}`},
		"reliability": {output: "boom", exitCode: 1},
	}

	p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Because: "partial review"})

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("stored verdict: %v", err)
	}
	if stored.AckToken() != "" {
		t.Errorf("a partial stored approval carries ack token %q", stored.AckToken())
	}
}

// TestAStoredPartialApprovalWithoutAckTokenRefusesAckAsPartial: the partial
// record clears its acknowledgement, so acking it reaches the final branch
// unless the guard reads the missing lenses too. It must say the verdict is
// partial and name the missing lens, never that it is already final.
func TestAStoredPartialApprovalWithoutAckTokenRefusesAckAsPartial(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.perLens = map[string]fakeAnswer{
		"risk":        {output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}]}`},
		"reliability": {output: "boom", exitCode: 1},
	}

	p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Because: "partial review"})

	acked := p.run(review.Options{Ack: "deadbeef"})
	if acked.Code != review.CodeBlocked {
		t.Fatalf("ack of a partial verdict = %d, want blocked (%s)", acked.Code, acked.Message)
	}
	for _, want := range []string{"partial", "missing lenses: reliability", "odachi review --lens reliability"} {
		if !strings.Contains(acked.Message, want) {
			t.Errorf("message = %q, want %q", acked.Message, want)
		}
	}
	if strings.Contains(acked.Message, "already final") {
		t.Errorf("message = %q, want the partial refusal, not the final-approval one", acked.Message)
	}
}
