// Package doctor implements `odachi doctor`: read-only health checks,
// each with one English line and, when something is wrong, the phrase that
// repairs it.
//
// It answers the question a person has after installing the tool — "is
// everything installed right?" - without them reading the repository. The most
// valuable of them is whether `odachi` resolves from a shell: in a real OpenCode
// session where it did not, the agent could not execute a single rule and spent
// its budget searching for the binary instead.
//
// A folder that is not a project yet gets one situation and one step instead of
// the checks: `odachi init` leaves the rules the agent reads, and `odachi
// start` is the interview. The checks name three different commands, and none
// of them is the sentence a beginner needs.
//
// The package is pure orchestration over three ports: Files (the disk), Lookup
// (whether a shell can resolve a name) and Profiles (the human's profile). The
// Files port has no write method, so "doctor never writes" is a property of the
// type and not a promise in a comment.
package doctor

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/app/adoption"
	"github.com/biggs-100/odachi/internal/app/resume"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/brief"
	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	domainopencode "github.com/biggs-100/odachi/internal/domain/opencode"
	"github.com/biggs-100/odachi/internal/domain/persona"
	reviewdomain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/rules"
	"github.com/biggs-100/odachi/internal/domain/shellpath"
	"github.com/biggs-100/odachi/internal/domain/skill"
	"github.com/biggs-100/odachi/internal/domain/store"
	"github.com/biggs-100/odachi/internal/domain/units"
	bundledskills "github.com/biggs-100/odachi/skills"
)

// Exit codes, the same shape as the other verbs.
const (
	// CodeOK means no check found a problem. Warnings do not fail the run.
	CodeOK = 0
	// CodeProblems means at least one check found something to fix.
	CodeProblems = 1
)

// The paths and layouts the checks read, relative to the project root. They are
// the same ones `init`, `start`, `check`, `review` and `skills --write` write;
// doctor owns none of them and writes none of them.
const (
	gitDir      = ".git"
	hookRel     = ".git/hooks/commit-msg"
	agentsFile  = "AGENTS.md"
	profileFile = layout.Profile
	briefFile   = "brief.md"
	skillsDir   = "skills"
	skillFile   = "SKILL.md"
	registry    = skill.RegistryFile
	// installedSkillsDir is where `odachi init` puts the skills every client
	// reads. The row that installs there belongs to the agent table — it is the
	// `standard` row — and a test pins that this string still matches it, so the
	// count doctor reports is the count init wrote.
	installedSkillsDir = ".agents/skills"
	proofDir           = "proof"
	ignoreFile         = ".gitignore"
	// sessionFile is the note a session leaves for the next one. The convention
	// belongs to the project: doctor reads it when it exists and never writes it.
	sessionFile = "docs/next-session.md"
)

// Options is one `odachi doctor` invocation.
type Options struct {
	Dir string
	// Version is what this binary reports, so the first line answers "what did
	// I install?" before anything else.
	Version string
	// Exe is the running binary. It is only used to name the folder a human has
	// to add to the PATH, and the message stays honest when it is empty.
	Exe string
	// Path is the PATH this process would hand to a command, and GOOS is the
	// platform that decides whether it is cut. They travel as values so both
	// branches are tested on any machine (0210).
	Path string
	GOOS string
	// Shell, ZDotDir and XDGConfigHome are the shell facts check 23 uses to
	// choose the startup file a new login shell reads. They travel as values
	// so a test can pin every shell on every OS.
	Shell         string
	ZDotDir       string
	XDGConfigHome string
	// Home is the human's home, where the global door lives. Empty means the
	// caller could not resolve it; the check skips the door instead of guessing.
	Home string
	// Agents is the client selection the project stored. nil means no store:
	// both clients, the default of a project that never chose.
	Agents Agents
	// Git is the repository port. Check 11 asks it one question -does this
	// repository already have a commit?- because that is the fact the adoption is
	// drawn from. nil answers nothing, and a note that cannot tell never claims an
	// adoption.
	Git Git
	// Plugin is the home copy of the design plugin this binary installs, when the
	// run has one. nil means there is nothing to audit: a run that does not install
	// it is not a broken install.
	Plugin *Plugin
	// Leftovers is what git kept after the work in this repository, when the run
	// could read it. nil means the question was not asked - a folder that is not
	// a repository is check 3's business - and the check then says nothing.
	Leftovers *Leftovers
}

// Plugin is one plugin the binary installs in the home: the path relative to the
// home and the bytes it should carry. The doctor compares, never writes.
type Plugin struct {
	RelPath string
	Content []byte
}

// Git is the repository port. doctor reports; it never runs anything that
// writes, and a repository it cannot read is check 2's business. CommonDir is
// where the evidence store hangs; the store check reads it and writes nothing.
type Git interface {
	Head(dir string) (string, error)
	CommonDir(dir string) (string, error)
}

// Agents is the selection port: which clients the project chose for the native
// agent, and whether it carries them at all. It only reads: doctor has no way to
// change the choice.
type Agents interface {
	Written(dir string) (persona.Store, error)
}

// Files is the disk port. It can only read: doctor has no way to write, which is
// what "strictly read-only" means structurally.
type Files interface {
	Exists(path string) (bool, error)
	IsDir(path string) (bool, error)
	Read(path string) ([]byte, error)
	List(dir string) ([]string, error)
}

// Lookup is the shell port: can a shell resolve this name, and where? It is a
// port and not a call to os/exec so a test can put `odachi` off the PATH without
// touching the machine it runs on.
type Lookup interface {
	LookPath(name string) (string, error)
}

// Profiles is the profile port. It answers the same question the CLI answers
// before every verb that reads a profile: which profile is in force, and is it
// valid? inferred says there is no file and the profile comes from what the tool
// can see, which is a valid answer and not a problem.
type Profiles interface {
	Resolve(dir string) (name string, inferred bool, err error)
}

// Result is what the CLI prints and exits with. Checks carries the lines
// in order so --json prints the same content as the human block, without printing
// twice. A folder that is not a project yet has no checks: Lines and Message are
// the situation and the one step, and they are what --json carries.
type Result struct {
	Code     int
	Message  string
	Lines    []string
	Checks   []domaindoctor.Check
	Problems int
	Warnings int
}

// Run performs one `odachi doctor`. Every check is independent: it reads what it
// needs and cannot change what the next one sees.
//
// The pre-flight comes first. In a folder where odachi was never started, the
// checks name three different commands in five problem lines, and none of them
// says the only thing that person needs: this folder is not a project yet, start
// here. One situation and one step is what a beginner can act on.
func Run(opts Options, files Files, lookup Lookup, profiles Profiles) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}

	r := &runner{opts: opts, files: files, lookup: lookup, profiles: profiles}

	if !r.isProject() {
		message, lines := domaindoctor.NotAProject()
		return Result{
			Code:     CodeProblems,
			Message:  message,
			Lines:    lines,
			Problems: 1,
		}
	}

	checks := []domaindoctor.Check{
		r.version(),
		r.onPath(),
		r.repository(),
		r.agents(),
		r.hook(),
		r.hookExe(),
		r.profile(),
		r.brief(),
		r.skills(),
		r.ignored(),
		r.voice(),
		r.taskDocs(),
		r.legacyFolder(),
		r.nextSession(),
		r.environment(),
		r.rulesLedger(),
		r.quorum(),
		r.store(),
		r.examLedger(),
		r.reviewMode(),
		r.runs(),
		r.gitLeftovers(),
		r.shellPath(),
	}

	lines := make([]string, 0, len(checks)+1)
	for _, check := range checks {
		lines = append(lines, domaindoctor.Line(check))
	}
	summary := domaindoctor.Summary(checks)
	lines = append(lines, summary)

	problems, warnings := domaindoctor.Tally(checks)
	return Result{
		Code:     domaindoctor.Code(checks),
		Message:  summary,
		Lines:    lines,
		Checks:   checks,
		Problems: problems,
		Warnings: warnings,
	}
}

// runner holds the facts one run needs.
type runner struct {
	opts     Options
	files    Files
	lookup   Lookup
	profiles Profiles
	// resolved caches the one resolution the mode and quorum checks
	// share: resolvedOK false means no home seam could locate the
	// machine layer, and resolvedErr carries a corrupt layer's refusal.
	resolved     reviewdomain.ResolvedConfig
	resolvedOK   bool
	resolvedErr  error
	resolvedDone bool
	// bundled is the binary's own copy of the craft, read once for the skills
	// check. It is the source a project without skills/ is compared against, and
	// a skill is its folder: name -> path -> bytes.
	bundled map[string]map[string]string
}

// isProject answers the question the checks take for granted: is there anything
// here at all? Git, the rules, a brief or the odachi folder each mean somebody
// already started, and a project with only one of them still gets every check
// with its per-check fix.
//
// A read error is not a verdict. Saying "this folder is not a project" about a
// folder odachi could not read would be a lie, so it falls through to the checks
// and the unreadable path becomes its own line.
func (r *runner) isProject() bool {
	// .git is a directory in a normal clone and a file in a linked worktree; both
	// mean git is already in charge here.
	for _, rel := range []string{gitDir, briefFile, agentsFile} {
		found, err := r.exists(rel)
		if err != nil {
			return true
		}
		if found {
			return true
		}
	}

	found, err := r.isDir(layout.Odd)
	if err != nil {
		return true
	}
	return found
}

