package init_test

import (
	"strings"
	"testing"

	initapp "github.com/biggs-100/odachi/internal/app/init"
)

// fakeReview renders the bytes a project is born with, the way the CLI wires the
// review adapter: the content is the test's, the port is init's.
type fakeReview struct{ data string }

func (f fakeReview) Default() ([]byte, error) { return []byte(f.data), nil }

// HasLensModels is the double's whole knowledge of the format: a non-comment line
// assigning a model to a lens name. Commented template rows name no judge.
func (f fakeReview) HasLensModels(data []byte) bool {
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		for _, lens := range []string{"risk", "readability", "reliability", "resilience"} {
			if strings.HasPrefix(trimmed, lens+" =") || strings.HasPrefix(trimmed, lens+"=") {
				return true
			}
		}
	}
	return false
}

// TestInitLeavesTheReviewOnForANewProject: a project with no review policy is
// born silent on the switch and the models, so the chain decides -the
// machine's global file when it decided, else the shipped on- and a
// non-passive close requires a verdict and a named risk requires
// independent verification instead of discovering the gate late (0495).
func TestInitLeavesTheReviewOnForANewProject(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Review: fakeReview{data: "mode = \"on\"\n"}}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (lines %q)", got.Code, got.Lines)
	}
	if content, ok := files.get("odd/review.toml"); !ok || content != "mode = \"on\"\n" {
		t.Errorf("odd/review.toml = %q, present %v; want the policy the port renders", content, ok)
	}
	lines := strings.Join(got.Lines, "\n")
	for _, want := range []string{
		"seeded without a switch or models",
		"the review follows ~/.odachi/review.toml when it decides, else on",
		"a non-passive close requires a verdict and a named risk requires verification",
		"odachi review mode off makes both optional",
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("lines %q do not say %q", got.Lines, want)
		}
	}
}

// TestInitWarnsThatTheSessionModelWillJudgeEveryLens: a project born with the
// review on and no lens model named is judged by the model that built it -a second
// reading, not a second opinion- and init is the last cheap moment to say so. The
// warning names the gate's own phrase, so the close-time warning is recognisable.
func TestInitWarnsThatTheSessionModelWillJudgeEveryLens(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Review: fakeReview{data: "mode = \"on\"\n"}}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (lines %q)", got.Code, got.Lines)
	}
	lines := strings.Join(got.Lines, "\n")
	for _, want := range []string{
		"odd/review.toml",
		"the session model will judge every lens",
		"[lenses]",
		"a second reading, not a second opinion",
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("lines %q do not warn %q: a fresh project learns who judges only at the close", got.Lines, want)
		}
	}
}

// TestInitDoesNotWarnWhenTheKeptPolicyNamesLensModels: the warning is about a
// file with no lens model, not about init running twice. A policy that already
// names its judges keeps its rows byte for byte and earns no warning.
func TestInitDoesNotWarnWhenTheKeptPolicyNamesLensModels(t *testing.T) {
	own := "mode = \"on\"\n\n[lenses]\nrisk = \"provider/model\"\nreadability = \"provider/model\"\nreliability = \"provider/model\"\nresilience = \"provider/model\"\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":       "ref: refs/heads/main\n",
		"odd/review.toml": own,
	})

	got := initapp.Run(initapp.Options{Dir: dir, Review: fakeReview{data: "mode = \"on\"\n"}}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (lines %q)", got.Code, got.Lines)
	}
	if content, _ := files.get("odd/review.toml"); content != own {
		t.Errorf("odd/review.toml = %q, want the project's own rows preserved %q", content, own)
	}
	lines := strings.Join(got.Lines, "\n")
	if strings.Contains(lines, "will judge every lens") || strings.Contains(lines, "second reading, not a second opinion") {
		t.Errorf("lines %q warn about the session judging when [lenses] already names the judges", got.Lines)
	}
}

// TestInitKeepsAReviewPolicyTheProjectAlreadyHas: the switch is the human's, so
// a file that exists is kept byte for byte, and the run says it kept it instead
// of staying silent about a decision it did not take.
func TestInitKeepsAReviewPolicyTheProjectAlreadyHas(t *testing.T) {
	own := "mode = \"off\"\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":       "ref: refs/heads/main\n",
		"odd/review.toml": own,
	})

	got := initapp.Run(initapp.Options{Dir: dir, Review: fakeReview{data: "mode = \"on\"\n"}}, files, &fakeSkills{})

	if content, _ := files.get("odd/review.toml"); content != own {
		t.Errorf("odd/review.toml = %q, want the project's own %q", content, own)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "kept; the review switch is the human's") {
		t.Errorf("lines %q do not say the policy was kept", got.Lines)
	}
}
