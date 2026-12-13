package delegate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/delegate"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// missionOptions is the common wiring for a complete mission: the delegated
// step of delegate_test's document, a writer reason, its trigger evidence and a
// bounded return.
func missionOptions(t *testing.T) (delegate.Options, fakeFiles) {
	t.Helper()
	opts, files := setup(t)
	opts.Reason = run.ReasonIndependentParallelism
	opts.Trigger = "two disjoint surfaces exceed one writer"
	opts.ReturnBound = 2000
	return opts, files
}

// TestPrepareMissionExportsTheCompleteContract: strict preparation returns the
// prompt and the route the run records, and the prompt carries every field a
// worker needs: role, reason, trigger, task, requirement, surfaces, commands,
// resolved skill paths and return bound.
func TestPrepareMissionExportsTheCompleteContract(t *testing.T) {
	t.Parallel()
	opts, files := missionOptions(t)

	prepared, result := delegate.PrepareMission(opts, files)
	if result.Code != delegate.CodeOK {
		t.Fatalf("PrepareMission: %s", result.Message)
	}
	if result.Prompt != prepared.Prompt {
		t.Error("the result and the prepared mission disagree on the prompt")
	}

	route := prepared.Route
	if route.Kind != run.RouteDelegated {
		t.Errorf("route kind = %q, want %q", route.Kind, run.RouteDelegated)
	}
	if route.Reason != run.ReasonIndependentParallelism {
		t.Errorf("route reason = %q, want %q", route.Reason, run.ReasonIndependentParallelism)
	}
	if route.Trigger != "two disjoint surfaces exceed one writer" {
		t.Errorf("route trigger = %q", route.Trigger)
	}
	if route.Mission == nil {
		t.Fatal("the delegated route carries no mission")
	}
	if route.Mission.Role != run.RoleWorker {
		t.Errorf("mission role = %q, want %q", route.Mission.Role, run.RoleWorker)
	}
	if route.Mission.ReturnBound != 2000 {
		t.Errorf("return bound = %d, want 2000", route.Mission.ReturnBound)
	}
	if !slices.Equal(route.Mission.Surfaces, opts.Surfaces) {
		t.Errorf("surfaces = %v, want %v", route.Mission.Surfaces, opts.Surfaces)
	}
	if !slices.Equal(route.Mission.Commands, opts.Commands) {
		t.Errorf("commands = %v, want %v", route.Mission.Commands, opts.Commands)
	}
	wantSkills := []string{`C:\skills\tests\SKILL.md`, `C:\skills\drive\SKILL.md`}
	if !slices.Equal(route.Mission.Skills, wantSkills) {
		t.Errorf("skills = %v, want %v", route.Mission.Skills, wantSkills)
	}

	for _, want := range []string{
		"# T1 · implementar el parser",
		"Task doc: " + opts.TaskDoc,
		"Role: worker",
		"Reason: independent-parallelism",
		"Trigger: two disjoint surfaces exceed one writer",
		"Return bound: 2000",
		"Requirement R1 (verbatim):",
		"> implementalo",
		"- config/config.go",
		"- config/config_test.go",
		"- go test ./...",
		"## Skills to load before work",
		`- C:\skills\tests\SKILL.md`,
		`- C:\skills\drive\SKILL.md`,
	} {
		if !strings.Contains(prepared.Prompt, want) {
			t.Errorf("the prompt does not carry %q:\n%s", want, prepared.Prompt)
		}
	}
}

// TestPreparedMissionOwnsItsContract: the prepared value is not a window into
// the caller's options. Changing the slices after preparation cannot move the
// route the run records or the prompt it prints.
func TestPreparedMissionOwnsItsContract(t *testing.T) {
	t.Parallel()
	opts, files := missionOptions(t)

	prepared, result := delegate.PrepareMission(opts, files)
	if result.Code != delegate.CodeOK {
		t.Fatalf("PrepareMission: %s", result.Message)
	}

	opts.Surfaces[0] = "somewhere/else.go"
	opts.Commands[0] = "go test ./somewhere"
	opts.Resolver = nil

	if !slices.Equal(prepared.Route.Mission.Surfaces, []string{"config/config.go", "config/config_test.go"}) {
		t.Errorf("the prepared surfaces moved with the caller's slice: %v", prepared.Route.Mission.Surfaces)
	}
	if !slices.Equal(prepared.Route.Mission.Commands, []string{"go test ./..."}) {
		t.Errorf("the prepared commands moved with the caller's slice: %v", prepared.Route.Mission.Commands)
	}
	if !strings.Contains(prepared.Prompt, "- config/config.go") {
		t.Error("the prepared prompt moved with the caller's slice")
	}
}

