package cli_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/cli"
)

// TestReviewDefaultSeedsNoLensModel: the file a project is born with asks for the
// verdict and shows the lens rows commented -init warns that the session model
// will judge until [lenses] names others, and this adapter is what answers that
// question, so the seeded bytes and the answer cannot disagree.
func TestReviewDefaultSeedsNoLensModel(t *testing.T) {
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
