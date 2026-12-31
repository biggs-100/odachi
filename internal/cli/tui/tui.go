package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/biggs-100/odachi/internal/app/configure"
	initapp "github.com/biggs-100/odachi/internal/app/init"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/cli"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
	"github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/rules"
)

// tuiState is what the first screen reads: the facts the wizard starts from. It
// is detected, never written: opening the TUI changes nothing.
type tuiState struct {
	Version    string
	Project    bool
	Clients    string
	Skills     string
	Voice      string
	VoiceScope string
	Review     string
	Models     map[string]string
	// Subagents is the model each generated subagent runs with, read from the
	// same file the lenses come from. A name absent here inherits the session
	// model, which is what the generated files carried before the table
	// existed (0490).
	Subagents map[string]string
	// Verify is the model odd/review.toml declares for the verifier, and
	// ClientModels the model each client's own file carries today. The models
	// section shows them and remembers them as the detected value, so a row that
	// is not touched is never a write (0337).
	Verify       string
	ClientModels map[string]string
	// ClientModelErrs is the reason a client's file could not be read, by client.
	// The row says so instead of showing an empty value it cannot vouch for (0337).
	ClientModelErrs map[string]string
	// Axes is the profile in force, one configurable field per row: the editor
	// renders what the file says today, never a second copy (0336).
	Axes []profile.Axis
	// The five scalars odd/review.toml carries, read where the file was read so
	// the limits section shows the values in force and a row kept as it was is a
	// no-op. Zero is a real value for some of them, so the section carries the
	// numbers read, never a second copy of the decision (0342).
	MaxPromptKB  int
	KeepVerdicts int
	KeepPrompts  int
	CheckTimeout int
	LensTimeout  int
	// Checks is the declared tools odd/review.toml carries, read where the file
	// was read so the checks section edits the list the project owns. The severity
	// each one carries is shown but never offered for edit: it fixes the verdict
	// and stays the file's decision (0346).
	Checks []review.Check
}

// Run opens the installation and configuration wizard. It refuses before the
// first screen when there is no terminal: a wizard that writes escape codes into a
// pipe is a script's problem disguised as a screen.
func Run(dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {

	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
			cli.UsageFor("tui", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: tui takes no flags: odachi tui")
		return start.CodeBlocked
	}

	if !cli.IsTerminal(stdin) || cli.StreamTarget(stdout) == nil {
		_, _ = fmt.Fprintln(stderr, "odachi: la tui necesita una terminal; configura con odachi setup (o odachi init) y sus flags")
		return start.CodeBlocked
	}

	state, err := detectTUIState(dir)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+cli.OneLine(err.Error()))
		return start.CodeBlocked
	}

	model := newTUIModel(state)
	model.dir = dir
	model.run = newTUIRunner(dir)
	if _, err := tea.NewProgram(model, tea.WithInput(stdin), tea.WithOutput(stdout), tea.WithAltScreen()).Run(); err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: la tui se cerró con un error: "+cli.OneLine(err.Error()))
		return start.CodeBlocked
	}
	return start.CodeOK
}

