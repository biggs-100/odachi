package persona_test

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/persona"
)

// TestNovatoTeachesAndSeniorLeads: the two personas are two voices, not two
// spellings of the same text. Novato tutors with the craft ceremony; senior leads
// with the decision and explains in fewer lines, without the ceremony.
func TestNovatoTeachesAndSeniorLeads(t *testing.T) {
	novato, err := persona.Voice(persona.Novato)
	if err != nil {
		t.Fatalf("Voice(novato): %v", err)
	}
	senior, err := persona.Voice(persona.Senior)
	if err != nil {
		t.Fatalf("Voice(senior): %v", err)
	}

	for _, want := range []string{"learns the craft", "odachi ask --craft", "odachi summary", "ask back", "sermon"} {
		if !strings.Contains(novato, want) {
			t.Errorf("the novato voice does not contain %q:\n%s", want, novato)
		}
	}
	for _, want := range []string{"Lead with the decision", "two or three lines", "proof"} {
		if !strings.Contains(senior, want) {
			t.Errorf("the senior voice does not contain %q:\n%s", want, senior)
		}
	}
	if strings.Contains(senior, "odachi ask --craft") {
		t.Errorf("the senior voice repeats the novato ceremony:\n%s", senior)
	}
	if novato == senior {
		t.Errorf("both voices are the same text")
	}
}

// TestOfficePeruVoiceIsForAnOfficeWithoutDeveloperJargon: the profile is useless
// if it answers a public servant in the vocabulary of a software team. The voice
// names the audience and the evidence habit, and leaves the build commands out
// (0354).
func TestOfficePeruVoiceIsForAnOfficeWithoutDeveloperJargon(t *testing.T) {
	name, err := persona.VoiceName("office-peru")
	if err != nil {
		t.Fatalf("VoiceName(office-peru) = %v, want nil", err)
	}
	if name != persona.OfficePeru {
		t.Errorf("VoiceName(office-peru) = %q, want %q", name, persona.OfficePeru)
	}
	voice, err := persona.Voice("office-peru")
	if err != nil {
		t.Fatalf("Voice(office-peru) = %v, want nil", err)
	}
	for _, want := range []string{"public office", "Peru", "primary source", "git"} {
		if !strings.Contains(voice, want) {
			t.Errorf("the office-peru voice does not contain %q:\n%s", want, voice)
		}
	}
	for _, forbidden := range []string{"go test", "odachi check --run", "pull request", "commit message"} {
		if strings.Contains(voice, forbidden) {
			t.Errorf("the office-peru voice carries developer jargon %q:\n%s", forbidden, voice)
		}
	}
	if !slices.Contains(persona.Names(), persona.OfficePeru) {
		t.Errorf("Names() = %v, want %q among them", persona.Names(), persona.OfficePeru)
	}
}

// TestVoicesEndInExactlyOneNewline: the renderer puts the text straight after the
// section's blank line and straight before the closing marker, so the newlines
// are the renderer's to compose and the text's to get right.
func TestVoicesEndInExactlyOneNewline(t *testing.T) {
	for _, name := range persona.Names() {
		voice, err := persona.Voice(name)
		if err != nil {
			t.Fatalf("Voice(%q): %v", name, err)
		}
		if !strings.HasSuffix(voice, "\n") || strings.HasSuffix(voice, "\n\n") {
			t.Errorf("%s: the voice does not end in exactly one newline: %q", name, voice)
		}
		if strings.HasPrefix(voice, "\n") {
			t.Errorf("%s: the voice starts with a newline: %q", name, voice)
		}
	}
}

// TestCIUsesTheSeniorVoice: ci is a profile, not a person. There is nobody to
// teach in a pipeline, and teaching an agent that is not a person is noise.
func TestCIUsesTheSeniorVoice(t *testing.T) {
	name, err := persona.VoiceName(persona.CI)
	if err != nil {
		t.Fatalf("VoiceName(ci): %v", err)
	}
	if name != persona.Senior {
		t.Fatalf("VoiceName(ci) = %q, want %q", name, persona.Senior)
	}

	ci, err := persona.Voice(persona.CI)
	if err != nil {
		t.Fatalf("Voice(ci): %v", err)
	}
	senior, err := persona.Voice(persona.Senior)
	if err != nil {
		t.Fatalf("Voice(senior): %v", err)
	}
	if ci != senior {
		t.Errorf("the ci voice is not the senior one:\n%s", ci)
	}
}

// TestVoiceNameTrimsAndIgnoresCase: a name arrives from a TOML file and from a
// flag, and a human types both.
func TestVoiceNameTrimsAndIgnoresCase(t *testing.T) {
	for input, want := range map[string]string{
		"  Novato ": persona.Novato,
		"SENIOR":    persona.Senior,
		"ci":        persona.Senior,
	} {
		got, err := persona.VoiceName(input)
		if err != nil {
			t.Fatalf("VoiceName(%q): %v", input, err)
		}
		if got != want {
			t.Errorf("VoiceName(%q) = %q, want %q", input, got, want)
		}
	}
}

