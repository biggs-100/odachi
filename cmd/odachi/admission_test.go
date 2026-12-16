package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// sealedVerdicts is the store's verdict files, without the questions beside
// them and without the refused answers kept for a repair: those are evidence,
// not authority.
func sealedVerdicts(t *testing.T, dir string) []string {
	t.Helper()
	var verdicts []string
	for _, name := range storeEntries(t, dir) {
		if strings.Contains(name, ".prompt") || strings.Contains(name, ".refused-") {
			continue
		}
		verdicts = append(verdicts, name)
	}
	return verdicts
}

// TestReviewRefusesAPlaceholderProofAndTheSamePlaceIsOfferedAgain: the refusal
// names the filler value, writes no verdict, and the next answer over the same
// tree is stored at the same place - a malformed capture consumes no slot.
func TestReviewRefusesAPlaceholderProofAndTheSamePlaceIsOfferedAgain(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	bad := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, bad, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[{"path":"internal/app/turnos.go","line":3,"severity":"WARNING","causal":true,"proof":["n/a"],"why":"la propagación no tiene prueba"}]}`)
	code, _, errOut := runDir(t, dir, []string{"review", "--attach", bad}, "")
	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	for _, want := range []string{"n/a", "placeholder"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, errOut)
		}
	}
	if verdicts := sealedVerdicts(t, dir); len(verdicts) != 0 {
		t.Fatalf("a refused capture sealed %v", verdicts)
	}

	good := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, good, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[{"path":"internal/app/turnos.go","line":3,"severity":"WARNING","causal":true,"proof":["internal/app/turnos.go:3"],"why":"la propagación no tiene prueba"}]}`)
	if code, out, errOut := runDir(t, dir, []string{"review", "--attach", good}, ""); code != 0 {
		t.Fatalf("the second attempt: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if verdicts := sealedVerdicts(t, dir); len(verdicts) != 1 {
		t.Fatalf("verdicts = %v, want exactly the one the second attempt stored", verdicts)
	}
	for _, name := range storeEntries(t, dir) {
		if strings.Contains(name, ".refused-") {
			t.Errorf("the refused answer %s survived the verdict that superseded it", name)
		}
	}
}

// TestReviewRefusesAHighSeverityFindingWithoutAnEvidenceClass is the
// binary-level face of the strict admission: the field is named, nothing is
// stored, and the same answer with the class declared lands.
func TestReviewRefusesAHighSeverityFindingWithoutAnEvidenceClass(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	bad := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, bad, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[{"path":"internal/app/turnos.go","line":3,"severity":"CRITICAL","causal":true,"proof":["internal/app/turnos.go:3"],"why":"la propagación no tiene prueba"}]}`)
	code, _, errOut := runDir(t, dir, []string{"review", "--attach", bad}, "")
	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	for _, want := range []string{"evidence", "cited", "argued"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, errOut)
		}
	}
	if verdicts := sealedVerdicts(t, dir); len(verdicts) != 0 {
		t.Fatalf("a refused capture sealed %v", verdicts)
	}

	good := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, good, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[{"path":"internal/app/turnos.go","line":3,"severity":"CRITICAL","causal":true,"evidence":"cited","proof":["internal/app/turnos.go:3"],"why":"la propagación no tiene prueba"}]}`)
	if code, out, errOut := runDir(t, dir, []string{"review", "--attach", good}, ""); code != 0 {
		t.Fatalf("the second attempt: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if verdicts := sealedVerdicts(t, dir); len(verdicts) != 1 {
		t.Fatalf("verdicts = %v, want exactly the one the second attempt stored", verdicts)
	}
}
