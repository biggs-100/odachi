package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/biggs-100/odachi/internal/app/ask"
	initapp "github.com/biggs-100/odachi/internal/app/init"
	"github.com/biggs-100/odachi/internal/app/level"
	"github.com/biggs-100/odachi/internal/app/pack"
	"github.com/biggs-100/odachi/internal/app/plan"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/app/summary"
	"github.com/biggs-100/odachi/internal/app/undo"
	"github.com/biggs-100/odachi/internal/domain/agent"
	"github.com/biggs-100/odachi/internal/domain/persona"
	bundledskills "github.com/biggs-100/odachi/skills"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type ModelFlag []string

func (m *ModelFlag) String() string { return strings.Join(*m, ",") }

func (m *ModelFlag) Set(value string) error {
	*m = append(*m, value)
	return nil
}

// RunInit parses the flags and wires the Files adapter.
func RunInit(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		asJSON         bool
		skillsScope    string
		agents         string
		models         ModelFlag
		subagentModels ModelFlag
		global         bool
	)
	flags.BoolVar(&asJSON, "json", false, "machine output")
	flags.StringVar(&skillsScope, "skills", "", "where to install the skills: home | project (default: the stored choice, the copy already here, or home)")
	flags.StringVar(&agents, "agents", "", "which clients receive the native agents: opencode | claude | commandcode | antigravity | both")
	flags.Var(&models, "model", "client=model (repeatable): the model opencode, claude or commandcode reads")
	flags.Var(&subagentModels, "subagent-model", "name=model (repeatable): the model a generated subagent runs with (worker, verify, reviewer)")
	// --global was the only way to install the door until 0242 and it is now what
	// every run does. It stays accepted, and hidden from the help, so a script
	// written for an older version keeps working; a flag that cannot change the
	// Outcome is not offered as a choice.
	flags.BoolVar(&global, "global", false, "the default since 0242: init always installs the home door; kept so an older script does not break")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("init", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi init -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi init only takes flags (run odachi init -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	if skillsScope != "" {
		if _, err := persona.NormalizeSkills(skillsScope); err != nil {
			_, _ = fmt.Fprintf(stderr, "odachi: --skills has to be \"project\" or \"home\", not %q; project leaves the skills in the project, home leaves them in ~/.agents/skills\n", skillsScope)
			return start.CodeBlocked
		}
		skillsScope = strings.ToLower(strings.TrimSpace(skillsScope))
	}
	if strings.TrimSpace(agents) != "" {
		if _, err := persona.NormalizeSelection(agents); err != nil {
			_, _ = fmt.Fprintf(stderr, "odachi: %s; use opencode, claude, commandcode, antigravity or both\n", OneLine(err.Error()))
			return start.CodeBlocked
		}
	}
	selectedModels, err := initapp.ParseModels(models)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	flaggedSubagents, err := initapp.ParseSubagentModels(subagentModels)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	// The assignments this run renders are the file's table with the flag
	// merged over it: a rerun keeps what the project chose, and naming one
	// subagent does not clear the others (0490).
	mergedSubagents, mergeProblem := mergeSubagentModels(dir, flaggedSubagents)
	if mergeProblem != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: "+mergeProblem+"; the subagent models were left alone - fix it and run odachi init again")
		return start.CodeBlocked
	}

	created, err := EnsureHistory(dir)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+err.Error())
		return start.CodeBlocked
	}
	// A repository that already has a commit is a project that already lives, and
	// adopting odachi there is a different job from starting one: the CLI reads
	// that fact and the app decides the footprint. A folder whose history this run
	// just created is not that case, and neither is a repository git cannot read:
	// that one is a refusal, because the answer would install a footprint nobody
	// chose.
	existing, err := RepositoryLives(dir, created)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+err.Error())
		return start.CodeBlocked
	}

	// Since 0242 init always installs the door in the home: an agent lives only
	// there, and the project keeps the rules, the plan and the hook. A machine
	// that says it may not be touched cannot run the job, so the refusal names the
	// variable instead of writing half of it.
	if os.Getenv("ODACHI_NO_SETUP") != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: ODACHI_NO_SETUP=1 is set: init writes the door in the home and the home is not touched; unset the variable to run init")
		return start.CodeBlocked
	}

	result := initapp.Run(initapp.Options{
		Dir:            dir,
		Exe:            HookExe(),
		PathMissing:    PathMissing(),
		Profiles:       WrittenProfile{},
		Agents:         agents,
		Models:         selectedModels,
		SubagentModels: mergedSubagents,
		AgentSelection: AgentSelection{},
		Home:           Home{},
		Global:         true,
		Review:         ReviewDefault{},
		Skills:         skillsScope,
		Existing:       existing,
		External:       ProjectStateExternal(dir),
	}, Disk(dir), &InitSkills{dir: dir, verb: "odachi init"})
	// A flag that named an assignment is recorded in odd/review.toml, the file
	// the next run reads it from: the rendered files already carry the lines,
	// and this write is what keeps a later plain init from stripping them
	// (0490).
	if flaggedSubagents != nil && result.Code == start.CodeOK {
		written := reviewapp.SetConfig(reviewapp.ConfigOptions{Dir: dir, Subagents: mergedSubagents}, Disk(dir), ReviewModeCodec{})
		if written.Code != start.CodeOK {
			_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(written.Message))
			return start.CodeBlocked
		}
	}
	if created {
		line := "project history: I created it in this folder (git init); it is what lets me prove that a proof belongs to this state of the code"
		result.Lines = append([]string{line}, result.Lines...)
	}
	if len(result.Files) > 0 || created {
		result.Files = append([]string{".git/"}, result.Files...)
	}

	// init prints its own block, so the voice is picked here rather than in
	// reportOutcome. The profile in force decides the language, never the files
	// this run wrote (0359).
	voice := VoiceProfileName(dir, "odachi init")
	return ReportInit(result, voice, asJSON, stdout, stderr)
}

