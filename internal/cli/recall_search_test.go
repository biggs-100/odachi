package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRecallSearchProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"odd/tasks/0007-reserva.md":      "# reserva\n\n## Requirements (verbatim, from the user)\nR1 · \"reservar turnos\"\n\n## Done when\n- reservo un turno\n\n## Steps\n- [ ] T1 · reservar un turno   R1\n",
		"brief.md":                       "# proyecto\n\n## 0007 · reserva\n\n## What must exist\n- reservar turnos\n",
		"CHANGELOG.md":                   "# Changelog\n\n## v0.0.9 - 2026-01-02\n\n- reservar turnos release note\n",
		"odd/memory/decision/reserva.md": "# reserva\n\nReservar turnos is a durable decision.\n",
	}
	for rel, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRecallCLISearchPrintsCompactHitsAndJSON(t *testing.T) {
	dir := writeRecallSearchProject(t)

	var out, errOut bytes.Buffer
	if code := RunRecall(dir, []string{"reservar"}, &out, &errOut); code != 0 {
		t.Fatalf("recall reservar: exit %d, stderr=%s", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) == 0 || len(lines) > recallLimitForTest+1 {
		t.Errorf("search printed %d lines:\n%s", len(lines), out.String())
	}
	for _, want := range []string{"brief.md:", "odd/tasks/0007-reserva.md:", "CHANGELOG.md:", "odd/memory/decision/reserva.md:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("search output lacks %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	if code := RunRecall(dir, []string{"reservar", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("recall reservar --json: exit %d, stderr=%s", code, errOut.String())
	}
	var payload struct {
		Code  int    `json:"code"`
		Query string `json:"query"`
		Hits  []struct {
			Kind    string `json:"kind"`
			Path    string `json:"path"`
			Line    int    `json:"line"`
			Excerpt string `json:"excerpt"`
		} `json:"hits"`
		Truncated bool `json:"truncated"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("recall search --json is not JSON: %v\n%s", err, out.String())
	}
	if payload.Code != 0 || payload.Query != "reservar" || len(payload.Hits) == 0 {
		t.Errorf("payload = %+v", payload)
	}
	if payload.Hits[0].Kind == "" || payload.Hits[0].Path == "" || payload.Hits[0].Line < 1 || payload.Hits[0].Excerpt == "" {
		t.Errorf("first hit incomplete: %+v", payload.Hits[0])
	}
}

func TestRecallCLISearchHonoursLimitAndDrillDown(t *testing.T) {
	dir := writeRecallSearchProject(t)

	var out, errOut bytes.Buffer
	if code := RunRecall(dir, []string{"reservar", "--limit", "1"}, &out, &errOut); code != 0 {
		t.Fatalf("recall reservar --limit 1: exit %d, stderr=%s", code, errOut.String())
	}
	if strings.Count(out.String(), ".md:") != 1 {
		t.Errorf("--limit 1 printed more than one hit:\n%s", out.String())
	}

	out.Reset()
	if code := RunRecall(dir, []string{"--at", "brief.md:5"}, &out, &errOut); code != 0 {
		t.Fatalf("recall --at: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "reservar turnos") || !strings.Contains(out.String(), "brief.md:5") {
		t.Errorf("drill-down output lacks the context or heading:\n%s", out.String())
	}

	out.Reset()
	if code := RunRecall(dir, []string{"--at", "brief.md:5", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("recall --at --json: exit %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"spot"`) || !strings.Contains(out.String(), `"lines"`) {
		t.Errorf("drill-down JSON lacks the spot:\n%s", out.String())
	}
}

func TestRecallCLIRefusesInvalidSearchFlags(t *testing.T) {
	dir := writeRecallSearchProject(t)
	cases := [][]string{
		{"reservar", "--limit", "0"},
		{"reservar", "--at", "brief.md:1"},
		{"--at", "README.md:1"},
		{"--limit", "2"},
	}
	for _, args := range cases {
		var out, errOut bytes.Buffer
		if code := RunRecall(dir, args, &out, &errOut); code == 0 {
			t.Errorf("recall %v succeeded, want refusal", args)
		}
		if strings.TrimSpace(errOut.String()) == "" {
			t.Errorf("recall %v printed no diagnostic", args)
		}
	}
}

const recallLimitForTest = 10
