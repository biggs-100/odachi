// Package init implements `odachi init`: the rules block in AGENTS.md —with the
// voice of the profile at hand as its last section—, the native agent that
// mirrors that block in the project, the door in the human's home that makes
// odachi available in any folder —opt-in, with --global—, the marked block in
// .gitignore that keeps the
// generated evidence out of the tree, the commit-msg hook that refuses a commit
// without a proof for the current tree, and the skills the agent reads — the
// curriculum in the project and the bootstrap skill in the human's home, so an
// agent can learn how to start a project in a folder where nothing exists yet.
//
// One voice, one owner. The profile (in odd/profile.toml, owned by `odachi
// start`) decides the ceremony and the voice; the block publishes it where every
// client reads it, the project agent mirrors the same block, and the home agent
// is the door that reads the project's block when there is one. init reads the
// profile only to know which voice to write, and never rewrites it.
//
// Every artifact is idempotent. A file that is already right is not rewritten, a
// file that exists is backed up before the rewrite (except .gitignore, whose
// block is additive and preserves every other byte), and a hook someone else
// wrote is never clobbered: the human gets the three lines to paste instead.
package init

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/app/adoption"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// Exit codes: the same two every verb uses when nothing needs a human answer.
const (
	// CodeOK means both halves are in place.
	CodeOK = 0
	// CodeBlocked means the job could not be finished and says why.
	CodeBlocked = 1
)

// The artifacts this command owns.
const (
	gitDir   = ".git"
	hookPath = ".git/hooks/commit-msg"
	// hookPathOld is where an older release kept the gate. pre-commit cannot see
	// the message, so a document-less change could never pass it; init retires
	// its own old hook instead of leaving two gates that disagree.
	hookPathOld = ".git/hooks/pre-commit"
)

// skillsCopy is the project's copy of the craft, spelled once: the adoption
// inference asks it and the refusal names it.
const skillsCopy = ".agents/skills"

// hookMarker names the hook as odachi's. A hook without it is somebody else's
// work and is never replaced.
const hookMarker = "# odachi: no commit with the gate red"

// hookMarkerOld is the marker written before the proof moved to the feature's
// close. It stays a read-only alias, like the Spanish one: the hook is still
// odachi's and is rewritten in place, so an existing project does not have to paste
// the lines by hand.
const hookMarkerOld = "# odachi: no commit without a proof for this tree"

// hookMarkerES is the marker written before the English migration. It stays a
// read-only alias: the hook is still odachi's and gets rewritten in place, so an
// existing project does not have to paste the lines by hand.
const hookMarkerES = "# odachi: no se commitea sin prueba de este árbol"

// hookFor is the hook itself. It calls this binary by absolute path when the
// binary is not on PATH, because a downloaded binary is the normal case for a
// beginner and a hook that says "command not found" blocks every commit without
// explaining anything. If that path later stops existing it falls back to
// `odachi` from PATH, and the last line stays the rule: no commit without a
// green check.
//
// The hook reads the feature number from a feat/NNNN-slug branch only
// (feat/0373-slug -> 0373) and passes it as --feature only when the document
// odd/tasks/0373-*.md is in the index the commit will carry, the same snapshot
// `check --message` reads: a document only on disk or removed from the index
// names no feature, and the hook keeps the command it always ran. The number
// loses its leading zeros because the flag parses an int: 0373 would be read as
// an octal literal; the document is still looked up under the padded name it is
// stored with. A branch like release/2026-11 names no feature at all, and the
// hook never names a base: a raw fork-point SHA would become the change base and
// disarm the default-branch refusal.
func hookFor(exe string) string {
	if exe == "" {
		exe = "odachi"
	}
	return "#!/bin/sh\n" + hookMarker +
		"\n# ODACHI_BIN selects the current tree binary (for example a build of this branch); otherwise odachi is used." +
		"\nODACHI=\"${ODACHI_BIN:-}\"" +
		"\nif [ -z \"$ODACHI\" ]; then ODACHI='" + exe + "'; fi" +
		"\nif ! command -v \"$ODACHI\" >/dev/null 2>&1; then ODACHI=odachi; fi" +
		"\nFEATURE=$(git rev-parse --abbrev-ref HEAD 2>/dev/null | sed -n 's#^feat/\\([0-9][0-9][0-9][0-9]\\)[-_].*#\\1#p')" +
		"\nFEATURE_ARG=$(printf '%s' \"$FEATURE\" | sed 's#^0*##')" +
		"\nif [ -n \"$FEATURE\" ] && git ls-files --cached \"odd/tasks/$FEATURE-*.md\" | grep -q .; then" +
		"\n\"$ODACHI\" check --message \"$1\" --quiet --feature \"$FEATURE_ARG\" || exit 1" +
		"\nelse" +
		"\n\"$ODACHI\" check --message \"$1\" --quiet || exit 1" +
		"\nfi\n"
}