// detectTUIState reads the facts the wizard shows first. Every read is a read: no
// file is written and no state is changed.
func detectTUIState(dir string) (tuiState, error) {
	state := tuiState{Version: cli.Version, Review: "off"}

	content, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	switch {
	case err == nil:
		state.Project = rules.HasBlock(string(content))
	case !errors.Is(err, os.ErrNotExist):
		return tuiState{}, fmt.Errorf("could not read AGENTS.md: %w", err)
	}

	stored, err := cli.AgentSelection{}.Written(dir)
	if err != nil {
		return tuiState{}, fmt.Errorf("could not read %s: %w", persona.SelectionPath, err)
	}
	state.Clients = strings.TrimSpace(stored.Agents)
	if state.Clients == "" {
		state.Clients = persona.SelectionBoth
	}
	// The skills scope is detection, not a second decision: persona weighs the
	// stored choice, then the copy already here, then home, the same order init
	// uses (0465). Only the stored choice missing makes the copy a question.
	craftHere := false
	if strings.TrimSpace(stored.Skills) == "" {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(".agents/skills"))); err == nil {
			craftHere = true
		} else if !errors.Is(err, os.ErrNotExist) {
			return tuiState{}, fmt.Errorf("could not check .agents/skills: %w", err)
		}
	}
	state.Skills, _ = persona.SkillsScope{Stored: strings.TrimSpace(stored.Skills), CraftHere: craftHere}.Resolve()

	voice, code, message := cli.CurrentProfile(dir, "odachi tui", false)
	if code != start.CodeOK {
		return tuiState{}, errors.New(message)
	}
	if voice != nil {
		state.Voice = voice.Name
		state.Axes = profile.Axes(*voice)
	}
	state.VoiceScope = cli.VoiceScopeFor(dir)

	config, _, problem := cli.CleanLimits(dir)
	if problem != "" {
		return tuiState{}, errors.New(problem)
	}
	if strings.EqualFold(config.Mode, review.ModeOn) {
		state.Review = review.ModeOn
	}
	state.Models = make(map[string]string, len(config.Lenses))
	for lens, model := range config.Lenses {
		state.Models[lens] = model
	}
	if len(config.Subagents) > 0 {
		state.Subagents = make(map[string]string, len(config.Subagents))
		for name, model := range config.Subagents {
			state.Subagents[name] = model
		}
	}
	state.Verify = config.Verify
	state.MaxPromptKB = config.MaxPromptKB
	state.KeepVerdicts = config.KeepVerdicts
	state.KeepPrompts = config.KeepPrompts
	state.CheckTimeout = config.CheckTimeout
	state.LensTimeout = config.LensTimeout
	state.Checks = config.Checks

	// The clients' models live in each client's own file, so the section reads
	// them where the verbs write them: one reader beside the writers, never a
	// second copy of the choice (0337).
	home, err := cli.Home{}.Home()
	if err != nil {
		return tuiState{}, fmt.Errorf("could not find the home to read the clients' models: %w", err)
	}
	clientModels, unreadable, err := initapp.ReadClientModels(home, cli.Disk(dir))
	if err != nil {
		return tuiState{}, err
	}
	state.ClientModels = clientModels
	// A file this reader cannot parse is a row that says so, not a verb that
	// refuses to open: the wizard configures three sections and only one of them
	// depends on that file (0337).
	state.ClientModelErrs = unreadable
	return state, nil
}

// tuiStep is where the wizard is: the linear order, with the scope and the
// skills screens skipped when the choice they ask does not exist.
type tuiStep int

const (
	stepState tuiStep = iota
	stepScope
	stepClients
	stepSkills
	stepVoice
	stepReview
	stepSummary
	stepApply
	// stepProfile is the second section of the hub: the six axes of the profile in
	// force, which is what a person comes back to change (0336).
	stepProfile
	// stepModels is the third section: the model the verifier runs with and the
	// model each installed client reads, which is the choice that decides who
	// answers (0337).
	stepModels
	// stepLimits is the fourth section: the five scalars of odd/review.toml that
	// decide the prompt budget, the two retention lifetimes, the check
	// ceiling and the lens budget (0342, 0490).
	stepLimits
	// stepChecks is the fifth section: the declared tools of odd/review.toml. A
	// person can edit each one's name, command and remedy, but not its severity,
	// which fixes the verdict and stays the file's decision (0346).
	stepChecks
)

// The options each single-choice screen offers, in the order a human reads them.
var (
	tuiClients = []string{persona.SelectionBoth, persona.SelectionOpenCode, persona.SelectionClaude, persona.SelectionCommandCode, persona.SelectionAntigravity}
	tuiSkills  = []string{persona.SkillsHome, persona.SkillsProject}
	tuiVoices  = voiceNames()
	// tuiVoiceScopes is where the voice is written. Machine sets the default in
	// the home; project keeps the old, local odd/profile.toml (0357).
	tuiVoiceScopes   = []string{configure.VoiceMachine, configure.VoiceProject}
	voiceScopeLabels = []string{"máquina (default)", "proyecto (solo aquí)"}
	tuiLenses        = review.AllLenses()
	tuiSubagents     = review.AllSubagents()

	// tuiMenu is the hub: the sections the first screen offers, each with the
	// screen it opens. The install section opens on the hub itself and walks the
	// table from there; the others are screens whose route comes back here
	// (0336, 0337, 0342, 0346).
	tuiMenu = []tuiSection{
		{label: "instalar y configurar", step: stepState},
		{label: "perfil", step: stepProfile},
		{label: "modelos", step: stepModels},
		{label: "límites", step: stepLimits},
		{label: "checks", step: stepChecks},
	}

	// tuiScopes is the choice a folder that is not a project had to be given: a
	// machine-only setup writes nothing here, init is what creates the project.
	tuiScopes = []string{"machine", "project"}
)

