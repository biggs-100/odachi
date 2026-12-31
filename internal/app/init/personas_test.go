package init_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	initapp "github.com/biggs-100/odachi/internal/app/init"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/rules"
)

// fakeProfiles is the profile port: the profile the human wrote down, or none.
// init must not infer one, so the double has no way to say "inferred".
type fakeProfiles struct {
	name string
	err  error
}

func (p fakeProfiles) Written(string) (string, error) { return p.name, p.err }

// runProfiled performs one `odachi init` with a profile already written down.
func runProfiled(files *fakeFiles, profiles fakeProfiles) initapp.Result {
	return initapp.Run(initapp.Options{Dir: dir, Profiles: profiles}, files, &fakeSkills{})
}

// fakeHome is the Home port: where the human lives, or the reason there is no
// answer. init must not reach os to find it.
type fakeHome struct {
	dir string
	err error
}

func (h fakeHome) Home() (string, error) { return h.dir, h.err }

// TestInitWithoutGlobalLeavesTheHomeAlone: the door in the home is opt-in. A
// plain init does not write the home, not even a backup, and one line names the
// flag that installs it: an agent primary in every folder is the human's
// decision, not a side effect of initializing a project.
func TestInitWithoutGlobalLeavesTheHomeAlone(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	for _, event := range files.events {
		if strings.Contains(event, home) {
			t.Errorf("init without --global touched the home: %s", event)
		}
	}
	for path := range files.files {
		if strings.Contains(path, home) {
			t.Errorf("init without --global left a file in the home: %s", path)
		}
	}
	if joined := strings.Join(got.Lines, "\n"); !strings.Contains(joined, "--global") {
		t.Errorf("the lines do not name the flag that installs the door:\n%s", joined)
	}
}

// TestInitGlobalInstallsTheGlobalDoor: with --global, one command leaves odachi
// available in every folder, not only in the project. The door is generated, so
// a second run keeps it and says so.
func TestInitGlobalInstallsTheGlobalDoor(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	runHome := func() initapp.Result {
		return initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true}, files, &fakeSkills{})
	}

	got := runHome()

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	for _, file := range persona.GlobalFiles() {
		abs := filepath.Join(home, filepath.FromSlash(file.Path))
		content, ok := files.files[abs]
		if !ok {
			t.Errorf("%s was not installed in the home", file.Path)
			continue
		}
		if string(content) != file.Content {
			t.Errorf("%s is not the door:\n%q\nvs\n%q", file.Path, content, file.Content)
		}
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "~/"+persona.Clients()[0].HomeDir) {
		t.Errorf("the lines do not name the home destination:\n%s", strings.Join(got.Lines, "\n"))
	}

	files.events = nil
	again := runHome()
	if len(files.events) != 0 {
		t.Errorf("the second run touched the home: %v", files.events)
	}
	if !strings.Contains(strings.Join(again.Lines, "\n"), "unchanged") {
		t.Errorf("the second run does not say the door was already there:\n%s", strings.Join(again.Lines, "\n"))
	}
}

// TestInitWritesTheVoiceOfTheProfileAtHand: the block carries the voice of the
// profile the human accepted, and novato when there is no file yet — init runs
// before the interview and cannot know the person.
func TestInitWritesTheVoiceOfTheProfileAtHand(t *testing.T) {
	cases := []struct {
		name     string
		profiles fakeProfiles
		want     string
	}{
		{"no profile is novato", fakeProfiles{}, persona.Novato},
		{"novato written", fakeProfiles{name: "novato"}, persona.Novato},
		{"senior written", fakeProfiles{name: "senior"}, persona.Senior},
		{"ci uses the senior voice", fakeProfiles{name: "ci"}, persona.Senior},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

			got := runProfiled(files, c.profiles)

			if got.Code != 0 {
				t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
			}
			want, err := rules.Block(c.want)
			if err != nil {
				t.Fatalf("rules.Block(%q): %v", c.want, err)
			}
			content, _ := files.get("AGENTS.md")
			if content != want {
				t.Fatalf("the block does not carry the %s voice:\n%q\nvs\n%q", c.want, content, want)
			}
			if !strings.Contains(strings.Join(got.Lines, "\n"), c.want) {
				t.Errorf("the lines do not say which voice the block was written with:\n%s", strings.Join(got.Lines, "\n"))
			}
		})
	}
}

