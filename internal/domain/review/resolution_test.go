package review_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestResolveModeCloneOffBeatsGlobalOnAndProjectOn: the clone is the one layer
// that can only say no, and its no outranks every yes below it.
func TestResolveModeCloneOffBeatsGlobalOnAndProjectOn(t *testing.T) {
	got := review.Resolve(true,
		review.PartialConfig{Mode: review.ModeOn, ModeSet: true},
		review.PartialConfig{Mode: review.ModeOn, ModeSet: true})
	if got.Config.Mode != review.ModeOff || got.Sources.Mode != review.SourceClone {
		t.Errorf("mode = %q from %q, want off from clone", got.Config.Mode, got.Sources.Mode)
	}
}

// TestResolveModeGlobalOffBeatsProjectOn: a machine that said off is not
// overruled by a repository that said on -the project file travels, the
// machine's choice does not.
func TestResolveModeGlobalOffBeatsProjectOn(t *testing.T) {
	got := review.Resolve(false,
		review.PartialConfig{Mode: review.ModeOff, ModeSet: true},
		review.PartialConfig{Mode: review.ModeOn, ModeSet: true})
	if got.Config.Mode != review.ModeOff || got.Sources.Mode != review.SourceGlobal {
		t.Errorf("mode = %q from %q, want off from global", got.Config.Mode, got.Sources.Mode)
	}
}

// TestResolveModeGlobalOnBeatsProjectOff: the global on wins over the
// project's off the same way, per key.
func TestResolveModeGlobalOnBeatsProjectOff(t *testing.T) {
	got := review.Resolve(false,
		review.PartialConfig{Mode: review.ModeOn, ModeSet: true},
		review.PartialConfig{Mode: review.ModeOff, ModeSet: true})
	if got.Config.Mode != review.ModeOn || got.Sources.Mode != review.SourceGlobal {
		t.Errorf("mode = %q from %q, want on from global", got.Config.Mode, got.Sources.Mode)
	}
}

// TestResolveModeProjectDecidesWhenGlobalSaysNothing: the project layer is a
// fallback, and a fallback that is reached decides.
func TestResolveModeProjectDecidesWhenGlobalSaysNothing(t *testing.T) {
	off := review.Resolve(false, review.PartialConfig{},
		review.PartialConfig{Mode: review.ModeOff, ModeSet: true})
	if off.Config.Mode != review.ModeOff || off.Sources.Mode != review.SourceProject {
		t.Errorf("mode = %q from %q, want off from project", off.Config.Mode, off.Sources.Mode)
	}
	on := review.Resolve(false, review.PartialConfig{},
		review.PartialConfig{Mode: review.ModeOn, ModeSet: true})
	if on.Config.Mode != review.ModeOn || on.Sources.Mode != review.SourceProject {
		t.Errorf("mode = %q from %q, want on from project", on.Config.Mode, on.Sources.Mode)
	}
}

// TestResolveModeDefaultsOnWhenNothingDecides: no layer decided, and the
// shipped answer is on -the rule init has always seeded.
func TestResolveModeDefaultsOnWhenNothingDecides(t *testing.T) {
	got := review.Resolve(false, review.PartialConfig{}, review.PartialConfig{})
	if got.Config.Mode != review.ModeOn || got.Sources.Mode != review.SourceDefault {
		t.Errorf("mode = %q from %q, want on from the default", got.Config.Mode, got.Sources.Mode)
	}
}

// TestResolveLensModelGlobalWinsOneLensAndProjectKeepsTheRest: resolution is
// per key, so one lens from the machine does not evict the others the project
// declared.
func TestResolveLensModelGlobalWinsOneLensAndProjectKeepsTheRest(t *testing.T) {
	got := review.Resolve(false,
		review.PartialConfig{Lenses: map[string]string{"risk": "machine/judge"}},
		review.PartialConfig{Lenses: map[string]string{
			"risk":        "project/judge",
			"reliability": "project/cheap",
			"resilience":  "project/tough",
			"readability": "project/clear",
		}})
	if got.Config.Lenses["risk"] != "machine/judge" || got.Sources.Lenses["risk"] != review.SourceGlobal {
		t.Errorf("risk = %q from %q, want the machine judge from global", got.Config.Lenses["risk"], got.Sources.Lenses["risk"])
	}
	for _, lens := range []string{"reliability", "resilience", "readability"} {
		want := "project/" + map[string]string{"reliability": "cheap", "resilience": "tough", "readability": "clear"}[lens]
		if got.Config.Lenses[lens] != want || got.Sources.Lenses[lens] != review.SourceProject {
			t.Errorf("%s = %q from %q, want %q from project", lens, got.Config.Lenses[lens], got.Sources.Lenses[lens], want)
		}
	}
}

