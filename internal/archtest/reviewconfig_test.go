package archtest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestThisRepositoryNamesAModelForEveryLens: the review this project pays for
// must say who judges each lens, and the file has to keep decoding as the
// vocabulary grows. A retired model is a measurement no offline test can see -the
// run names it and where it came from- but a lens left without a judge is a
// mistake a reader finds only when the reviewer starts.
func TestThisRepositoryNamesAModelForEveryLens(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "odd", "review.toml"))
	if err != nil {
		t.Fatalf("read odd/review.toml: %v", err)
	}

	config, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("odd/review.toml does not decode: %v", err)
	}

	for _, lens := range review.AllLenses() {
		if config.Lenses[lens] == "" {
			t.Errorf("odd/review.toml names no model for %s: the reviewer would judge it with whatever the session runs", lens)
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
