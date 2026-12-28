package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRecallProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"odd/tasks/0007-reserva.md": "# reserva\n\n## Requirements (verbatim, from the user)\nR1 · \"reservar turnos\"\n\n## Done when\n- reservo un turno\n\n## Steps\n- [ ] T1 · reservar un turno   R1\n",
		"brief.md":                  "# proyecto\n\n## 0007 · reserva\n\n## What must exist\n- reservar turnos\n",
		"CHANGELOG.md":              "# Changelog\n\n## v0.0.9 - 2026-01-02\n\n- newest work\n",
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

func TestRecallCLIPrintsABoundedCard(t *testing.T) {
	dir := writeRecallProject(t)
	var out, errOut bytes.Buffer
	if code := RunRecall(dir, nil, &out, &errOut); code != 0 {
		t.Fatalf("recall: exit %d, stderr=%s", code, errOut.String())
	}
	card := out.String()
	for _, want := range []string{"feature: 0007", "reservar turnos", "newest work", "proof: none"} {
		if !strings.Contains(card, want) {
			t.Errorf("recall card lacks %q:\n%s", want, card)
		}
	}
	if len(card) > 4096 {
		t.Errorf("recall card is %d bytes, want <= 4096", len(card))
	}
}

func TestRecallCLIJSONCarriesTheCard(t *testing.T) {
	dir := writeRecallProject(t)
	var out, errOut bytes.Buffer
	if code := RunRecall(dir, []string{"--json"}, &out, &errOut); code != 0 {
		t.Fatalf("recall --json: exit %d, stderr=%s", code, errOut.String())
	}
	var payload struct {
		Code int    `json:"code"`
		Card string `json:"card"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("recall --json is not JSON: %v\n%s", err, out.String())
	}
	if payload.Code != 0 || !strings.Contains(payload.Card, "reservar turnos") {
		t.Errorf("payload = %+v", payload)
	}
}

func TestRecallCLIHelpIsConcise(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := RunRecall(t.TempDir(), []string{"-h"}, &out, &errOut); code != 0 {
		t.Fatalf("recall -h: exit %d, stderr=%s", code, errOut.String())
	}
	if out.Len() > 4096 || !strings.Contains(out.String(), "full manual: odachi -h") {
		t.Errorf("recall -h is not concise:\n%s", out.String())
	}
}