// version says what was installed. It is the one check with no problem: a
// version is a fact, not a state to fix.
func (r *runner) version() domaindoctor.Check {
	version := strings.TrimSpace(r.opts.Version)
	if version == "" {
		version = "dev"
	}
	return domaindoctor.OK(domaindoctor.CheckVersion, "odachi "+version)
}

// onPath is the check that matters most. Every rule in AGENTS.md tells the agent
// to run `odachi`; when a shell cannot resolve that name, the agent cannot obey a
// single one of them.
func (r *runner) onPath() domaindoctor.Check {
	path, err := r.lookup.LookPath("odachi")
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckOnPath,
			"it is not on the PATH: the agent cannot run the rules",
			domaindoctor.PathFix(r.opts.Exe))
	}
	return domaindoctor.OK(domaindoctor.CheckOnPath, "yes: "+filepath.ToSlash(path))
}

// shellPath is check 23: whether the startup file a new login shell reads
// keeps the binary's folder on PATH. Check 2 answers for this process; this
// one answers for the next shell. It reads only the chosen profile and never
// runs a shell, so doctor stays read-only.
func (r *runner) shellPath() domaindoctor.Check {
	if r.opts.GOOS == "windows" {
		return domaindoctor.OK(domaindoctor.CheckShellPath, "Windows keeps PATH in the user environment; install.ps1 adds the binary folder there")
	}
	exe := strings.TrimSpace(r.opts.Exe)
	dir := ""
	if exe != "" {
		if d := filepath.Dir(filepath.FromSlash(exe)); d != "." && d != string(filepath.Separator) && d != "" {
			dir = filepath.ToSlash(d)
		}
	}
	if dir == "" {
		return domaindoctor.Warning(domaindoctor.CheckShellPath,
			"the running binary path is unknown, so I cannot tell which folder a new shell needs on PATH; add the folder where odachi lives to the PATH in the startup file your shell reads")
	}

	target, reason := shellpath.Plan(r.opts.Home, r.opts.Shell, r.opts.ZDotDir, r.opts.XDGConfigHome, func(path string) bool {
		found, err := r.files.Exists(path)
		return err == nil && found
	})
	if reason != "" {
		return domaindoctor.Warning(domaindoctor.CheckShellPath,
			reason+"; add this line to the startup file your shell reads: "+shellpath.ExportLine(shellpath.POSIX, dir))
	}

	manual := shellpath.ExportLine(target.Kind, dir)
	content, err := r.readProfile(target.Path)
	if err != nil {
		return domaindoctor.Warning(domaindoctor.CheckShellPath,
			"could not read "+target.Display+": "+oneLine(err.Error())+"; add this line by hand: "+manual)
	}
	foundDir, found, malformed := shellpath.Inspect(content, target.Kind)
	switch {
	case malformed != nil:
		return domaindoctor.Warning(domaindoctor.CheckShellPath,
			target.Display+" carries "+oneLine(malformed.Error())+"; fix or remove that block and run odachi setup; the line it should carry is: "+manual)
	case found && foundDir == dir:
		return domaindoctor.OK(domaindoctor.CheckShellPath,
			"a new login shell reads "+dir+" from the odachi block in "+target.Display)
	case found:
		return domaindoctor.Warning(domaindoctor.CheckShellPath,
			target.Display+" puts "+foundDir+" on PATH, not "+dir+"; run odachi setup to replace the block with: "+manual)
	case shellpath.NamesDir(content, r.opts.Home, dir):
		return domaindoctor.OK(domaindoctor.CheckShellPath,
			target.Display+" already puts "+dir+" on PATH for a new login shell")
	default:
		return domaindoctor.Warning(domaindoctor.CheckShellPath,
			target.Display+" does not put "+dir+" on PATH for a new login shell; run odachi setup or add this line: "+manual)
	}
}

// readProfile reads the login profile, treating a missing one as empty and not
// an error: a shell with no startup file is exactly a shell that needs the block.
func (r *runner) readProfile(path string) ([]byte, error) {
	exists, err := r.files.Exists(path)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}
	return r.files.Read(path)
}

// repository: without .git there is nowhere to install the hook.
func (r *runner) repository() domaindoctor.Check {
	found, err := r.isDir(gitDir)
	if err != nil {
		return r.unreadable(domaindoctor.CheckGit, gitDir, err)
	}
	if !found {
		// In a linked worktree .git is a file pointing at the main repository.
		// Saying "there is no .git, run git init" there is a lie and a dead end:
		// git init is already done, in the main repository.
		if exists, err := r.files.Exists(filepath.Join(r.opts.Dir, filepath.FromSlash(gitDir))); err == nil && exists {
			return domaindoctor.OK(domaindoctor.CheckGit, "yes: worktree (the real .git is in the main repository)")
		}
		return domaindoctor.Broken(domaindoctor.CheckGit, "there is no "+gitDir+": no hook is possible", "run git init")
	}
	return domaindoctor.OK(domaindoctor.CheckGit, "yes")
}

// inWorktree reports whether this project is a linked worktree, where the hook
// lives in the main repository and init cannot install it here.
func (r *runner) inWorktree() bool {
	isDir, err := r.isDir(gitDir)
	if err != nil || isDir {
		return false
	}
	exists, err := r.files.Exists(filepath.Join(r.opts.Dir, filepath.FromSlash(gitDir)))
	return err == nil && exists
}

// agents: the rules block is what makes the agent read them at all.
func (r *runner) agents() domaindoctor.Check {
	content, exists, err := r.read(agentsFile)
	if err != nil {
		return r.unreadable(domaindoctor.CheckAgents, agentsFile, err)
	}
	if !exists {
		return domaindoctor.Broken(domaindoctor.CheckAgents,
			"there is no "+agentsFile+": the agent does not read the rules",
			"run odachi init")
	}
	if !domaindoctor.HasBlock(content) {
		return domaindoctor.Broken(domaindoctor.CheckAgents,
			agentsFile+" does not have the odachi block (missing "+domaindoctor.AgentsBegin+" and "+domaindoctor.AgentsEnd+"): the agent does not read the rules",
			"run odachi init")
	}
	if detail, stale := r.staleBlock(content); stale {
		return domaindoctor.Warning(domaindoctor.CheckAgents, detail)
	}
	return domaindoctor.OK(domaindoctor.CheckAgents, "yes: "+agentsFile+" with the block")
}

// staleBlock reports whether the block AGENTS.md carries differs from the one this
// binary writes for the project's voice and for the folder its craft lives in.
// Presence is not currency: a project that upgraded odachi keeps the rules it adopted
// with, and a rule that arrived later never reaches its agent - the one about other
// folders, or the four hard rules when they changed shape. It is a warning and not a
// blocker: the old block still works, it is simply older. Line endings and trailing
// spaces are not a stale block, for the reason 0031 already wrote for the brief: a
// Windows checkout is not an older rule.
//
// The folder is part of the comparison, because the block is what tells every agent
// where the craft lives: a block naming a copy this project does not keep sends the
// agent to a folder nothing refreshes -the state a deletion leaves behind-. The scope
// is the one init resolves, asked through the package that owns the rule, so the two
// verbs cannot disagree; and a question that could not be answered keeps both variants
// current, because a failed read is not an absence.
func (r *runner) staleBlock(content string) (string, bool) {
	// The parser folds line endings once (rules.fold), so a CRLF checkout reads here too;
	// what is left to ignore is what a text editor does: trailing spaces and the blank
	// lines at the end.
	body, ok := rules.BodyIn(content)
	if !ok {
		return "", false
	}
	name, _, err := r.profiles.Resolve(r.opts.Dir)
	if err != nil {
		// The profile port is what names the voice; a port that cannot answer leaves
		// nothing to generate the block with. Check 7 owns that refusal.
		return "", false
	}
	scope, known := r.blockScope()
	if !known {
		for _, candidate := range []string{persona.SkillsProject, persona.SkillsHome} {
			want, err := rules.BodyFor(name, candidate)
			if err == nil && sameBlock(body, want) {
				return "", false
			}
		}
		return olderBlock, true
	}
	if want, err := rules.BodyFor(name, scope); err == nil && sameBlock(body, want) {
		return "", false
	}
	// The bytes are current for the other folder: the pointer is what is wrong, so the
	// warning names the folder it names, the one this project keeps, and the command
	// that rewrites the block.
	other := otherScope(scope)
	if want, err := rules.BodyFor(name, other); err == nil && sameBlock(body, want) {
		return agentsFile + " names the craft in " + craftFolder(other) + " and this project keeps it in " +
			craftFolder(scope) + ": run odachi init to rewrite the block", true
	}
	return olderBlock, true
}

// olderBlock is the warning for a block that is older than this binary writes.
const olderBlock = agentsFile + " carries an older block than this binary writes: the rules that arrived after this project adopted odachi are not in it (run odachi init)"

