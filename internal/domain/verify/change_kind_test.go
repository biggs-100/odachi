package verify_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/verify"
)

func TestChangeKindClassifiesFixtures(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		paths []string
		req   string
		want  string
	}{
		{"skill", []string{"skills/drive/SKILL.md"}, "actualizar la guia", verify.KindPromptContract},
		{"brief only", []string{"brief.md"}, "actualizar vision", verify.KindPromptContract},
		{"task doc only", []string{"odd/tasks/0513.md"}, "actualizar plan", verify.KindPromptContract},
		{"agents", []string{"sub/AGENTS.md"}, "", verify.KindPromptContract},
		{"nested skill", []string{"packages/x/skills/a/SKILL.md"}, "", verify.KindPromptContract},
		{"external", []string{"go.mod", "internal/x.go"}, "", verify.KindExternalTool},
		{"lock", []string{"package-lock.json"}, "", verify.KindExternalTool},
		{"workflow", []string{".github/workflows/gate.yml"}, "", verify.KindExternalTool},
		{"user-fix", []string{"internal/a.go"}, "corrige el fallo reportado en el parser", verify.KindUserFix},
		{"code", []string{"internal/a.go"}, "agrega el comando nuevo", verify.KindCode},
		{"code with brief and task doc", []string{"internal/a.go", "brief.md", "odd/tasks/0513.md"}, "agrega el comando nuevo", verify.KindCode},
		{"fixture is not fix", []string{"internal/a.go"}, "agrega un fixture nuevo", verify.KindCode},
		{"prefix and suffix are not fix", []string{"internal/a.go"}, "actualiza prefix y suffix", verify.KindCode},
		{"fix word boundary", []string{"internal/a.go"}, "fix the parser bug", verify.KindUserFix},
	}
	for _, tc := range cases {
		if got := verify.ChangeKind(tc.paths, tc.req); got != tc.want {
			t.Errorf("%s: ChangeKind = %q, want %q", tc.name, got, tc.want)
		}
	}
}