// TestResolveVerifyFallsThroughToTheProjectWhenGlobalIsSilent: the verifier
// model obeys the lens rule -global first, project when the machine never
// named one.
func TestResolveVerifyFallsThroughToTheProjectWhenGlobalIsSilent(t *testing.T) {
	got := review.Resolve(false, review.PartialConfig{},
		review.PartialConfig{Verify: "project/verifier", VerifySet: true})
	if got.Config.Verify != "project/verifier" || got.Sources.Verify != review.SourceProject {
		t.Errorf("verify = %q from %q, want project/verifier from project", got.Config.Verify, got.Sources.Verify)
	}
	global := review.Resolve(false,
		review.PartialConfig{Verify: "machine/verifier", VerifySet: true},
		review.PartialConfig{Verify: "project/verifier", VerifySet: true})
	if global.Config.Verify != "machine/verifier" || global.Sources.Verify != review.SourceGlobal {
		t.Errorf("verify = %q from %q, want machine/verifier from global", global.Config.Verify, global.Sources.Verify)
	}
}

// TestResolveReviewerGlobalWinsAndProjectIsTheFallback: the reviewer model is
// one more layered model key -global first, the project when the machine never
// named one, the default when nobody did.
func TestResolveReviewerGlobalWinsAndProjectIsTheFallback(t *testing.T) {
	global := review.Resolve(false,
		review.PartialConfig{Reviewer: "machine/reviewer", ReviewerSet: true},
		review.PartialConfig{Reviewer: "project/reviewer", ReviewerSet: true})
	if global.Config.Reviewer != "machine/reviewer" || global.Sources.Reviewer != review.SourceGlobal {
		t.Errorf("reviewer = %q from %q, want machine/reviewer from global", global.Config.Reviewer, global.Sources.Reviewer)
	}

	project := review.Resolve(false, review.PartialConfig{},
		review.PartialConfig{Reviewer: "project/reviewer", ReviewerSet: true})
	if project.Config.Reviewer != "project/reviewer" || project.Sources.Reviewer != review.SourceProject {
		t.Errorf("reviewer = %q from %q, want project/reviewer from project", project.Config.Reviewer, project.Sources.Reviewer)
	}

	none := review.Resolve(false, review.PartialConfig{}, review.PartialConfig{})
	if none.Config.Reviewer != "" || none.Sources.Reviewer != review.SourceDefault {
		t.Errorf("reviewer = %q from %q, want empty from the default", none.Config.Reviewer, none.Sources.Reviewer)
	}
}

// TestResolveLensModelLensLineThenReviewerThenSession: the one order every
// lens model is chosen in -the flag for this run, the lens's own line, the
// reviewer that fills the unnamed lenses, and the session last.
func TestResolveLensModelOrder(t *testing.T) {
	lenses := map[string]string{"risk": "lens/model"}
	cases := []struct {
		name     string
		flag     string
		lens     string
		reviewer string
		session  string
		want     string
	}{
		{"the flag wins everything", "flag/model", "risk", "reviewer/model", "session/model", "flag/model"},
		{"the lens line beats the reviewer", "", "risk", "reviewer/model", "session/model", "lens/model"},
		{"the reviewer fills the unnamed lens", "", "reliability", "reviewer/model", "session/model", "reviewer/model"},
		{"the session is the last resort", "", "reliability", "", "session/model", "session/model"},
		{"nobody declared one", "", "reliability", "", "", ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := review.ResolveLensModel(tt.flag, lenses, tt.reviewer, tt.lens, tt.session); got != tt.want {
				t.Errorf("ResolveLensModel(%q, %v, %q, %q, %q) = %q, want %q",
					tt.flag, lenses, tt.reviewer, tt.lens, tt.session, got, tt.want)
			}
		})
	}
}