// errNoRepositoryPort is a doctor wired without the question the adoption is drawn
// from. It is not "this folder does not live": no answer is no answer, and the block
// check keeps both variants current instead of deciding on a fact nobody read.
var errNoRepositoryPort = errors.New("the doctor has no repository port")

// blockScope is the folder this project's craft lives in, decided the way init decides
// it: the choice the store recorded, then the adoption of a repository that already
// lives and carries no copy here. known is false when a fact the answer needs could not
// be read, because a failed read is not an absence -check 2 already names a repository
// git refuses, and this check does not guess over it.
func (r *runner) blockScope() (scope string, known bool) {
	facts, err := adoption.Read(adoption.Reader{
		Lives: func() (bool, error) {
			if r.opts.Git == nil {
				return false, errNoRepositoryPort
			}
			if _, err := r.opts.Git.Head(r.opts.Dir); err != nil {
				return false, err
			}
			return true, nil
		},
		CraftHere: func() (bool, error) { return r.exists(".agents/skills") },
		// The agent is inferred separately and this question never asks it: a false
		// answer that is never consulted is not a claim about the project.
		AgentHere: func() (bool, error) { return false, nil },
		Stored:    r.stored,
	})
	if err != nil {
		return "", false
	}
	scope, _ = facts.Scope("")
	// The scope comes from the store as written and the store is not validated here:
	// a value that names neither folder is a question nobody answered, and answering
	// it with "project" would warn about the wrong folder.
	if scope != persona.SkillsProject && scope != persona.SkillsHome {
		return "", false
	}
	return scope, true
}

// craftFolder is one of the two folders a block can name, in the words the block uses.
func craftFolder(scope string) string {
	if scope == persona.SkillsHome {
		return "`~/.agents/skills/`"
	}
	return "`.agents/skills/`"
}

// otherScope is the folder the other copy lives in.
func otherScope(scope string) string {
	if scope == persona.SkillsHome {
		return persona.SkillsProject
	}
	return persona.SkillsHome
}

// sameBlock compares two blocks the way a person reads them: line endings, trailing
// spaces and the blank lines at the end are not a difference; the words are.
func sameBlock(carried, want string) bool {
	return normalizeBlock(carried) == normalizeBlock(want)
}

// normalizeBlock folds what a checkout does to a file: CRLF becomes LF, a trailing
// space goes, and the text ends where its last word does.
func normalizeBlock(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// hook: the local gate. A hook odachi did not write is somebody else's work and
// `init` refuses to replace it, so the repair is to run init and paste its block.
func (r *runner) hook() domaindoctor.Check {
	content, exists, err := r.read(hookRel)
	if err != nil {
		return r.unreadable(domaindoctor.CheckHook, hookRel, err)
	}
	switch {
	case !exists && r.inWorktree():
		return domaindoctor.Broken(domaindoctor.CheckHook,
			"you are in a worktree: hooks live in the main repository, so there is no local gate here",
			"run odachi init from the main repository (where "+gitDir+" is a directory)")
	case !exists:
		return domaindoctor.Broken(domaindoctor.CheckHook,
			"there is no "+hookRel+": there is no local gate",
			"run odachi init")
	case !domaindoctor.IsOurHook(content):
		return domaindoctor.Broken(domaindoctor.CheckHook,
			hookRel+" is not odachi's: there is no local gate",
			"run odachi init and paste its block into the hook")
	default:
		return domaindoctor.OK(domaindoctor.CheckHook, "yes: "+hookRel)
	}
}

// hookExe: a hook is only a gate if the binary it calls still exists. When there
// is no odachi hook, this check reports nothing extra: the previous line already
// named the one cause.
func (r *runner) hookExe() domaindoctor.Check {
	content, exists, err := r.read(hookRel)
	if err != nil {
		return r.unreadable(domaindoctor.CheckHookExe, hookRel, err)
	}
	if !exists || !domaindoctor.IsOurHook(content) {
		return domaindoctor.OK(domaindoctor.CheckHookExe, "there is no odachi hook to check")
	}

	exe := domaindoctor.HookExe(content)
	if exe == "" {
		// A hook with no ODACHI= line runs `odachi` from the PATH.
		exe = "odachi"
	}

	if isBareName(exe) {
		if _, err := r.lookup.LookPath(exe); err != nil {
			return domaindoctor.Broken(domaindoctor.CheckHookExe,
				"the hook runs «"+exe+"» and a shell cannot find it: the hook fails on every commit",
				domaindoctor.PathFix(r.opts.Exe))
		}
		return domaindoctor.OK(domaindoctor.CheckHookExe, "yes: "+exe+" (from the PATH)")
	}

	found, err := r.regular(exe)
	if err != nil {
		return r.unreadable(domaindoctor.CheckHookExe, exe, err)
	}
	if !found {
		return domaindoctor.Broken(domaindoctor.CheckHookExe,
			"the hook runs «"+filepath.ToSlash(exe)+"», which no longer exists: the hook fails on every commit",
			"run odachi init so it points at the current binary")
	}
	return domaindoctor.OK(domaindoctor.CheckHookExe, "yes: "+filepath.ToSlash(exe))
}

// profile: a profile that does not resolve breaks the ceremony for every verb
// that reads it. A missing file is not a problem — the profile is inferred from
// what the tool can see, and that always resolves.
func (r *runner) profile() domaindoctor.Check {
	name, inferred, err := r.profiles.Resolve(r.opts.Dir)
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckProfile,
			profileFile+" does not resolve: "+oneLine(err.Error()),
			"fix the file (or delete it) and run odachi doctor again")
	}
	if inferred {
		return domaindoctor.OK(domaindoctor.CheckProfile, "there is no file: the "+name+" profile is inferred")
	}
	return domaindoctor.OK(domaindoctor.CheckProfile, "profile "+name)
}

// brief: without a vision there is nothing to build, and an incomplete brief
// blocks the gate with the same sentence every time.
func (r *runner) brief() domaindoctor.Check {
	content, exists, err := r.read(briefFile)
	if err != nil {
		return r.unreadable(domaindoctor.CheckBrief, briefFile, err)
	}
	if !exists {
		return domaindoctor.Broken(domaindoctor.CheckBrief,
			"there is no "+briefFile+": without a vision there is nothing to build",
			"run odachi start")
	}

	if missing := brief.Parse(content).Missing(); len(missing) > 0 {
		return domaindoctor.Broken(domaindoctor.CheckBrief,
			"missing from "+briefFile+": "+strings.Join(missing, ", "),
			"run odachi start --force (or complete the file)")
	}
	return domaindoctor.OK(domaindoctor.CheckBrief, "complete")
}

// skills answers two questions `init` made easy to confuse, with one answer each
// and neither of them hidden: how many skills the project registers in skills/
// with an up-to-date SKILLS.md, and how many are installed where the clients read
// them. A project that just ran `odachi init` read "none: there is no skills/"
// while the skills init had installed sat in .agents/skills, and the two facts
// are not the same fact: the registry is the project's own craft and the
// installed copy is what a client loads.
func (r *runner) skills() domaindoctor.Check {
	registered, fix, err := r.skillRegistry()
	if err != nil {
		return r.unreadable(domaindoctor.CheckSkills, skillsDir, err)
	}

	source, sourceLabel, err := r.skillSource()
	if err != nil {
		return r.unreadable(domaindoctor.CheckSkills, skillsDir+" or the binary", err)
	}

	installed, compared, drift, err := r.installedSkills(source)
	if err != nil {
		return r.unreadable(domaindoctor.CheckSkills, installedSkillsDir, err)
	}
	home, homeCompared, homeDrift, err := r.homeSkills(source)
	if err != nil {
		return r.unreadable(domaindoctor.CheckSkills, "~/.agents/skills", err)
	}
	block, err := r.blockBytes()
	if err != nil {
		return r.unreadable(domaindoctor.CheckSkills, agentsFile, err)
	}

	detail := registered
	if block != "" {
		detail += ", the block is " + block
	}
	detail += "; " + installedSkillsDir + ": " + installed
	if compared > 0 && len(drift) == 0 {
		detail += "; " + "compared: " + count(compared, "match", "matches") + " in " + sourceLabel
	}
	if home != "" {
		detail += "; " + home
		if homeCompared > 0 && len(homeDrift) == 0 {
			detail += "; " + "compared: " + count(homeCompared, "match", "matches") + " in " + sourceLabel
		}
	}
	drift = append(drift, homeDrift...)
	switch {
	case fix != "":
		return domaindoctor.Broken(domaindoctor.CheckSkills, detail, fix)
	case len(drift) > 0:
		return domaindoctor.Warning(domaindoctor.CheckSkills, detail+
			"; do not match "+sourceLabel+": "+strings.Join(drift, ", ")+"; run odachi init (or odachi init --skills home)")
	}
	return domaindoctor.OK(domaindoctor.CheckSkills, detail)
}

// skillSource is where the installed copies are compared against: the project's
// own skills/ when it carries one, and the binary's embedded payload when it does
// not. A skill is its folder: name -> path -> bytes, so a reference that changed
// is as visible as the SKILL.md that links it.
type skillSource func(name string) (files map[string]string, exists bool, err error)

