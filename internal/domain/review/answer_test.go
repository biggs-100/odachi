package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestAUnitOfOneRoundWritesItsOwnAnswerFile: the units of one round are paid at
// the same time and each one is given a file to write. One shared name would let
// the second answer overwrite the first, and the run would read whichever arrived
// last. The name says the tree, the lens and the part, so no two units collide.
func TestAUnitOfOneRoundWritesItsOwnAnswerFile(t *testing.T) {
	tree := "4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e"

	cases := []struct {
		name   string
		lenses []string
		part   int
		of     int
		want   string
		refuse bool
	}{
		{name: "no lens keeps the canonical name", want: "answers/" + tree + ".json"},
		{name: "one lens", lenses: []string{"risk"}, want: "answers/" + tree + "-risk.json"},
		{
			name:   "two lenses are one name",
			lenses: []string{"risk", "reliability"},
			want:   "answers/" + tree + "-risk+reliability.json",
		},
		{name: "a part names the part", lenses: []string{"risk"}, part: 2, of: 3,
			want: "answers/" + tree + "-risk-part-2of3.json"},
		{name: "part one of one has no suffix", lenses: []string{"risk"}, part: 1, of: 1,
			want: "answers/" + tree + "-risk.json"},
		{name: "the vocabulary is closed", lenses: []string{"seguridad"}, refuse: true},
		{name: "a part above the count is refused", lenses: []string{"risk"}, part: 4, of: 3, refuse: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := review.UnitAnswerPath(tree, tc.lenses, tc.part, tc.of)
			if tc.refuse {
				if err == nil {
					t.Fatalf("UnitAnswerPath = %q, want a refusal", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("UnitAnswerPath = %v", err)
			}
			if got != tc.want {
				t.Errorf("UnitAnswerPath = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestDifferentLensesNeverShareAnAnswerFile is the property the concurrency needs:
// the answer two lenses write at the same time must not land in one file.
func TestDifferentLensesNeverShareAnAnswerFile(t *testing.T) {
	tree := "4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e"

	seen := map[string]string{}
	for _, lens := range review.AllLenses() {
		path, err := review.UnitAnswerPath(tree, []string{lens}, 0, 0)
		if err != nil {
			t.Fatalf("UnitAnswerPath(%s) = %v", lens, err)
		}
		if other, ok := seen[path]; ok {
			t.Fatalf("%s and %s share the answer file %q", other, lens, path)
		}
		seen[path] = lens
	}

	first, err := review.UnitAnswerPath(tree, []string{"risk"}, 1, 2)
	if err != nil {
		t.Fatalf("UnitAnswerPath(part 1) = %v", err)
	}
	second, err := review.UnitAnswerPath(tree, []string{"risk"}, 2, 2)
	if err != nil {
		t.Fatalf("UnitAnswerPath(part 2) = %v", err)
	}
	if first == second {
		t.Fatalf("two parts of one lens share the answer file %q", first)
	}
}

// TestTheTreeStillNamesTheAnswerFile: the tree is the name, and the tree it names
// has to be a hash; a name that could describe a path is refused the way the
// verdict's own name is.
func TestTheTreeStillNamesTheAnswerFile(t *testing.T) {
	for _, bad := range []string{"", "../afuera", "a/b", `a\b`, "arbol.json"} {
		if _, err := review.UnitAnswerPath(bad, []string{"risk"}, 0, 0); err == nil {
			t.Errorf("UnitAnswerPath(%q) = nil error, want a refusal", bad)
		}
	}

	canonical, err := review.AnswerPath("4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e")
	if err != nil {
		t.Fatalf("AnswerPath = %v", err)
	}
	if canonical != "answers/4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e4a1c9f2e.json" {
		t.Errorf("AnswerPath = %q, want the single answer's file unchanged", canonical)
	}
	if !strings.HasSuffix(canonical, ".json") {
		t.Errorf("AnswerPath = %q, want a json file", canonical)
	}
}