// TestResolveSubagentModelGlobalWinsPerAgent: the subagent table resolves one
// agent at a time, like the lenses.
func TestResolveSubagentModelGlobalWinsPerAgent(t *testing.T) {
	got := review.Resolve(false,
		review.PartialConfig{Subagents: map[string]string{"worker": "machine/worker"}},
		review.PartialConfig{Subagents: map[string]string{"worker": "project/worker", "verify": "project/checker"}})
	if got.Config.Subagents["worker"] != "machine/worker" || got.Sources.Subagents["worker"] != review.SourceGlobal {
		t.Errorf("worker = %q from %q, want machine/worker from global", got.Config.Subagents["worker"], got.Sources.Subagents["worker"])
	}
	if got.Config.Subagents["verify"] != "project/checker" || got.Sources.Subagents["verify"] != review.SourceProject {
		t.Errorf("verify = %q from %q, want project/checker from project", got.Config.Subagents["verify"], got.Sources.Subagents["verify"])
	}
}

// TestResolveTimeoutsAndBudgetGlobalWinsAndAbsenceIsTheDefault: the three
// numbers globalize like the models, and a number nobody wrote reads as the
// shipped default, named as such.
func TestResolveTimeoutsAndBudgetGlobalWinsAndAbsenceIsTheDefault(t *testing.T) {
	got := review.Resolve(false,
		review.PartialConfig{MaxPromptKB: 64, MaxPromptKBSet: true, LensTimeout: 1200, LensTimeoutSet: true, CheckTimeout: 45, CheckTimeoutSet: true},
		review.PartialConfig{MaxPromptKB: 96, MaxPromptKBSet: true, LensTimeout: 900, LensTimeoutSet: true, CheckTimeout: 60, CheckTimeoutSet: true})
	if got.Config.MaxPromptKB != 64 || got.Sources.MaxPromptKB != review.SourceGlobal {
		t.Errorf("max_prompt_kb = %d from %q, want 64 from global", got.Config.MaxPromptKB, got.Sources.MaxPromptKB)
	}
	if got.Config.LensTimeout != 1200 || got.Sources.LensTimeout != review.SourceGlobal {
		t.Errorf("lens_timeout_s = %d from %q, want 1200 from global", got.Config.LensTimeout, got.Sources.LensTimeout)
	}
	if got.Config.CheckTimeout != 45 || got.Sources.CheckTimeout != review.SourceGlobal {
		t.Errorf("check_timeout_s = %d from %q, want 45 from global", got.Config.CheckTimeout, got.Sources.CheckTimeout)
	}

	none := review.Resolve(false, review.PartialConfig{}, review.PartialConfig{})
	if none.Config.CheckTimeout != review.DefaultCheckTimeout || none.Sources.CheckTimeout != review.SourceDefault {
		t.Errorf("check_timeout_s = %d from %q, want the default %d from default", none.Config.CheckTimeout, none.Sources.CheckTimeout, review.DefaultCheckTimeout)
	}
	if none.Config.MaxPromptKB != 0 || none.Sources.MaxPromptKB != review.SourceDefault {
		t.Errorf("max_prompt_kb = %d from %q, want 0 (no limit) from default", none.Config.MaxPromptKB, none.Sources.MaxPromptKB)
	}
	if none.Config.LensTimeout != 0 || none.Sources.LensTimeout != review.SourceDefault {
		t.Errorf("lens_timeout_s = %d from %q, want 0 (the shipped budget) from default", none.Config.LensTimeout, none.Sources.LensTimeout)
	}
}

