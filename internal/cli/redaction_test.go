package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/start"
)

func TestDiagnosticBoundaryRedactsHomeAndCredentials(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home directory")
	}
	line := "note: " + filepath.Join(home, "proj", "x.go") + " token=super-secret-value"
	var out, errOut bytes.Buffer
	code := ReportOutcome(Outcome{Code: start.CodeOK, Message: line, Lines: []string{line}}, false, &out, &errOut)
	if code != start.CodeOK || strings.Contains(out.String(), "super-secret-value") {
		t.Fatalf("ReportOutcome = %d %q, want redacted token", code, out.String())
	}
	if !strings.Contains(out.String(), "[redacted]") || !strings.Contains(out.String(), filepath.Join(home, "proj", "x.go")) {
		t.Fatalf("ReportOutcome output = %q, want [redacted] and the actionable home path kept", out.String())
	}

	out.Reset()
	errOut.Reset()
	raw := "RAW-COMMAND-OUTPUT"
	reviewResult := reviewapp.Result{Code: reviewapp.CodeBlocked, Message: line, Lines: []string{line}, Output: raw}
	ReportReview(reviewResult, false, &out, &errOut)
	if strings.Contains(errOut.String(), "super-secret-value") {
		t.Errorf("review diagnostics leaked: %q", errOut.String())
	}
	if !strings.Contains(errOut.String(), "RAW-COMMAND-OUTPUT") {
		t.Errorf("raw reviewer output was rewritten: %q", errOut.String())
	}
}
