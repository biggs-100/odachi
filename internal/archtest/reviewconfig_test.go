package archtest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestThisRepositoryResolvesAJudgeForEveryLens: inherit is the default -a lens
// with no line of its own is judged by the session model, and the verdict
// records which one- but a lens must never resolve to nothing, and a model the
// file does name must be one the vocabulary knows (Decode refuses the rest). A
// retired model is a measurement no offline test can see; the run names it and
// where it came from.
func TestThisRepositoryResolvesAJudgeForEveryLens(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "odd", "review.toml"))
	if err != nil {
		t.Fatalf("read odd/review.toml: %v", err)
	}

	config, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("odd/review.toml does not decode: %v", err)
	}

	for _, lens := range review.AllLenses() {
		// A session model is the last resort: with one, every lens resolves,
		// whether the file names it or not.
		if got := review.ResolveLensModel("", config.Lenses, config.Reviewer, lens, "session/model"); got == "" {
			t.Errorf("lens %s resolves to no judge at all", lens)
		}
		// Without one, only what the file names may answer: inherit is the
		// session's model, never an invented one.
		if config.Lenses[lens] == "" && config.Reviewer == "" {
			if got := review.ResolveLensModel("", config.Lenses, config.Reviewer, lens, ""); got != "" {
				t.Errorf("lens %s has no judge in the file and resolved to %q anyway", lens, got)
			}
		}
	}
}

// TestThisRepositoryPinsThePromptLimit: a frozen candidate names one directory
// in the prompt; it does not inline the tree. The budget itself is deliberate
// project policy, not a number that drifts with whatever prompt is being paid
// for: the human approved 400 KB for the final 0371 integration after measuring
// a 365.9 KiB candidate, and a different number takes a deliberate edit, the way
// the pinned bytes in bytes.baseline do.
func TestThisRepositoryPinsThePromptLimit(t *testing.T) {
	const wantMaxPromptKB = 400

	data, err := os.ReadFile(filepath.Join("..", "..", "odd", "review.toml"))
	if err != nil {
		t.Fatalf("read odd/review.toml: %v", err)
	}
	config, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("odd/review.toml does not decode: %v", err)
	}
	if config.MaxPromptKB != wantMaxPromptKB {
		t.Errorf("odd/review.toml says %d KB, want %d: the 400 KB budget is project policy approved for the final 0371 integration, and the reviewer reads the frozen tree instead of carrying it in the prompt", config.MaxPromptKB, wantMaxPromptKB)
	}
}