// tuiSection is one row of the hub: what a human reads and where enter goes.
type tuiSection struct {
	label string
	step  tuiStep
}

// modelVerifier is the key of the verifier's row in the models section. The
// clients' rows are keyed by the name the client table and --model use, so the
// screen and the verb cannot spell a client two ways (0337).
const modelVerifier = "verifier"

// modelRefusal is the one sentence both editors give: the review screen and the
// models section check the same rule, and a second sentence is how two screens
// start disagreeing (0337).
const modelRefusal = "el modelo no es un identificador: usa provider/name#variant"

// clientModelRefusal answers the one empty value a client's row cannot keep while
// its file names a model: no verb removes that key, so the row has to say where
// the line lives (0337).
const clientModelRefusal = "un cliente no se queda sin modelo desde aquí: escribe uno, o borra la clave model de su archivo"

// tuiSteps is every screen the wizard has, in the order the table walks them.
var tuiSteps = []tuiStep{stepState, stepScope, stepClients, stepSkills, stepVoice, stepReview, stepSummary, stepApply, stepProfile, stepModels, stepLimits, stepChecks}

// tuiRoute is where one screen goes: forward with enter, backward with esc, and
// whether the screen exists for this run at all. The table is the only place
// navigation is written, so a new screen is a row and a test can walk every row
// instead of trusting two switches to stay in step (0336).
type tuiRoute struct {
	forward tuiStep
	back    tuiStep
	when    func(tuiModel) bool
}

var tuiRoutes = map[tuiStep]tuiRoute{
	stepState: {forward: stepScope, back: stepState, when: always},
	// A project already carries the block: there is nothing to decide about the
	// scope, so the question is walked past in both directions.
	stepScope:   {forward: stepClients, back: stepState, when: func(m tuiModel) bool { return !m.state.Project }},
	stepClients: {forward: stepSkills, back: stepScope, when: always},
	// The skills screen belongs to init: a machine-only setup installs the craft
	// once per machine and has no project copy to choose.
	stepSkills:  {forward: stepVoice, back: stepClients, when: func(m tuiModel) bool { return m.init }},
	stepVoice:   {forward: stepReview, back: stepSkills, when: always},
	stepReview:  {forward: stepSummary, back: stepVoice, when: always},
	stepSummary: {forward: stepApply, back: stepReview, when: always},
	stepApply:   {forward: stepApply, back: stepSummary, when: always},
	// The profile section has one screen: esc is the way back to the menu.
	stepProfile: {forward: stepProfile, back: stepState, when: always},
	// The models section is the same shape: one screen, and esc is the menu.
	stepModels: {forward: stepModels, back: stepState, when: always},
	// The limits section is the fourth screen of that shape (0342).
	stepLimits: {forward: stepLimits, back: stepState, when: always},
	// The checks section is the fifth, and esc is the menu (0346).
	stepChecks: {forward: stepChecks, back: stepState, when: always},
}

// always is the row of a screen that exists for every run.
func always(tuiModel) bool { return true }

// forwardStep walks the table from the screen the wizard is on to the first one
// that exists for this run.
func (m tuiModel) forwardStep() tuiStep {
	next := tuiRoutes[m.step].forward
	for steps := 0; next != m.step && steps < len(tuiSteps); steps++ {
		if tuiRoutes[next].when(m) {
			return next
		}
		next = tuiRoutes[next].forward
	}
	return m.step
}