// A profile that cannot be read is not a failed install: the hook and the skills
// are what the project needs, and the voice falls back to novato with the file
// named and the action that fixes it.
func TestInitNamesABrokenProfileAndKeepsGoing(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := runProfiled(files, fakeProfiles{err: errors.New("profile: invalid TOML")})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	want, err := rules.Block(persona.Novato)
	if err != nil {
		t.Fatalf("rules.Block(novato): %v", err)
	}
	if content, _ := files.get("AGENTS.md"); content != want {
		t.Errorf("the block did not come out with the novato voice:\n%q", content)
	}
	joined := strings.Join(got.Lines, "\n")
	for _, want := range []string{"odd/profile.toml", "odachi init"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the lines do not name %q:\n%s", want, joined)
		}
	}
}

// A profile name odachi has no voice for is the same case: fall back, say it, and
// name the three names that have a voice.
func TestInitNamesAProfileWithoutAVoice(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := runProfiled(files, fakeProfiles{name: "mio"})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	joined := strings.Join(got.Lines, "\n")
	for _, want := range []string{"mio", "novato", "senior", "ci"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the lines do not name %q:\n%s", want, joined)
		}
	}
}

// TestInitReportsTheV0100PersonaFilesAndTouchesNothing: the human's disk is not
// odachi's to clean. One line says what those files are and that they can go.
func TestInitReportsTheV0100PersonaFilesAndTouchesNothing(t *testing.T) {
	leftover := ".opencode/agents/odachi-senior.md"
	files := newFakeFiles(map[string]string{
		".git/HEAD": "ref: refs/heads/main\n",
		leftover:    "la versión vieja\n",
	})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	joined := strings.Join(got.Lines, "\n")
	for _, want := range []string{"v0.10.0", ".opencode/agents", rules.File, "delete them"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the lines do not say %q:\n%s", want, joined)
		}
	}
	if content, _ := files.get(leftover); content != "la versión vieja\n" {
		t.Errorf("init touched the old file: %q", content)
	}
	for _, event := range files.events {
		if strings.Contains(event, leftover) {
			t.Errorf("init wrote or backed up the old file: %s", event)
		}
	}
}