func (r *runner) skillSource() (skillSource, string, error) {
	found, err := r.isDir(skillsDir)
	if err != nil {
		return nil, "", err
	}
	if found {
		return func(name string) (map[string]string, bool, error) {
			return r.readSkillFolder(filepath.Join(skillsDir, name))
		}, skillsDir + "/", nil
	}

	bundled, err := r.bundledSkills()
	if err != nil {
		return nil, "", err
	}
	return func(name string) (map[string]string, bool, error) {
		files, ok := bundled[name]
		return files, ok, nil
	}, "the binary", nil
}

// readSkillFolder reads one skill folder from the project: its SKILL.md and the
// markdown under references/. A reference is a file, not a tree; the check
// refuses a tree, so the comparison skips it instead of failing the run.
func (r *runner) readSkillFolder(dir string) (map[string]string, bool, error) {
	main, exists, err := r.read(filepath.Join(dir, skillFile))
	if err != nil || !exists {
		return nil, exists, err
	}
	files := map[string]string{skillFile: main}

	refsDir := filepath.Join(r.opts.Dir, filepath.FromSlash(dir), "references")
	found, err := r.files.IsDir(refsDir)
	if err != nil {
		return nil, false, err
	}
	if !found {
		return files, true, nil
	}
	names, err := r.files.List(refsDir)
	if err != nil {
		return nil, false, err
	}
	for _, name := range names {
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		entry := filepath.Join(refsDir, name)
		isDir, err := r.files.IsDir(entry)
		if err != nil {
			return nil, false, err
		}
		if isDir {
			continue
		}
		data, err := r.files.Read(entry)
		if err != nil {
			return nil, false, err
		}
		files["references/"+name] = string(data)
	}
	return files, true, nil
}

// bundledSkills is the craft the binary carries, keyed by name. It is loaded once
// per run: the check compares every installed copy against it, and the embedded
// filesystem answers the same bytes every time.
func (r *runner) bundledSkills() (map[string]map[string]string, error) {
	if r.bundled != nil {
		return r.bundled, nil
	}
	all, err := bundledskills.All()
	if err != nil {
		return nil, err
	}
	r.bundled = make(map[string]map[string]string, len(all))
	for _, s := range all {
		files := make(map[string]string, len(s.Files))
		for _, file := range s.Files {
			files[file.Path] = string(file.Content)
		}
		r.bundled[s.Name] = files
	}
	return r.bundled, nil
}

// skillRegistry is the half that existed before: the project's own skills/ and
// the catalogue generated from them. fix is empty unless the catalogue drifted,
// and a project without skills/ has nothing to drift.
func (r *runner) skillRegistry() (detail, fix string, err error) {
	found, err := r.isDir(skillsDir)
	if err != nil {
		return "", "", err
	}
	if !found {
		return skillsDir + "/: does not exist", "", nil
	}

	loaded, err := r.loadSkills()
	if err != nil {
		return "", "", err
	}
	if len(loaded) == 0 {
		return skillsDir + "/: none", "", nil
	}

	want := skill.Registry(loaded)
	content, exists, err := r.read(registry)
	if err != nil {
		return "", "", err
	}
	if !exists || content != want {
		return skillsDir + "/: " + registry + " is not up to date: the catalogue drifted", "run odachi skills --write", nil
	}
	return skillsDir + "/: " + count(len(loaded), "skill", "skills") + ", " + registry + " up to date (" + units.Bytes(int64(len(content))) + ")", "", nil
}

// blockBytes is the odachi block's size: the part of AGENTS.md an agent reads on
// every turn, not the whole file. A file without the block has no cost to name;
// check 4 is what says it is missing, and a read that fails is its own problem.
func (r *runner) blockBytes() (string, error) {
	content, exists, err := r.read(agentsFile)
	if err != nil || !exists {
		return "", err
	}
	body, ok := rules.BodyIn(content)
	if !ok {
		return "", nil
	}
	return units.Bytes(int64(len(body))), nil
}

// installedSkills counts the directories that hold a SKILL.md under the folder
// init installs into, and compares every one that also exists in the project's
// source `skills/`. A directory without a SKILL.md is not a skill, which is the
// same rule `odachi skills` applies, and a stray file is not counted either.
//
// compared is how many installed skills had a source to compare against; drift
// names the ones whose bytes differ. A project without `skills/` has no source:
// it gets the count and no comparison, because the installed copy is the only
// copy it has.
func (r *runner) installedSkills(source skillSource) (detail string, compared int, drift []string, err error) {
	found, err := r.isDir(installedSkillsDir)
	if err != nil {
		return "", 0, nil, err
	}
	if !found {
		return "none", 0, nil, nil
	}

	dirPath := filepath.Join(r.opts.Dir, filepath.FromSlash(installedSkillsDir))
	names, err := r.files.List(dirPath)
	if err != nil {
		return "", 0, nil, err
	}

	installed := 0
	for _, name := range names {
		entry := filepath.Join(dirPath, name)
		isDir, err := r.files.IsDir(entry)
		if err != nil {
			return "", 0, nil, err
		}
		if !isDir {
			continue
		}

		installedPath := filepath.Join(entry, skillFile)
		has, err := r.files.Exists(installedPath)
		if err != nil {
			return "", 0, nil, err
		}
		if !has {
			continue
		}
		installed++

		sourceFiles, exists, err := source(name)
		if err != nil {
			return "", 0, nil, err
		}
		if !exists {
			continue
		}
		compared++

		moved, err := r.driftOf(entry, installedSkillsDir+"/"+name, sourceFiles)
		if err != nil {
			return "", 0, nil, err
		}
		drift = append(drift, moved...)
	}

	if installed == 0 {
		return "none", 0, nil, nil
	}
	return count(installed, "installed", "installed"), compared, drift, nil
}

// homeSkills is the other scope of the same question: `init --skills home`
// installs the whole payload in ~/.agents/skills, so a doctor that only counted
// the project copy would call that project empty. It compares the same way, when
// the project has a source `skills/` to compare against.
func (r *runner) homeSkills(source skillSource) (detail string, compared int, drift []string, err error) {
	if r.opts.Home == "" {
		return "", 0, nil, nil
	}

	dirPath := filepath.Join(r.opts.Home, filepath.FromSlash(installedSkillsDir))
	found, err := r.files.IsDir(dirPath)
	if err != nil {
		return "", 0, nil, err
	}
	if !found {
		return "~/.agents/skills: none", 0, nil, nil
	}

	names, err := r.files.List(dirPath)
	if err != nil {
		return "", 0, nil, err
	}

	installed := 0
	for _, name := range names {
		entry := filepath.Join(dirPath, name)
		isDir, err := r.files.IsDir(entry)
		if err != nil {
			return "", 0, nil, err
		}
		if !isDir {
			continue
		}

		installedPath := filepath.Join(entry, skillFile)
		has, err := r.files.Exists(installedPath)
		if err != nil {
			return "", 0, nil, err
		}
		if !has {
			continue
		}
		installed++

		sourceFiles, exists, err := source(name)
		if err != nil {
			return "", 0, nil, err
		}
		if !exists {
			continue
		}
		compared++

		moved, err := r.driftOf(entry, "~/.agents/skills/"+name, sourceFiles)
		if err != nil {
			return "", 0, nil, err
		}
		drift = append(drift, moved...)
	}

	if installed == 0 {
		return "~/.agents/skills: none", 0, nil, nil
	}
	return "~/.agents/skills: " + count(installed, "installed", "installed"), compared, drift, nil
}

// driftOf names every file of one installed skill that is missing or differs
// from the source. The skill is one count; a drift is one file, because that is
// what a human has to open and what the check has to name.
func (r *runner) driftOf(dir, display string, want map[string]string) ([]string, error) {
	paths := make([]string, 0, len(want))
	for path := range want {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	drift := []string{}
	for _, path := range paths {
		target := filepath.Join(dir, filepath.FromSlash(path))
		exists, err := r.files.Exists(target)
		if err != nil {
			return nil, err
		}
		if !exists {
			drift = append(drift, display+"/"+path)
			continue
		}
		data, err := r.files.Read(target)
		if err != nil {
			return nil, err
		}
		if string(data) != want[path] {
			drift = append(drift, display+"/"+path)
		}
	}
	return drift, nil
}

// noProfileFile is the second half of check 11 when there is nothing to compare:
// the voice comes from the block, and the profile file is the only thing that can
// contradict it. Saying which voice is in force is still information.
const noProfileFile = "without " + profileFile + " there is no profile to compare"

// voice answers the question a directory listing cannot: does the block talk the
// way the profile says it should, and does the native agent still mirror it? The
// binary writes both, so the halves disagreeing is a project that prints one
// register and talks in another, and nobody notices until the agent sounds wrong.
//
// No profile file is not a problem: there is no claim to compare against, and the
// block carries the voice `odachi init` wrote. The persona files v0.10.0 left
// behind are reported in the same line as leftovers — ok, not a warning: nothing
// reads them and nothing is broken.
//
// taskDocs names the documents in odd/tasks that odachi does not read. It never
// fails the run: another shape of task document is a project decision, not a
// broken install, and the line exists so the human hears what the tool skips
// instead of wondering why summary counts one.
//
// A document that carries the shape of a plan and a name odachi cannot read is a
// warning: that is a feature which would be silently ignored. A document with no
// plan shape is prose -a note in the folder of the plan- and it is named in an ok
// line: nothing was lost by not reading it.
func (r *runner) taskDocs() domaindoctor.Check {
	skipped, err := tasks.Skipped(r.files, r.opts.Dir)
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckTaskDocs, oneLine(err.Error()), "check the permissions of "+tasks.Dir)
	}
	if len(skipped) == 0 {
		return domaindoctor.OK(domaindoctor.CheckTaskDocs, "")
	}

	planned, prose, err := tasks.Split(r.files, r.opts.Dir)
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckTaskDocs, oneLine(err.Error()), "check the permissions of "+tasks.Dir)
	}
	if len(planned) > 0 {
		detail := tasks.SkippedLine(planned) + "; the project keeps two memories"
		// A mixed folder is the ordinary state: the plan is the loss and the note
		// is named next to it, so the warning never hides what it skipped.
		if len(prose) > 0 {
			detail += "; " + tasks.ProseLine(prose)
		}
		return domaindoctor.Warning(domaindoctor.CheckTaskDocs, detail)
	}
	return domaindoctor.OK(domaindoctor.CheckTaskDocs, tasks.ProseLine(prose))
}

