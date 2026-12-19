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
		{"agents", []string{"sub/AGENTS.md"}, "", verify.KindPromptContract},
		{"external", []string{"go.mod", "internal/x.go"}, "", verify.KindExternalTool},
		{"lock", []string{"package-lock.json"}, "", verify.KindExternalTool},
		{"workflow", []string{".github/workflows/gate.yml"}, "", verify.KindExternalTool},
		{"user-fix", []string{"internal/a.go"}, "corrige el fallo reportado en el parser", verify.KindUserFix},
		{"code", []string{"internal/a.go"}, "agrega el comando nuevo", verify.KindCode},
	}
	for _, tc := range cases {
		if got := verify.ChangeKind(tc.paths, tc.req); got != tc.want {
			t.Errorf("%s: ChangeKind = %q, want %q", tc.name, got, tc.want)
		}
	}
}
