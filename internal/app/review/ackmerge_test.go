package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// citedBlockedVerdict is a changes_requested verdict for this tree: one causal
// blocker that quoted its line, so a single witness lifts it. It is stored as
// the tree's verdict, the way an earlier run would have left it.
func citedBlockedVerdict(t *testing.T) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Risk},
		Findings: []domainreview.Finding{{
			Path:     "internal/auth/session.go",
			Line:     12,
			Severity: domainreview.Blocker,
			Causal:   true,
			Why:      "la sesión se acepta sin verificar la firma",
			Evidence: domainreview.EvidenceCited,
			Proof:    []string{"internal/auth/session.go:12"},
		}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the blocked verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// approvingAnswer is the lens answer the merge tests use: it passes every lens
// the candidate's class asks for, on the one changed path.
const approvingAnswer = `{"inspection":{"status":"completed","paths":["internal/auth/session.go"]},"passes":[{"path":"internal/auth/session.go","lens":"risk"},{"path":"internal/auth/session.go","lens":"readability"},{"path":"internal/auth/session.go","lens":"reliability"},{"path":"internal/auth/session.go","lens":"resilience"}],"findings":[]}`

// mergedApproval seeds a blocked verdict for this tree, refutes its one blocker
// with a witness, then tops the verdict up with a second draw of its lens: the
// merge rewrites the file and the refuted row travels dismissed, so the stored
// verdict becomes an approval. It returns the project and the top-up's result.
func mergedApproval(t *testing.T) (*project, review.Result) {
	t.Helper()
	p := refutationProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"internal/auth/session.go": gitBlob}
	p.files.files[storePath(currentTree)] = []byte(citedBlockedVerdict(t))

	p.files.files[fullPath("refutacion.json")] = []byte(`{"refuter":"humano","refutations":[{"id":"F1","verdict":"refuted","why":"internal/auth/session.go:12 el diff +nuevo muestra que la firma ya se validaba en la línea 12"}]}`)
	if got := p.run(review.Options{Attach: "refutacion.json"}); got.Code != review.CodeOK {
		t.Fatalf("storing the refutation: code = %d (%s)", got.Code, got.Message)
	}

	p.shell.output = approvingAnswer
	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 2})
	if result.Code != review.CodeOK {
		t.Fatalf("the top-up: code = %d (%s)", result.Code, result.Message)
	}
	return p, result
}

// storedApproval reads the merged verdict back.
func storedApproval(t *testing.T, p *project) domainreview.Verdict {
	t.Helper()
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the merged verdict does not parse: %v", err)
	}
	if stored.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, want the merge to approve (the only row was refuted)", stored.Verdict)
	}
	return stored
}

// TestAMergeIntoAnApprovalIsStoredPending: a stored changes_requested carries
// no ack - Seal drops the record of a non-approval - and the later run that
// merges it into an approval must not copy that absence. The merged approval is
// born pending with a token, and the run prints the command that seals it.
func TestAMergeIntoAnApprovalIsStoredPending(t *testing.T) {
	p, result := mergedApproval(t)

	stored := storedApproval(t, p)
	if stored.AckToken() == "" {
		t.Fatal("the merged approval was stored without a token: the gate counts it as satisfied")
	}
	if !stored.Pending() {
		t.Fatalf("the merged approval is not pending: ack = %+v", stored.Ack)
	}
	command := "odachi review --ack " + stored.AckToken()
	if lines := strings.Join(result.Lines, "\n"); !strings.Contains(lines, command) {
		t.Errorf("the run does not print %q:\n%s", command, lines)
	}
}

// TestAReplayedAckOfAMergedApprovalWritesNothing: the seal the merge minted is
// idempotent like any other - the exact ack answers the same line twice and the
// second one writes no byte.
func TestAReplayedAckOfAMergedApprovalWritesNothing(t *testing.T) {
	p, _ := mergedApproval(t)
	token := storedApproval(t, p).AckToken()

	first := p.run(review.Options{Ack: token})
	if first.Code != review.CodeOK {
		t.Fatalf("first ack: code = %d (%s)", first.Code, first.Message)
	}
	before := append([]byte{}, p.files.files[storePath(currentTree)]...)
	writes := len(p.files.writes)

	second := p.run(review.Options{Ack: token})

	if second.Code != review.CodeOK {
		t.Fatalf("replayed ack: code = %d (%s)", second.Code, second.Message)
	}
	if len(p.files.writes) != writes {
		t.Errorf("the replay wrote %v, want no write", p.files.writes[writes:])
	}
	if after := p.files.files[storePath(currentTree)]; string(after) != string(before) {
		t.Error("the replay changed the stored verdict")
	}
}

// TestARewriteOfAnAckedApprovalAsksForTheAckAgain is the decision finding 2
// asked for: any rewrite re-asks. The token hashes the file it sealed, seal
// instant included, so a merge can never prove the stored seal describes the
// bytes it writes - and carrying it would be exactly the bug the pending rule
// exists to prevent.
func TestARewriteOfAnAckedApprovalAsksForTheAckAgain(t *testing.T) {
	p, _ := mergedApproval(t)
	oldToken := storedApproval(t, p).AckToken()

	if got := p.run(review.Options{Ack: oldToken}); got.Code != review.CodeOK {
		t.Fatalf("acking the merged approval: code = %d (%s)", got.Code, got.Message)
	}
	if sealed := storedApproval(t, p); sealed.Pending() {
		t.Fatalf("the ack did not seal: %+v", sealed.Ack)
	}

	// One more draw merges into the acknowledged verdict.
	p.shell.output = approvingAnswer
	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 3})
	if result.Code != review.CodeOK {
		t.Fatalf("the top-up of the sealed verdict: code = %d (%s)", result.Code, result.Message)
	}

	stored := storedApproval(t, p)
	if !stored.Pending() {
		t.Fatal("a rewrite carried the seal of other bytes: the merged approval is final without a new ack")
	}
	if stored.AckToken() == oldToken {
		t.Errorf("the token survived the rewrite: it seals the bytes it was made for, not the merged ones")
	}
	command := "odachi review --ack " + stored.AckToken()
	if lines := strings.Join(result.Lines, "\n"); !strings.Contains(lines, command) {
		t.Errorf("the run does not print the fresh command %q:\n%s", command, lines)
	}
}

// TestALegacyApprovalStaysFinal: a verdict stored before the ack field existed
// carries no record, and absence reads as final - the gate that counted it had
// no ack to ask for. Reading it never demands one, and never rewrites it.
func TestALegacyApprovalStaysFinal(t *testing.T) {
	p := newProject()
	legacy := `{"schema":14,"tree":"` + currentTree + `","base":"HEAD","reviewer":"humano","at":"2026-10-20T10:00:00Z","findings":[],"verdict":"approved"}`
	p.files.files[storePath(currentTree)] = []byte(legacy)

	result := p.run(review.Options{Show: true})

	if result.Code != review.CodeOK {
		t.Fatalf("show: code = %d (%s)", result.Code, result.Message)
	}
	if result.Verdict == nil || result.Verdict.Pending() {
		t.Fatal("a legacy approval was read as pending: nobody can ack a verb that predates the record")
	}
	if lines := strings.Join(result.Lines, "\n"); strings.Contains(lines, "--ack") {
		t.Errorf("a legacy approval was asked for an ack:\n%s", lines)
	}
	if got := string(p.files.files[storePath(currentTree)]); got != legacy {
		t.Error("reading a legacy approval rewrote it")
	}
}