// mergeSubagentModels is the table a run renders: the project's [subagents]
// with the flag's assignments over it. A file the tool cannot read is refused
// when the flag asks to merge into it -the base would be empty and the flag's
// assignments would replace the project's table wholesale- while a run without
// the flag keeps what it always did: nothing merged, and init's own path keeps
// such a file byte for byte. The refusal is the sentence CleanLimits already
// gives a broken file (0490).
func mergeSubagentModels(dir string, flagged map[string]string) (map[string]string, string) {
	config, _, problem := CleanLimits(dir)
	if problem != "" {
		if flagged != nil {
			return nil, problem
		}
		return nil, ""
	}
	merged := map[string]string{}
	for name, model := range config.Subagents {
		merged[name] = model
	}
	for name, model := range flagged {
		merged[name] = model
	}
	if len(merged) == 0 {
		return nil, ""
	}
	return merged, ""
}

// RunSetup parses the flags and installs the global half. It takes no directory:
// the point is that the folder the human is in is not touched. The installer
// runs it after copying the binary, so the first conversation already has an
// agent that knows the verbs.
func RunSetup(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi setup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		agents         string
		models         ModelFlag
		subagentModels ModelFlag
		asJSON         bool
		dryRun         bool
	)
	flags.StringVar(&agents, "agents", "", "opencode | claude | commandcode | antigravity | both (default: the clients installed in the home)")
	flags.Var(&models, "model", "client=model (repeatable): the model opencode, claude or commandcode reads")
	flags.Var(&subagentModels, "subagent-model", "name=model (repeatable): the model a generated subagent runs with (worker, verify, reviewer)")
	flags.BoolVar(&dryRun, "dry-run", false, "report every file this run would write, and write none")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("setup", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi setup -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi setup only takes flags (run odachi setup -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	selectedModels, err := initapp.ParseModels(models)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	flaggedSubagents, err := initapp.ParseSubagentModels(subagentModels)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}

	if os.Getenv("ODACHI_NO_SETUP") != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: ODACHI_NO_SETUP=1 is set: this machine's home is not touched; unset it to run setup")
		return start.CodeBlocked
	}

	binDir := ""
	if exe, err := os.Executable(); err == nil {
		binDir = filepath.Dir(exe)
	}
	result := initapp.RunSetup(initapp.Options{
		Profiles:       WrittenProfile{},
		Agents:         agents,
		Models:         selectedModels,
		SubagentModels: flaggedSubagents,
		Home:           Home{},
		DryRun:         dryRun,
		BinDir:         binDir,
		GOOS:           runtime.GOOS,
		Shell:          os.Getenv("SHELL"),
		ZDotDir:        os.Getenv("ZDOTDIR"),
		XDGConfigHome:  os.Getenv("XDG_CONFIG_HOME"),
	}, SetupFiles(dryRun), &InitSkills{dir: ".", verb: "odachi setup"})
	// setup is a different verb; only init, start and level are translated (0359).
	return ReportInit(result, "", asJSON, stdout, stderr)
}