// TestPrepareMissionRefusesAnIncompleteOrUnsafeMission: every refusal leaves no
// partial prompt and no route behind. The message names the flag or the field
// the parent fixes, because guessing a mission is how a worker edits outside it.
func TestPrepareMissionRefusesAnIncompleteOrUnsafeMission(t *testing.T) {
	t.Parallel()

	replaceDoc := func(opts *delegate.Options, files fakeFiles, old, next string) {
		files[opts.TaskDoc] = []byte(strings.Replace(doc, old, next, 1))
	}

	cases := []struct {
		name   string
		mutate func(*delegate.Options, fakeFiles)
		want   string
	}{
		{
			name:   "missing reason",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Reason = "" },
			want:   "reason",
		},
		{
			name:   "blank reason",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Reason = "   " },
			want:   "reason",
		},
		{
			name:   "unknown reason",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Reason = "the file is big" },
			want:   "reason",
		},
		{
			name:   "missing trigger",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Trigger = "" },
			want:   "trigger",
		},
		{
			name:   "blank trigger",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Trigger = "  " },
			want:   "trigger",
		},
		{
			name:   "missing surfaces",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Surfaces = nil },
			want:   "surface",
		},
		{
			name:   "absolute surface",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Surfaces = []string{"/etc/passwd"} },
			want:   "surface",
		},
		{
			name:   "glob surface",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Surfaces = []string{"internal/**"} },
			want:   "glob",
		},
		{
			name:   "root surface",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Surfaces = []string{"."} },
			want:   "surface",
		},
		{
			name:   "traversal surface",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Surfaces = []string{"../outside"} },
			want:   "surface",
		},
		{
			name:   "duplicate surface",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Surfaces = append(opts.Surfaces, opts.Surfaces[0]) },
			want:   "twice",
		},
		{
			name:   "missing commands",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Commands = nil },
			want:   "command",
		},
		{
			name:   "blank command",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Commands = []string{""} },
			want:   "command",
		},
		{
			name:   "duplicate command",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Commands = append(opts.Commands, opts.Commands[0]) },
			want:   "twice",
		},
		{
			name:   "no resolved skill",
			mutate: func(opts *delegate.Options, files fakeFiles) { replaceDoc(opts, files, " · skills:tests,drive", "") },
			want:   "skill",
		},
		{
			name: "malformed resolved skill",
			mutate: func(opts *delegate.Options, _ fakeFiles) {
				opts.Resolver = fakeResolver{
					"tests": `C:\skills\tests\SKILL.md`,
					"drive": `C:\skills\drive\README.md`,
				}
			},
			want: "SKILL.md",
		},
		{
			name: "duplicate resolved skill",
			mutate: func(opts *delegate.Options, files fakeFiles) {
				replaceDoc(opts, files, "skills:tests,drive", "skills:tests,tests")
			},
			want: "twice",
		},
		{
			name:   "missing resolver",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Resolver = nil },
			want:   "resolver",
		},
		{
			name:   "a writer under a read-only reason",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Reason = run.ReasonMappingExploration },
			want:   "writer needs",
		},
		{
			name:   "a return bound of zero",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.ReturnBound = 0 },
			want:   "return bound",
		},
		{
			name:   "a return bound above the ceiling",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.ReturnBound = run.MaxReturnBound + 1 },
			want:   "return bound",
		},
		{
			name: "a dangling requirement citation",
			mutate: func(opts *delegate.Options, files fakeFiles) {
				replaceDoc(opts, files, "R1 · route:delegated", "R7 · route:delegated")
			},
			want: "R7",
		},
		{
			name:   "an inline step",
			mutate: func(opts *delegate.Options, _ fakeFiles) { opts.Step = "T2" },
			want:   "inline",
		},
		{
			name: "a verifier executor",
			mutate: func(opts *delegate.Options, files fakeFiles) {
				replaceDoc(opts, files, "route:delegated/odachi-worker", "route:delegated/odachi-verify")
			},
			want: "odachi-verify",
		},
		{
			name: "a reviewer executor",
			mutate: func(opts *delegate.Options, files fakeFiles) {
				replaceDoc(opts, files, "route:delegated/odachi-worker", "route:delegated/odachi-reviewer")
			},
			want: "odachi-reviewer",
		},
		{
			name: "a delegated step with no executor",
			mutate: func(opts *delegate.Options, files fakeFiles) {
				replaceDoc(opts, files, "route:delegated/odachi-worker", "route:delegated")
			},
			want: "agent",
		},
		{
			name: "an unknown executor",
			mutate: func(opts *delegate.Options, files fakeFiles) {
				replaceDoc(opts, files, "route:delegated/odachi-worker", "route:delegated/odachi-writer")
			},
			want: "odachi-writer",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts, files := missionOptions(t)
			tc.mutate(&opts, files)

			prepared, result := delegate.PrepareMission(opts, files)
			if result.Code != delegate.CodeBlocked {
				t.Fatalf("PrepareMission code = %d, want %d", result.Code, delegate.CodeBlocked)
			}
			if result.Prompt != "" || prepared.Prompt != "" {
				t.Error("a refused mission left a partial prompt")
			}
			if prepared.Route.Kind != "" || prepared.Route.Mission != nil {
				t.Error("a refused mission left a route behind")
			}
			if !strings.Contains(result.Message, tc.want) {
				t.Errorf("message %q does not name %q", result.Message, tc.want)
			}
		})
	}
}

