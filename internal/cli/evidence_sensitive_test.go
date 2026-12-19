package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestEvidenceRefusesSensitiveOutAndBundlePaths(t *testing.T) {
	t.Parallel()
	var out, errOut bytes.Buffer
	if code := RunEvidence(t.TempDir(), []string{"export", "0123456789abcdef0123456789abcdef01234567", "--out", ".env"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "sensitive") {
		t.Fatalf("evidence export --out .env = %d %q, want blocked", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := RunEvidence(t.TempDir(), []string{"import", "secrets/bundle.json"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "sensitive") {
		t.Fatalf("evidence import secrets/bundle.json = %d %q, want blocked", code, errOut.String())
	}
}