// backStep is forwardStep in the other direction.
func (m tuiModel) backStep() tuiStep {
	prev := tuiRoutes[m.step].back
	for steps := 0; prev != m.step && steps < len(tuiSteps); steps++ {
		if tuiRoutes[prev].when(m) {
			return prev
		}
		prev = tuiRoutes[prev].back
	}
	return m.step
}

// tuiRun is what the wizard calls: the operations it applies, plus the host's
// model catalog the picker shows. It embeds configure.Runner instead of growing
// that interface, because the app that applies operations must not gain a read it
// never uses -a verb that only writes has no reason to spawn `opencode models`- and
// the fake in a test implements the same two halves (0338).
type tuiRun interface {
	configure.Runner
	// Catalog answers the models the host serves, and false when it cannot say.
	Catalog() ([]string, bool)
	// Limits writes the five scalars of the limits section. Only the fields the
	// human changed are set (0342).
	Limits(choice limitChoice) error
	// Checks writes the declared checks the human edited. Each edit carries the
	// identity read from the file and the three editable fields; severity is not
	// among them and the app keeps the file's (0346).
	Checks(edits []checkChoice) error
}

// limitChoice is one write of the limits section: a pointer per scalar, nil for
// the three the human left alone. It travels to the review app unchanged so the
// app decides how each value is normalized and what stays preserved (0342).
type limitChoice struct {
	MaxPromptKB  *int
	KeepVerdicts *int
	KeepPrompts  *int
	CheckTimeout *int
	LensTimeout  *int
}

// checkChoice is one check the wizard edited. Identity is the name read from the
// file, so a rename still locates its row; the other three are the new values.
// There is no severity field on purpose: a person cannot change the verdict from
// here (0346).
type checkChoice struct {
	Identity string
	Name     string
	Command  string
	Remedy   string
}

// The three editable fields of a check, in the order the editor walks them. The
// severity is deliberately absent from this list: it is shown on the row but no
// key opens it (0346).
const (
	checkFieldName = iota
	checkFieldCommand
	checkFieldRemedy
	checkFieldCount
)

// checkFieldLabel is the name a person reads for an editable field. The labels
// fit the row's gutter the same way the other nested lists do (0346).
func checkFieldLabel(field int) string {
	switch field {
	case checkFieldName:
		return "nombre"
	case checkFieldCommand:
		return "comando"
	case checkFieldRemedy:
		return "remedio"
	}
	return ""
}

// The five rows of the limits section, keyed by the TOML key they write. The
// keys are the ones a person reads in odd/review.toml, so a row and the line it
// edits cannot drift apart (0342).
const (
	limitMaxPromptKB  = "max_prompt_kb"
	limitKeepVerdicts = "keep_verdicts"
	limitKeepPrompts  = "keep_prompts"
	limitCheckTimeout = "check_timeout_s"
	limitLensTimeout  = "lens_timeout_s"
)

// limitRefusal is the sentence a value the domain refuses earns. A number that
// cannot be parsed is the other refusal, and both keep the editor open (0342).
const limitNumberRefusal = "el valor tiene que ser un número entero"

// catalogState is what the wizard knows about the host's list: nothing yet, one
// probe in flight, the answer, or the fact that the host could not answer. It is
// a state and not a pair of flags because "still asking" and "asked and unable"
// are the two a screen has to tell apart, and only one of them is worth a
// sentence (0338).
type catalogState int

const (
	catalogIdle catalogState = iota
	catalogAsking
	catalogReady
	catalogFailed
)

// catalogMsg is the host's answer as the tea runtime delivers it, off the key
// loop: the screen never blocks on a process (0338).
type catalogMsg struct {
	models []string
	ok     bool
}

// The two sentences the picker adds to the host's entries: the row that opens the
// line editor, and the state the screen shows while the probe runs (0338).
const (
	manualModelRow   = "escribir a mano"
	detectingCatalog = "detectando…"
	// pickerNoMatches is the muted line a filter with no matches earns: it
	// names the manual door that stays reachable under it (0481).
	pickerNoMatches = "sin coincidencias: escribe el id a mano"
)