func (r *runner) voice() domaindoctor.Check {
	content, exists, err := r.read(agentsFile)
	if err != nil {
		return r.unreadable(domaindoctor.CheckVoice, agentsFile, err)
	}
	if !exists {
		return r.voiceCheck(domaindoctor.Broken(domaindoctor.CheckVoice,
			"there is no "+agentsFile+": the voice is not in the project",
			"run odachi init"), "")
	}
	if !rules.HasBlock(content) {
		return r.voiceCheck(domaindoctor.Broken(domaindoctor.CheckVoice,
			agentsFile+" does not have the odachi block: there is no voice to compare",
			"run odachi init"), content)
	}

	published, hasVoice := rules.VoiceIn(content)

	name, inferred, err := r.profiles.Resolve(r.opts.Dir)
	if err != nil {
		// The profile is check 7's to report. Here it only means there is
		// nothing to compare the voice against.
		return r.voiceCheck(domaindoctor.OK(domaindoctor.CheckVoice,
			"I did not compare the voice: the profile does not resolve (see check 7)"), content)
	}
	if inferred {
		detail := noProfileFile
		if hasVoice {
			detail += "; the block voice is " + named(published)
		} else {
			detail += " and the block has no voice section"
		}
		return r.voiceCheck(domaindoctor.OK(domaindoctor.CheckVoice, detail), content)
	}

	want, err := persona.Voice(name)
	if err != nil {
		return r.voiceCheck(domaindoctor.OK(domaindoctor.CheckVoice,
			"I did not compare the voice: "+profileFile+" names a profile without a voice ("+oneLine(err.Error())+")"), content)
	}

	if !hasVoice {
		return r.voiceCheck(domaindoctor.Broken(domaindoctor.CheckVoice,
			"the block has no «"+rules.Section+"» section and "+profileFile+" says "+name+": the voice is not in the block",
			"run odachi init"), content)
	}

	if published != strings.TrimSpace(want) {
		return r.voiceCheck(domaindoctor.Broken(domaindoctor.CheckVoice,
			"the block voice is "+named(published)+" and "+profileFile+" says "+name+
				": the agent talks differently from what the profile promises",
			"run odachi level --to "+name), content)
	}

	return r.voiceCheck(domaindoctor.OK(domaindoctor.CheckVoice,
		"the block voice is "+name+", the same one "+profileFile+" says"), content)
}

// voiceCheck appends the native agent files, the global door and the leftovers of
// v0.10.0 to a line about the voice. The leftovers of an older project agent are
// the one thing that turns the line into a warning: since 0242 no project carries
// an agent file, so a file with our name is read by nobody and the human is the
// one who deletes it. A broken or missing block still keeps its own status.
func (r *runner) voiceCheck(check domaindoctor.Check, content string) domaindoctor.Check {
	notes := make([]string, 0, 4)
	leftover := false
	_, clients, selectionNote, readable := r.clientSelection()
	if readable {
		note, left := r.personaNote(clients)
		if note != "" {
			notes = append(notes, note)
		}
		leftover = left
		if note := r.globalPersonaNote(clients); note != "" {
			notes = append(notes, note)
		}
	}
	if selectionNote != "" {
		notes = append(notes, selectionNote)
	}
	note, err := r.leftovers()
	if err != nil {
		return r.unreadable(domaindoctor.CheckVoice, agentsFile, err)
	}
	if note != "" {
		notes = append(notes, note)
	}
	if len(notes) > 0 {
		detail := strings.Join(notes, "; ")
		switch check.Detail {
		case "":
			check.Detail = detail
		default:
			check.Detail += "; " + detail
		}
	}
	if leftover && check.Status == domaindoctor.StatusOK {
		check.Status = domaindoctor.StatusWarning
	}
	return check
}

// clientSelection reads the choice the project stored. A project that never
// chose, or a doctor without the port, keeps both clients: the same default init
// has. A file doctor cannot read is a note, not a failed check: the block still
// works, and the line tells the human which file to fix instead of guessing a
// client and reporting files that were never meant to exist.
func (r *runner) clientSelection() (string, []persona.Client, string, bool) {
	if r.opts.Agents == nil {
		return persona.SelectionBoth, persona.Clients(), "", true
	}
	stored, err := r.opts.Agents.Written(r.opts.Dir)
	if err != nil {
		return "", nil, "could not read " + persona.SelectionPath + ": " + oneLine(err.Error()) +
			"; fix the file or run odachi init --agents both", false
	}
	name, clients, err := persona.ResolveSelection(stored.Agents)
	if err != nil {
		return "", nil, "could not read " + persona.SelectionPath + ": " + oneLine(err.Error()) +
			"; fix the file or run odachi init --agents both", false
	}
	note := ""
	if name != persona.SelectionBoth {
		note = "I only check " + name + ", as " + persona.SelectionPath + " says"
	}
	return name, clients, note, true
}

// personaNote compares the project's agent files with the store and the home.
// Since 0242 there is no project agent: any file with our name that exists is a
// leftover the human may delete, whatever its content, so it is named with its
// path and the caller turns it into a warning. With no file, the question left is
// whether the home has the door. A file the run could not read is named, not
// guessed.
func (r *runner) personaNote(clients []persona.Client) (string, bool) {
	present, missing := []string{}, []string{}
	anyPrimary := false
	for _, client := range clients {
		if client.HasPrimary {
			anyPrimary = true
		}
		owned := persona.SubagentFilesFor(client.Agent)
		if primary, ok := persona.FilesFor(client.Agent, ""); ok && primary.Path != "" {
			owned = append([]persona.File{primary}, owned...)
		}
		for _, file := range owned {
			_, exists, err := r.read(file.Path)
			switch {
			case err != nil:
				return "could not read " + file.Path + ": " + oneLine(err.Error()) + "; run odachi init", false
			case exists:
				present = append(present, file.Path)
			default:
				missing = append(missing, file.Path)
			}
		}
	}

	if len(present) > 0 {
		return "left from an older release: " + strings.Join(present, ", ") +
			"; this version keeps the agent in the home, so nobody reads them: remove them", true
	}

	choice := r.storedProjectChoice()
	home := r.homeCarriesTheAgents(clients)
	// No project file was found above, so the adoption question is asked with
	// agentHere false: the file is what the inference looks for.
	adopted := r.adoptedHere(false)
	store := persona.SelectionPath + ": project_agents = "
	installed := "the door is installed"
	notInstalled := "the door is not installed"
	homeMissing := "the home does not carry the door"
	homeRuns := "the door in the home is the one that runs"
	itIs := "it is what the agent comes from"
	if !anyPrimary {
		installed = "the subagents are installed"
		notInstalled = "the subagents are not installed"
		homeMissing = "the home does not carry the subagents"
		homeRuns = "the subagents in the home are the ones that run"
		itIs = "they are what the agent comes from"
	}

	switch {
	case len(missing) > 0 && adopted && home:
		// The shape the adoption leaves, and everything it needs is in place: the
		// rules and the hook here, the craft and the agent in the machine. The store
		// keeps no choice because an inference is not a decision, and a note that
		// called that gap would send the human to record one nobody made.
		return "this project adopted odachi: the rules and the hook live here, and the craft and the agent live in the machine -" + installed + "-; " +
			persona.SelectionPath + " keeps no choice because the adoption is inferred, not decided: nothing to run", false
	case len(missing) > 0 && adopted:
		// The adoption, without the door: the machine is the only place the agent
		// comes from, and `setup` installs it once per machine without recording a
		// choice in the project's store.
		return "this project adopted odachi: the rules and the hook live here, and the craft and the agent live in the machine; " +
			notInstalled + ", and " + itIs + ": run odachi setup once", false
	case choice == persona.ProjectAgentsNone && home:
		return "the project has no agent files, and the store says so (" + store +
			"none): " + homeRuns, false
	case choice == persona.ProjectAgentsNone:
		return "the project has no agent files because the store keeps the agent in the home (" + store +
			"none), and " + homeMissing + ": run odachi init", false
	case choice == persona.ProjectAgentsWrite:
		// The store says write, and this version writes no project agent: the key is
		// inert, not an instruction. A file it wrote is the leftover check's business.
		return "the store says this project writes its agents (" + store +
			"write); this version writes none, so the key does nothing: no command is owed", false
	case home:
		// The store is silent and the door is up: nothing is missing and there is
		// nothing to record, because no command chooses a project agent any more.
		return "the project has no agent files: " + homeRuns + "; nothing to record", false
	default:
		return "the native agent or its subagents are missing in " + strings.Join(missing, ", ") +
			"; this version keeps the agent in the home: run odachi init", false
	}
}