// TestPrepareMissionNamesOnlyTheWriterReasonsWhenTheReasonIsMissing: this verb
// prepares a writer, so a parent who forgot --reason reads the writer reasons
// it accepts, not the explorer and per-action reasons it can never accept.
func TestPrepareMissionNamesOnlyTheWriterReasonsWhenTheReasonIsMissing(t *testing.T) {
	t.Parallel()
	opts, files := missionOptions(t)
	opts.Reason = ""

	_, result := delegate.PrepareMission(opts, files)
	if result.Code != delegate.CodeBlocked {
		t.Fatalf("PrepareMission code = %d, want %d", result.Code, delegate.CodeBlocked)
	}
	for _, want := range []string{
		string(run.ReasonIndependentParallelism),
		string(run.ReasonContextBackstop),
		string(run.ReasonBoundedStep),
	} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message %q does not name %q", result.Message, want)
		}
	}
	for _, unwanted := range []string{
		string(run.ReasonMappingExploration),
		string(run.ReasonPerActionVerification),
	} {
		if strings.Contains(result.Message, unwanted) {
			t.Errorf("message %q advertises %q, which this verb never accepts", result.Message, unwanted)
		}
	}
}

// TestRunKeepsTheLegacyPrompt: the existing application callers keep the prompt
// 0240 shipped. Only PrepareMission adds the mission contract, so a legacy
// caller that owns the mission rule itself is not broken by the new one.
func TestRunKeepsTheLegacyPrompt(t *testing.T) {
	t.Parallel()
	opts, files := setup(t)

	result := delegate.Run(opts, files)
	if result.Code != delegate.CodeOK {
		t.Fatalf("Run: %s", result.Message)
	}
	for _, want := range []string{
		"# T1 · implementar el parser",
		"Requirement R1 (verbatim):",
		"## Skills to load before work",
		`- C:\skills\tests\SKILL.md`,
	} {
		if !strings.Contains(result.Prompt, want) {
			t.Errorf("the legacy prompt does not carry %q:\n%s", want, result.Prompt)
		}
	}
	if strings.Contains(result.Prompt, "Role:") || strings.Contains(result.Prompt, "Return bound:") {
		t.Errorf("the legacy prompt grew the mission contract:\n%s", result.Prompt)
	}
}