// TestResolveProofTimeoutGlobalBeatsProjectAndAbsenceIsTheDefault: the proof
// budget globalizes like the sibling numbers, and a budget nobody wrote
// resolves to the shipped 1800 -what a full suite actually takes on a loaded
// machine- with the default named as its source (0498).
func TestResolveProofTimeoutGlobalBeatsProjectAndAbsenceIsTheDefault(t *testing.T) {
	got := review.Resolve(false,
		review.PartialConfig{ProofTimeout: 2400, ProofTimeoutSet: true},
		review.PartialConfig{ProofTimeout: 1200, ProofTimeoutSet: true})
	if got.Config.ProofTimeout != 2400 || got.Sources.ProofTimeout != review.SourceGlobal {
		t.Errorf("proof_timeout_s = %d from %q, want 2400 from global", got.Config.ProofTimeout, got.Sources.ProofTimeout)
	}

	projectOnly := review.Resolve(false, review.PartialConfig{},
		review.PartialConfig{ProofTimeout: 1200, ProofTimeoutSet: true})
	if projectOnly.Config.ProofTimeout != 1200 || projectOnly.Sources.ProofTimeout != review.SourceProject {
		t.Errorf("proof_timeout_s = %d from %q, want 1200 from project", projectOnly.Config.ProofTimeout, projectOnly.Sources.ProofTimeout)
	}

	none := review.Resolve(false, review.PartialConfig{}, review.PartialConfig{})
	if none.Config.ProofTimeout != review.DefaultProofTimeout || none.Sources.ProofTimeout != review.SourceDefault {
		t.Errorf("proof_timeout_s = %d from %q, want the default %d from default", none.Config.ProofTimeout, none.Sources.ProofTimeout, review.DefaultProofTimeout)
	}
	if review.DefaultProofTimeout != 1800 {
		t.Errorf("DefaultProofTimeout = %d, want the shipped 1800", review.DefaultProofTimeout)
	}
}

// TestResolveProofTimeoutExplicitZeroDeclaresTheShippedDefault: presence
// wins, exactly as the sibling numbers behave under 0495 — a global
// proof_timeout_s = 0 outranks the project's 1200 and resolves to the shipped
// default with the global layer as its source. The value follows
// check_timeout_s here, not lens_timeout_s: lens zero stays zero at
// resolution and the app layer applies its shipped budget, while check
// timeout normalizes zero to its default inside ResolveLayers — proof
// resolves 1800 the same way, so a resolved config never carries zero (0498).
func TestResolveProofTimeoutExplicitGlobalZeroDeclaresTheShippedDefault(t *testing.T) {
	got := review.Resolve(false,
		review.PartialConfig{ProofTimeout: 0, ProofTimeoutSet: true},
		review.PartialConfig{ProofTimeout: 1200, ProofTimeoutSet: true})
	if got.Config.ProofTimeout != review.DefaultProofTimeout || got.Sources.ProofTimeout != review.SourceGlobal {
		t.Errorf("proof_timeout_s = %d from %q, want the shipped default %d declared by the global zero",
			got.Config.ProofTimeout, got.Sources.ProofTimeout, review.DefaultProofTimeout)
	}

	projectZero := review.Resolve(false, review.PartialConfig{},
		review.PartialConfig{ProofTimeout: 0, ProofTimeoutSet: true})
	if projectZero.Config.ProofTimeout != review.DefaultProofTimeout || projectZero.Sources.ProofTimeout != review.SourceProject {
		t.Errorf("proof_timeout_s = %d from %q, want the shipped default %d declared by the project zero",
			projectZero.Config.ProofTimeout, projectZero.Sources.ProofTimeout, review.DefaultProofTimeout)
	}
}

// TestResolveKeepsChecksAndRetentionFromTheProject: the declared tools and
// the lifetimes never globalize in this step -they are the project's stack
// and the project's store, so the project layer carries them through even
// when the global layer decided everything else.
func TestResolveKeepsChecksAndRetentionFromTheProject(t *testing.T) {
	checks := []review.Check{{Name: "lint", Command: "lint ./...", Severity: review.Warning, Remedy: "fix it"}}
	got := review.Resolve(false,
		review.PartialConfig{Mode: review.ModeOn, ModeSet: true},
		review.PartialConfig{Checks: checks, KeepVerdicts: 3, KeepPrompts: 1})
	if len(got.Config.Checks) != 1 || got.Config.Checks[0].Name != "lint" {
		t.Errorf("checks = %+v, want the project's lint", got.Config.Checks)
	}
	if got.Config.KeepVerdicts != 3 || got.Config.KeepPrompts != 1 {
		t.Errorf("retention = %d/%d, want the project's 3/1", got.Config.KeepVerdicts, got.Config.KeepPrompts)
	}
}