// setupFiles is the disk the machine refresh reads through. A rehearsal gets a
// port that answers every question from the real disk and swallows every write:
// the run compares the bytes it would write and reports them, and not one byte
// moves. It lives in the CLI because it is a decision about this verb; the app
// only learns, through the report, that it was a rehearsal.
func SetupFiles(dryRun bool) initapp.Files {
	if !dryRun {
		return Files{}
	}
	return &DryRunFiles{real: Files{}}
}

// DryRunFiles is the rehearsal's disk: reads are real, writes are recorded and
// dropped. Backup is recorded too, because a run that would rewrite a file also
// would copy it first, and the report should not claim a backup nobody took.
type DryRunFiles struct {
	real Files
}

func (f *DryRunFiles) Exists(path string) (bool, error) { return f.real.Exists(path) }
func (f *DryRunFiles) Read(path string) ([]byte, error) { return f.real.Read(path) }
func (f *DryRunFiles) Write(string, []byte) error       { return nil }
func (f *DryRunFiles) Backup(path string) (string, error) {
	return path + ".bak", nil
}
func (f *DryRunFiles) MakeExecutable(string) error { return nil }
func (f *DryRunFiles) ProfileState(path string) (string, error) {
	return f.real.ProfileState(path)
}

func (f *DryRunFiles) WriteProfile(string, []byte) error {
	return nil
}
func (f *DryRunFiles) Remove(string) error { return nil }

// InitSkills is the join between `odachi init` and `odachi pack`. init decides
// where the skills go — the project's cross-client directory, or the human's home
// when the scope says one copy per machine — and pack owns how a skill is
// installed: the destination table, the backup before a differing file, the
// identical bytes skipped.
//
// The join lives here, in the CLI, and not in internal/app/init importing
// internal/app/pack: the CLI is the only layer that already wires pack's payload
// and its two adapters, and an app that imports another app would inherit its
// error strings and its destination table for a job that is not its own.
type InitSkills struct {
	dir string
	// verb is the command this run is: the refusal names it, because a failed
	// `setup` that says `init` sends the human to a command this run already did.
	verb string
}

// Install writes the skills job the scope asks for and turns what pack reports
// into the lines a human reads. Project scope keeps the old two destinations: the
// curriculum in the project and bootstrap in the home. Home scope puts the whole
// payload in the home; it never deletes a project copy an earlier run left.
func (s InitSkills) Install(scope string, dryRun bool) initapp.SkillReport {
	// A binary that does not carry its own payload is a failed install for every
	// scope: there is nothing to put in the project and nothing in the machine, so
	// the run did not do its job. It is not a destination left pending.
	if _, ok := bundledskills.Bootstrap(); !ok {
		return initapp.SkillReport{
			Blocked: "this binary does not carry the " + bundledskills.BootstrapName + " skill: it is an incomplete installation; download odachi again",
			Next:    s.verb,
			Fatal:   true,
		}
	}

	if scope == persona.SkillsHome {
		all, err := bundledskills.All()
		if err != nil {
			return initapp.SkillReport{Blocked: OneLine(err.Error()) + "; download odachi again", Next: s.verb, Fatal: true}
		}
		home := pack.Run(pack.Options{Agents: agent.Standard, Scope: string(agent.ScopeHome), Dir: s.dir, Skills: Payload(all), DryRun: dryRun}, Disk(s.dir), Home{})
		report := s.Report(scope, ScopedResult{scope: string(agent.ScopeHome), result: home})
		if standard, err := agent.Resolve(agent.Standard); err == nil {
			exists, err := (Files{}).Exists(filepath.Join(s.dir, filepath.FromSlash(standard.Dest)))
			if err == nil && exists {
				report.Notice = append(report.Notice, standard.Display()+": it already had a copy from an earlier init; I did not touch it: now the skills live in "+standard.In(agent.ScopeHome).Display())
			}
		}
		return report
	}

	curriculum, err := bundledskills.Curriculum()
	if err != nil {
		return initapp.SkillReport{Blocked: OneLine(err.Error()) + "; download odachi again", Next: s.verb, Fatal: true}
	}
	bootstrap, _ := bundledskills.Bootstrap()

	// The project gets the craft, in the cross-client location every client
	// reads. The home gets the one skill that teaches how to arrive, because
	// before a project exists the home is the only place a skill can live.
	project := pack.Run(pack.Options{Agents: agent.Standard, Dir: s.dir, Skills: Payload(curriculum), DryRun: dryRun}, Disk(s.dir), Home{})
	home := pack.Run(pack.Options{Agents: agent.Standard, Scope: string(agent.ScopeHome), Dir: s.dir, Skills: Payload([]bundledskills.Skill{bootstrap}), DryRun: dryRun}, Disk(s.dir), Home{})
	return s.Report(scope,
		ScopedResult{scope: string(agent.ScopeProject), result: project},
		ScopedResult{scope: string(agent.ScopeHome), result: home},
	)
}

