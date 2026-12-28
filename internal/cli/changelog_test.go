package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const changelogFixture = `# Changelog

## Unreleased

- work in progress

## v0.88.4 - 2026-12-27

- newest release

## v0.88.3 - 2026-12-26

- older release
`

func writeChangelog(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(changelogFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestChangelogCLIPrintsOnlyTheRequestedSection(t *testing.T) {
	dir := writeChangelog(t)

	var out, errOut bytes.Buffer
	if code := RunChangelog(dir, nil, &out, &errOut); code != 0 {
		t.Fatalf("changelog: exit %d, stderr=%s", code, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "## Unreleased") || !strings.Contains(got, "work in progress") {
		t.Errorf("default output lacks the newest section:\n%s", got)
	}
	for _, older := range []string{"newest release", "older release"} {
		if strings.Contains(got, older) {
			t.Errorf("default output leaked %q:\n%s", older, got)
		}
	}

	out.Reset()
	if code := RunChangelog(dir, []string{"--version", "0.88.3"}, &out, &errOut); code != 0 {
		t.Fatalf("changelog --version: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "older release") || strings.Contains(out.String(), "newest release") {
		t.Errorf("--version 0.88.3 printed the wrong section:\n%s", out.String())
	}

	out.Reset()
	if code := RunChangelog(dir, []string{"--limit", "2"}, &out, &errOut); code != 0 {
		t.Fatalf("changelog --limit 2: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "work in progress") || !strings.Contains(out.String(), "newest release") || strings.Contains(out.String(), "older release") {
		t.Errorf("--limit 2 printed the wrong sections:\n%s", out.String())
	}
}

func TestChangelogCLIJSONCarriesTheSections(t *testing.T) {
	dir := writeChangelog(t)
	var out, errOut bytes.Buffer
	if code := RunChangelog(dir, []string{"--unreleased", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("changelog --unreleased --json: exit %d, stderr=%s", code, errOut.String())
	}
	var payload struct {
		Code     int `json:"code"`
		Sections []struct {
			Title string `json:"title"`
			Kind  string `json:"kind"`
			Text  string `json:"text"`
		} `json:"sections"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("changelog --json is not JSON: %v\n%s", err, out.String())
	}
	if payload.Code != 0 || len(payload.Sections) != 1 {
		t.Fatalf("payload = %+v", payload)
	}
	if payload.Sections[0].Title != "Unreleased" || payload.Sections[0].Kind != "unreleased" || !strings.Contains(payload.Sections[0].Text, "work in progress") {
		t.Errorf("section = %+v", payload.Sections[0])
	}
}

func TestChangelogCLIRefusesConflictingOrInvalidFlags(t *testing.T) {
	dir := writeChangelog(t)
	cases := [][]string{
		{"--unreleased", "--version", "v0.88.4"},
		{"--limit", "2", "--version", "v0.88.4"},
		{"--limit", "0"},
		{"--unreleased", "--limit", "2"},
		{"extra"},
	}
	for _, args := range cases {
		var out, errOut bytes.Buffer
		if code := RunChangelog(dir, args, &out, &errOut); code == 0 {
			t.Errorf("changelog %v succeeded, want refusal", args)
		}
		if strings.TrimSpace(errOut.String()) == "" {
			t.Errorf("changelog %v printed no diagnostic", args)
		}
	}
}

func TestChangelogCLIMissingFileIsBlocked(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := RunChangelog(t.TempDir(), nil, &out, &errOut); code == 0 {
		t.Fatal("changelog without CHANGELOG.md succeeded")
	}
	if !strings.Contains(errOut.String(), "CHANGELOG.md") {
		t.Errorf("diagnostic does not name CHANGELOG.md: %q", errOut.String())
	}
}

func TestChangelogCLIHelpIsConcise(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := RunChangelog(t.TempDir(), []string{"-h"}, &out, &errOut); code != 0 {
		t.Fatalf("changelog -h: exit %d, stderr=%s", code, errOut.String())
	}
	if out.Len() > 4096 || !strings.Contains(out.String(), "--unreleased") || !strings.Contains(out.String(), "full manual: odachi -h") {
		t.Errorf("changelog -h is not concise or lacks its flags:\n%s", out.String())
	}
}
