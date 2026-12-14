package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
)

// TestExecOutputThatIsNotVerdictJSONNamesWhatTheCommandHadToReturn: an
// --exec command that answers with ordinary program output (npm test's, say)
// earns a refusal that keeps the parse error and says what was expected —
// the verdict JSON on stdout or in the {verdict} file, from a command that
// receives {prompt} and {model} — without model-switch advice on this path.
func TestExecOutputThatIsNotVerdictJSONNamesWhatTheCommandHadToReturn(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = "ok  \tgithub.com/example/pkg  0.12s\nPASS"

	result := p.run(review.Options{Exec: "npm test"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	text := result.Message + "\n" + strings.Join(result.Lines, "\n")
	for _, want := range []string{"did not give a verdict:", "verdict JSON", "{prompt}", "{model}", "{verdict}"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "switch with --model") {
		t.Errorf("the parse refusal carries model-switch advice that belongs to a reviewer that did not answer:\n%s", text)
	}
}