// The sentences a probe that produced no list earns. They are two because they are
// two facts: one host could not be asked, the other answered that there is nothing
// here, and a screen that used one sentence for both would be guessing (0338).
const (
	catalogFailedNote = "no se pudo leer la lista de modelos del host: escribe el id a mano, o comprueba que el host responde"
	catalogEmptyNote  = "el host no nombró ningún modelo aquí: escribe el id a mano"
)

// claudeModelAliases are the model aliases Claude Code documents for --model. The
// probe answers OpenCode's catalogue, so offering that list on a Claude row would
// name models this client does not serve. The three names Claude Code accepts were
// checked against its CLI reference in 2026-11; a slice cannot be a constant in Go,
// so this is the one declaration to update when the client renames one (0338).
var claudeModelAliases = []string{"sonnet", "opus", "haiku"}

// claudeAliasNote explains a list that is not the host's: these are short names,
// and the last row of the picker is where the full identifier is written (0338).
const claudeAliasNote = `son alias de Claude Code: el id completo está en "escribir a mano"`

// commandCodeModelNote explains why a Command Code row has no host catalogue:
// the probe answers OpenCode's catalogue, and Command Code serves its own /model
// ids, so the identifier is written by hand.
const commandCodeModelNote = `Command Code usa sus propios ids de /model: escribe el id a mano`

// tuiModel is the wizard: the detected facts, the choices and where it stands.
type tuiModel struct {
	state tuiState
	// dir is the folder the wizard configures. It is the context the header
	// names under the title; empty means nothing to name and the line is left
	// out, which keeps the screens readable in a test (0338).
	dir string
	// width and height are the terminal size the runtime last reported. Zero
	// until the first tea.WindowSizeMsg: the screens then draw as the 80x24
	// terminal they were designed for, so a run that never reports a size -
	// every test that drives keys alone- keeps its frames (0479).
	width        int
	height       int
	step         tuiStep
	init         bool // the chosen action: initialize the project, or the machine only
	scope        int
	client       int
	skills       int
	voice        int
	voiceScope   int
	menu         int
	reviewCursor int
	// The profile section: which row the cursor is on (the axes, then the apply
	// row), the value picker it opened, the values the human chose but did not
	// write yet, and the line the last apply left (0336).
	profileCursor int
	picking       bool
	pickCursor    int
	pending       map[string]string
	fieldMsg      string
	// The models section: which row the cursor is on, and the value the human
	// chose but did not write yet, keyed by row. A row that is not here was never
	// changed, which is what keeps the plan (and the disk) empty (0337).
	modelsCursor int
	modelPending map[string]string
	// lensFromHub is set once a lens row was kept in the models section: the
	// apply then writes the lens table even with the review off, which the
	// install flow alone never does (0490).
	lensFromHub bool
	// subagentsFromHub is the same mark for a subagent row: the apply then
	// writes the [subagents] table and regenerates the agent files (0490).
	subagentsFromHub bool
	// The limits section: which row the cursor is on and the scalar the human
	// chose but did not write yet, keyed by row. A row that is not here was never
	// changed, which is what keeps the write (and the checks array) alone (0342).
	limitsCursor  int
	limitsPending map[string]int
	// The checks section: which check row the cursor is on, whether its three
	// fields are open, which field owns the buffer, and the edited values keyed
	// by the identity read from the file. A check that was never opened has no
	// pending entry, which is what keeps the write empty (0346).
	checksCursor  int
	checkOpen     bool
	checkField    int
	checksPending map[string]checkChoice
	checkNotice   string
	// The host's catalog and the picker that shows it: the state of the one probe
	// the run makes, the entries it answered, whether the list is open, and which
	// entry its cursor is on. Both screens that edit a model -the review lens table
	// and the models section- share this one picker (0338).
	probe           catalogState
	catalog         []string
	pickingModel    bool
	modelPickCursor int
	// modelFilter is the text typed into the open picker: it owns the
	// keyboard from the moment the list opens, and an empty filter is the
	// unfiltered list the picker always drew. Opening, closing or
	// confirming the picker resets it, so a reopened picker never inherits
	// a stale search (0481).
	modelFilter string
	// edited is every axis the editor wrote in this run, by name: the voice op
	// recomputes the whole profile from the builtin, so these are re-applied after
	// it and an explicit edit is the last word (0336).
	edited  map[string]string
	editing bool
	// helpOpen overlays the key list on whatever screen stands: it is not a
	// step, so the step and every cursor and buffer under it stay untouched
	// and closing the overlay redraws the exact prior frame (0482).
	helpOpen bool
	buffer   string
	// editCursor is the editor's cursor as a rune index into buffer: every
	// editor opens with it at the end of the buffer, so typing appends as it
	// always did until an arrow moves it (0481).
	editCursor int
	editErr    string
	run        tuiRun
	applied    bool
	result     configure.Result
	// applying is true while the apply chain runs: the step in flight is
	// applyCurrent, the ones behind it wait in applyQueue, and neither esc
	// nor q abandons the apply partway (0482).
	applying     bool
	applyCurrent applyTask
	applyQueue   []applyTask
}

