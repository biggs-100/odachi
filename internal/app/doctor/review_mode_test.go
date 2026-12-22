package doctor

import (
	"strings"
	"testing"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
)

// TestAMissingReviewFileResolvesOnByDefault: an adopted project has no
// odd/review.toml and no layer decided otherwise, so the resolved mode is
// the shipped on -doctor says exactly that, naming the default as the
// decider instead of narrating an absence that decides nothing (0495).
func TestAMissingReviewFileResolvesOnByDefault(t *testing.T) {
	result := run(configured(), cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi")

	check := checkOf(t, result, domaindoctor.CheckReviewMode)
	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("check %d is %v with no review file, want ok: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
	for _, want := range []string{"review: on", "no layer decided: the default is on"} {
		if !strings.Contains(check.Detail, want) {
			t.Errorf("the line does not say %q: %s", want, check.Detail)
		}
	}
	if strings.Contains(check.Detail, "off by default") {
		t.Errorf("the line narrates an off-by-absence the chain no longer has: %s", check.Detail)
	}
	if result.Code != CodeOK {
		t.Fatalf("the resolved default must not fail the run, got %d: %s", result.Code, result.Message)
	}
	// The newest check is appended last, so the report's order stays the
	// numbering's order: this guard moves with each appended check.
	if last := result.Checks[len(result.Checks)-1]; last.Number != domaindoctor.CheckGitLeftovers {
		t.Errorf("the git-leftovers check is not appended last: check %d sits at the end", last.Number)
	}
}

// TestDoctorNamesTheGlobalLayerWithNoProjectFile: the machine's switch
// resolves over the absent project file, and doctor says so -the same
// answer `review mode status` gives, from the same chain (0495).
func TestDoctorNamesTheGlobalLayerWithNoProjectFile(t *testing.T) {
	files := configured()
	files.putHome(".odachi/review.toml", "mode = \"on\"\n")

	check := checkOf(t, run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi"), domaindoctor.CheckReviewMode)
	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("check %d is %v with a global on, want ok: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
	for _, want := range []string{"review: on", "the global review file declares on"} {
		if !strings.Contains(check.Detail, want) {
			t.Errorf("the line does not say %q: %s", want, check.Detail)
		}
	}
	if strings.Contains(check.Detail, "off by default") {
		t.Errorf("the line claims an off-by-absence under a global on: %s", check.Detail)
	}
}

// TestDoctorNamesGlobalOffOverASilentSeed: a born project's seeded file
// declares nothing, so a global off is the decider -doctor must not credit
// the silent file with declaring anything (0495).
func TestDoctorNamesGlobalOffOverASilentSeed(t *testing.T) {
	files := configured()
	files.put("odd/review.toml", "keep_verdicts = 10\nkeep_prompts = 0\n")
	files.putHome(".odachi/review.toml", "mode = \"off\"\n")

	check := checkOf(t, run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi"), domaindoctor.CheckReviewMode)
	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("check %d is %v with a global off, want ok: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
	if !strings.Contains(check.Detail, "the global review file declares off") {
		t.Errorf("the line does not name the global decider: %s", check.Detail)
	}
}

// TestDoctorNamesCloneOffOverGlobalAndProjectOn: the clone override is the
// top layer, and doctor names it over both declarations below it (0495).
func TestDoctorNamesCloneOffOverGlobalAndProjectOn(t *testing.T) {
	files := configured()
	files.put("odd/review.toml", "mode = \"on\"\n")
	files.putHome(".odachi/review.toml", "mode = \"on\"\n")
	files.put(".git/odachi/review-mode.toml", "mode = \"off\"\n")

	check := checkOf(t, runInARepository(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi", fakeGit{}), domaindoctor.CheckReviewMode)
	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("check %d is %v with a clone off, want ok: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
	if !strings.Contains(check.Detail, "this clone declares off") {
		t.Errorf("the line does not name the clone decider: %s", check.Detail)
	}
}

// TestDoctorNamesACorruptGlobalAsTheProblem: a machine file nobody can
// parse is a named problem in the health report -never a silent fall back
// to the project's values, which would report a mode nobody resolved
// (0495).
func TestDoctorNamesACorruptGlobalAsTheProblem(t *testing.T) {
	files := configured()
	files.put("odd/review.toml", "mode = \"on\"\n")
	files.putHome(".odachi/review.toml", "mode = \"on\n")

	result := run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi")
	check := checkOf(t, result, domaindoctor.CheckReviewMode)
	if check.Status != domaindoctor.StatusProblem {
		t.Fatalf("check %d is %v with a corrupt global, want a problem: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
	if !strings.Contains(check.Detail, ".odachi") || !strings.Contains(check.Detail, "review.toml") {
		t.Errorf("the problem does not name the global file: %s", check.Detail)
	}
}

// TestADeclaredOffSaysNothing: a file that declares the mode off is the
// human's decision. The check reports nothing about it - no warning, no remedy
// for a choice already made (0473).
func TestADeclaredOffSaysNothing(t *testing.T) {
	files := configured()
	files.put("odd/review.toml", "mode = \"off\"\n")

	check := checkOf(t, run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi"), domaindoctor.CheckReviewMode)

	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("check %d is %v with a declared off, want ok: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
	if strings.Contains(check.Detail, "odachi review mode on") {
		t.Errorf("a declared off was handed the remedy for an absence: %s", check.Detail)
	}
}

// TestAModeOnSaysNothing: a file that declares the mode on is the state the
// remedy would create, so the check is already satisfied (0473).
func TestAModeOnSaysNothing(t *testing.T) {
	files := configured()
	files.put("odd/review.toml", "mode = \"on\"\n")

	check := checkOf(t, run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi"), domaindoctor.CheckReviewMode)

	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("check %d is %v with a declared on, want ok: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
}
