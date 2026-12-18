package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
)

func TestShowNamesThePromptSizeAndChangedPathCount(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{Show: true, Lens: "reliability"})

	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "prompt:") || !strings.Contains(lines, "1 changed path(s)") {
		t.Errorf("--show does not name the prompt size and path count:\n%s", lines)
	}
}

func TestShowWarnsWhenThePromptIsOverTheConfiguredLimit(t *testing.T) {
	p := newProject()
	p.git.diff += strings.Repeat("+var veryLongLine = \""+strings.Repeat("x", 3000)+"\"\n", 2)

	result := p.run(review.Options{Show: true, Lens: "reliability", MaxPromptKB: 1})

	lines := strings.Join(result.Lines, "\n")
	for _, want := range []string{"over the 1 KB limit", "--since <tree>", "--lens <lens>", "max_prompt_kb"} {
		if !strings.Contains(lines, want) {
			t.Errorf("--show over the limit does not carry %q:\n%s", want, lines)
		}
	}
}