// newTUIModel is the model a run starts with, positioned on what the project
// already chose.
func newTUIModel(state tuiState) tuiModel {
	if state.Models == nil {
		state.Models = map[string]string{}
	}
	if state.Subagents == nil {
		state.Subagents = map[string]string{}
	}
	// A caller that did not read the file -a test, and the first day- still sees the
	// axes of the profile it named: the screen never renders an empty list (0336).
	if len(state.Axes) == 0 && state.Voice != "" {
		if resolved, err := profile.Resolve(profile.Builtin(), state.Voice); err == nil {
			state.Axes = profile.Axes(resolved)
		}
	}
	scopeName := state.VoiceScope
	if scopeName == "" {
		scopeName = configure.VoiceProject
	}
	state.VoiceScope = scopeName
	return tuiModel{
		state:         state,
		init:          state.Project,
		client:        indexOf(tuiClients, state.Clients),
		skills:        indexOf(tuiSkills, state.Skills),
		voice:         indexOf(tuiVoices, state.Voice),
		voiceScope:    indexOf(tuiVoiceScopes, scopeName),
		pending:       map[string]string{},
		limitsPending: map[string]int{},
		checksPending: map[string]checkChoice{},
		edited:        map[string]string{},
	}
}

// Init does nothing: the first screen is already the state.
func (m tuiModel) Init() tea.Cmd { return nil }

// Update handles the keys the wizard answers. Nothing here touches the disk: the
// choices are the model's until the apply screen runs them.
func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// The real size: list budgets and every truncation below read it, so a
		// resize re-plans the next frame without touching keys or buffers (0479).
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case catalogMsg:
		m.catalog = msg.models
		if msg.ok {
			// An answer with no entries is still an answer: the host looked and
			// named nothing here, which is a different fact from not being asked
			// and earns its own sentence (0338).
			m.probe = catalogReady
		} else {
			// Remembered as unable, not forgotten: a second visit finds the fact
			// instead of spawning the same process on every key (0338).
			m.probe = catalogFailed
		}
		return m, nil
	case applyStepMsg:
		// One apply step finished off the key loop: record it and hand back
		// the next step's command, until the chain runs out (0482).
		return m.applyStepResult(msg.err)
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.applying {
			// Mid-apply no key leaves: esc and q wait for the chain to
			// finish, and enter does nothing (0482).
			return m, nil
		}
		if m.helpOpen {
			// The overlay owns the keyboard without owning any state: esc
			// and ? close it, every other key is ignored, and ctrl+c above
			// kept its global precedence (0482).
			if msg.String() == "esc" || msg.String() == "?" {
				m.helpOpen = false
			}
			return m, nil
		}
		if m.pickingModel {
			return m.modelPickKey(msg)
		}
		if m.editing {
			return m.editKey(msg), nil
		}
		if msg.String() == "?" {
			// Help opens only where ? writes no text: the applying block
			// above, the filter picker and the editor have already taken
			// the key by the time this runs (0482).
			m.helpOpen = true
			return m, nil
		}
		if m.step == stepProfile {
			return m.profileKey(msg)
		}
		if m.step == stepModels {
			return m.modelsKey(msg)
		}
		if m.step == stepLimits {
			return m.limitsKey(msg)
		}
		if m.step == stepChecks {
			return m.checksKey(msg)
		}
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "esc":
			m = m.back()
		case "enter":
			if m.step == stepReview {
				return m.enterReview()
			}
			if m.step == stepSummary {
				return m.apply()
			}
			return m.next()
		case "tab":
			if m.step == stepReview {
				m.step = stepSummary
			}
			if m.step == stepVoice {
				m.voiceScope = (m.voiceScope + 1) % len(tuiVoiceScopes)
			}
		case "up", "k":
			m = m.move(-1)
		case "down", "j":
			m = m.move(1)
		}
	}
	return m, nil
}