// Options is one `odachi init` invocation.
type Options struct {
	Dir string
	// Exe is how the hook reaches this binary. Empty means `odachi` from PATH.
	Exe string
	// PathMissing says a shell cannot run `odachi` by name. The rules block this
	// command writes tells the agent to run exactly that command, so an
	// unreachable name makes every rule unexecutable while the hook still works
	// from its absolute path. init says so instead of reporting a clean install.
	PathMissing bool
	// Profiles is the profile at hand, read and not inferred. nil means the
	// tool's default audience: novato.
	Profiles Profiles
	// Review renders the review policy a project is born with. nil writes
	// nothing: a caller that only wants the rules and the hook says so with a
	// nil port, the way it says it with a nil Home.
	Review ReviewConfig
	// Agents is the client selection this run was asked for. Empty means "the
	// stored one, or both": a plain init after `--agents opencode` must not
	// bring the other client back.
	Agents string
	// Models is the model this run was told to write for a client, as
	// `--model <client>=<model>`. The flag names a client explicitly, so a model
	// is written whatever --agents says, and only for the clients it names.
	Models map[string]string
	// SubagentModels is the model each generated subagent was assigned, by
	// short name: the table odd/review.toml's [subagents] carries, or the one
	// --subagent-model named. A subagent with no entry renders exactly as it
	// did before assignments existed (0490).
	SubagentModels map[string]string
	// AgentSelection is the store of that choice. nil behaves like a project
	// without a file: both clients, and nothing written.
	AgentSelection AgentSelection
	// Home resolves the human's home, where the global agent lives. nil means
	// this run does not install the global half (tests that only care about the
	// project); the binary always passes an adapter.
	Home Home
	// Global says this run installs the door of the home. The CLI always asks for
	// it since 0242: an agent lives only in the home, and the project keeps the
	// rules and the plan. The field stays because a caller that wires no home -the
	// tests that only care about the project- must still be able to say so.
	Global bool
	// Skills is where this run was asked to put the craft. Empty means "the
	// stored one, the copy already here, or the machine": a plain init keeps the
	// choice the project recorded, and a project with no copy and no choice gets
	// one copy per machine.
	Skills string
	// DryRun is the rehearsal: the run reads the machine and reports every file
	// it would write, and writes none. Only `setup` sets it -the verb a machine
	// refresh runs- and an init that ignored it would be a flag that lies.
	DryRun bool
	// Existing says this repository already has a commit: an older project may
	// carry odachi's tracked artifacts; a new repository does not.
	Existing bool
	// External says the repository uses the Engram project store: init installs
	// the global guidance and never writes AGENTS.md, .gitignore or
	// .gitattributes into the worktree.
	External bool
	// BinDir is the folder holding this binary, which `odachi setup` may put
	// on PATH in the shell startup file. Empty skips that write.
	BinDir string
	// GOOS is the platform that decides whether a shell startup file exists:
	// Windows keeps PATH in the user environment and install.ps1 owns it.
	GOOS string
	// Shell, ZDotDir and XDGConfigHome are the shell facts that choose the
	// startup file: SHELL, ZDOTDIR and XDG_CONFIG_HOME. They travel as values
	// so tests can pin every shell on every OS.
	Shell         string
	ZDotDir       string
	XDGConfigHome string
}

// AgentSelection is the selection port: the choice a project recorded, when
// there is one, and the canonical bytes that write it. It is a port and not a
// read of the TOML here because the domain owns the names and the adapter owns
// the format.
type AgentSelection interface {
	// Written returns the stored choices, or an empty Store when there is no
	// file.
	Written(dir string) (persona.Store, error)
	// Target names the file the selection lives in: the absolute path to write,
	// and the label a human reads. The file is in the clone's store, so the app
	// cannot build it from the project root.
	Target(dir string) (path, label string, err error)
	// Render turns the choices into the bytes of the store.
	Render(store persona.Store) ([]byte, error)
}

// Home is the port that answers where the human lives. The global agent is the
// door of every folder, so `init` writes it once per machine; the app never
// touches os.
type Home interface {
	Home() (string, error)
}

// Profiles is the profile port, one question wide: which profile did the human
// write down, if any? Written returns the profile named in odd/profile.toml
// and an empty name when there is no file. It is a port and not a read of the
// TOML here because the domain owns the names and the adapter owns the format,
// and because init must not infer a profile: inference is a guess about a person
// and the voice is a decision.
type Profiles interface {
	Written(dir string) (name string, err error)
}

// ReviewConfig is the review policy port: the bytes of a file that asks for the
// verdict, and whether a file -the one just seeded or one the project already
// has- names a model for any lens. A port and not a render here for the same
// reason as Profiles: the domain owns the mode, the adapter owns the format, and
// init must not carry a second copy of either -reading the lenses out of a
// human's TOML here would be exactly that copy.
type ReviewConfig interface {
	Default() ([]byte, error)
	// HasLensModels reports whether data names a model for at least one lens. A
	// file that does not parse names none the caller can trust, so it reports
	// false rather than failing a run whose job -keeping that file- is done.
	HasLensModels(data []byte) bool
}

// Files is the disk port: enough to read, back up and replace the two files,
// and to make the hook executable.
type Files interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
	Write(path string, data []byte) error
	Backup(path string) (string, error)
	Remove(path string) error
	MakeExecutable(path string) error
	// ProfileState says whether a shell startup file may be edited safely:
	// "absent" or "file", or the reason it must not be touched ("symlink",
	// "not a regular file", "read-only").
	ProfileState(path string) (string, error)
	// WriteProfile replaces a shell startup file keeping the mode an existing
	// file already has, so a private profile is never widened; a new file is
	// created with the adapter's default mode.
	WriteProfile(path string, data []byte) error
}

