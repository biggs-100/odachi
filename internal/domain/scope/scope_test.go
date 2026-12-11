package scope_test

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/scope"
)

// TestTheRuleDeniesEveryExternalDirectory: these bytes are the boundary. A rule
// that stops naming external_directory confines nothing, and a run that writes it
// while believing otherwise is the defect 0323's field run found.
func TestTheRuleDeniesEveryExternalDirectory(t *testing.T) {
	t.Parallel()

	var conf struct {
		Permissions []struct {
			Action   string `json:"action"`
			Resource string `json:"resource"`
			Effect   string `json:"effect"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(scope.Render(), &conf); err != nil {
		t.Fatalf("the rule is not JSON the client can read: %v\n%s", err, scope.Render())
	}

	denied := false
	for _, rule := range conf.Permissions {
		if rule.Action != "external_directory" {
			continue
		}
		if rule.Resource != "*" {
			t.Errorf("the external directory rule names %q, want every path", rule.Resource)
		}
		if rule.Effect == "deny" {
			denied = true
		}
	}
	if !denied {
		t.Errorf("nothing denies an external directory, so the reviewer's tools are unconfined:\n%s", scope.Render())
	}
}

// TestTheRuleIsPinnedByItsBytes: a file a client reads on every run is a shape
// somebody else consumes. Changing it is a deliberate act with a reason, not a
// reformat that lands with something else.
func TestTheRuleIsPinnedByItsBytes(t *testing.T) {
	t.Parallel()

	const pinned = `{
  "$schema": "https://opencode.ai/config.json",
  "permissions": [
    { "action": "external_directory", "resource": "*", "effect": "deny" }
  ]
}
`
	if got := string(scope.Render()); got != pinned {
		t.Errorf("the rule changed:\n%s\nwant:\n%s", got, pinned)
	}
	if !strings.HasSuffix(scope.FileName, ".json") {
		t.Errorf("FileName = %q, and the client discovers a JSON document", scope.FileName)
	}
}

// TestCarriedNamesTheConfigurationACandidateBrings: the client reads the file
// nearest to where it runs, so one inside the candidate is discovered after the
// rule beside it and wins. Naming that file is what lets a run refuse it instead
// of reviewing bytes whose boundary the candidate set.
func TestCarriedNamesTheConfigurationACandidateBrings(t *testing.T) {
	t.Parallel()

	candidate := filepath.FromSlash("C:/temp/run/candidate")
	for _, name := range []string{scope.FileName, "opencode.jsonc"} {
		path := filepath.Join(candidate, name)
		if got := scope.Carried(candidate, func(p string) bool { return p == path }); got != path {
			t.Errorf("Carried with a %s in the candidate = %q, want %q", name, got, path)
		}
	}
	if got := scope.Carried(candidate, func(string) bool { return false }); got != "" {
		t.Errorf("Carried on a candidate that brings nothing = %q, want empty", got)
	}
	deeper := filepath.Join(candidate, "sub", scope.FileName)
	if got := scope.Carried(candidate, func(p string) bool { return p == deeper }); got != "" {
		t.Errorf("Carried saw a nested %s at %q, want empty: the run starts at the root", scope.FileName, got)
	}
}

// TestCarriesOwnRuleNamesTheConfigurationACandidateBrings: a candidate that
// brings its own rule file must be named by its path, because the client reads
// the nearest configuration and that file would win over the rule beside it.
func TestCarriesOwnRuleNamesTheConfigurationACandidateBrings(t *testing.T) {
	t.Parallel()

	candidate := filepath.FromSlash("C:/temp/run/candidate")
	want := filepath.Join(candidate, scope.FileName)
	got, err := scope.CarriesOwnRule(candidate, func(p string) (bool, error) {
		return p == want, nil
	})
	if err != nil {
		t.Fatalf("CarriesOwnRule on a candidate carrying %s: err = %v, want nil", scope.FileName, err)
	}
	if got != want {
		t.Errorf("CarriesOwnRule on a candidate carrying %s = %q, want %q", scope.FileName, got, want)
	}
}

// TestCarriesOwnRuleNamesNothingWhenACandidateBringsNone: an absent rule file
// is not a refusal, and no error is invented for a disk that answered fine.
func TestCarriesOwnRuleNamesNothingWhenACandidateBringsNone(t *testing.T) {
	t.Parallel()

	candidate := filepath.FromSlash("C:/temp/run/candidate")
	got, err := scope.CarriesOwnRule(candidate, func(string) (bool, error) { return false, nil })
	if err != nil {
		t.Fatalf("CarriesOwnRule on a candidate that brings nothing: err = %v, want nil", err)
	}
	if got != "" {
		t.Errorf("CarriesOwnRule on a candidate that brings nothing = %q, want empty", got)
	}
}

// TestCarriesOwnRuleKeepsTheFirstErrorWhenTheDiskCannotAnswer: a boundary
// nobody could check is not one a run may claim, so the first disk error is
// kept and returned even when a later path answers cleanly.
func TestCarriesOwnRuleKeepsTheFirstErrorWhenTheDiskCannotAnswer(t *testing.T) {
	t.Parallel()

	candidate := filepath.FromSlash("C:/temp/run/candidate")
	first := filepath.Join(candidate, scope.FileName)
	second := filepath.Join(candidate, "opencode.jsonc")
	wantErr := errors.New("disk cannot answer")
	calls := 0
	got, err := scope.CarriesOwnRule(candidate, func(p string) (bool, error) {
		calls++
		switch p {
		case first:
			return false, wantErr
		case second:
			return false, nil
		}
		return false, nil
	})
	if !errors.Is(err, wantErr) {
		t.Errorf("CarriesOwnRule with the first path failing: err = %v, want %v", err, wantErr)
	}
	if got != "" {
		t.Errorf("CarriesOwnRule with the first path failing = %q, want empty", got)
	}
	if calls != 2 {
		t.Errorf("CarriesOwnRule with the first path failing made %d calls, want both carried paths checked", calls)
	}
}

// TestCarriesOwnRuleKeepsTheFirstErrorEvenWhenALaterPathIsFound: when the
// first path errors and a later one is found, both travel back together, as
// the copies in review and verify did; the caller decides which blocks first.
func TestCarriesOwnRuleKeepsTheFirstErrorEvenWhenALaterPathIsFound(t *testing.T) {
	t.Parallel()

	candidate := filepath.FromSlash("C:/temp/run/candidate")
	first := filepath.Join(candidate, scope.FileName)
	want := filepath.Join(candidate, "opencode.jsonc")
	wantErr := errors.New("disk cannot answer")
	got, err := scope.CarriesOwnRule(candidate, func(p string) (bool, error) {
		switch p {
		case first:
			return false, wantErr
		case want:
			return true, nil
		}
		return false, nil
	})
	if !errors.Is(err, wantErr) {
		t.Errorf("CarriesOwnRule with the first path failing and the second found: err = %v, want %v", err, wantErr)
	}
	if got != want {
		t.Errorf("CarriesOwnRule with the first path failing and the second found = %q, want %q", got, want)
	}
}

// TestCarriesOwnRuleStopsAtAFoundPathBeforeALaterError: a found first path
// ends the walk, so an error a later path would have raised is never seen —
// the short-circuit both copies had through scope.Carried.
func TestCarriesOwnRuleStopsAtAFoundPathBeforeALaterError(t *testing.T) {
	t.Parallel()

	candidate := filepath.FromSlash("C:/temp/run/candidate")
	want := filepath.Join(candidate, scope.FileName)
	var seen []string
	got, err := scope.CarriesOwnRule(candidate, func(p string) (bool, error) {
		seen = append(seen, p)
		if p == want {
			return true, nil
		}
		return false, errors.New("disk cannot answer")
	})
	if err != nil {
		t.Fatalf("CarriesOwnRule on a candidate carrying %s: err = %v, want nil", scope.FileName, err)
	}
	if got != want {
		t.Errorf("CarriesOwnRule on a candidate carrying %s = %q, want %q", scope.FileName, got, want)
	}
	if len(seen) != 1 || seen[0] != want {
		t.Errorf("CarriesOwnRule checked %v, want only %q before stopping at the found path", seen, want)
	}
}
