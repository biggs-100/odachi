package start

import (
	"slices"
	"testing"
)

// TestPathTokensExtractsOnlyPathLikeTokens pins the 0486 extraction contract at
// the string level: a token is path-like when it is a structured glob or a
// slash-joined path with real segments; prose, dates, URLs and one-letter
// segments bring nothing. The whole exclusion sentence is the input, because
// that is what a human types after --exclude.
func TestPathTokensExtractsOnlyPathLikeTokens(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"glob in prose", "no tocar legacy/**", []string{"legacy/**"}},
		{"structured glob", "no tocar **/payments/**", []string{"**/payments/**"}},
		{"glob with extension", "no tocar internal/app/review/*.md", []string{"internal/app/review/*.md"}},
		{"plain path with extension", "no tocar docs/legacy.md", []string{"docs/legacy.md"}},
		{"trailing slash folder gains globstar", "no tocar src/domain/", []string{"src/domain/**"}},
		{"bare directory gains globstar", "no tocar src/domain", []string{"src/domain/**"}},
		{"directory forms dedupe after normalization", "ni src/domain/ ni src/domain", []string{"src/domain/**"}},
		{"backticked token", "no tocar `internal/app/review/*.md`", []string{"internal/app/review/*.md"}},
		{"bracketed quoted token with period", `no tocar ("docs/legacy.md").`, []string{"docs/legacy.md"}},
		{"two tokens keep order", "ni src/domain/ ni docs/legacy.md", []string{"src/domain/**", "docs/legacy.md"}},
		{"repeated token deduped", "no tocar legacy/** ni legacy/** jamas", []string{"legacy/**"}},
		{"bare star word is prose", "payment* queda fuera", nil},
		{"star extension glob", "no*.md queda fuera", []string{"no*.md"}},
		{"spanish y/o is prose", "nombres y/o direcciones", nil},
		{"one letter segments are prose", "a/b no califica", nil},
		{"ok/no is prose", "ok/no no califica", nil},
		{"date is not a path", "vence el 12/12/2026", nil},
		{"url is not a path", "ver https://example.com/docs hoy", nil},
		{"starred url is not a path", "ver https://example.com/v1/* hoy", nil},
		{"drive letter is not a path", "no tocar C:/Users/x", nil},
		{"control byte in token rejects it", "no tocar legacy/**\x1b", nil},
		{"empty segment rejects", "no tocar src//domain", nil},
		{"leading slash rejects", "no tocar /abs/path", nil},
		{"plain prose", "datos de pacientes", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pathTokens(tc.text); !slices.Equal(got, tc.want) {
				t.Errorf("pathTokens(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}