// storedProjectChoice is where the store says the project's agent lives, or
// empty when nothing recorded it. A store doctor cannot read is the selection
// note's business, not this one's.
func (r *runner) storedProjectChoice() string {
	stored, err := r.stored()
	if err != nil {
		return ""
	}
	return stored.ProjectAgents
}

// stored is the clone's store as this run reads it: the keys the checks ask about.
// A doctor wired without the port answers nothing, which is the same as a project
// that never chose.
func (r *runner) stored() (persona.Store, error) {
	if r.opts.Agents == nil {
		return persona.Store{}, nil
	}
	return r.opts.Agents.Written(r.opts.Dir)
}

// adoptedHere says this project carries the shape the adoption leaves: a
// repository that already lives, no copy of the craft here, the agent absent from
// the project, and nothing recorded -because an inference is never stored. It is
// the same inference init writes from, asked through the package that owns it, so
// the note cannot call a correct adoption unfinished.
//
// A repository git cannot read answers "no commit" here and never an error: check 2
// already names a broken repository, and a note that cannot tell does not claim an
// adoption.
func (r *runner) adoptedHere(agentHere bool) bool {
	facts, err := adoption.Read(adoption.Reader{
		Lives: func() (bool, error) {
			if r.opts.Git == nil {
				return false, nil
			}
			if _, err := r.opts.Git.Head(r.opts.Dir); err != nil {
				return false, nil
			}
			return true, nil
		},
		CraftHere: func() (bool, error) { return r.exists(".agents/skills") },
		// The agent files were scanned a few lines above, by the same definition:
		// asking the disk again would be a second answer to one question.
		AgentHere: func() (bool, error) { return agentHere, nil },
		Stored:    r.stored,
	})
	if err != nil {
		return false
	}
	return facts.Craft() && facts.Agent()
}

// homeCarriesTheAgents reports whether the home already carries the door and the
// subagents that make the project's agent files optional. It is a question about
// the home, not a guess: no home, or half of what it needs, means no clean mode.
func (r *runner) homeCarriesTheAgents(clients []persona.Client) bool {
	if r.opts.Home == "" {
		return false
	}
	for _, client := range clients {
		if file, ok := persona.GlobalFilesFor(client.Agent); ok {
			exists, err := r.files.Exists(filepath.Join(r.opts.Home, filepath.FromSlash(file.Path)))
			if err != nil || !exists {
				return false
			}
		}
		for _, sub := range persona.GlobalSubagentFilesFor(client.Agent) {
			subExists, subErr := r.files.Exists(filepath.Join(r.opts.Home, filepath.FromSlash(sub.Path)))
			if subErr != nil || !subExists {
				return false
			}
		}
	}
	return len(clients) > 0
}

// globalPersonaNote compares the door in the human's home with the files this
// binary would install. It is a note, not a Problem: a project with the block and
// the project agent still works without the global door; what is lost is odachi
// appearing in every other folder. The fix is the same `odachi init`.
func (r *runner) globalPersonaNote(clients []persona.Client) string {
	if r.opts.Home == "" {
		return ""
	}

	missing, stale := []string{}, []string{}
	doors := 0
	for _, client := range clients {
		file, ok := persona.GlobalFilesFor(client.Agent)
		if !ok {
			continue
		}
		doors++
		path := filepath.Join(r.opts.Home, filepath.FromSlash(file.Path))
		display := "~/" + file.Path

		exists, err := r.files.Exists(path)
		if err != nil {
			return "could not check the global door " + display + ": " + oneLine(err.Error()) + "; run odachi init"
		}
		if !exists {
			missing = append(missing, display)
			continue
		}

		data, err := r.files.Read(path)
		if err != nil {
			return "could not read the global door " + display + ": " + oneLine(err.Error()) + "; run odachi init"
		}
		if string(data) != file.Content {
			stale = append(stale, display)
		}
	}

	var result string
	if doors > 0 {
		switch {
		case len(missing) > 0:
			result = "the global door is not in " + strings.Join(missing, ", ") + "; it is opt-in: run odachi init --global if you want odachi in any folder"
		case len(stale) > 0:
			result = "the global door does not match this binary in " + strings.Join(stale, ", ") + "; run odachi init --global"
		default:
			result = "the global door is up to date in the home"
		}
	}

	// The door is global and the agents it invokes are too, so they are compared
	// by the same command and named by the same line. A client without a door
	// (Command Code) has only its subagents, which still carry this part.
	result = joinNote(result, r.globalSubagentsNote(clients))
	result = joinNote(result, r.runtimeSectionNote(clients))
	result = joinNote(result, r.opencodeDefaultNote(clients))
	result = joinNote(result, r.designPluginNote(clients))
	return result
}

// runtimeSectionNote compares the user-level runtime section of each chosen
// client with the one this binary installs. A missing section or an old one is
// a note, not a problem: the client still reads the project block, but the
// agent no longer knows its runtime from its own instructions. It is empty
// when every chosen client is current.
func (r *runner) runtimeSectionNote(clients []persona.Client) string {
	if r.opts.Home == "" {
		return ""
	}
	missing, stale := []string{}, []string{}
	voice := persona.Novato
	if name, _, err := r.profiles.Resolve(r.opts.Dir); err == nil && strings.TrimSpace(name) != "" {
		voice = name
	}
	scope, known := r.blockScope()
	if !known {
		scope = persona.SkillsHome
	}
	for _, client := range clients {
		file, ok, err := rules.RuntimeFileFor(client.Agent, voice, scope)
		if err != nil || !ok {
			continue
		}
		display := "~/" + file.Path
		path := filepath.Join(r.opts.Home, filepath.FromSlash(file.Path))
		exists, err := r.files.Exists(path)
		if err != nil {
			return "could not check the runtime section " + display + ": " + oneLine(err.Error()) + "; run odachi init"
		}
		current := ""
		if exists {
			data, err := r.files.Read(path)
			if err != nil {
				return "could not read the runtime section " + display + ": " + oneLine(err.Error()) + "; run odachi init"
			}
			current = string(data)
		}
		if !strings.Contains(current, persona.RuntimeBegin) {
			missing = append(missing, display)
			continue
		}
		if updated, changed := persona.WithRuntimeBlock(current, file.Content); changed && updated != current {
			stale = append(stale, display)
		}
	}
	switch {
	case len(missing) > 0:
		return "the runtime section is not in " + strings.Join(missing, ", ") + "; run odachi init"
	case len(stale) > 0:
		return "the runtime section does not match this binary in " + strings.Join(stale, ", ") + "; run odachi init"
	}
	return ""
}

// joinNote appends one note sentence to a growing detail line, keeping the
// separator rule in one place.
func joinNote(result, extra string) string {
	switch {
	case extra == "":
		return result
	case result == "":
		return extra
	default:
		return result + "; " + extra
	}
}

// designPluginNote audits the third home copy the binary installs: the OpenCode
// plugin that delivers canvas comments to the session. It is a note like the door
// and the subagents -the project works without it, and the comments are still in
// the folder- but a stale copy teaches an old protocol, so the line names it.
func (r *runner) designPluginNote(clients []persona.Client) string {
	if r.opts.Home == "" || r.opts.Plugin == nil {
		return ""
	}

	opencode := false
	for _, client := range clients {
		if client.Agent == persona.SelectionOpenCode {
			opencode = true
			break
		}
	}
	if !opencode {
		return ""
	}

	display := "~/" + r.opts.Plugin.RelPath
	path := filepath.Join(r.opts.Home, filepath.FromSlash(r.opts.Plugin.RelPath))
	exists, err := r.files.Exists(path)
	if err != nil {
		return "could not check the design plugin " + display + ": " + oneLine(err.Error()) + "; run odachi init"
	}
	if !exists {
		return "the design plugin is not in " + display + "; it travels with the home door: run odachi init --global"
	}
	current, err := r.files.Read(path)
	if err != nil {
		return "could not read the design plugin " + display + ": " + oneLine(err.Error()) + "; run odachi init"
	}
	if string(current) != string(r.opts.Plugin.Content) {
		return "the design plugin does not match this binary in " + display + "; run odachi init --global"
	}
	return "the design plugin matches this binary in " + display
}

