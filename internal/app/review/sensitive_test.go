package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
)

func TestAttachRefusesASensitivePathBeforeReading(t *testing.T) {
	p := newProject()
	got := p.run(review.Options{Base: "HEAD", Attach: ".env"})
	if got.Code != review.CodeBlocked || !strings.Contains(got.Message, "sensitive") {
		t.Fatalf("attach .env = %+v, want blocked before reading", got)
	}
	if len(p.files.writes) != 0 {
		t.Errorf("writes = %v, want none for a refused attach", p.files.writes)
	}
}

func TestReviewPromptOmitsSensitiveHunkContent(t *testing.T) {
	p := newProject()
	p.git.changed = []string{".env", "a.go"}
	p.git.diff = "diff --git a/.env b/.env\n--- a/.env\n+++ b/.env\n@@ -1 +1 @@\n+TOKEN=super-secret-value\n" + diff
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":[".env","a.go"]}}`
	got := p.run(review.Options{Base: "HEAD", Exec: "revisor"})
	if got.Code != review.CodeOK {
		t.Fatalf("review = %+v, want the redacted prompt to run", got)
	}
	if strings.Contains(p.shell.input, "super-secret-value") {
		t.Errorf("sensitive diff content reached the prompt:\n%s", p.shell.input)
	}
	if !strings.Contains(p.shell.input, "# sensitive path omitted: .env") {
		t.Errorf("prompt does not name the omitted sensitive path:\n%s", p.shell.input)
	}
}
