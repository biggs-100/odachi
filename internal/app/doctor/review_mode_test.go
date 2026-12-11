package doctor

import (
	"strings"
	"testing"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
)

// TestAMissingReviewFileIsAWarningThatNamesTheRemedy: an adopted project has
// no odd/review.toml, so review is off by a default nobody declared. Doctor
// says so once, with the command that declares a mode - and it stays a warning,
// because absence is a legitimate state, not a broken install (0473).
func TestAMissingReviewFileIsAWarningThatNamesTheRemedy(t *testing.T) {
	result := run(configured(), cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi")

	check := checkOf(t, result, domaindoctor.CheckReviewMode)
	if check.Status != domaindoctor.StatusWarning {
		t.Fatalf("check %d is %v with no review file, want a warning: %s", domaindoctor.CheckReviewMode, check.Status, domaindoctor.Line(check))
	}
	for _, want := range []string{"no odd/review.toml", "off by default", "odachi review mode on"} {
		if !strings.Contains(check.Detail, want) {
			t.Errorf("the warning does not say %q: %s", want, check.Detail)
		}
	}
	if result.Code != CodeOK {
		t.Fatalf("a warning must not fail the run, got %d: %s", result.Code, result.Message)
	}
	if last := result.Checks[len(result.Checks)-1]; last.Number != domaindoctor.CheckReviewMode {
		t.Errorf("the review-file check is not appended last: check %d sits at the end", last.Number)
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