// next advances one screen, committing the choice the screen was showing. The
// step it lands on is the table's answer, not a chain of ifs (0336).
func (m tuiModel) next() (tea.Model, tea.Cmd) {
	m = m.commit()
	// The menu is the one screen whose enter picks its destination: that is what a
	// menu is, and the table still says where each section starts (0336). The
	// row itself names the screen, so a fourth section is data and not a branch
	// (0337, 0342).
	if m.step == stepState && m.menu > 0 {
		section := tuiMenu[m.menu]
		m.step = section.step
		// The hub applies the voice in one section and edits the profile in another:
		// the rows are re-read on entry so they describe the file that stands (0336).
		if section.step == stepProfile && m.run != nil {
			if axes, err := m.run.Axes(); err == nil && len(axes) > 0 {
				m.state.Axes = axes
			}
		}
		return m.withCatalog()
	}
	m.step = m.forwardStep()
	return m.withCatalog()
}

// withCatalog fires the host's catalog probe when the wizard lands on a screen
// that picks a model, and only once per run. The answer is a command, so the
// screen is readable while the process runs; a second visit finds the state the
// first one left instead of asking the host again (0338).
func (m tuiModel) withCatalog() (tea.Model, tea.Cmd) {
	if m.step != stepReview && m.step != stepModels {
		return m, nil
	}
	cmd := m.detectModels()
	if cmd != nil {
		m.probe = catalogAsking
	}
	return m, cmd
}

// detectModels is the one place the wizard asks the host what it serves. It
// returns nil when the question was already asked, which is what keeps a run to
// one process: idle is the only state that asks (0338).
func (m tuiModel) detectModels() tea.Cmd {
	if m.probe != catalogIdle || m.run == nil {
		return nil
	}
	run := m.run
	return func() tea.Msg {
		models, ok := run.Catalog()
		return catalogMsg{models: models, ok: ok}
	}
}

// commit records the choice the screen is showing. Nothing here touches the disk.
func (m tuiModel) commit() tuiModel {
	switch m.step {
	case stepScope:
		m.init = tuiScopes[m.scope] == "project"
	case stepClients:
		m.state.Clients = tuiClients[m.client]
	case stepSkills:
		m.state.Skills = tuiSkills[m.skills]
	case stepVoice:
		m.state.Voice = tuiVoices[m.voice]
		m.state.VoiceScope = tuiVoiceScopes[m.voiceScope]
	}
	return m
}

// back is one screen towards the first one, skipping the screens this run does
// not have.
func (m tuiModel) back() tuiModel {
	if m.step == stepState {
		return m
	}
	m.step = m.backStep()
	return m
}

// enterReview toggles the switch on its row, or opens the model of the lens the
// cursor is on: the host's list when the probe answered one, the line editor
// otherwise (0338).
func (m tuiModel) enterReview() (tea.Model, tea.Cmd) {
	if m.reviewCursor == 0 {
		if m.state.Review == review.ModeOn {
			m.state.Review = review.ModeOff
		} else {
			m.state.Review = review.ModeOn
		}
		return m, nil
	}
	return m.openModelRow()
}

// openModelRow opens what a model row offers: the list the row shows when there is
// one to pick from, and the line editor otherwise. Typing is not removed by the
// picker, it is moved behind the list's last row (0338).
