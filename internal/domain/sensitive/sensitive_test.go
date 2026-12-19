package sensitive_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/sensitive"
)

func TestSensitivePaths(t *testing.T) {
	for _, path := range []string{".env", "config/.env.local", ".envrc", ".netrc", "auth.json", "secrets/token.txt", ".ssh/id_rsa", "cert.pem", "a/private.key", "x.p12", "x.pfx", "credentials.json"} {
		if !sensitive.Path(path) {
			t.Errorf("Path(%q) = false, want sensitive", path)
		}
	}
	for _, path := range []string{"internal/app/check/check.go", "README.md", "skills/drive/SKILL.md", "secret_test.go", "docs/security.md"} {
		if sensitive.Path(path) {
			t.Errorf("Path(%q) = true, want ordinary", path)
		}
	}
}

func TestRedactHidesHomeAndCredentials(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home to redact")
	}
	token := "token=super-secret-value"
	line := "note: " + filepath.Join(home, "project", "file.go") + " " + token + " Authorization: Bearer abc.def"
	got := sensitive.Redact(line)
	if strings.Contains(got, home) || strings.Contains(got, "super-secret-value") || strings.Contains(got, "abc.def") {
		t.Errorf("Redact leaked a value: %q", got)
	}
	if !strings.Contains(got, "~") || !strings.Contains(got, "token=[redacted]") {
		t.Errorf("Redact = %q, want ~ and [redacted]", got)
	}
}

func TestRedactDiffOmitsSensitiveHunks(t *testing.T) {
	diff := "diff --git a/.env b/.env\n--- a/.env\n+++ b/.env\n@@ -1 +1 @@\n-OLD=one\n+TOKEN=super-secret\n" +
		"diff --git a/main.go b/main.go\n--- a/main.go\n+++ b/main.go\n@@ -1 +1 @@\n-old\n+new\n"
	got, skipped := sensitive.RedactDiff(diff)
	if strings.Contains(got, "super-secret") || strings.Contains(got, "OLD=one") {
		t.Errorf("sensitive diff content survived:\n%s", got)
	}
	if !strings.Contains(got, "# sensitive path omitted: .env") || !strings.Contains(got, "diff --git a/main.go b/main.go") || !strings.Contains(got, "+new") {
		t.Errorf("redacted diff = %s", got)
	}
	if len(skipped) != 1 || skipped[0] != ".env" {
		t.Errorf("skipped = %v, want [.env]", skipped)
	}
}