// Result is what the CLI prints and exits with. It has the same shape as the
// other verbs; Next names the command that finishes a blocked run, and SkillDests
// and PersonaDests are what the two generated halves wrote, so `--json` can carry
// the destinations too.
type Result struct {
	Code         int
	Message      string
	Next         string
	Lines        []string
	Files        []string
	SkillDests   []SkillDest
	PersonaDests []PersonaDest
	// DryRun says this run was a rehearsal: the files above are the ones it would
	// write. A machine reading the payload cannot tell a plan from a fact
	// otherwise, and the two look identical by design.
	DryRun bool
}

// Run performs one `odachi init`.
func Run(opts Options, files Files, skills Skills) Result {
	r := &runner{dir: opts.Dir, files: files, skills: skills, profiles: opts.Profiles, agentSelection: opts.AgentSelection, home: opts.Home, review: opts.Review}
	if r.dir == "" {
		r.dir = "."
	}

	hasGit, err := r.files.Exists(filepath.Join(r.dir, gitDir))
	if err != nil {
		return blocked("could not check " + gitDir + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
	}
	if !hasGit {
		// No repository means nowhere to install the hook. Writing only the
		// AGENTS.md half would report success for a job that is half done.
		return blocked("there is no " + gitDir + " in this directory: cannot install the hook " + hookPath + "; run git init and run odachi init again")
	}

	selection, clients, problem := r.resolveAgents(opts.Agents)
	if problem != nil {
		return *problem
	}
	r.selection = selection
	r.clients = clients
	// The model flag is checked before any write: a typo in a client name or a
	// value that is not an identifier is a question about the command, not a
	// half-finished install.
	models, err := NormalizeModels(opts.Models)
	if err != nil {
		return blocked("the model flag is not valid: " + oneLine(err.Error()) +
			"; run odachi init --model opencode=<id>, --model claude=<id> or --model commandcode=<id>")
	}
	// The subagent assignments are checked before the first write for the same
	// reason: a name that is not a subagent is a question about the command.
	subagentModels, err := review.NormalizeSubagentModels(opts.SubagentModels)
	if err != nil {
		return blocked("the subagent model flag is not valid: " + oneLine(err.Error()) +
			"; run odachi init --subagent-model worker=<id>")
	}
	r.subagentModels = subagentModels
	// The footprint is an inference, and an inference may not be drawn from a
	// question odachi did not get an answer to: the facts are read here, before the
	// first byte, and a failed read stops the run naming the path.
	facts, problem := r.footprint(opts.Existing)
	if problem != nil {
		return *problem
	}
	r.minimal = facts.Craft()
	r.adoptAgent = facts.Agent()
	// Where the craft lives is one decision, and the package that owns the adoption
	// answers it: `role` and `doctor` ask the same question about the same project.
	r.skillsScope, r.skillsSource = facts.Scope(opts.Skills)
	// The store records decisions, never inferences. A flag names one, and only
	// the flags are written when the footprint was inferred: otherwise the next
	// plain init would read a choice nobody made.
	r.persistSkills = r.skillsScope
	if r.minimal {
		if strings.TrimSpace(opts.Skills) == "" {
			r.persistSkills = r.storedSkills
		}
	}

	if opts.External {
		r.voiceName = r.voice()
		r.lines = append(r.lines, "repository files: skipped (AGENTS.md, .gitignore and .gitattributes stay untouched; the odachi guidance lives in the user-level agent files)")
	} else {
		if problem := r.writeAgents(); problem != nil {
			return *problem
		}
		if r.voiceNote != "" {
			r.lines = append(r.lines, r.voiceNote)
		}
		if problem := r.writeIgnore(); problem != nil {
			// The rules block may already be written: report it, so the human knows
			// exactly how much of the job is done.
			problem.Files = append([]string{}, r.changed...)
			return *problem
		}
		if problem := r.writeAttributes(); problem != nil {
			problem.Files = append([]string{}, r.changed...)
			return *problem
		}
	}
	if problem := r.installHook(opts.Exe); problem != nil {
		// The rules block may already be written: report it, so the human knows
		// exactly how much of the job is done.
		problem.Files = append([]string{}, r.changed...)
		return *problem
	}
	if problem := r.writeAgentStore(opts.Agents != "" || opts.Skills != ""); problem != nil {
		// The hook and the rules block are already in place: report how much of
		// the job is done instead of pretending nothing happened.
		problem.Files = append([]string{}, r.changed...)
		return *problem
	}
	// A project is born with the review on: the switch is a file, and a file that
	// already exists is the human's decision, never init's to overwrite.
	if problem := r.writeReview(); problem != nil {
		problem.Files = append([]string{}, r.changed...)
		return *problem
	}
	r.skipProjectPersonas()
	// The home gets the door that appears in every other folder, and only when the
	// human asked for it with --global. A home that cannot be written is pending,
	// never a failed project.
	if opts.Global {
		r.installGlobalPersonas()
		r.installOpenCodeDefault()
		r.installDesignPlugin()
	} else {
		r.lines = append(r.lines, "global door: I did not install it (it is opt-in); odachi init --global puts it in the home and odachi shows up in any folder")
	}

	// The model flag names a client explicitly, so it is written whether or not
	// this run installed the door. The flag is the decision; --agents is not.
	r.installClientModels(models)

	r.installSkills()

	// Nothing here is broken: an earlier version wrote one persona file per
	// client, they are still on disk, and the human is the one who decides
	// whether they go. One line says what they are, not what to do with them.
	r.reportLeftovers()

	if opts.PathMissing {
		r.lines = append(r.lines, pathWarning(opts.Exe)...)
	}

	return r.result()
}

// resolveAgents knows which clients receive the native agent. The flag wins; a
// run without it keeps the stored choice, and a project with no file keeps both,
// the behavior every existing project already had.
func (r *runner) resolveAgents(requested string) (string, []persona.Client, *Result) {
	if r.agentSelection != nil {
		stored, err := r.agentSelection.Written(r.dir)
		if err != nil {
			problem := blocked("could not read " + persona.SelectionPath + ": " + oneLine(err.Error()) +
				"; fix the file or run odachi init --agents both")
			return "", nil, &problem
		}
		r.storedSelection = stored.Agents
		r.storedProject = stored.ProjectAgents
		r.storedSkills = stored.Skills
	}

	value := strings.TrimSpace(requested)
	if value == "" {
		value = r.storedSelection
	}
	selection, clients, err := persona.ResolveSelection(value)
	if err != nil {
		problem := blocked("the client selection is not valid: " + oneLine(err.Error()) +
			"; run odachi init --agents both")
		return "", nil, &problem
	}
	return selection, clients, nil
}

// effectiveSkills is the same rule for the other half of the store: an absent
// scope is the machine, the answer this tool installs since 0242.
func effectiveSkills(store persona.Store) persona.Store {
	if store.Skills == "" {
		store.Skills = persona.SkillsHome
	}
	return store
}

// footprint gathers the adoption's facts through this run's own ports and asks the
// one package that says what they mean together. A check that fails is not an
// answer -"the craft is not here" and "I could not look" are different facts, and
// one of them installs the wrong footprint- so a failed read stops the run before
// it writes anything, naming the path.
func (r *runner) footprint(existing bool) (adoption.Facts, *Result) {
	facts, err := adoption.Read(adoption.Reader{
		Lives: func() (bool, error) { return existing, nil },
		CraftHere: func() (bool, error) {
			found, err := r.files.Exists(filepath.Join(r.dir, filepath.FromSlash(skillsCopy)))
			if err != nil {
				return false, fmt.Errorf("could not check %s: %s", skillsCopy, oneLine(err.Error()))
			}
			return found, nil
		},
		AgentHere: r.agentFileHere,
		Stored: func() (persona.Store, error) {
			return persona.Store{Skills: r.storedSkills, ProjectAgents: r.storedProject}, nil
		},
	})
	if err != nil {
		problem := blocked(err.Error() + "; check the permissions and run odachi init again")
		return adoption.Facts{}, &problem
	}
	return facts, nil
}

// agentFileHere says the project already carries the native agent a client reads,
// even if it never carried the craft: an old `--skills home` install leaves exactly
// that split. The signal is the file, never the folder -a repository that uses
// OpenCode or Claude for its own settings has the folder and no agent of ours- so
// the craft's inference does not decide the agent half. A file it could not look at
// is not a file that is absent: the read fails with the path.
func (r *runner) agentFileHere() (bool, error) {
	for _, client := range persona.Clients() {
		file, ok := persona.FilesFor(client.Agent, "")
		if !ok || file.Path == "" {
			continue
		}
		found, err := r.files.Exists(filepath.Join(r.dir, filepath.FromSlash(file.Path)))
		if err != nil {
			return false, fmt.Errorf("could not check %s: %s", file.Path, oneLine(err.Error()))
		}
		if found {
			return true, nil
		}
	}
	return false, nil
}

// resolveSkillsScope decided where the craft lives. It is persona's decision now
// (persona.SkillsScope), because `role` asks the same question about the same
// project and a second copy of the rule would let the two disagree.

// skillsFromSetup is the fifth answer to "who decided where the craft goes", and
// the only one `setup` can give: before a project exists the home is the only
// place a skill can live, so the verb does not weigh any facts.
const skillsFromSetup = "setup"

// writeAgentStore persists the choice only when someone made it: an explicit
// flag, or a store that already exists. A project that never chose keeps no file
// and both clients, so the default install gains no new artifact.
func (r *runner) writeAgentStore(explicit bool) *Result {
	// decided is what may be written; want is the same answer with the absent
	// keys read as their defaults, which is how two stores are compared without
	// rewarding a file for saying aloud what its silence already says.
	decided := persona.Store{Agents: r.selection, ProjectAgents: r.storedProject, Skills: r.persistSkills}
	want := effectiveSkills(decided)
	stored := effectiveSkills(persona.Store{Agents: r.storedSelection, ProjectAgents: r.storedProject, Skills: r.storedSkills})
	if !explicit && r.storedSelection == "" {
		return nil
	}
	if stored == want {
		parts := []string{r.selection}
		if want.ProjectAgents != "" {
			parts = append(parts, want.ProjectAgents)
		}
		parts = append(parts, want.Skills)
		r.lines = append(r.lines, persona.SelectionPath+": "+strings.Join(parts, ", ")+", unchanged")
		return nil
	}
	if r.agentSelection == nil {
		// A caller that wired no store (the tests that only care about the
		// project) has nowhere to record the choice; the run still honors it.
		return nil
	}

	data, err := r.agentSelection.Render(decided)
	if err != nil {
		problem := blocked("could not build " + persona.SelectionPath + ": " + oneLine(err.Error()) +
			"; run odachi init --agents " + r.selection + " again")
		return &problem
	}

	path, label, err := r.agentSelection.Target(r.dir)
	if err != nil {
		problem := blocked("could not find the clone's store: " + oneLine(err.Error()) +
			"; run odachi init --agents " + r.selection + " again")
		return &problem
	}
	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked("could not check " + persona.SelectionPath + ": " + oneLine(err.Error()) +
			"; check the permissions and run odachi init --agents " + r.selection + " again")
		return &problem
	}
	if exists {
		if _, err := r.files.Backup(path); err != nil {
			problem := blocked("could not back up " + persona.SelectionPath + " before rewriting it: " + oneLine(err.Error()) +
				"; check the permissions and run odachi init --agents " + r.selection + " again")
			return &problem
		}
	}
	if err := r.files.Write(path, data); err != nil {
		problem := blocked("could not write " + persona.SelectionPath + ": " + oneLine(err.Error()) +
			"; check the permissions and run odachi init --agents " + r.selection + " again")
		return &problem
	}

	r.changed = append(r.changed, label)
	r.lines = append(r.lines, label+": saved the choice "+r.selection+"; the other clients files are not touched")
	return nil
}