// TestUnknownVoiceIsRefusedNamingWhatExists: nothing is guessed for a name that
// is not a voice, and the error says which two there are.
func TestUnknownVoiceIsRefusedNamingWhatExists(t *testing.T) {
	_, err := persona.Voice("principiante")
	if err == nil {
		t.Fatalf("Voice(principiante) returned a voice that does not exist")
	}
	for _, want := range []string{"principiante", persona.Novato, persona.Senior} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q: %v", want, err)
		}
	}
}

// TestDeprecatedIsTheV0100Install: the files the previous version wrote, named
// exactly, because the report and the check both point at them and the fix is the
// human deleting them.
func TestDeprecatedIsTheV0100Install(t *testing.T) {
	want := []string{
		".opencode/agents/odachi-novato.md",
		".opencode/agents/odachi-senior.md",
		".claude/output-styles/odachi-novato.md",
		".claude/output-styles/odachi-senior.md",
	}
	got := persona.Deprecated()
	if len(got) != len(want) {
		t.Fatalf("Deprecated() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Deprecated()[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	dirs := persona.DeprecatedDirs()
	if len(dirs) != 2 || dirs[0] != ".opencode/agents" || dirs[1] != ".claude/output-styles" {
		t.Fatalf("DeprecatedDirs() = %v, want the two client directories", dirs)
	}
}

// TestFilesMirrorTheBlockForEveryClient: one generated file per client, in the
// client's own selector directory, and the block is the last thing in it. The
// mirror is the whole point: the agent a human picks reads the same words as the
// block, so the voice and the rules cannot drift.
func TestFilesMirrorTheBlockForEveryClient(t *testing.T) {
	block := "# Project rules (odachi)\n\nla voz del perfil\n"
	files := persona.Files(block)

	primary := 0
	for _, client := range persona.Clients() {
		if client.HasPrimary {
			primary++
		}
	}
	if len(files) != primary {
		t.Fatalf("Files() = %d files, want %d (one per primary client)", len(files), primary)
	}
	wantPaths := []string{
		".opencode/agents/odachi.md",
		".claude/output-styles/odachi.md",
		".agents/agents/odachi.md",
	}
	for i, want := range wantPaths {
		if files[i].Path != want {
			t.Errorf("Files()[%d].Path = %q, want %q", i, files[i].Path, want)
		}
		if !strings.HasSuffix(files[i].Content, block) {
			t.Errorf("%s does not end with the block:\n%s", files[i].Path, files[i].Content)
		}
		if !strings.Contains(files[i].Content, "generated by odachi init") {
			t.Errorf("%s does not say it is generated:\n%s", files[i].Path, files[i].Content)
		}
	}
}

// TestOpenCodeFileIsAPrimaryAgent: Tab only cycles primary agents. A file the
// model alone can reach is not the selector the human asked for.
func TestOpenCodeFileIsAPrimaryAgent(t *testing.T) {
	for _, file := range persona.Files("bloque\n") {
		if file.Path != ".opencode/agents/odachi.md" {
			continue
		}
		for _, want := range []string{"mode: primary", "description:", "odachi:"} {
			if !strings.Contains(file.Content, want) {
				t.Errorf("%s does not carry %q:\n%s", file.Path, want, file.Content)
			}
		}
		return
	}
	t.Fatalf("Files() did not write the OpenCode agent")
}

// TestClaudeFileKeepsTheCodingInstructions: a style without that flag replaces
// Claude Code's own software engineering instructions, which is not a voice.
func TestClaudeFileKeepsTheCodingInstructions(t *testing.T) {
	for _, file := range persona.Files("bloque\n") {
		if file.Path != ".claude/output-styles/odachi.md" {
			continue
		}
		for _, want := range []string{"name: odachi", "keep-coding-instructions: true"} {
			if !strings.Contains(file.Content, want) {
				t.Errorf("%s does not carry %q:\n%s", file.Path, want, file.Content)
			}
		}
		return
	}
	t.Fatalf("Files() did not write the Claude agent")
}

// TestAntigravityFileIsAPrimaryAgent: Antigravity selects a primary agent with
// /agents or agy --agent, and mainAgent: true is what makes those agents
// selectable; the odachi door is not offered as a subagent.
func TestAntigravityFileIsAPrimaryAgent(t *testing.T) {
	for _, file := range persona.Files("bloque\n") {
		if file.Path != ".agents/agents/odachi.md" {
			continue
		}
		for _, want := range []string{"name: odachi", "mainAgent: true", "subagent: false", "description:", "odachi:"} {
			if !strings.Contains(file.Content, want) {
				t.Errorf("%s does not carry %q:\n%s", file.Path, want, file.Content)
			}
		}
		return
	}
	t.Fatalf("Files() did not write the Antigravity agent")
}

// TestGlobalFilesAreTheDoorInTheHome: the file the human finds in any folder is
// a door, not a project mirror. It lives in the client's global directory, reads
// the project's block when there is one, and sends a new folder to bootstrap.
func TestGlobalFilesAreTheDoorInTheHome(t *testing.T) {
	files := persona.GlobalFiles()

	wantPaths := []string{
		".config/opencode/agents/odachi.md",
		".claude/output-styles/odachi.md",
		".gemini/config/agents/odachi.md",
	}
	if len(files) != len(wantPaths) {
		t.Fatalf("GlobalFiles() = %d files, want %d", len(files), len(wantPaths))
	}
	for i, want := range wantPaths {
		if files[i].Path != want {
			t.Errorf("GlobalFiles()[%d].Path = %q, want %q", i, files[i].Path, want)
		}
		for _, marker := range []string{
			"entry door",
			"AGENTS.md",
			"<!-- odachi:begin -->",
			"drive/SKILL.md",
			"bootstrap/SKILL.md",
			"odachi init",
			"odachi start",
		} {
			if !strings.Contains(files[i].Content, marker) {
				t.Errorf("%s does not say %q:\n%s", want, marker, files[i].Content)
			}
		}
		if strings.Contains(files[i].Content, "# Project rules (odachi)") {
			t.Errorf("%s copies the project rules: the door is not a second owner", want)
		}
	}
}

// TestProjectAndGlobalShareTheName: the project copy wins inside an initialized
// project, and the global copy is the same name everywhere else. Two names would
// make the human learn which one to pick.
func TestProjectAndGlobalShareTheName(t *testing.T) {
	project := persona.Files("bloque\n")
	global := persona.GlobalFiles()
	if len(project) != len(global) {
		t.Fatalf("project %d files, global %d", len(project), len(global))
	}
	for i := range project {
		if filepath.Base(project[i].Path) != filepath.Base(global[i].Path) {
			t.Errorf("%s and %s do not share a name", project[i].Path, global[i].Path)
		}
	}
}

// TestSubagentFilesAreSubagentsForEveryClient: the worker and the verifier are
// native subagents, not primary agents. OpenCode gets `mode: subagent` and a
// permission block; Claude Code gets the name and, for the verifier, a tools
// allowlist without Edit or Write.
func TestSubagentFilesAreSubagentsForEveryClient(t *testing.T) {
	files := persona.SubagentFiles()

	wantPaths := []string{
		".opencode/agents/odachi-worker.md",
		".opencode/agents/odachi-verify.md",
		".opencode/agents/odachi-reviewer.md",
		".claude/agents/odachi-worker.md",
		".claude/agents/odachi-verify.md",
		".claude/agents/odachi-reviewer.md",
		".commandcode/agents/odachi-worker.md",
		".commandcode/agents/odachi-verify.md",
		".commandcode/agents/odachi-reviewer.md",
		".agents/agents/odachi-worker.md",
		".agents/agents/odachi-verify.md",
		".agents/agents/odachi-reviewer.md",
	}
	if len(files) != len(wantPaths) {
		t.Fatalf("SubagentFiles() = %d files, want %d", len(files), len(wantPaths))
	}
	for i, want := range wantPaths {
		if files[i].Path != want {
			t.Errorf("SubagentFiles()[%d].Path = %q, want %q", i, files[i].Path, want)
		}
		if !strings.Contains(files[i].Content, "generated by odachi init") {
			t.Errorf("%s does not say it is generated", want)
		}
	}
	for _, file := range files {
		switch file.Path {
		case ".opencode/agents/odachi-worker.md", ".opencode/agents/odachi-verify.md", ".opencode/agents/odachi-reviewer.md":
			if !strings.Contains(file.Content, "mode: subagent") {
				t.Errorf("%s is not an OpenCode subagent:\n%s", file.Path, file.Content)
			}
		case ".claude/agents/odachi-worker.md", ".claude/agents/odachi-verify.md", ".claude/agents/odachi-reviewer.md":
			if !strings.Contains(file.Content, "name: odachi-") {
				t.Errorf("%s does not declare the Claude name:\n%s", file.Path, file.Content)
			}
		case ".commandcode/agents/odachi-worker.md", ".commandcode/agents/odachi-verify.md", ".commandcode/agents/odachi-reviewer.md":
			if !strings.Contains(file.Content, "name: odachi-") || !strings.Contains(file.Content, "tools: \"") {
				t.Errorf("%s does not declare the Command Code name and tools:\n%s", file.Path, file.Content)
			}
		case ".agents/agents/odachi-worker.md", ".agents/agents/odachi-verify.md", ".agents/agents/odachi-reviewer.md":
			for _, want := range []string{"name: odachi-", "mainAgent: true", "subagent: true", "tools:\n  - "} {
				if !strings.Contains(file.Content, want) {
					t.Errorf("%s does not declare the Antigravity %q:\n%s", file.Path, want, file.Content)
				}
			}
		}
		if strings.Contains(file.Content, "mode: primary") {
			t.Errorf("%s declares mode: primary: subagents are not selected with Tab", file.Path)
		}
	}
}

// TestTheReviewerReadsOnlyTheFrozenTree: the reviewer may read files, but only
// the snapshot the prompt names - never the live worktree, git history or a
// shell. OpenCode drops the four read denies and keeps the rest; Claude gets a
// small allowlist without Edit, Bash or WebFetch.
func TestTheReviewerReadsOnlyTheFrozenTree(t *testing.T) {
	for _, file := range persona.SubagentFiles() {
		switch file.Path {
		case ".opencode/agents/odachi-reviewer.md":
			for _, want := range []string{"edit: deny", "bash: deny", "task: deny", "webfetch: deny"} {
				if !strings.Contains(file.Content, want) {
					t.Errorf("%s does not deny %q:\n%s", file.Path, want, file.Content)
				}
			}
			for _, gone := range []string{"read: deny", "glob: deny", "grep: deny", "list: deny"} {
				if strings.Contains(file.Content, gone) {
					t.Errorf("%s still says %q:\n%s", file.Path, gone, file.Content)
				}
			}
			if !strings.Contains(file.Content, "Read only the frozen candidate") {
				t.Errorf("%s lost the frozen-tree contract:\n%s", file.Path, file.Content)
			}
		case ".claude/agents/odachi-reviewer.md":
			if !strings.Contains(file.Content, "tools: Read, Grep, Glob") {
				t.Errorf("%s does not declare the read-only allowlist:\n%s", file.Path, file.Content)
			}
			if strings.Contains(file.Content, "tools: []") {
				t.Errorf("%s still declares an empty tool list:\n%s", file.Path, file.Content)
			}
		case ".commandcode/agents/odachi-reviewer.md":
			if !strings.Contains(file.Content, "tools: \"read_file, read_directory, grep, glob\"") {
				t.Errorf("%s does not declare only the read-only tools:\n%s", file.Path, file.Content)
			}
			for _, gone := range []string{"shell_command", "edit_file", "write_file", "web_fetch", "web_search"} {
				if strings.Contains(file.Content, gone) {
					t.Errorf("%s grants %q to the reviewer:\n%s", file.Path, gone, file.Content)
				}
			}
			if !strings.Contains(file.Content, "Read only the frozen candidate") {
				t.Errorf("%s lost the frozen-tree contract:\n%s", file.Path, file.Content)
			}
		case ".agents/agents/odachi-reviewer.md":
			if !strings.Contains(file.Content, "tools:\n  - read_file\n") {
				t.Errorf("%s does not declare only the read-only tool:\n%s", file.Path, file.Content)
			}
			for _, gone := range []string{"run_command", "edit_file", "write_file", "list_dir", "grep_search", "find_by_name"} {
				if strings.Contains(file.Content, "- "+gone) {
					t.Errorf("%s grants %q to the reviewer:\n%s", file.Path, gone, file.Content)
				}
			}
			if !strings.Contains(file.Content, "Read only the frozen candidate") {
				t.Errorf("%s lost the frozen-tree contract:\n%s", file.Path, file.Content)
			}
		}
	}
}

// TestTheVerifierIsReadOnly: the verifier must not be able to edit. OpenCode
// enforces it with `edit: deny`; Claude Code by leaving Edit and Write out of
// the tools allowlist. The worker keeps edit access and cannot delegate.
func TestTheVerifierIsReadOnly(t *testing.T) {
	for _, file := range persona.SubagentFiles() {
		switch file.Path {
		case ".opencode/agents/odachi-verify.md":
			for _, want := range []string{"edit: deny", "task: deny"} {
				if !strings.Contains(file.Content, want) {
					t.Errorf("%s does not carry %q:\n%s", file.Path, want, file.Content)
				}
			}
		case ".opencode/agents/odachi-worker.md":
			if !strings.Contains(file.Content, "task: deny") {
				t.Errorf("%s does not forbid delegating:\n%s", file.Path, file.Content)
			}
		case ".claude/agents/odachi-verify.md":
			if !strings.Contains(file.Content, "tools: Read, Grep, Glob, Bash") {
				t.Errorf("%s does not declare read-only tools:\n%s", file.Path, file.Content)
			}
			if strings.Contains(file.Content, "Edit") || strings.Contains(file.Content, "Write") {
				t.Errorf("%s allows editing:\n%s", file.Path, file.Content)
			}
		case ".commandcode/agents/odachi-verify.md":
			if !strings.Contains(file.Content, "shell_command") {
				t.Errorf("%s cannot run verification commands:\n%s", file.Path, file.Content)
			}
			if strings.Contains(file.Content, "edit_file") || strings.Contains(file.Content, "write_file") {
				t.Errorf("%s allows editing:\n%s", file.Path, file.Content)
			}
		case ".commandcode/agents/odachi-worker.md":
			for _, want := range []string{"edit_file", "write_file", "shell_command"} {
				if !strings.Contains(file.Content, want) {
					t.Errorf("%s cannot perform the worker's job, missing %q:\n%s", file.Path, want, file.Content)
				}
			}
		case ".agents/agents/odachi-verify.md":
			for _, want := range []string{"- read_file", "- run_command"} {
				if !strings.Contains(file.Content, want) {
					t.Errorf("%s cannot verify, missing %q:\n%s", file.Path, want, file.Content)
				}
			}
			for _, gone := range []string{"- edit_file", "- write_file"} {
				if strings.Contains(file.Content, gone) {
					t.Errorf("%s allows editing, grants %q:\n%s", file.Path, gone, file.Content)
				}
			}
		case ".agents/agents/odachi-worker.md":
			for _, want := range []string{"- read_file", "- write_file", "- edit_file", "- run_command"} {
				if !strings.Contains(file.Content, want) {
					t.Errorf("%s cannot perform the worker's job, missing %q:\n%s", file.Path, want, file.Content)
				}
			}
		}
	}
}

// TestTheWorkerRefusesWithoutTheSkillsSection: the prompt is the only place the
// rule can live, so a change that drops it must fail here. The sixth probe showed
// the parent drops the section and the worker started anyway (0238).
func TestTheWorkerRefusesWithoutTheSkillsSection(t *testing.T) {
	found := 0
	for _, file := range persona.SubagentFiles() {
		if filepath.Base(file.Path) != "odachi-worker.md" {
			continue
		}
		found++
		for _, want := range []string{
			"If that section is absent, return `status: blocked` with `skills_loaded: none` and name the missing section",
			"If the section says there are none, proceed",
		} {
			if !strings.Contains(file.Content, want) {
				t.Errorf("%s does not carry %q:\n%s", file.Path, want, file.Content)
			}
		}
	}
	if found == 0 {
		t.Fatal("no odachi-worker.md among SubagentFiles()")
	}
}

// TestSubagentFilesForUnknownClient: nothing is guessed for a client this table
// does not know.
func TestSubagentFilesForUnknownClient(t *testing.T) {
	if got := persona.SubagentFilesFor("inventado"); got != nil {
		t.Errorf("SubagentFilesFor(inventado) = %v, want nil", got)
	}
}

// TestCommandCodeHasSubagentsButNoPrimary: Command Code has no primary-agent
// selector, so odachi writes no primary mirror and no home door for it, but the
// three native subagents land in its project and home agent folders with the
// role's own tool allowlist.
func TestCommandCodeHasSubagentsButNoPrimary(t *testing.T) {
	if file, ok := persona.FilesFor("commandcode", "block"); ok {
		t.Errorf("FilesFor(commandcode) = %q, want no primary file", file.Path)
	}
	if file, ok := persona.GlobalFilesFor("commandcode"); ok {
		t.Errorf("GlobalFilesFor(commandcode) = %q, want no global door", file.Path)
	}
	for _, file := range persona.Files("bloque\n") {
		if strings.Contains(file.Path, "commandcode") {
			t.Errorf("Files() wrote a Command Code primary file: %s", file.Path)
		}
	}
	for _, file := range persona.GlobalFiles() {
		if strings.Contains(file.Path, "commandcode") {
			t.Errorf("GlobalFiles() wrote a Command Code door: %s", file.Path)
		}
	}

	project := persona.SubagentFilesFor("commandcode")
	if len(project) != len(persona.SubagentNames()) {
		t.Fatalf("SubagentFilesFor(commandcode) = %d files, want %d", len(project), len(persona.SubagentNames()))
	}
	for _, file := range project {
		if !strings.HasPrefix(file.Path, ".commandcode/agents/") {
			t.Errorf("Path = %q, want the Command Code project agents folder", file.Path)
		}
	}
	home := persona.GlobalSubagentFilesFor("commandcode")
	if len(home) != len(persona.SubagentNames()) {
		t.Fatalf("GlobalSubagentFilesFor(commandcode) = %d files, want %d", len(home), len(persona.SubagentNames()))
	}
	for _, file := range home {
		if !strings.HasPrefix(file.Path, ".commandcode/agents/") {
			t.Errorf("Path = %q, want the Command Code home agents folder", file.Path)
		}
	}
	if _, ok := persona.RoleFile("commandcode", "marketing", "d", "b", "s"); ok {
		t.Error("RoleFile(commandcode) = ok, want a refusal without a primary selector")
	}
}

// TestAntigravityAgentsLiveInItsFolders: the workspace agents live under
// .agents/agents and the personal ones under ~/.gemini/config/agents, where
// Antigravity App and CLI discover them.
func TestAntigravityAgentsLiveInItsFolders(t *testing.T) {
	primary, ok := persona.FilesFor("antigravity", "block")
	if !ok || primary.Path != ".agents/agents/odachi.md" {
		t.Fatalf("FilesFor(antigravity) = %q, %v; want .agents/agents/odachi.md", primary.Path, ok)
	}
	door, ok := persona.GlobalFilesFor("antigravity")
	if !ok || door.Path != ".gemini/config/agents/odachi.md" {
		t.Fatalf("GlobalFilesFor(antigravity) = %q, %v; want .gemini/config/agents/odachi.md", door.Path, ok)
	}
	if !strings.Contains(door.Content, "mainAgent: true") || !strings.Contains(door.Content, "subagent: false") {
		t.Errorf("the global door does not declare Antigravity's primary selector:\n%s", door.Content)
	}
	project := persona.SubagentFilesFor("antigravity")
	if len(project) != len(persona.SubagentNames()) {
		t.Fatalf("SubagentFilesFor(antigravity) = %d files, want %d", len(project), len(persona.SubagentNames()))
	}
	for _, file := range project {
		if !strings.HasPrefix(file.Path, ".agents/agents/") {
			t.Errorf("Path = %q, want the Antigravity project agents folder", file.Path)
		}
	}
	home := persona.GlobalSubagentFilesFor("antigravity")
	if len(home) != len(persona.SubagentNames()) {
		t.Fatalf("GlobalSubagentFilesFor(antigravity) = %d files, want %d", len(home), len(persona.SubagentNames()))
	}
	for _, file := range home {
		if !strings.HasPrefix(file.Path, ".gemini/config/agents/") {
			t.Errorf("Path = %q, want the Antigravity personal agents folder", file.Path)
		}
	}
}

// TestTheRendererDoesNotReadTheProfile: the voices do not depend on
// odd/profile.toml. If the two axes ever get wired together, this fails.
func TestTheRendererDoesNotReadTheProfile(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", "{{join .Imports \"\\n\"}}", ".").CombinedOutput()
	if err != nil {
		t.Skipf("go list did not run in this environment: %v: %s", err, out)
	}
	for _, path := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if strings.Contains(path, "profile") {
			t.Errorf("the voice renderer imports %q: ceremony and voice are two axes and never touch", path)
		}
	}
}

// TestTheDoorTellsTheAgentToRunTheCommands: the human installs odachi and talks.
// The door is the agent's instruction, so it runs the setup itself and never
// asks the human to type a verb.
func TestTheDoorTellsTheAgentToRunTheCommands(t *testing.T) {
	file, ok := persona.GlobalFilesFor("opencode")
	if !ok {
		t.Fatal("opencode has no global door")
	}
	for _, want := range []string{
		"set it up yourself",
		"Never ask the human to type these commands",
	} {
		if !strings.Contains(file.Content, want) {
			t.Errorf("the door does not contain %q:\n%s", want, file.Content)
		}
	}
}

// TestAgentNamesIsTheClosedSet: the review treats exactly these names as the
// tool's own plumbing. The set is a contract: a generated agent whose name is not
// here would be reviewed as if a human wrote it, and a human file whose name is
// here would disappear from review, which is the defect this list closes.
func TestAgentNamesIsTheClosedSet(t *testing.T) {
	want := []string{
		"odachi.md",
		"odachi-worker.md",
		"odachi-verify.md",
		"odachi-reviewer.md",
		"odachi-novato.md",
		"odachi-senior.md",
	}
	if got := persona.AgentNames(); !slices.Equal(got, want) {
		t.Errorf("AgentNames() = %v, want %v", got, want)
	}
}

// TestTheVoiceStylesTheChatAndNeverTheArtifacts: the voice is how the agent talks,
// not what it writes. Both voices say it, and they name the artifacts: a rule that
// says "the artifacts are English" and leaves the list out is the rule a model
// forgets at the first long file.
func TestTheVoiceStylesTheChatAndNeverTheArtifacts(t *testing.T) {
	for _, name := range []string{persona.Novato, persona.Senior} {
		voice, err := persona.Voice(name)
		if err != nil {
			t.Fatalf("Voice(%s): %v", name, err)
		}
		for _, want := range []string{
			"the artifacts are English",
			"identifiers",
			"comments",
			"documents",
			"commit messages",
			"pull requests",
			"the human's own words",
			"quoted as they were said",
			"regional slang",
			"voseo",
			"neutral Spanish",
			"emphasis",
		} {
			if !strings.Contains(voice, want) {
				t.Errorf("the %s voice does not carry %q:\n%s", name, want, voice)
			}
		}
	}
}

// TestOnlyTheHumanChangesTheLanguage: a tool result, a subagent's report or a pasted
// fragment is input, not a language switch. Without that rule the voice drifts on the
// first turn that begins with somebody else's words.
func TestOnlyTheHumanChangesTheLanguage(t *testing.T) {
	for _, name := range []string{persona.Novato, persona.Senior} {
		voice, err := persona.Voice(name)
		if err != nil {
			t.Fatalf("Voice(%s): %v", name, err)
		}
		for _, want := range []string{"Only the human changes the language", "subagent"} {
			if !strings.Contains(voice, want) {
				t.Errorf("the %s voice does not carry %q:\n%s", name, want, voice)
			}
		}
	}
}

// TestSubagentFilesWithoutModelsAreByteIdenticalToToday: with no assignment, every
// subagent file carries exactly the frontmatter it carried before assignments
// existed -for every client-, so a project that never named a model gains no byte
// (0490).
func TestSubagentFilesWithoutModelsAreByteIdenticalToToday(t *testing.T) {
	want := map[string]string{
		".opencode/agents/odachi-worker.md":      "---\ndescription: \"odachi-worker: implements a bounded task-doc step and returns evidence\"\nmode: subagent\npermission:\n  task: deny\n---\n",
		".opencode/agents/odachi-verify.md":      "---\ndescription: \"odachi-verify: verifies a delegated step without editing or committing\"\nmode: subagent\npermission:\n  edit: deny\n  task: deny\n---\n",
		".opencode/agents/odachi-reviewer.md":    "---\ndescription: \"odachi-reviewer: answers the review prompt with its JSON, reading only the frozen candidate\"\nmode: subagent\npermission:\n  edit: deny\n  bash: deny\n  task: deny\n  webfetch: deny\n  websearch: deny\n---\n",
		".claude/agents/odachi-worker.md":        "---\nname: odachi-worker\ndescription: \"odachi-worker: implements a bounded task-doc step and returns evidence\"\n---\n",
		".claude/agents/odachi-verify.md":        "---\nname: odachi-verify\ndescription: \"odachi-verify: verifies a delegated step without editing or committing\"\ntools: Read, Grep, Glob, Bash\n---\n",
		".claude/agents/odachi-reviewer.md":      "---\nname: odachi-reviewer\ndescription: \"odachi-reviewer: answers the review prompt with its JSON, reading only the frozen candidate\"\ntools: Read, Grep, Glob\n---\n",
		".commandcode/agents/odachi-worker.md":   "---\nname: odachi-worker\ndescription: \"odachi-worker: implements a bounded task-doc step and returns evidence\"\ntools: \"read_file, read_directory, grep, glob, edit_file, write_file, shell_command\"\n---\n",
		".commandcode/agents/odachi-verify.md":   "---\nname: odachi-verify\ndescription: \"odachi-verify: verifies a delegated step without editing or committing\"\ntools: \"read_file, read_directory, grep, glob, shell_command\"\n---\n",
		".commandcode/agents/odachi-reviewer.md": "---\nname: odachi-reviewer\ndescription: \"odachi-reviewer: answers the review prompt with its JSON, reading only the frozen candidate\"\ntools: \"read_file, read_directory, grep, glob\"\n---\n",
		".agents/agents/odachi-worker.md":        "---\nname: odachi-worker\ndescription: \"odachi-worker: implements a bounded task-doc step and returns evidence\"\ntools:\n  - read_file\n  - write_file\n  - edit_file\n  - run_command\nmainAgent: true\nsubagent: true\n---\n",
		".agents/agents/odachi-verify.md":        "---\nname: odachi-verify\ndescription: \"odachi-verify: verifies a delegated step without editing or committing\"\ntools:\n  - read_file\n  - run_command\nmainAgent: true\nsubagent: true\n---\n",
		".agents/agents/odachi-reviewer.md":      "---\nname: odachi-reviewer\ndescription: \"odachi-reviewer: answers the review prompt with its JSON, reading only the frozen candidate\"\ntools:\n  - read_file\nmainAgent: true\nsubagent: true\n---\n",
	}
	if len(want) != 12 {
		t.Fatalf("the pin names %d files, want the three subagents for every client", len(want))
	}
	for _, file := range persona.SubagentFilesWithModels(nil) {
		prefix, ok := want[file.Path]
		if !ok || !strings.HasPrefix(file.Content, prefix) {
			t.Errorf("%s does not start with its pre-assignment frontmatter:\n%s", file.Path, file.Content)
		}
		if strings.Contains(file.Content, "\nmodel:") {
			t.Errorf("%s declares a model with no assignment:\n%s", file.Path, file.Content)
		}
	}
	for _, file := range persona.GlobalSubagentFilesForWithModels("opencode", nil) {
		if !strings.HasPrefix(file.Content, want[".opencode/agents/"+filepath.Base(file.Path)]) {
			t.Errorf("global %s changed its frontmatter with no assignment", file.Path)
		}
	}
	plain := persona.SubagentFiles()
	withNone := persona.SubagentFilesWithModels(map[string]string{})
	if len(plain) != len(withNone) {
		t.Fatalf("SubagentFiles = %d files, WithModels(empty) = %d", len(plain), len(withNone))
	}
	for i := range plain {
		if plain[i].Path != withNone[i].Path || plain[i].Content != withNone[i].Content {
			t.Errorf("%s differs between no assignments and an empty assignment table", plain[i].Path)
		}
	}
}

// TestAnAssignedModelIsDeclaredOnlyOnItsSubagent: an assignment puts one model line
// on that subagent's file for every client, and the other two files stay byte for
// byte what they were -the session model answers for them (0490).
func TestAnAssignedModelIsDeclaredOnlyOnItsSubagent(t *testing.T) {
	plain := map[string]string{}
	for _, file := range persona.SubagentFiles() {
		plain[file.Path] = file.Content
	}
	assigned := persona.SubagentFilesWithModels(map[string]string{"worker": "acme/worker-x#fast"})
	for _, file := range assigned {
		if strings.HasSuffix(file.Path, "odachi-worker.md") {
			// Antigravity's agent model is a tier, not a model identity: the
			// assigned slug is never written there and the agent inherits.
			if strings.HasPrefix(file.Path, ".agents/agents/") {
				if strings.Contains(file.Content, "\nmodel:") {
					t.Errorf("%s declares a model identity Antigravity cannot read:\n%s", file.Path, file.Content)
				}
				continue
			}
			if !strings.Contains(file.Content, "\nmodel: acme/worker-x#fast\n") {
				t.Errorf("%s does not declare its assigned model:\n%s", file.Path, file.Content)
			}
			continue
		}
		if file.Content != plain[file.Path] {
			t.Errorf("%s changed although only the worker was assigned a model", file.Path)
		}
	}
	for _, client := range []string{"opencode", "claude", "commandcode"} {
		for _, file := range persona.GlobalSubagentFilesForWithModels(client, map[string]string{"reviewer": "sharp/judge"}) {
			if strings.HasSuffix(file.Path, "odachi-reviewer.md") && !strings.Contains(file.Content, "\nmodel: sharp/judge\n") {
				t.Errorf("global %s does not declare its assigned model:\n%s", file.Path, file.Content)
			}
		}
	}
	for _, file := range persona.GlobalSubagentFilesForWithModels("antigravity", map[string]string{"reviewer": "sharp/judge"}) {
		if strings.Contains(file.Content, "\nmodel:") {
			t.Errorf("global %s declares a model identity Antigravity cannot read:\n%s", file.Path, file.Content)
		}
	}
}

// TestTheFullNameBeatsTheShortOneWhateverTheMapOrder: the table accepts either
// spelling of a subagent, and when both are present the full agent name wins.
// The check repeats because the old lookup ranged over the map: it would pass or
// fail by the runtime's iteration order, which is exactly the ambiguity (0490).
func TestTheFullNameBeatsTheShortOneWhateverTheMapOrder(t *testing.T) {
	models := map[string]string{"worker": "short/one", "odachi-worker": "full/one"}
	for run := 0; run < 100; run++ {
		for _, file := range persona.SubagentFilesWithModels(models) {
			if !strings.HasSuffix(file.Path, "odachi-worker.md") {
				continue
			}
			if strings.HasPrefix(file.Path, ".agents/agents/") {
				if strings.Contains(file.Content, "\nmodel:") {
					t.Fatalf("run %d: Antigravity %s declares a model identity:\n%s", run, file.Path, file.Content)
				}
				continue
			}
			if !strings.Contains(file.Content, "\nmodel: full/one\n") {
				t.Fatalf("run %d: %s did not keep the full-name assignment over the short one:\n%s", run, file.Path, file.Content)
			}
		}
	}
	// Either spelling alone still finds its subagent.
	for _, name := range []string{"worker", "odachi-worker"} {
		found := false
		for _, file := range persona.SubagentFilesWithModels(map[string]string{name: "acme/worker-x"}) {
			if strings.HasSuffix(file.Path, "odachi-worker.md") {
				if strings.HasPrefix(file.Path, ".agents/agents/") {
					continue
				}
				found = strings.Contains(file.Content, "\nmodel: acme/worker-x\n")
			}
		}
		if !found {
			t.Errorf("the %q spelling did not reach the worker", name)
		}
	}
}

// TestSeniorIsAVoiceOfItsOwn: senior is not novato with the teaching taken out.
// It still leads with the decision and now explains its why and its cost, defines
// a concept the first time it appears and says what a question decides, in fewer
// lines than the tutor: the two voices are different crafts, not one craft and
// its absence.
func TestSeniorIsAVoiceOfItsOwn(t *testing.T) {
	senior, err := persona.Voice(persona.Senior)
	if err != nil {
		t.Fatalf("Voice(senior): %v", err)
	}
	for _, want := range []string{"Lead with the decision", "its cost", "define it in one sentence", "what the answer changes"} {
		if !strings.Contains(senior, want) {
			t.Errorf("the senior voice does not carry %q:\n%s", want, senior)
		}
	}
}
