package delegate

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// PreparedMission is one delegation that passed strict preparation: the exact
// prompt the actor reads, the route the run records and the canonical task facts
// a managed grant binds. It owns every slice it carries, so changing the
// caller's Options afterwards cannot move the mission the run will enforce.
type PreparedMission struct {
	Prompt     string
	Route      run.Route
	TaskPath   string
	TaskDigest [sha256.Size]byte
	Step       taskdoc.Step
}

// missionAgent is the only executor this verb can prepare. A mission carries
// edit rights, so a verifier or reviewer is never handed one: that actor reads
// the frozen candidate and must not be able to move it.
const missionAgent = "odachi-worker"

// PrepareMission validates one delegated step into the exact mission a worker
// receives. It is the strict boundary the CLI uses: a missing reason, trigger,
// surface, command, resolved skill or return bound, a step delegated to any
// executor other than odachi-worker, a surface or command the domain refuses,
// and a requirement citation the document does not declare are all blocked
// before a single byte of prompt exists. The route it returns is the one
// `run.Route.Validate` accepts, so the printed delegation and the recorded run
// cannot disagree.
func PrepareMission(opts Options, files Files) (PreparedMission, Result) {
	loaded, result := load(opts, files)
	if result.Code != CodeOK {
		return PreparedMission{}, result
	}

	if problem := executorRefusal(loaded.step); problem != "" {
		return PreparedMission{}, blocked(problem)
	}

	if strings.TrimSpace(string(opts.Reason)) == "" {
		return PreparedMission{}, blocked(fmt.Sprintf("missing the delegation reason: pass --reason %s | %s | %s", run.ReasonIndependentParallelism, run.ReasonContextBackstop, run.ReasonBoundedStep))
	}
	if !opts.Reason.Valid() {
		return PreparedMission{}, blocked(fmt.Sprintf("the reason %q is not one of %s, %s, %s, %s or %s", opts.Reason,
			run.ReasonMappingExploration, run.ReasonIndependentParallelism, run.ReasonContextBackstop, run.ReasonBoundedStep, run.ReasonPerActionVerification))
	}
	if strings.TrimSpace(opts.Trigger) == "" {
		return PreparedMission{}, blocked(`missing the trigger: pass --trigger "<the evidence that launched this delegation>"`)
	}
	if len(opts.Surfaces) == 0 {
		return PreparedMission{}, blocked(`missing the surfaces: pass --surface <path> for every path the worker may edit`)
	}
	if len(opts.Commands) == 0 {
		return PreparedMission{}, blocked(`missing the verification commands: pass --command "<command>" for every command the worker runs`)
	}
	if opts.ReturnBound < 1 || opts.ReturnBound > run.MaxReturnBound {
		return PreparedMission{}, blocked(fmt.Sprintf("the return bound %d is outside 1..%d: pass --return-bound <1..%d>", opts.ReturnBound, run.MaxReturnBound, run.MaxReturnBound))
	}

	if loaded.step.Requirement != "" && !loaded.hasRequirement {
		return PreparedMission{}, blocked(fmt.Sprintf("the step cites requirement %s, which the task doc does not declare: fix the step or add the requirement", loaded.step.Requirement))
	}

	skills, problem := resolveMission(opts.Resolver, loaded.step.Skills)
	if problem != "" {
		return PreparedMission{}, blocked(problem)
	}

	// A directory surface's trailing slash is spelling, not storage: the
	// mission records the normalized path the lease fences, while the prompt
	// below is composed from what the parent wrote so the slash still reads
	// as a directory.
	surfaces := make([]string, len(opts.Surfaces))
	for i, surface := range opts.Surfaces {
		surfaces[i] = run.NormalizedSurface(surface)
	}
	mission := run.Mission{
		Role:        run.RoleWorker,
		Surfaces:    surfaces,
		Commands:    slices.Clone(opts.Commands),
		Skills:      skillPaths(skills),
		ReturnBound: opts.ReturnBound,
	}
	route := run.Route{
		Kind:    run.RouteDelegated,
		Reason:  opts.Reason,
		Trigger: opts.Trigger,
		Mission: new(mission),
	}
	if err := route.Validate(); err != nil {
		return PreparedMission{}, blocked("the delegation mission is refused: " + oneLine(err.Error()))
	}

	prompt := compose(loaded.taskPath, loaded.step, loaded.requirement, loaded.hasRequirement, opts.Surfaces, mission.Commands, skills, &route)
	return PreparedMission{
		Prompt:     prompt,
		Route:      route,
		TaskPath:   loaded.taskPath,
		TaskDigest: loaded.taskDigest,
		Step:       loaded.step,
	}, Result{Code: CodeOK, Prompt: prompt, Task: opts.TaskDoc}
}

// executorRefusal names the step this verb cannot prepare. The mission it
// composes is a worker mission, so the step's executor must be exactly
// odachi-worker: a blank, read-only or unknown executor would otherwise receive
// edit rights the plan never gave it.
func executorRefusal(step taskdoc.Step) string {
	agent := strings.TrimSpace(step.Agent)
	if agent == missionAgent {
		return ""
	}
	if agent == "" {
		return fmt.Sprintf("step %s is delegated with no agent: this verb prepares %s missions only, so name the worker with route:%s/%s", step.ID, missionAgent, taskdoc.RouteDelegated, missionAgent)
	}
	return fmt.Sprintf("step %s is delegated to %q, not %s: this verb prepares %s missions only, and no other executor may receive its edit rights", step.ID, agent, missionAgent, missionAgent)
}

// resolveMission resolves the craft a strict mission owes. Unlike the legacy
// prompt, a step that records no skill cannot produce a mission: a worker whose
// craft is missing cannot prove what it read.
func resolveMission(resolver Resolver, names []string) ([]skill, string) {
	if len(names) == 0 {
		return nil, "the step records no skill: fix the plan with --skill <name> so the worker reads its craft"
	}
	return resolve(resolver, names)
}

// skillPaths is the exact path of every resolved skill, in the order the step
// recorded them.
func skillPaths(skills []skill) []string {
	paths := make([]string, 0, len(skills))
	for _, resolved := range skills {
		paths = append(paths, resolved.path)
	}
	return paths
}
