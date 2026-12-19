package verify_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/verify"
	domainverify "github.com/biggs-100/odachi/internal/domain/verify"
)

func TestVerifyPromptCarriesChangeKindAndBaselineContract(t *testing.T) {
	t.Parallel()
	opts := verify.Options{
		Document:    "odd/tasks/0513.md",
		Requirement: "actualizar la guia de skills",
		Base:        "abc123",
		Changed:     []string{"skills/drive/SKILL.md", ".env", "internal/a.go"},
		Diff: "diff --git a/skills/drive/SKILL.md b/skills/drive/SKILL.md\n--- a/skills/drive/SKILL.md\n+++ b/skills/drive/SKILL.md\n@@ -1 +1 @@\n-old rule\n+new rule\n" +
			"diff --git a/.env b/.env\n--- a/.env\n+++ b/.env\n@@ -1 +1 @@\n+TOKEN=super-secret-value\n",
	}
	got := verify.Prompt(opts, "tree123")
	for _, want := range []string{
		"Change kind: " + domainverify.KindPromptContract,
		"Compare every removed or rewritten sentence",
		"## The change against baseline abc123",
		"- skills/drive/SKILL.md",
		"# sensitive path omitted: .env",
		"unrun: <exact command> - <why>",
		"setup: <detail>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
	if strings.Contains(got, "super-secret-value") {
		t.Error("sensitive baseline diff content reached the verifier prompt")
	}

	withTask := verify.Prompt(verify.Options{
		Requirement: "verificar feature vieja",
		Base:        "abc123",
		Changed:     []string{"odd/tasks/0002-otra.md", "internal/a.go"},
		Diff: "diff --git a/odd/tasks/0002-otra.md b/odd/tasks/0002-otra.md\n--- a/odd/tasks/0002-otra.md\n+++ b/odd/tasks/0002-otra.md\n@@ -0,0 +1 @@\n+requisito de otra feature\n" +
			"diff --git a/internal/a.go b/internal/a.go\n--- a/internal/a.go\n+++ b/internal/a.go\n@@ -1 +1 @@\n-old\n+new\n",
	}, "tree123")
	if strings.Contains(withTask, "requisito de otra feature") || strings.Contains(withTask, "odd/tasks/0002-otra.md") {
		t.Errorf("another feature's task document reached the baseline prompt:\n%s", withTask)
	}
}

func TestVerifyPromptWithoutBaseOmitsBaselineAndClassifiesExternalAndFix(t *testing.T) {
	t.Parallel()
	plain := verify.Prompt(verify.Options{Requirement: "agregar comando"}, "tree123")
	if strings.Contains(plain, "The change against baseline") {
		t.Error("baseline section appeared with no documented base")
	}
	external := verify.Prompt(verify.Options{Changed: []string{"go.mod"}}, "tree123")
	if !strings.Contains(external, "Change kind: "+domainverify.KindExternalTool) {
		t.Errorf("external tool prompt does not name its kind:\n%s", external)
	}
	fix := verify.Prompt(verify.Options{Requirement: "arregla el fallo reportado", Changed: []string{"internal/a.go"}}, "tree123")
	if !strings.Contains(fix, "Change kind: "+domainverify.KindUserFix) {
		t.Errorf("user fix prompt does not name its kind:\n%s", fix)
	}
}