// sessionJudgesWarning is said when the policy this run leaves behind names no
// model for any lens: the session model -the builder's own- will judge every
// lens. The gate says the same thing at the close, minutes and paid draws later,
// in the gate's own phrase; init is the cheap moment to say it, while choosing a
// judge costs nothing but a line in [lenses]. The choice stays the human's: init
// seeds no model, it only names who judges until one is written.
const sessionJudgesWarning = "the session model will judge every lens unless [lenses] names another model: a second reading, not a second opinion"

// writeReview seeds odd/review.toml silent on the switch and the models:
// since 0495 those are the machine's layer to decide, and a born project
// inherits them (or the shipped on). The file still exists on purpose -it
// carries what stays per-project, the retention and any declared checks-
// and a project that already has one is never met by this code: the file
// is the human's decision, so an existing one is kept byte for byte and
// the run says so.
func (r *runner) writeReview() *Result {
	if r.review == nil {
		return nil
	}

	name := filepath.ToSlash(layout.Review)
	path := filepath.Join(r.dir, layout.Review)
	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked("could not check " + name + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}
	if exists {
		r.lines = append(r.lines, name+": kept; the review switch is the human's, and init does not rewrite it")
		// A kept policy that names its judges owes no warning; one that does not
		// is read -never rewritten- so the same warning the seeded file earns is
		// said, and a read that fails keeps the run as it was before the warning
		// existed: the file is kept and nothing else is claimed about it.
		if data, err := r.files.Read(path); err == nil && !r.review.HasLensModels(data) {
			r.lines = append(r.lines, name+": "+sessionJudgesWarning)
		}
		return nil
	}

	data, err := r.review.Default()
	if err != nil {
		problem := blocked("could not write the review policy: " + oneLine(err.Error()) + "; run odachi review mode on after odachi init")
		return &problem
	}
	if err := r.files.Write(path, data); err != nil {
		problem := blocked("could not write " + name + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}
	r.changed = append(r.changed, name)
	r.lines = append(r.lines, name+": seeded without a switch or models; the review follows ~/.odachi/review.toml when it decides, else on: a non-passive close requires a verdict and a named risk requires verification; odachi review mode off makes both optional")
	if !r.review.HasLensModels(data) {
		r.lines = append(r.lines, name+": "+sessionJudgesWarning)
	}
	return nil
}

// pathWarning is the half-broken install: the hook works from the absolute path,
// the rules do not work at all. It names the folder to add, because "put it on
// the PATH" is the kind of advice that leaves a beginner exactly where they were.
func pathWarning(exe string) []string {
	lines := []string{
		"odachi is not on your PATH: the AGENTS.md block asks the agent to run `odachi`, and it will not be able to",
	}
	if dir := filepath.Dir(exe); exe != "" && dir != "." && dir != string(filepath.Separator) {
		return append(lines, "the hook still works because it uses the absolute path; add that folder to the PATH (in sh: export PATH=\""+dir+":$PATH\")")
	}
	return append(lines, "the hook still works because it uses the absolute path; add the folder where you installed odachi to the PATH and run odachi init again")
}

// runner holds what one run touched and what it reports.
type runner struct {
	dir            string
	files          Files
	skills         Skills
	profiles       Profiles
	agentSelection AgentSelection
	home           Home
	review         ReviewConfig
	changed        []string
	lines          []string
	// storedSelection is what the project had before this run: empty means no
	// file and both clients. selection is what this run resolved, and clients is
	// the filtered table every persona write uses.
	storedSelection string
	selection       string
	clients         []persona.Client
	// storedProject is the key an older release wrote; it is carried through so a
	// run never rewrites a file to drop it. Nothing reads it to decide what to
	// write: the project gets no agent file any more.
	storedProject string
	// storedSkills and skillsScope are the same pair for the craft: where the
	// store said the skills live and what this run decided. skillsSource says who
	// decided, so the output names where the answer came from.
	storedSkills string
	skillsScope  string
	skillsSource string
	// dryRun is the rehearsal: every writer still compares, and the lines say
	// "would write" because no byte moved. It is the runner's job and not the
	// Files port's: a port that silently swallowed a write would hide the report.
	dryRun bool
	// minimal is the answer this run derived from the footprint: the project never
	// chose, nothing of odachi's footprint is here yet, and the machine is where the
	// craft lives.
	minimal bool
	// adoptAgent is the agent half's own inference: a repository that already
	// lives, no choice recorded about its agent, and no agent file here. It does
	// not read the craft's answer, because a project that keeps its copy is not
	// a project that asked for the mirrors.
	adoptAgent bool
	// persistSkills is what a store may record: the resolved answer, except under
	// an inference, where only a flag counts.
	persistSkills string
	// absent is what detection did not find: a client whose config folder is not
	// in this home. It is reported, because an installer that stays quiet about a
	// client looks like it forgot one.
	absent []string
	// unchecked is what detection could not look at: a read that failed, which is
	// not the same thing as a client that is not here.
	unchecked []string
	// voiceNote is the sentence for a profile init could not read or name: the
	// block still gets the default voice, and the human learns why.
	voiceNote string
	// voiceName is the voice the block and the native agent were written with,
	// resolved once so the two surfaces cannot disagree.
	voiceName string

	// The skills half. skillFiles are the display paths this run wrote, kept
	// apart from changed because the summary names the project artifacts and
	// not forty-nine files.
	skillDests   []SkillDest
	skillLabels  []string
	skillFiles   []string
	skillBlocked string
	skillNext    string
	skillFatal   bool

	// The persona half: the same split between what a human reads (dirs) and
	// what --json carries (files), for the same reason.
	personaDests  []PersonaDest
	personaLabels []string
	personaFiles  []string
	// homePending is the sentence for a home that could not take the global
	// agent. It is said in the message and never changes the exit code.
	homePending string
	// subagentModels are the assignments the global subagent files declare,
	// resolved once so every client renders the same table (0490).
	subagentModels map[string]string
}

// installHook installs the commit-msg hook, keeps odachi's own hook up to date,
// and refuses to replace a hook someone else wrote.
func (r *runner) installHook(exe string) *Result {
	path := filepath.Join(r.dir, hookPath)
	hook := hookFor(exe)

	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked("could not check " + hookPath + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}

	if exists {
		data, err := r.files.Read(path)
		if err != nil {
			problem := blocked("could not read " + hookPath + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
			return &problem
		}

		if !strings.Contains(string(data), hookMarker) && !strings.Contains(string(data), hookMarkerOld) && !strings.Contains(string(data), hookMarkerES) {
			problem := foreignHook(exe)
			return &problem
		}
		if string(data) == hook {
			r.lines = append(r.lines, hookPath+": unchanged")
			return r.retireOldHook()
		}

		if _, err := r.files.Backup(path); err != nil {
			problem := blocked("could not back up " + hookPath + " before rewriting it: " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
			return &problem
		}
	}

	if err := r.files.Write(path, []byte(hook)); err != nil {
		problem := blocked("could not write " + hookPath + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}
	if err := r.files.MakeExecutable(path); err != nil {
		problem := blocked("could not make executable " + hookPath + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}

	r.changed = append(r.changed, hookPath)
	r.lines = append(r.lines, hookPath+": installed")
	return r.retireOldHook()
}

// retireOldHook removes the gate an older release wrote at pre-commit, now that
// commit-msg carries it. A hook somebody else wrote is named and left alone: it
// is the human's, and init never deletes work it did not write.
func (r *runner) retireOldHook() *Result {
	path := filepath.Join(r.dir, hookPathOld)

	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked("could not check " + hookPathOld + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}
	if !exists {
		return nil
	}
	data, err := r.files.Read(path)
	if err != nil {
		problem := blocked("could not read " + hookPathOld + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}
	if !strings.Contains(string(data), hookMarker) && !strings.Contains(string(data), hookMarkerOld) && !strings.Contains(string(data), hookMarkerES) {
		r.lines = append(r.lines, hookPathOld+": left alone, it is not odachi's")
		return nil
	}
	// The marker travels with the snippet init tells a human to paste inside their
	// own hook, so a match is not ownership: a line odachi never writes keeps the
	// file. Only the hook odachi wrote, line by line, is retired.
	if !ownGate(string(data)) {
		r.lines = append(r.lines, hookPathOld+": left alone, it has lines odachi did not write")
		return nil
	}
	// The old hook is not versioned and may carry a human's own checks; the copy
	// is the difference between a move and a loss.
	if _, err := r.files.Backup(path); err != nil {
		problem := blocked("could not back up " + hookPathOld + " before removing it: " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}

	if err := r.files.Remove(path); err != nil {
		problem := blocked("could not remove " + hookPathOld + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
		return &problem
	}
	r.changed = append(r.changed, hookPathOld)
	r.lines = append(r.lines, hookPathOld+": removed, the gate lives in "+hookPath)
	return nil
}

// ownGate reports whether every line of a hook is one odachi writes. A human's
// hook that pasted odachi's snippet inside it carries the marker but keeps its
// own lines, and one of those is enough to make the file the human's.
func ownGate(content string) bool {
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "", line == "#!/bin/sh":
		case line == hookMarker, line == hookMarkerOld, line == hookMarkerES:
		case strings.HasPrefix(line, "ODACHI="):
		case line == `[ -x "$ODACHI" ] || ODACHI=odachi`:
		case line == `ODACHI="${ODACHI_BIN:-}"`:
		case strings.HasPrefix(line, `if [ -z "$ODACHI" ]; then ODACHI='`):
		case line == `if ! command -v "$ODACHI" >/dev/null 2>&1; then ODACHI=odachi; fi`:
		case strings.HasPrefix(line, "# ODACHI_BIN selects"):
		case strings.HasPrefix(line, "FEATURE="), strings.HasPrefix(line, "FEATURE_ARG="):
		// The guard line changed after the branch-parity fix; every shape stays
		// odachi's, because a hook written by an older release is retired here and
		// must not be mistaken for a human's. The current shape proves the
		// document in the staged index; the older one read the worktree.
		case line == `if [ -n "$FEATURE" ]; then`,
			line == `if [ -n "$FEATURE" ] && ls odd/tasks/"$FEATURE"-*.md >/dev/null 2>&1; then`,
			line == `if [ -n "$FEATURE" ] && git ls-files --cached "odd/tasks/$FEATURE-*.md" | grep -q .; then`,
			line == "else", line == "fi":
		case strings.HasPrefix(line, `"$ODACHI" check`):
		default:
			return false
		}
	}
	return true
}

// foreignHook is the refusal: the three lines to paste, and nothing touched.
func foreignHook(exe string) Result {
	message := "there is already " + hookPath + " and it is not odachi's: I did not overwrite it; paste these lines inside your hook and run odachi init again"
	lines := []string{message, ""}
	lines = append(lines, strings.Split(strings.TrimRight(hookFor(exe), "\n"), "\n")...)
	lines = append(lines, "", "next: odachi init")
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Next:    "odachi init",
		Lines:   lines,
	}
}

// result reports what changed. A rerun that changed nothing says so instead of
// claiming work it did not do, skills included.
func (r *runner) result() Result {
	// The rehearsal says so first, before any destination: a line list that opens
	// with "would write" and never says "dry run" reads like a report of work done.
	if r.dryRun {
		notice := "dry run: this is what odachi setup would write, and it writes nothing"
		if len(r.changed) == 0 && len(r.skillFiles) == 0 && len(r.personaFiles) == 0 {
			notice = "dry run: nothing to write, this machine is already current"
		}
		r.lines = append([]string{notice}, r.lines...)
	}

	files := append(append(append([]string{}, r.changed...), r.skillFiles...), r.personaFiles...)

	if len(r.changed) == 0 && len(r.skillFiles) == 0 && len(r.personaFiles) == 0 {
		message := "unchanged: " + agentsFile + ", " + ignoreFile + ", " + attributesFile + ", the hook " + hookPath + " and the native agent were already up to date"
		if len(r.skillLabels) > 0 {
			message += "; the skills of " + humanList(r.skillLabels) + " as well"
		}
		if r.dryRun {
			message = "dry run: nothing to write, everything is already current"
			if len(r.skillLabels) > 0 {
				message = "dry run: nothing to write, everything is already current (" + humanList(r.skillLabels) + " included)"
			}
		}
		return Result{
			Code:         r.code(),
			Message:      r.withBlocked(message),
			Next:         r.skillNext,
			Lines:        r.lines,
			SkillDests:   r.skillDests,
			PersonaDests: r.personaDests,
			DryRun:       r.dryRun,
		}
	}

	// What this run finished, in the three kinds the job has: it can be none of
	// the project artifacts and still be real work (a persona that changed, a
	// skill that arrived).
	written := make([]string, 0, 3)
	if len(r.changed) > 0 {
		written = append(written, humanList(r.changed))
	}
	if len(r.skillFiles) > 0 {
		written = append(written, "the skills ("+humanList(r.skillLabels)+")")
	}
	if len(r.personaFiles) > 0 {
		written = append(written, "the native agents ("+humanList(r.personaLabels)+")")
	}
	message := "done: " + humanList(written) + " are up to date"
	if r.dryRun {
		message = "dry run: would write " + humanList(written) + "; nothing was touched"
	}

	lines := append([]string{}, r.lines...)
	lines = append(lines, r.legacyMoves()...)
	// The human does not commit: the agent does. Saying "commit" here assumed the
	// one thing this tool exists to remove from their plate.
	lines = append(lines, "next: "+r.next())

	return Result{
		Code:         r.code(),
		Message:      r.withBlocked(message),
		Next:         r.skillNext,
		Lines:        lines,
		Files:        files,
		SkillDests:   r.skillDests,
		PersonaDests: r.personaDests,
		DryRun:       r.dryRun,
	}
}

// next is the command that finishes what this run started. A rehearsal's next
// step is the same command without the flag, because the point of a dry run is
// the run that follows it.
func (r *runner) next() string {
	if r.skillNext != "" {
		return r.skillNext
	}
	if r.dryRun {
		return "odachi setup"
	}
	return "check " + agentsFile + "; when odachi check --quiet is green, the agent saves the progress"
}

// legacyMoves names the rules an older release kept in .odachi/ and the exact git
// command that moves each one. init prints them and never runs them: a tracked
// file belongs to git, and the human commits the move.
func (r *runner) legacyMoves() []string {
	present := []string{}
	for _, to := range layout.LegacyRules[0:3] {
		rel := filepath.ToSlash(filepath.Join(layout.LegacyDir, filepath.Base(to)))
		if found, err := r.files.Exists(filepath.Join(r.dir, filepath.FromSlash(rel))); err == nil && found {
			present = append(present, rel)
		}
	}
	if found, err := r.files.Exists(filepath.Join(r.dir, filepath.FromSlash(layout.LegacyDir), filepath.Base(layout.Roles))); err == nil && found {
		present = append(present, filepath.ToSlash(filepath.Join(layout.LegacyDir, filepath.Base(layout.Roles))))
	}

	moves := layout.LegacyMoves(present)
	if len(moves) == 0 {
		return nil
	}
	return append([]string{"the rules an older release kept in " + layout.LegacyDir + "/ move with git (I do not touch a tracked file):"}, moves...)
}

// code is the exit code of a finished run. A block inside the project is a
// blocked run: the artifacts are written, but the agent would work without the
// skills it reads. A block in the home is not, because the project is done.
func (r *runner) code() int {
	if r.skillFatal {
		return CodeBlocked
	}
	return CodeOK
}

// withBlocked adds the pending half to the one-line message, so a caller that
// reads only `message` still learns the run left something behind.
func (r *runner) withBlocked(message string) string {
	if r.skillBlocked != "" {
		message += "; " + r.skillBlocked
	}
	if r.homePending != "" {
		message += "; " + r.homePending
	}
	return message
}

// blocked is a result the human can act on: the message names the fix, and no next
// line is invented. Naming the verb that just refused printed a loop; 0383 and ADR
// 0060 removed it here as well as in check.
func blocked(message string) Result {
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   []string{message},
	}
}

// humanList joins two or three paths the way an English sentence does.
func humanList(items []string) string {
	switch len(items) {
	case 0:
		return "nothing"
	case 1:
		return items[0]
	default:
		return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
	}
}

// relative reports a path the way the human typed it: inside the project, not
// an absolute path from a temporary directory.
func relative(dir, path string) string {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

// oneLine keeps every message to a single line, whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}

// anyPrimaryClient reports whether at least one chosen client has a primary
// agent file and a home door. Command Code has native subagents only, so a
// Command Code-only run must not promise a door that does not exist.
func (r *runner) anyPrimaryClient() bool {
	for _, client := range r.clients {
		if client.HasPrimary {
			return true
		}
	}
	return false
}

// skipProjectPersonas is the clean mode: the project keeps the rules and the
// plan, and the agents it would have written stay in the home, where the door
// and its subagents are the ones that run.
func (r *runner) skipProjectPersonas() {
	reason := "the agent lives only in the home"
	if r.adoptAgent {
		reason = "this repository already lives, so the agent stays in the machine"
	}
	runs := "the door in the home is the one that runs"
	installs := "it installs the door the agent comes from"
	if !r.anyPrimaryClient() {
		runs = "the subagents in the home are the ones that run"
		installs = "it installs the subagents the agent comes from"
	}
	r.lines = append(r.lines, "project agents: not written ("+reason+"); "+runs+", and odachi init writes no agent file here")
	// The minimal footprint skips both halves here, so the machine is the only
	// place the agent can come from. Saying it is not advice: without setup the
	// project has no agent at all.
	if r.adoptAgent {
		r.lines = append(r.lines, "if this machine never ran odachi setup, do it once: "+installs)
	}
	// An agent an older release wrote here still works, and odachi does not delete
	// a file it did not write in this version: the human is the one who decides.
	// The line names the exact files, never their folders: `.opencode/agents` and
	// `.claude/output-styles` also hold a role's agent and the human's own styles,
	// and a folder is the wrong unit to offer for deletion.
	if left, err := r.projectAgentFiles(); err != nil {
		r.lines = append(r.lines, err.Error()+"; check the permissions and run odachi init again")
	} else if len(left) > 0 {
		r.lines = append(r.lines, "project agents left from an older release: "+humanList(left)+"; I did not delete them: delete them if you want")
	}
}

// projectAgentFiles names the files under the project that this version does not
// write but an older release did. Only the names odachi generated: a role's agent
// and the human's own styles live in the same folders and are not ours to offer.
func (r *runner) projectAgentFiles() ([]string, error) {
	var files []string
	for _, client := range persona.Clients() {
		owned := persona.SubagentFilesFor(client.Agent)
		if primary, ok := persona.FilesFor(client.Agent, ""); ok && primary.Path != "" {
			owned = append([]persona.File{primary}, owned...)
		}
		for _, file := range owned {
			exists, err := r.files.Exists(filepath.Join(r.dir, filepath.FromSlash(file.Path)))
			if err != nil {
				return nil, fmt.Errorf("could not check %s: %s", file.Path, oneLine(err.Error()))
			}
			if exists {
				files = append(files, file.Path)
			}
		}
	}
	return files, nil
}
