package run_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// TestBoundedStepLaunchesAWriterAndRefusesAReadOnlyRole: bounded-step is the
// writer lane's ordinary-sequential reason. A writer under it is authorized;
// a read-only role under it is refused, because the reason names a hand-off
// with edit surfaces, commands and a return bound, not an exploration.
func TestBoundedStepLaunchesAWriterAndRefusesAReadOnlyRole(t *testing.T) {
	cases := []struct {
		name string
		role run.Role
		want error
	}{
		{name: "bounded-step a writer", role: run.RoleWorker},
		{name: "bounded-step an explorer", role: run.RoleExplorer, want: run.ErrInvalidMission},
		{name: "bounded-step a reviewer", role: run.RoleReviewer, want: run.ErrInvalidMission},
		{name: "bounded-step a verifier", role: run.RoleVerifier, want: run.ErrInvalidMission},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			routing := testRouting(t)
			mission := testMission(t)
			mission.Role = tc.role
			routing.Route.Reason = run.ReasonBoundedStep
			routing.Route.Mission = &mission

			_, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing)
			if tc.want == nil {
				if err != nil {
					t.Fatalf("Authorize() error = %v, want none", err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("Authorize() error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestMissionValidationAcceptsADirectorySurfaceAndRefusesAGlob: a trailing
// slash names a directory the lease fences as a tree; a glob is refused and
// the refusal teaches that directory form while keeping the exact-path rule.
func TestMissionValidationAcceptsADirectorySurfaceAndRefusesAGlob(t *testing.T) {
	mission := testMission(t)
	mission.Surfaces = []string{"src/domain/"}
	if err := mission.Validate(); err != nil {
		t.Fatalf("Validate(directory surface) error = %v, want none", err)
	}

	mission.Surfaces = []string{"src/**"}
	err := mission.Validate()
	if !errors.Is(err, run.ErrInvalidMission) {
		t.Fatalf("Validate(glob surface) error = %v, want %v", err, run.ErrInvalidMission)
	}
	for _, want := range []string{"glob", "exact path", "directory", "trailing slash"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("glob refusal %q does not name %q", err.Error(), want)
		}
	}
}

// TestMissionValidationRefusesTheSameDirectoryTwiceInTwoSpellings: once the
// trailing slash is normalized, "src/domain/" and "src/domain" are one
// surface, so naming both is the duplicate the mission already refuses.
func TestMissionValidationRefusesTheSameDirectoryTwiceInTwoSpellings(t *testing.T) {
	mission := testMission(t)
	mission.Surfaces = []string{"src/domain/", "src/domain"}
	if err := mission.Validate(); !errors.Is(err, run.ErrInvalidMission) {
		t.Fatalf("Validate() error = %v, want %v", err, run.ErrInvalidMission)
	}
}

// TestAuthorizeMatchesADirectoryMissionAgainstADirectoryAuthority: the slash
// is a spelling of the directory, not a different surface, so a mission and
// the authority that fences it match across the two spellings.
func TestAuthorizeMatchesADirectoryMissionAgainstADirectoryAuthority(t *testing.T) {
	for _, tc := range []struct {
		name      string
		authority string
		mission   string
	}{
		{name: "slash mission, plain authority", authority: "src/domain", mission: "src/domain/"},
		{name: "plain mission, slash authority", authority: "src/domain/", mission: "src/domain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			authority := testAuthority(t)
			authority.Surfaces = []string{tc.authority}
			routing := testRouting(t)
			routing.Route.Mission.Surfaces = []string{tc.mission}

			if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, routing); err != nil {
				t.Fatalf("Authorize() error = %v, want none", err)
			}
		})
	}
}