// subagentAssignments is the effective model table the generated
// subagents run with, resolved through the same chain as the quorum
// check: since 0495 the machine global wins per agent over the project's
// fallback, and the home files were regenerated from those effective
// values. An absent or unreadable resolution degrades to no assignments:
// its own checks already name that problem, and this note only ever
// compares, never refuses (0490).
func (r *runner) subagentAssignments() map[string]string {
	if resolved, ok, err := r.effectiveReview(); ok {
		if err != nil {
			return nil
		}
		return resolved.Config.Subagents
	}
	content, exists, err := r.read(layout.Review)
	if err != nil || !exists {
		return nil
	}
	config, err := reviewtoml.Decode([]byte(content))
	if err != nil {
		return nil
	}
	return config.Subagents
}

// globalSubagentsNote compares the subagents in the home with the files this
// binary would install there. Like the door it is a note: the project works
// without them, and what is lost is delegating and verifying in a project that
// never writes `.opencode/`.
//
// The expected bytes are rendered with this project's [subagents] table, so a
// home file carrying its assigned model line is up to date here and stale in a
// project that assigns none. That is the per-project truth this check owes:
// a setup --subagent-model run is machine scope and records no project table,
// so its model lines read stale in a project that declares none -correct,
// because this check answers for this project, and re-running init here
// installs the bytes this project declares (0490).
func (r *runner) globalSubagentsNote(clients []persona.Client) string {
	if r.opts.Home == "" {
		return ""
	}

	assignments := r.subagentAssignments()
	missing, stale := []string{}, []string{}
	dirs := []string{}
	for _, client := range clients {
		files := persona.GlobalSubagentFilesForWithModels(client.Agent, assignments)
		if len(files) == 0 {
			continue
		}
		dirs = append(dirs, "~/"+client.HomeSubagentDir)

		for _, file := range files {
			path := filepath.Join(r.opts.Home, filepath.FromSlash(file.Path))
			display := "~/" + file.Path

			exists, err := r.files.Exists(path)
			if err != nil {
				return "could not check the global subagents " + display + ": " + oneLine(err.Error()) + "; run odachi init --global"
			}
			if !exists {
				missing = append(missing, display)
				continue
			}

			data, err := r.files.Read(path)
			if err != nil {
				return "could not read the global subagents " + display + ": " + oneLine(err.Error()) + "; run odachi init --global"
			}
			if string(data) != file.Content {
				stale = append(stale, display)
			}
		}
	}

	switch {
	case len(missing) > 0:
		return "the global subagents are not in " + strings.Join(dirs, ", ") + "; run odachi init --global to install them"
	case len(stale) > 0:
		return "the global subagents do not match this binary in " + strings.Join(stale, ", ") + "; run odachi init --global"
	case len(dirs) == 0:
		return ""
	default:
		return "the global subagents are up to date in " + strings.Join(dirs, ", ")
	}
}

// opencodeDefaultNote says whether the global OpenCode config starts a session
// with the door. It is a note: the door works without it, the human's own
// default is respected, and the fix is the same `odachi init --global`.
func (r *runner) opencodeDefaultNote(clients []persona.Client) string {
	if r.opts.Home == "" {
		return ""
	}

	hasOpenCode := false
	for _, client := range clients {
		if client.Agent == "opencode" {
			hasOpenCode = true
			break
		}
	}
	if !hasOpenCode {
		return ""
	}

	door, ok := persona.GlobalFilesFor("opencode")
	if !ok {
		return ""
	}

	// A missing door is already the previous note's sentence; this one only
	// speaks when the door is installed and the config does not choose it.
	doorPath := filepath.Join(r.opts.Home, filepath.FromSlash(door.Path))
	exists, err := r.files.Exists(doorPath)
	if err != nil || !exists {
		return ""
	}

	rel := path.Join(path.Dir(path.Dir(door.Path)), "opencode.json")
	jsoncRel := strings.TrimSuffix(rel, ".json") + ".jsonc"
	target := filepath.Join(r.opts.Home, filepath.FromSlash(rel))
	display := "~/" + rel

	exists, err = r.files.Exists(target)
	if err != nil {
		return "could not check " + display + ": " + oneLine(err.Error()) + "; run odachi init --global"
	}
	if !exists {
		if jsoncExists, err := r.files.Exists(filepath.Join(r.opts.Home, filepath.FromSlash(jsoncRel))); err == nil && jsoncExists {
			target = filepath.Join(r.opts.Home, filepath.FromSlash(jsoncRel))
			display = "~/" + jsoncRel
			exists = true
		}
	}
	if !exists {
		return "the door is installed but " + display + " has no default_agent; run odachi init --global"
	}

	data, err := r.files.Read(target)
	if err != nil {
		return "could not read " + display + ": " + oneLine(err.Error()) + "; run odachi init --global"
	}

	agent, found, err := domainopencode.CurrentAgent([]byte(data))
	if err != nil {
		return "could not read the default agent in " + display + ": " + oneLine(err.Error()) + "; run odachi init --global"
	}
	if !found {
		return "the door is installed but " + display + " does not choose it; run odachi init --global"
	}
	if agent != persona.AgentName {
		return "your default agent is " + agent + " in " + display + ", not " + persona.AgentName + "; set default_agent if you want odachi in any folder"
	}
	return ""
}

// leftovers names the per-client persona files v0.10.0 wrote, when they are still
// there: one line for the human to read, or empty when there are none. They still
// work as a voice, but they no longer mirror the block, so the new agent is the
// one to pick.
func (r *runner) leftovers() (string, error) {
	found := make([]string, 0, len(persona.Deprecated()))
	for _, file := range persona.Deprecated() {
		exists, err := r.exists(file)
		if err != nil {
			return "", err
		}
		if exists {
			found = append(found, file)
		}
	}
	if len(found) == 0 {
		return "", nil
	}
	return "left over from v0.10.0: " + strings.Join(persona.DeprecatedDirs(), " and ") +
		" (the old personas): the agent of this version is " + persona.FileName + "; you can delete them", nil
}

// named is the voice a body belongs to, by name. Text that is neither is text
// somebody edited by hand, and saying so is more useful than naming a voice that
// is not there.
func named(body string) string {
	for _, name := range persona.Names() {
		voice, err := persona.Voice(name)
		if err != nil {
			continue
		}
		if strings.TrimSpace(voice) == body {
			return name
		}
	}
	return "neither one: they edited it by hand"
}

// loadSkills reads every skills/<name>/SKILL.md. A directory without a SKILL.md
// is not a skill, which is the same rule `odachi skills` applies.
func (r *runner) loadSkills() ([]skill.Skill, error) {
	dirPath := filepath.Join(r.opts.Dir, skillsDir)
	names, err := r.files.List(dirPath)
	if err != nil {
		return nil, err
	}

	loaded := make([]skill.Skill, 0, len(names))
	for _, name := range names {
		entry := filepath.Join(dirPath, name)
		isDir, err := r.files.IsDir(entry)
		if err != nil {
			return nil, err
		}
		if !isDir {
			continue
		}

		rel := skillsDir + "/" + name + "/" + skillFile
		content, exists, err := r.read(rel)
		if err != nil {
			return nil, err
		}
		if !exists {
			continue
		}
		loaded = append(loaded, skill.Parse(name, rel, content))
	}
	return loaded, nil
}

// ignored: proof/ lives inside the tree it certifies, so without an ignore rule
// every write invalidates the evidence that was already there. Two mechanisms
// count, and either one is enough: the project's own .gitignore (the block
// `odachi init` writes) and the per-directory .gitignore the proof itself lands
// with. Only when neither is there is the evidence moving the tree, and then the
// fix is the command that writes the rule: init owns it now, and `check` is what
// produces evidence, not what protects it.
//
// The verdicts are not checked here: they live in the clone's store, outside the
// worktree, so there is no rule they could need.
//
// An existing but empty directory is still a warning: nothing is broken yet, and
// the next write is the one that would be.
func (r *runner) ignored() domaindoctor.Check {
	type part struct {
		rel    string
		ignore string
		detail string
	}

	parts := []part{
		{
			rel:    proofDir,
			ignore: proofDir + "/" + ignoreFile,
			detail: proofDir + "/ is not ignored: every proof would invalidate the next one",
		},
	}

	gitignore, hasGitignore, err := r.read(ignoreFile)
	if err != nil {
		return r.unreadable(domaindoctor.CheckIgnored, ignoreFile, err)
	}

	protected := []string{}
	problems := []string{}
	warnings := []string{}

	for _, p := range parts {
		found, err := r.isDir(p.rel)
		if err != nil {
			return r.unreadable(domaindoctor.CheckIgnored, p.rel, err)
		}
		if !found {
			continue
		}

		// The repository's rules first: that is what init writes, and it survives
		// a clone. The lazy file is the second mechanism, kept for the projects
		// that never ran init.
		if hasGitignore && domaindoctor.IgnoredBy(gitignore, p.rel) {
			protected = append(protected, p.rel+" via "+ignoreFile)
			continue
		}

		has, err := r.exists(p.ignore)
		if err != nil {
			return r.unreadable(domaindoctor.CheckIgnored, p.ignore, err)
		}
		if has {
			protected = append(protected, p.rel+" with its own "+ignoreFile)
			continue
		}

		files, err := r.files.List(filepath.Join(r.opts.Dir, filepath.FromSlash(p.rel)))
		if err != nil {
			return r.unreadable(domaindoctor.CheckIgnored, p.rel, err)
		}
		if len(files) == 0 {
			warnings = append(warnings, p.rel+"/ exists and is empty: there is nothing to ignore yet")
			continue
		}

		problems = append(problems, p.detail)
	}

	switch {
	case len(problems) > 0:
		return domaindoctor.Broken(domaindoctor.CheckIgnored, strings.Join(problems, "; "), "run odachi init")
	case len(warnings) > 0:
		return domaindoctor.Warning(domaindoctor.CheckIgnored, strings.Join(warnings, "; "))
	case len(protected) == 0:
		return domaindoctor.OK(domaindoctor.CheckIgnored, "there are no proofs yet: nothing to ignore")
	default:
		return domaindoctor.OK(domaindoctor.CheckIgnored, "yes: "+strings.Join(protected, " and ")+": they do not move the tree they certify")
	}
}