// TestInitRerunStillWritesNothing: the block is generated, so a second run leaves
// no backup behind and says it changed nothing.
func TestInitRerunStillWritesNothing(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	if code := run(files).Code; code != 0 {
		t.Fatalf("first run code = %d", code)
	}

	files.events = nil
	got := run(files)

	if got.Code != 0 {
		t.Fatalf("second run code = %d (message %q)", got.Code, got.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("second run touched %v, want no writes and no backups", files.events)
	}
	if len(got.Files) != 0 {
		t.Errorf("Files = %v, want none on a rerun that wrote nothing", got.Files)
	}
	if !strings.Contains(got.Message, "unchanged") {
		t.Errorf("Message = %q, want it to say nothing changed", got.Message)
	}
}

// TestInitGlobalInstallsTheGlobalSubagents: the door is global, so the agents it
// invokes are too: a project that never writes .opencode keeps the worker, the
// verifier and the reviewer.
func TestInitGlobalInstallsTheGlobalSubagents(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	for _, client := range persona.Clients() {
		for _, file := range persona.GlobalSubagentFilesFor(client.Agent) {
			abs := filepath.Join(home, filepath.FromSlash(file.Path))
			content, ok := files.files[abs]
			if !ok {
				t.Errorf("%s was not installed in the home", file.Path)
				continue
			}
			if string(content) != file.Content {
				t.Errorf("%s is not the subagent:\n%q\nvs\n%q", file.Path, content, file.Content)
			}
		}
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), persona.SubagentNames()[0]) {
		t.Errorf("the report does not name the subagents:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// TestInitForAntigravityWritesItsDoorAndSubagents: choosing Antigravity
// installs its door and three home subagents in ~/.gemini/config/agents and
// nothing for the other clients, and a second run leaves the bytes alone.
func TestInitForAntigravityWritesItsDoorAndSubagents(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	opts := initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionAntigravity}

	got := initapp.Run(opts, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	door, ok := persona.GlobalFilesFor(persona.SelectionAntigravity)
	if !ok {
		t.Fatal("GlobalFilesFor(antigravity) returned no door")
	}
	want := append([]persona.File{door}, persona.GlobalSubagentFilesFor("antigravity")...)
	if len(want) != 4 {
		t.Fatalf("want the door and three subagents, got %d", len(want))
	}
	for _, file := range want {
		content, ok := files.files[filepath.Join(home, filepath.FromSlash(file.Path))]
		if !ok {
			t.Errorf("%s was not installed in the home", file.Path)
			continue
		}
		if string(content) != file.Content {
			t.Errorf("%s is not the Antigravity file", file.Path)
		}
	}
	for path := range files.files {
		if strings.Contains(path, ".opencode") || strings.Contains(path, ".claude") || strings.Contains(path, ".commandcode") {
			t.Errorf("init wrote another client's file when only Antigravity was chosen: %s", path)
		}
	}
	if len(got.PersonaDests) != 1 {
		t.Fatalf("PersonaDests = %+v, want one Antigravity row", got.PersonaDests)
	}
	row := got.PersonaDests[0]
	if row.Client != "antigravity" || row.Scope != initapp.ScopeHome || row.Dir != "~/.gemini/config/agents" ||
		row.Written != 4 || row.Kept != 0 || len(row.Files) != 4 {
		t.Errorf("persona row = %+v, want four written files in ~/.gemini/config/agents", row)
	}
	if !strings.Contains(got.Message, "~/.gemini/config/agents") {
		t.Errorf("the summary does not name the Antigravity directory: %q", got.Message)
	}

	files.events = nil
	again := initapp.Run(opts, files, &fakeSkills{})
	if again.Code != 0 {
		t.Fatalf("second Code = %d, want 0 (message %q)", again.Code, again.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("the second run touched the home: %v", files.events)
	}
	if len(again.PersonaDests) != 1 || again.PersonaDests[0].Kept != 4 || again.PersonaDests[0].Written != 0 {
		t.Errorf("second PersonaDests = %+v, want four kept files", again.PersonaDests)
	}
}

// TestInitForCommandCodeWritesOnlyItsSubagents: choosing Command Code installs
// its three home subagents and nothing else: there is no primary agent file and
// no door, and a second run leaves the bytes alone.
func TestInitForCommandCodeWritesOnlyItsSubagents(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	opts := initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionCommandCode}

	got := initapp.Run(opts, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	subagents := persona.GlobalSubagentFilesFor("commandcode")
	if len(subagents) != len(persona.SubagentNames()) {
		t.Fatalf("GlobalSubagentFilesFor(commandcode) = %d files, want %d", len(subagents), len(persona.SubagentNames()))
	}
	for _, file := range subagents {
		content, ok := files.files[filepath.Join(home, filepath.FromSlash(file.Path))]
		if !ok {
			t.Errorf("%s was not installed in the home", file.Path)
			continue
		}
		if string(content) != file.Content {
			t.Errorf("%s is not the Command Code subagent", file.Path)
		}
	}
	if _, ok := files.files[homeFile(home, ".commandcode/agents/odachi.md")]; ok {
		t.Error("init wrote a primary agent for Command Code")
	}
	for path := range files.files {
		if strings.Contains(path, ".commandcode") && !strings.HasPrefix(path, home+string(filepath.Separator)) {
			t.Errorf("init wrote a Command Code agent in the project: %s", path)
		}
		if strings.Contains(path, ".opencode") || strings.Contains(path, ".claude") {
			t.Errorf("init wrote another client's file when only Command Code was chosen: %s", path)
		}
	}
	if strings.Contains(got.Message, "(nothing)") || strings.Contains(got.Message, "the door") {
		t.Errorf("the summary lies about a client without a door: %q", got.Message)
	}
	if !strings.Contains(got.Message, "~/.commandcode/agents") {
		t.Errorf("the summary does not name the Command Code directory: %q", got.Message)
	}
	if len(got.PersonaDests) != 1 {
		t.Fatalf("PersonaDests = %+v, want one Command Code row", got.PersonaDests)
	}
	row := got.PersonaDests[0]
	if row.Client != "commandcode" || row.Scope != initapp.ScopeHome || row.Dir != "~/.commandcode/agents" ||
		row.Written != 3 || row.Kept != 0 || len(row.Files) != 3 {
		t.Errorf("persona row = %+v, want three written files in ~/.commandcode/agents", row)
	}
	if joined := strings.Join(got.Lines, "\n"); strings.Contains(joined, "the door in the home is the one that runs") ||
		!strings.Contains(joined, "the subagents in the home are the ones that run") {
		t.Errorf("the lines promise a door Command Code does not have:\n%s", joined)
	}

	files.events = nil
	again := initapp.Run(opts, files, &fakeSkills{})
	if again.Code != 0 {
		t.Fatalf("second Code = %d, want 0 (message %q)", again.Code, again.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("the second run touched the home: %v", files.events)
	}
	if !strings.Contains(strings.Join(again.Lines, "\n"), "unchanged") {
		t.Errorf("the second run does not say the files are unchanged:\n%s", strings.Join(again.Lines, "\n"))
	}
	if len(again.PersonaDests) != 1 || again.PersonaDests[0].Kept != 3 || again.PersonaDests[0].Written != 0 {
		t.Errorf("second PersonaDests = %+v, want three kept files", again.PersonaDests)
	}
}

// TestInitPrimaryClientKeepsTheDoorWording: a client with a door keeps the
// primary wording and the adoption line keeps the door variant; only a client
// without a primary uses the subagent wording on both lines.
func TestInitPrimaryClientKeepsTheDoorWording(t *testing.T) {
	home := "hogar"
	t.Run("primary client promises the door", func(t *testing.T) {
		files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
		got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionOpenCode}, files, &fakeSkills{})
		if got.Code != 0 {
			t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
		}
		lines := strings.Join(got.Lines, "\n")
		if !strings.Contains(lines, "the door in the home is the one that runs") {
			t.Errorf("the primary wording lost the door:\n%s", lines)
		}
		if strings.Contains(lines, "the subagents in the home are the ones that run") {
			t.Errorf("a primary client promised subagents instead of the door:\n%s", lines)
		}
	})
	t.Run("adopting a living repository promises the door", func(t *testing.T) {
		files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
		got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Existing: true}, files, &fakeSkills{})
		if got.Code != 0 {
			t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
		}
		lines := strings.Join(got.Lines, "\n")
		if !strings.Contains(lines, "if this machine never ran odachi setup, do it once: it installs the door the agent comes from") {
			t.Errorf("the adoption line lost the door:\n%s", lines)
		}
		if strings.Contains(lines, "it installs the subagents the agent comes from") {
			t.Errorf("a primary client promised subagents in the adoption line:\n%s", lines)
		}
	})
	t.Run("adopting with Command Code promises the subagents", func(t *testing.T) {
		files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
		got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Existing: true, Agents: persona.SelectionCommandCode}, files, &fakeSkills{})
		if got.Code != 0 {
			t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
		}
		lines := strings.Join(got.Lines, "\n")
		if !strings.Contains(lines, "if this machine never ran odachi setup, do it once: it installs the subagents the agent comes from") {
			t.Errorf("the adoption line missed the subagents:\n%s", lines)
		}
		if strings.Contains(lines, "it installs the door the agent comes from") {
			t.Errorf("Command Code promised a door in the adoption line:\n%s", lines)
		}
	})
}

