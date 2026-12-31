package doctor

import (
	"strings"
	"testing"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/rules"
)

// TestDoctorNamesAMissingRuntimeSection: a chosen client whose user-level file
// has no runtime section is named with the command that installs it.
func TestDoctorNamesAMissingRuntimeSection(t *testing.T) {
	files := configured()
	delete(files.files, atHome(".config/opencode/AGENTS.md"))

	result := run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi")

	if result.Code != CodeOK {
		t.Fatalf("a missing runtime section does not break the project: %s", strings.Join(result.Lines, " / "))
	}
	got := checkOf(t, result, domaindoctor.CheckVoice)
	for _, want := range []string{"runtime section is not in", "~/.config/opencode/AGENTS.md", "odachi init"} {
		if !strings.Contains(got.Detail, want) {
			t.Errorf("the line must say %q: %q", want, got.Detail)
		}
	}
}

// TestDoctorNamesAStaleRuntimeSection: a runtime section whose bytes no longer
// match this binary is named as stale.
func TestDoctorNamesAStaleRuntimeSection(t *testing.T) {
	files := configured()
	files.putHome(".config/opencode/AGENTS.md", persona.RuntimeBegin+"\nold bytes\n"+persona.RuntimeEnd+"\n")

	result := run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi")

	if result.Code != CodeOK {
		t.Fatalf("a stale runtime section does not break the project: %s", strings.Join(result.Lines, " / "))
	}
	got := checkOf(t, result, domaindoctor.CheckVoice)
	for _, want := range []string{"runtime section does not match this binary", "~/.config/opencode/AGENTS.md", "odachi init"} {
		if !strings.Contains(got.Detail, want) {
			t.Errorf("the line must say %q: %q", want, got.Detail)
		}
	}
}

// TestDoctorChecksTheRuntimeSectionOnlyForChosenClients: a client that was not
// chosen has no complaint in check 11.
func TestDoctorChecksTheRuntimeSectionOnlyForChosenClients(t *testing.T) {
	files := configured()
	delete(files.files, atHome(".claude/CLAUDE.md"))

	result := runSelected(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi",
		fakeAgentSelection{stored: persona.SelectionOpenCode})

	got := checkOf(t, result, domaindoctor.CheckVoice)
	if strings.Contains(got.Detail, "runtime section") && strings.Contains(got.Detail, ".claude") {
		t.Errorf("the line reports a runtime section for an unchosen client: %q", got.Detail)
	}
}

// TestDoctorAcceptsARuntimeSectionWithUserContent: the user's own bytes around
// the section are the human's and the section still reads as current.
func TestDoctorAcceptsARuntimeSectionWithUserContent(t *testing.T) {
	files := configured()
	note, _, _ := rules.RuntimeFileFor(persona.SelectionOpenCode, persona.Novato, persona.SkillsHome)
	files.putHome(note.Path, "# mi archivo\n\n"+note.Content+"\nfin\n")

	result := run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi")

	got := checkOf(t, result, domaindoctor.CheckVoice)
	if strings.Contains(got.Detail, "runtime section") {
		t.Errorf("a current runtime section with user bytes around it is reported: %q", got.Detail)
	}
}
