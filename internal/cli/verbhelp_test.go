package cli

import (
	"bytes"
	"strings"
	"testing"
)

// TestVerbHelpIsConciseAndComplete: every verb's -h prints its own from its
// synopsis, flags and a pointer to the full manual, staying under 4 KB so an
// agent asking one flag never pays for every other verb's prose.
func TestVerbHelpIsConciseAndComplete(t *testing.T) {
	for _, verb := range VerbCatalog {
		var out bytes.Buffer
		UsageFor(verb.Name, &out)
		text := out.String()
		if len(text) == 0 {
			t.Errorf("%s: -h printed nothing", verb.Name)
			continue
		}
		if len(text) > 4096 {
			t.Errorf("%s: -h printed %d bytes, over the 4096-byte budget", verb.Name, len(text))
		}
		if !strings.Contains(text, "odachi "+verb.Name) {
			t.Errorf("%s: help lacks its synopsis:\n%s", verb.Name, text)
		}
		if !strings.Contains(text, "full manual: odachi -h") {
			t.Errorf("%s: help lacks the full-manual pointer:\n%s", verb.Name, text)
		}
	}
}

// TestVerbHelpNamesTheVerbFlags: the concise help carries the flags each verb
// actually reads, including the recent limits and the verify environment flags.
func TestVerbHelpNamesTheVerbFlags(t *testing.T) {
	cases := map[string][]string{
		"summary":  {"--all", "--feature", "--limit"},
		"progress": {"--brief", "--feature"},
		"review":   {"--all", "--limit", "--exec", "--ack"},
		"verify":   {"--pass-env", "--silence-seconds", "--model"},
		"start":    {"--waive-review", "--outcome", "--force"},
		"delegate": {"--surface", "--command", "--return-bound"},
		"init":     {".agents/skills"},
	}
	for verb, wants := range cases {
		var out bytes.Buffer
		UsageFor(verb, &out)
		text := out.String()
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s -h does not name %q:\n%s", verb, want, text)
			}
		}
	}
}
