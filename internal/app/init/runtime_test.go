package init_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	initapp "github.com/biggs-100/odachi/internal/app/init"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/rules"
)

// runtimeFileFor returns the full user-level runtime file this binary installs
// for a client with the default novato voice and home skills.
func runtimeFileFor(t *testing.T, client string) (persona.File, bool) {
	t.Helper()
	file, ok, err := rules.RuntimeFileFor(client, persona.Novato, persona.SkillsHome)
	if err != nil || !ok {
		t.Fatalf("rules.RuntimeFileFor(%s) = ok %v, err %v", client, ok, err)
	}
	return file, true
}

// TestInitInstallsRuntimeSectionForChosenClients: choosing one client writes
// only its user-level runtime file, the file carries the exact marked section,
// and a second run writes nothing.
func TestInitInstallsRuntimeSectionForChosenClients(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	opts := initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionOpenCode}

	got := initapp.Run(opts, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}

	note, ok := runtimeFileFor(t, persona.SelectionOpenCode)
	if !ok {
		t.Fatal("RuntimeFileFor(opencode) = none")
	}
	path := homeFile(home, note.Path)
	content, exists := files.files[path]
	if !exists {
		t.Fatalf("%s was not written", note.Path)
	}
	if string(content) != note.Content {
		t.Errorf("%s = %q, want the marked OpenCode section", note.Path, content)
	}
	if !slices.Contains(got.Files, "~/"+note.Path) {
		t.Errorf("Files = %v, want ~/%s", got.Files, note.Path)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "~/"+note.Path+": runtime section written") {
		t.Errorf("lines do not name the runtime file:\n%s", strings.Join(got.Lines, "\n"))
	}
	for _, client := range persona.Clients() {
		if client.Agent == persona.SelectionOpenCode {
			continue
		}
		other, ok := runtimeFileFor(t, client.Agent)
		if !ok {
			continue
		}
		if _, exists := files.files[homeFile(home, other.Path)]; exists {
			t.Errorf("%s was written for a client that was not chosen", other.Path)
		}
	}

	files.events = nil
	again := initapp.Run(opts, files, &fakeSkills{})
	if again.Code != 0 {
		t.Fatalf("second Code = %d, want 0 (message %q)", again.Code, again.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("the second run touched the home: %v", files.events)
	}
	if !strings.Contains(strings.Join(again.Lines, "\n"), "~/"+note.Path+": runtime section unchanged") {
		t.Errorf("the second run does not call the section unchanged:\n%s", strings.Join(again.Lines, "\n"))
	}
}

// TestInitRuntimeSectionsCoverAllClientsByDefault: default init writes every
// chosen client's runtime file, each with its own section.
func TestInitRuntimeSectionsCoverAllClientsByDefault(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	for _, client := range persona.Clients() {
		note, ok := runtimeFileFor(t, client.Agent)
		if !ok {
			t.Fatalf("RuntimeFileFor(%s) = none", client.Agent)
		}
		content, exists := files.files[homeFile(home, note.Path)]
		if !exists {
			t.Errorf("%s was not written", note.Path)
			continue
		}
		if string(content) != note.Content {
			t.Errorf("%s does not carry the %s section", note.Path, client.Agent)
		}
	}
}

// TestRuntimeSectionPreservesUserContentAndUpdatesInPlace: a user-level file
// odachi did not write keeps every byte around the section, is backed up before
// the update, and a stale section is replaced in place without a second write
// on the following run.
func TestRuntimeSectionPreservesUserContentAndUpdatesInPlace(t *testing.T) {
	home := "hogar"
	note, _ := runtimeFileFor(t, persona.SelectionOpenCode)
	user := "# My OpenCode rules\n\nKeep this.\n"
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	target := homeFile(home, note.Path)
	files.files[target] = []byte(user + "\n" + persona.RuntimeBegin + "\nold section\n" + persona.RuntimeEnd + "\n\nTrailing text.\n")

	got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionOpenCode}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	updated := string(files.files[target])
	if !strings.HasPrefix(updated, user+"\n") {
		t.Errorf("the user's prefix was lost:\n%s", updated)
	}
	if !strings.HasSuffix(updated, "\nTrailing text.\n") {
		t.Errorf("the user's trailing bytes were lost:\n%s", updated)
	}
	if strings.Contains(updated, "old section") || !strings.Contains(updated, note.Content) {
		t.Errorf("the stale section was not replaced in place:\n%s", updated)
	}
	backedUp := false
	for _, event := range files.events {
		if strings.Contains(event, "backup") && strings.HasSuffix(filepath.ToSlash(event), "AGENTS.md") {
			backedUp = true
		}
	}
	if !backedUp {
		t.Errorf("the existing file was not backed up before the update: %v", files.events)
	}

	files.events = nil
	again := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionOpenCode}, files, &fakeSkills{})
	if again.Code != 0 {
		t.Fatalf("second Code = %d, want 0", again.Code)
	}
	if len(files.events) != 0 {
		t.Errorf("the second run touched the file: %v", files.events)
	}
}

