package cli_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/cli"
)

// TestReviewDefaultSeedsNoModeOrModels: the file a project is born with
// carries only what stays per-project -the retention defaults and the
// commented lens rows that show the choice- and no active switch or model:
// since 0495 the machine's global file decides those, and the seed must not
// shadow it with a born-on switch (0495). HasLensModels answers over the
// same bytes, so the seed and the answer cannot disagree.
func TestReviewDefaultSeedsNoModeOrModels(t *testing.T) {
	seed := cli.ReviewDefault{}
	data, err := seed.Default()
	if err != nil {
		t.Fatalf("Default() = %v", err)
	}
	if seed.HasLensModels(data) {
		t.Errorf("Default() names a lens model; the seed must leave the choice to the human:\n%s", data)
	}
	if !strings.Contains(string(data), `# risk = "provider/model"`) {
		t.Errorf("Default() =\n%s\nwant the commented lens rows", data)
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		for _, banned := range []string{"mode =", "verify =", "max_prompt_kb", "check_timeout_s", "lens_timeout_s", "[lenses]", "[subagents]"} {
			if strings.HasPrefix(trimmed, banned) {
				t.Errorf("Default() seeds the active line %q: a born project inherits the machine layer (0495):\n%s", line, data)
			}
		}
	}
	for _, want := range []string{"keep_verdicts = 10", "keep_prompts = 0"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("Default() =\n%s\nwant the retention default %q exactly as today", data, want)
		}
	}
}

// TestReviewDefaultReadsLensModelsFromAnExistingFile: a kept policy that already
// names its judges answers true, and a file that does not parse names none -init
// keeps it either way and never rewrites it to find out.
func TestReviewDefaultReadsLensModelsFromAnExistingFile(t *testing.T) {
	seed := cli.ReviewDefault{}
	if !seed.HasLensModels([]byte("mode = \"on\"\n[lenses]\nrisk = \"provider/model\"\n")) {
		t.Error("a file naming a lens model reported none")
	}
	if seed.HasLensModels([]byte("mode = \"on\n")) {
		t.Error("an unparseable file reported a lens model")
	}
}