// legacyFolder reports the folder older releases used. The distinction that matters
// is whether the rules inside it are still the ones being read: a project that
// never moved its fence has a fence nobody enforces, and that is a problem, not a
// notice. Once the new path exists too, the old file is dead weight and the line
// is a warning.
func (r *runner) legacyFolder() domaindoctor.Check {
	old := layout.LegacyDir

	oldFiles := []string{}
	for _, name := range []string{filepath.Base(layout.Profile), filepath.Base(layout.Fence), filepath.Base(layout.Review), store.Agents} {
		if r.has(filepath.FromSlash(filepath.Join(old, name))) {
			oldFiles = append(oldFiles, filepath.ToSlash(filepath.Join(old, name)))
		}
	}
	for _, name := range []string{store.Reviews, store.Backups} {
		if found, err := r.isDir(filepath.Join(old, name)); err == nil && found {
			oldFiles = append(oldFiles, filepath.ToSlash(filepath.Join(old, name))+"/")
		}
	}

	if len(oldFiles) == 0 && !r.has(filepath.Join(old, filepath.Base(layout.Roles))) {
		return domaindoctor.OK(domaindoctor.CheckLeftovers, "there is no "+old+"/: the rules live in odd/ and the store in the clone")
	}

	// A rule that moved in name but not in place: the file the team wrote is not
	// the one this binary reads.
	notRead := []string{}
	for _, to := range []string{layout.Profile, layout.Fence, layout.Review, layout.Roles} {
		from := filepath.ToSlash(filepath.Join(old, filepath.Base(to)))
		if r.has(filepath.FromSlash(from)) && !r.has(to) {
			notRead = append(notRead, from+" (today "+to+")")
		}
	}
	if len(notRead) > 0 {
		return domaindoctor.Broken(domaindoctor.CheckLeftovers,
			"the rules this project wrote are not read any more: "+strings.Join(notRead, ", ")+"; a fence nobody enforces is worse than no fence",
			"run odachi store move (it adopts the evidence and prints the git mv for the rules)")
	}

	return domaindoctor.Warning(domaindoctor.CheckLeftovers,
		old+"/ is still there ("+strings.Join(oldFiles, ", ")+") and nothing reads it; run odachi store move to adopt the evidence, then the git mv it prints")
}

// has reports whether a project-relative path exists.
func (r *runner) has(rel string) bool {
	found, err := r.exists(rel)
	return err == nil && found
}

// unreadable turns an adapter error into a line a human can act on. doctor reads
// a project it did not write, so a permission error is a line and never a panic.
func (r *runner) unreadable(number int, rel string, err error) domaindoctor.Check {
	return domaindoctor.Broken(number,
		"could not read "+rel+": "+oneLine(err.Error()),
		"check the permissions and run odachi doctor again")
}

// read is one project-relative read. exists is false when the file is not there,
// which every check treats as a state and not as an error.
func (r *runner) read(rel string) (content string, exists bool, err error) {
	path := filepath.Join(r.opts.Dir, filepath.FromSlash(rel))

	exists, err = r.files.Exists(path)
	if err != nil || !exists {
		return "", false, err
	}

	data, err := r.files.Read(path)
	if err != nil {
		return "", true, err
	}
	return string(data), true, nil
}

// exists is read's question without the bytes.
func (r *runner) exists(rel string) (bool, error) {
	path := filepath.Join(r.opts.Dir, filepath.FromSlash(rel))
	return r.files.Exists(path)
}

// isDir is exists for a directory: a file with that name is not what the check
// is asking about.
func (r *runner) isDir(rel string) (bool, error) {
	path := filepath.Join(r.opts.Dir, filepath.FromSlash(rel))
	return r.files.IsDir(path)
}

// regular is "a file, not a directory, not nothing": the hook names a binary, and
// a directory with that name is not one.
func (r *runner) regular(path string) (bool, error) {
	found, err := r.files.Exists(path)
	if err != nil || !found {
		return false, err
	}
	isDir, err := r.files.IsDir(path)
	if err != nil {
		return false, err
	}
	return !isDir, nil
}

// isBareName reports whether the hook named the binary by name instead of by
// path: a bare name is resolved through the PATH, a path is resolved by existing.
func isBareName(name string) bool {
	return !strings.ContainsAny(name, `/\`)
}

// nextSession answers check 14: does the note a session leaves name the newest
// feature? The newest feature is the highest task document, and the note is read
// only when it exists - the convention is the project's.
func (r *runner) nextSession() domaindoctor.Check {
	all, err := tasks.All(r.files, r.opts.Dir)
	if err != nil {
		// The unreadable folder is check 12's problem, and saying it twice is not a
		// second opinion: this line only admits it has nothing to compare against.
		return domaindoctor.OK(domaindoctor.CheckNextSession, "there is no feature to compare against: "+oneLine(err.Error())+", and check 12 says why")
	}

	newest := 0
	if len(all) > 0 {
		newest = all[len(all)-1].Number
	}

	content, exists, err := r.read(sessionFile)
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckNextSession, oneLine(err.Error()), "check the permissions of docs")
	}
	check := domaindoctor.NextSession(newest, content, exists, tasks.Totals(all))
	if check.Status != domaindoctor.StatusOK || !exists {
		return check
	}
	if r.opts.Git == nil {
		return check
	}
	root, err := store.Root(r.opts.Dir, r.opts.Git)
	if err != nil {
		return domaindoctor.Warning(domaindoctor.CheckNextSession,
			"could not determine whether docs/next-session.md is stale: "+oneLine(err.Error())+"; check the repository and run odachi doctor again")
	}
	snap, _, err := resume.Build(resume.Options{Dir: r.opts.Dir, Store: root, Version: r.opts.Version}, r.files)
	if err != nil {
		return domaindoctor.Warning(domaindoctor.CheckNextSession,
			"could not read the artifacts to check whether docs/next-session.md is stale: "+oneLine(err.Error())+"; check the project and run odachi resume --write")
	}
	if stale := resume.Stale(content, snap); len(stale) > 0 {
		return domaindoctor.Warning(domaindoctor.CheckNextSession,
			"docs/next-session.md is stale: "+strings.Join(stale, "; ")+"; run odachi resume --write")
	}
	return check
}

// environment is the check that explains a proof failing for a reason nobody can
// see: the PATH a command inherits when Windows cuts it (0210).
func (r *runner) environment() domaindoctor.Check {
	return domaindoctor.Environment(r.opts.Path, r.opts.GOOS)
}

// reviewMode is check 20: the RESOLVED mode and the layer that decided it,
// through the same chain the gate obeys (0495). A silent seeded file
// declares nothing and is never credited with a decision; no file at all
// resolves on-from-global or on-by-default exactly as the gate resolves
// it. A corrupt layer is this check's problem, naming its file. Only when
// no home seam can locate the machine layer at all does the legacy
// project-file reading answer.
func (r *runner) reviewMode() domaindoctor.Check {
	resolved, ok, err := r.effectiveReview()
	if ok && err != nil {
		return domaindoctor.Broken(domaindoctor.CheckReviewMode, oneLine(err.Error()),
			"fix the file named above, or remove it and run odachi doctor again")
	}
	if ok {
		phrase := reviewapp.ModeSourcePhrase(resolved.Sources.Mode, resolved.Config.Mode)
		return domaindoctor.OK(domaindoctor.CheckReviewMode,
			"review: "+resolved.Config.Mode+" ("+phrase+")")
	}

	exists, err := r.exists(layout.Review)
	if err != nil {
		return r.unreadable(domaindoctor.CheckReviewMode, layout.Review, err)
	}
	if exists {
		return domaindoctor.OK(domaindoctor.CheckReviewMode,
			"there is "+layout.Review+": the project's file declares the mode")
	}
	return domaindoctor.Warning(domaindoctor.CheckReviewMode,
		"no "+layout.Review+": review is off by default and no file declares a mode; run odachi review mode on to declare one")
}

// count is how an English sentence counts things.
func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// oneLine keeps every message on one line, whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}