// TestSetupRuntimeSectionFollowsDetectedClient: setup writes the runtime
// section of the client it detects in the home and no other client's.
func TestSetupRuntimeSectionFollowsDetectedClient(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(nil)
	files.files[homeFile(home, ".gemini/config/config.json")] = []byte("{}")

	got := initapp.RunSetup(initapp.Options{Home: fakeHome{dir: home}}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	note, _ := runtimeFileFor(t, persona.SelectionAntigravity)
	if content, exists := files.files[homeFile(home, note.Path)]; !exists || string(content) != note.Content {
		t.Errorf("%s was not written with the Antigravity section", note.Path)
	}
	for _, client := range persona.Clients() {
		if client.Agent == persona.SelectionAntigravity {
			continue
		}
		other, _ := runtimeFileFor(t, client.Agent)
		if _, exists := files.files[homeFile(home, other.Path)]; exists {
			t.Errorf("%s was written for a client that is not in the home", other.Path)
		}
	}
}

// TestInitRefusesAnUnsafeRuntimeSection: a symlinked, read-only or non-regular
// user-level runtime instruction file is never followed, replaced or backed up;
// the run names the file and its state and leaves it byte-for-byte alone.
func TestInitRefusesAnUnsafeRuntimeSection(t *testing.T) {
	home := "hogar"
	note, _ := runtimeFileFor(t, persona.SelectionOpenCode)
	for _, state := range []string{"symlink", "read-only", "not a regular file"} {
		t.Run(state, func(t *testing.T) {
			files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
			target := homeFile(home, note.Path)
			files.files[target] = []byte("# keep me\n")
			files.profileState = map[string]string{target: state}

			got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionOpenCode}, files, &fakeSkills{})
			if got.Code != 0 {
				t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
			}
			if string(files.files[target]) != "# keep me\n" {
				t.Errorf("init edited a %s runtime file: %q", state, files.files[target])
			}
			for _, event := range files.events {
				if strings.Contains(event, note.Path) {
					t.Errorf("init touched a %s runtime file (%s): %v", state, event, files.events)
				}
			}
			joined := strings.Join(got.Lines, "\n")
			if !strings.Contains(joined, "pending: ~/"+note.Path+": it is "+state) {
				t.Errorf("the report does not name the refused file and its state:\n%s", joined)
			}
		})
	}
}

// stateFailingFiles answers ProfileState with an error for one path, the way a
// home that cannot be inspected answers.
type stateFailingFiles struct {
	*fakeFiles
	path string
	err  error
}

func (f stateFailingFiles) ProfileState(path string) (string, error) {
	if path == f.path {
		return "", f.err
	}
	return f.fakeFiles.ProfileState(path)
}

// TestInitLeavesTheRuntimeSectionAloneWhenStateFails: when ProfileState cannot
// inspect the user-level file the run says so, does not read or write it, and
// names the file.
func TestInitLeavesTheRuntimeSectionAloneWhenStateFails(t *testing.T) {
	home := "hogar"
	note, _ := runtimeFileFor(t, persona.SelectionOpenCode)
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	target := homeFile(home, note.Path)
	files.files[target] = []byte("# keep me\n")
	broken := stateFailingFiles{fakeFiles: files, path: target, err: fmt.Errorf("permission denied")}

	got := initapp.Run(initapp.Options{Dir: dir, Home: fakeHome{dir: home}, Global: true, Agents: persona.SelectionOpenCode}, broken, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	if string(files.files[target]) != "# keep me\n" {
		t.Errorf("init edited a file it could not inspect: %q", files.files[target])
	}
	for _, event := range files.events {
		if strings.Contains(event, note.Path) {
			t.Errorf("init touched a file it could not inspect (%s): %v", event, files.events)
		}
	}
	joined := strings.Join(got.Lines, "\n")
	if !strings.Contains(joined, "could not check ~/"+note.Path) || !strings.Contains(joined, "permission denied") {
		t.Errorf("the report does not name the failed check:\n%s", joined)
	}
}

// TestSetupRefusesAnUnsafeRuntimeSection: setup gates the runtime section the
// same way and still finishes the rest of the home.
func TestSetupRefusesAnUnsafeRuntimeSection(t *testing.T) {
	home := "hogar"
	note, _ := runtimeFileFor(t, persona.SelectionOpenCode)
	files := newFakeFiles(nil)
	files.files[homeFile(home, ".config/opencode/opencode.json")] = []byte("{}")
	target := homeFile(home, note.Path)
	files.files[target] = []byte("# keep me\n")
	files.profileState = map[string]string{target: "symlink"}

	got := initapp.RunSetup(initapp.Options{Home: fakeHome{dir: home}, Agents: persona.SelectionOpenCode}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	if string(files.files[target]) != "# keep me\n" {
		t.Errorf("setup edited a symlinked runtime file: %q", files.files[target])
	}
	joined := strings.Join(got.Lines, "\n")
	if !strings.Contains(joined, "pending: ~/"+note.Path+": it is symlink") {
		t.Errorf("setup does not name the refused file and its state:\n%s", joined)
	}
}

// TestSetupRuntimeSectionDryRunWritesNothing: the rehearsal reaches the writer
// for the runtime file, says it would write, and leaves the home untouched.
func TestSetupRuntimeSectionDryRunWritesNothing(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(nil)
	dry := &dryFiles{real: files}

	got := initapp.RunSetup(initapp.Options{Home: fakeHome{dir: home}, Agents: persona.SelectionOpenCode, DryRun: true}, dry, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	note, _ := runtimeFileFor(t, persona.SelectionOpenCode)
	if !slices.Contains(dry.attempted, homeFile(home, note.Path)) {
		t.Errorf("the rehearsal never reached the writer for %s: %v", note.Path, dry.attempted)
	}
	if _, exists := files.files[homeFile(home, note.Path)]; exists {
		t.Errorf("the dry run wrote %s", note.Path)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "would write") {
		t.Errorf("the rehearsal does not say it would write:\n%s", strings.Join(got.Lines, "\n"))
	}
}