// TestPrepareMissionAcceptsADirectorySurfaceWithTreeSemantics: a parent who
// names a tree with a trailing slash must not invent the file layout before it
// exists. The mission records the normalized directory, so the lease's
// surface+"/" prefix match fences every path under it, and the prompt says so.
func TestPrepareMissionAcceptsADirectorySurfaceWithTreeSemantics(t *testing.T) {
	t.Parallel()
	opts, files := missionOptions(t)
	opts.Surfaces = []string{"src/domain/"}

	prepared, result := delegate.PrepareMission(opts, files)
	if result.Code != delegate.CodeOK {
		t.Fatalf("PrepareMission: %s", result.Message)
	}
	if !slices.Equal(prepared.Route.Mission.Surfaces, []string{"src/domain"}) {
		t.Errorf("surfaces = %v, want the trailing slash normalized away", prepared.Route.Mission.Surfaces)
	}
	if want := "- src/domain (directory: any path under it)"; !strings.Contains(prepared.Prompt, want) {
		t.Errorf("the prompt does not carry %q:\n%s", want, prepared.Prompt)
	}
}

// TestPrepareMissionMarksAnExtensionlessSurfaceAsADirectory: the lease already
// fences a surface and everything below surface+"/", so a path with no
// file-looking suffix is a tree too and the prompt must read it as one.
func TestPrepareMissionMarksAnExtensionlessSurfaceAsADirectory(t *testing.T) {
	t.Parallel()
	opts, files := missionOptions(t)
	opts.Surfaces = []string{"src/domain"}

	prepared, result := delegate.PrepareMission(opts, files)
	if result.Code != delegate.CodeOK {
		t.Fatalf("PrepareMission: %s", result.Message)
	}
	if !slices.Equal(prepared.Route.Mission.Surfaces, []string{"src/domain"}) {
		t.Errorf("surfaces = %v, want the exact path unchanged", prepared.Route.Mission.Surfaces)
	}
	if want := "- src/domain (directory: any path under it)"; !strings.Contains(prepared.Prompt, want) {
		t.Errorf("the prompt does not carry %q:\n%s", want, prepared.Prompt)
	}
}

// TestPrepareMissionAcceptsBoundedStepForASequentialWriter: an ordinary step
// handed over bounded is neither parallel nor an emergency, so it needs its
// own writer reason instead of burning context-backstop as a wildcard.
func TestPrepareMissionAcceptsBoundedStepForASequentialWriter(t *testing.T) {
	t.Parallel()
	opts, files := missionOptions(t)
	opts.Reason = run.ReasonBoundedStep

	prepared, result := delegate.PrepareMission(opts, files)
	if result.Code != delegate.CodeOK {
		t.Fatalf("PrepareMission: %s", result.Message)
	}
	if prepared.Route.Reason != run.ReasonBoundedStep {
		t.Errorf("route reason = %q, want %q", prepared.Route.Reason, run.ReasonBoundedStep)
	}
	if !strings.Contains(prepared.Prompt, "Reason: bounded-step") {
		t.Errorf("the prompt does not carry the reason:\n%s", prepared.Prompt)
	}
}

// TestPrepareMissionRefusesAGlobSurfaceNamingTheDirectoryForm: a glob stays
// refused, but the refusal teaches the directory form that names the same
// tree, with the exact-path rule kept for files.
func TestPrepareMissionRefusesAGlobSurfaceNamingTheDirectoryForm(t *testing.T) {
	t.Parallel()
	for _, surface := range []string{"src/**", "*.go"} {
		opts, files := missionOptions(t)
		opts.Surfaces = []string{surface}

		_, result := delegate.PrepareMission(opts, files)
		if result.Code != delegate.CodeBlocked {
			t.Fatalf("surface %q: PrepareMission code = %d, want %d", surface, result.Code, delegate.CodeBlocked)
		}
		for _, want := range []string{"glob", "exact path", "directory", "trailing slash"} {
			if !strings.Contains(result.Message, want) {
				t.Errorf("surface %q: message %q does not name %q", surface, result.Message, want)
			}
		}
	}
}