// ScopedResult is one pack run and the scope it was asked for. The scope decides
// whether a failure there leaves the project without the craft.
type ScopedResult struct {
	scope  string
	result pack.Result
}

// report turns the pack results into one SkillReport. It is shared by the two
// scopes so the failure sentences and the fatal rule cannot drift.
func (s InitSkills) Report(scope string, results ...ScopedResult) initapp.SkillReport {
	report := initapp.SkillReport{}
	for _, scoped := range results {
		result := scoped.result
		for _, dest := range result.Dests {
			report.Dests = append(report.Dests, initapp.SkillDest{
				Label:     dest.Dest,
				Installed: dest.Installed,
				Replaced:  dest.BackedUp,
				Written:   dest.Written,
				Unchanged: dest.Unchanged,
				Files:     dest.Files,
			})
		}
		if result.Code == pack.CodeOK || report.Blocked != "" {
			continue
		}
		report.Blocked = BlockedSkills(result, s.verb)
		report.Next = s.verb
		// The rule is the scope the run chose, not the folder that failed: a
		// destination that failed for the scope this project asked for leaves it
		// without the craft -the project's own copy, or the machine that is now
		// the only place it lives. Any other destination is pending.
		report.Fatal = scoped.scope == scope
	}
	report.Notice = append(report.Notice, s.OtherProjectCopy()...)
	return report
}

// otherProjectCopy acknowledges a second project location: somebody who ran
// `pack --agents opencode` before init has the curriculum in that client's native
// directory too. init writes one project location and never deletes, so it says
// the other copy is there instead of pretending it is not.
func (s InitSkills) OtherProjectCopy() []string {
	files := Files{}
	standard, err := agent.Resolve(agent.Standard)
	if err != nil {
		return nil
	}
	lines := []string{}
	for _, a := range agent.Supported() {
		if a.Scope != agent.ScopeProject {
			continue
		}
		exists, err := files.Exists(filepath.Join(s.dir, filepath.FromSlash(a.Dest)))
		if err != nil || !exists {
			continue
		}
		lines = append(lines, a.Display()+": it already has a copy of the skills (odachi pack --agents "+a.Name+" put it there); I do not touch it: the project one is "+standard.Display())
	}
	return lines
}

// blockedSkills is the sentence for a destination that could not be written:
// the file, the reason the adapter gave, and the command that retries it -the
// verb that ran, because a failed `setup` that says `init` sends the human to a
// command this run already did.
func BlockedSkills(result pack.Result, verb string) string {
	for _, dest := range result.Dests {
		if dest.Failure == nil {
			continue
		}
		return "could not write " + dest.Failure.Path + ": " + dest.Failure.Reason + "; check the permissions and run " + verb + " again"
	}
	return OneLine(result.Message)
}

// voiceProfileName asks the one resolver which profile is in force without
// changing any domain input. A run that cannot resolve has no voice, and keeps
// the English bytes it would have printed before this feature (0359).
func VoiceProfileName(dir, verb string) string {
	loaded, code, _ := CurrentProfile(dir, verb, false)
	if code != start.CodeOK || loaded == nil {
		return ""
	}
	return loaded.Name
}