// TestInitWritesTheHomeOnly: the project keeps the rules and the plan; the door
// and its subagents live in the home, and nothing writes a project agent file.
func TestInitWritesTheHomeOnly(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	body, err := rules.Body(persona.Novato)
	if err != nil {
		t.Fatalf("rules.Body(novato): %v", err)
	}
	for _, file := range persona.Files(body) {
		if _, ok := files.files[filepath.Join(dir, filepath.FromSlash(file.Path))]; ok {
			t.Errorf("%s was written in the project with --no-project-agents", file.Path)
		}
	}
	for _, client := range persona.Clients() {
		for _, file := range persona.SubagentFilesFor(client.Agent) {
			if _, ok := files.files[filepath.Join(dir, filepath.FromSlash(file.Path))]; ok {
				t.Errorf("%s was written in the project with --no-project-agents", file.Path)
			}
		}
		for _, file := range persona.GlobalSubagentFilesFor(client.Agent) {
			if _, ok := files.files[filepath.Join(home, filepath.FromSlash(file.Path))]; !ok {
				t.Errorf("%s was not written in the home", file.Path)
			}
		}
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "not written") {
		t.Errorf("the report does not say the project agents were skipped:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// TestInitGlobalSubagentsCarryTheirAssignedModels: an assignment from
// odd/review.toml's [subagents] lands as a model line on that subagent's home
// file for every client, and the subagents without one keep their exact bytes
// (0490).
func TestInitGlobalSubagentsCarryTheirAssignedModels(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{
		Dir:            dir,
		Home:           fakeHome{dir: home},
		Global:         true,
		SubagentModels: map[string]string{"worker": "acme/worker-x"},
	}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	for _, client := range persona.Clients() {
		for _, file := range persona.GlobalSubagentFilesForWithModels(client.Agent, map[string]string{"worker": "acme/worker-x"}) {
			content, ok := files.files[filepath.Join(home, filepath.FromSlash(file.Path))]
			if !ok {
				t.Errorf("%s was not installed in the home", file.Path)
				continue
			}
			if string(content) != file.Content {
				t.Errorf("%s is not the assigned subagent", file.Path)
			}
		}
	}
	worker := files.files[homeFile(home, ".config/opencode/agents/odachi-worker.md")]
	if !strings.Contains(string(worker), "\nmodel: acme/worker-x\n") {
		t.Errorf("the worker file does not declare its model:\n%s", worker)
	}
	verify := files.files[homeFile(home, ".config/opencode/agents/odachi-verify.md")]
	for _, plain := range persona.GlobalSubagentFilesFor("opencode") {
		if strings.HasSuffix(plain.Path, "odachi-verify.md") && string(verify) != plain.Content {
			t.Errorf("the unassigned verifier changed its bytes")
		}
	}
}

// TestSetupSubagentsCarryTheirAssignedModels: setup renders the same
// assignments it was handed, so a machine refresh writes the model lines the
// project named (0490).
func TestSetupSubagentsCarryTheirAssignedModels(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(nil)
	files.files[homeFile(home, ".config/opencode/opencode.json")] = []byte("{}")

	got := initapp.RunSetup(initapp.Options{
		Home:           fakeHome{dir: home},
		SubagentModels: map[string]string{"reviewer": "sharp/judge"},
	}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	reviewer := files.files[homeFile(home, ".config/opencode/agents/odachi-reviewer.md")]
	if !strings.Contains(string(reviewer), "\nmodel: sharp/judge\n") {
		t.Errorf("the reviewer file does not declare its model:\n%s", reviewer)
	}
	worker := files.files[homeFile(home, ".config/opencode/agents/odachi-worker.md")]
	if strings.Contains(string(worker), "\nmodel:") {
		t.Errorf("the unassigned worker declares a model:\n%s", worker)
	}
}

// TestParseSubagentModels: the flag grammar is name=model with the three
// subagent names, and every refusal names the form (0490).
func TestParseSubagentModels(t *testing.T) {
	got, err := initapp.ParseSubagentModels([]string{"Worker=acme/x#fast"})
	if err != nil {
		t.Fatalf("ParseSubagentModels = %v", err)
	}
	if got["worker"] != "acme/x#fast" {
		t.Errorf("models = %v, want the folded name and the model", got)
	}
	for _, bad := range []string{"worker", "builder=acme/x", "worker=a b", "worker="} {
		if _, err := initapp.ParseSubagentModels([]string{bad}); err == nil {
			t.Errorf("ParseSubagentModels(%q) accepted, want a refusal", bad)
		}
	}

	// A repeated name with two models is refused naming both: keeping the
	// last one silently would erase what the human typed first (0490).
	if _, err := initapp.ParseSubagentModels([]string{"worker=acme/x", "worker=acme/y"}); err == nil ||
		!strings.Contains(err.Error(), "acme/x") || !strings.Contains(err.Error(), "acme/y") {
		t.Errorf("a repeated --subagent-model = %v, want a refusal naming both models", err)
	}
	// The same pair typed twice is one decision, not a conflict.
	if got, err := initapp.ParseSubagentModels([]string{"worker=acme/x", "worker=acme/x"}); err != nil || got["worker"] != "acme/x" {
		t.Errorf("the same value twice = %v, %v; want it accepted", got, err)
	}
}

// TestTheGlobalSubagentLineHasNoEmptyClause: the subagents are not selected with
// a key, so the line must not leave the switch clause empty.
func TestTheGlobalSubagentLineHasNoEmptyClause(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: "hogar"}, Global: true}, files, &fakeSkills{})

	for _, line := range got.Lines {
		if strings.Contains(line, "; ;") || strings.HasSuffix(line, "; ") {
			t.Errorf("the line leaves an empty clause: %q", line)
		}
	}
}
