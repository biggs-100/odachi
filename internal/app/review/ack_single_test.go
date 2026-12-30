package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestSplitReviewPrintsOneAckToken: a candidate reviewed in parts merges one
// verdict per part, and each merge mints a fresh token. Only the final stored
// token is authority; the run must print that one line, not one token per part.
func TestSplitReviewPrintsOneAckToken(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"a.go", "b.go"}
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.git.diff = bigDiff("a.go", "b.go")
	p.shell.script = []fakeAnswer{
		{output: `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`},
		{output: `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`},
	}

	result := p.run(review.Options{Exec: "revisor --model {model}", MaxPromptKB: 25})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	token := stored.AckToken()
	if token == "" {
		t.Fatal("the stored approval carries no token")
	}

	var acks []string
	for _, line := range result.Lines {
		if strings.HasPrefix(line, "ack: pending") {
			acks = append(acks, line)
		}
	}
	if len(acks) != 1 {
		t.Fatalf("the split run printed %d ack lines, want exactly one:\n%s", len(acks), strings.Join(result.Lines, "\n"))
	}
	if !strings.Contains(acks[0], "odachi review --ack "+token) {
		t.Errorf("the ack line %q does not carry the stored token %s", acks[0], token)
	}
}