// ReportInit prints what init did. Unlike the other verbs it always prints its
// block on a block, because the block contains the three lines the human has to
// paste into a hook odachi did not write.
func ReportInit(result initapp.Result, profileName string, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		files := result.Files
		if files == nil {
			files = []string{}
		}
		skills := make([]InitSkillDest, 0, len(result.SkillDests))
		for _, dest := range result.SkillDests {
			destFiles := dest.Files
			if destFiles == nil {
				destFiles = []string{}
			}
			skills = append(skills, InitSkillDest{
				Dest:      dest.Label,
				Installed: dest.Installed,
				Replaced:  dest.Replaced,
				Unchanged: dest.Unchanged,
				Files:     destFiles,
			})
		}
		personas := make([]InitPersonaDest, 0, len(result.PersonaDests))
		for _, dest := range result.PersonaDests {
			destFiles := dest.Files
			if destFiles == nil {
				destFiles = []string{}
			}
			personas = append(personas, InitPersonaDest{
				Client:    dest.Client,
				Scope:     dest.Scope,
				Dir:       dest.Dir,
				Written:   dest.Written,
				Unchanged: dest.Kept,
				Files:     destFiles,
			})
		}
		payload := struct {
			Code     int               `json:"code"`
			Message  string            `json:"message"`
			Next     string            `json:"next,omitempty"`
			Lines    []string          `json:"lines,omitempty"`
			Files    []string          `json:"files"`
			Skills   []InitSkillDest   `json:"skills"`
			Personas []InitPersonaDest `json:"personas"`
			DryRun   bool              `json:"dry_run,omitempty"`
		}{
			Code:     result.Code,
			Message:  result.Message,
			Next:     result.Next,
			Lines:    result.Lines,
			Files:    files,
			Skills:   skills,
			Personas: personas,
			DryRun:   result.DryRun,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}

	lines := result.Lines
	if len(lines) == 0 {
		lines = []string{result.Message}
	}

	out := stdout
	if result.Code != start.CodeOK {
		out = stderr
	}
	for i, line := range VoiceLines(profileName, lines) {
		if i == 0 && result.Code != start.CodeOK {
			line = "odachi: " + line
		}
		_, _ = fmt.Fprintln(out, line)
	}
	return result.Code
}

// InitSkillDest is one row of the machine report: the same destination a human
// reads on the same run, with what it got.
type InitSkillDest struct {
	Dest      string   `json:"dest"`
	Installed int      `json:"installed"`
	Replaced  int      `json:"replaced,omitempty"`
	Unchanged int      `json:"unchanged"`
	Files     []string `json:"files"`
}

// InitPersonaDest is one client's native agent in the same report: which client,
// which scope, where it reads agents from, what this run did there, and the file
// it owns. Project and home are two rows because they are two files with two
// jobs: the mirror obeys the project, the door works in any folder.
type InitPersonaDest struct {
	Client    string   `json:"client"`
	Scope     string   `json:"scope"`
	Dir       string   `json:"dir"`
	Written   int      `json:"written"`
	Unchanged int      `json:"unchanged"`
	Files     []string `json:"files"`
}

// Outcome is what every verb hands the printer: one line for a human, or JSON
// for a machine. start, ask, level and summary all return this shape.
// report prints the result of `odachi start`.
func Report(result start.Result, profileName string, asJSON bool, stdout, stderr io.Writer) int {
	return ReportOutcome(Outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Profile: result.Profile,
		Task:    result.Task,
		Files:   result.Files,
		Voice:   profileName,
	}, asJSON, stdout, stderr)
}

// reportAsk prints the result of `odachi ask`.
func ReportAsk(result ask.Result, asJSON bool, stdout, stderr io.Writer) int {
	return ReportOutcome(Outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Task:    result.Task,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

// reportPlan prints the result of `odachi plan`.
func ReportPlan(result plan.Result, asJSON bool, stdout, stderr io.Writer) int {
	return ReportOutcome(Outcome{
		Code:    result.Code,
		Message: result.Message,
		Task:    result.Task,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

// reportLevel prints the result of `odachi level`.
func ReportLevel(result level.Result, profileName string, asJSON bool, stdout, stderr io.Writer) int {
	return ReportOutcome(Outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Profile: result.Profile,
		Task:    result.Task,
		Files:   result.Files,
		Voice:   profileName,
	}, asJSON, stdout, stderr)
}

// reportSummary prints the result of `odachi summary`.
func ReportSummary(result summary.Result, asJSON bool, stdout, stderr io.Writer) int {
	return ReportOutcome(Outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Task:    result.Task,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

// reportUndo prints the result of `odachi undo`.
func ReportUndo(result undo.Result, asJSON bool, stdout, stderr io.Writer) int {
	return ReportOutcome(Outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

func IsTerminal(in io.Reader) bool {
	file, ok := in.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// StreamTarget is the writer a run streams to, or nil when the writer is not a
// terminal. A pipe nobody drains fills and blocks the command writing to it; the
// proof already keeps both streams, so the live copy is a courtesy a terminal
// can accept and a pipe cannot.
func StreamTarget(w io.Writer) io.Writer {
	file, ok := w.(*os.File)
	if !ok {
		return nil
	}
	info, err := file.Stat()
	if err != nil {
		return nil
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return nil
	}
	return w
}

// firstOf is the first non-empty value: two environment names for the same fact
// (Windows and the rest), and joining them would invent a person.
func FirstOf(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
