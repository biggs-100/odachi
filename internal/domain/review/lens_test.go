package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// lensBody is what the app hands the prompt for one lens: the file as it lives
// in internal/assets/review, frontmatter included. The domain strips it, so the
// prompt never reads like a file dump.
const lensBody = `---
name: risk
description: Trigger: revisar seguridad, permisos y datos sensibles.
---

Heredás las cinco reglas y el piso de severidad: WARNING y SUGGESTION nunca bloquean.

## Qué mirar
- una consulta armada concatenando entrada del request

## Qué NO reportar
- preferencias de estilo
`

// TestPromptWithoutLensesIsTheSamePromptAsBefore: the bare verb keeps one
// prompt. A project whose change asks for no lens gets exactly the review it got
// before lenses existed.
func TestPromptWithoutLensesIsTheSamePromptAsBefore(t *testing.T) {
	prompt := review.Prompt(promptInput())

	if strings.Contains(prompt, "## The lenses") {
		t.Error("the prompt of a candidate with no lens announces lenses")
	}
	if !strings.Contains(prompt, "## The six rules") {
		t.Error("the prompt lost the six rules")
	}
	if !strings.Contains(prompt, "## What to return") {
		t.Error("the prompt lost the answer shape")
	}
}

// TestPromptCarriesTheLensAndItsRules: a lens is the specialist's whole job, so
// its rules and its "what not to report" go in verbatim, without the frontmatter.
func TestPromptCarriesTheLensAndItsRules(t *testing.T) {
	in := promptInput()
	in.Lenses = []review.Lens{{Name: review.Risk, Body: lensBody}}

	prompt := review.Prompt(in)

	for _, want := range []string{
		"## The lenses of this tree",
		review.Risk,
		"## Qué mirar",
		"una consulta armada concatenando entrada del request",
		"## Qué NO reportar",
		"preferencias de estilo",
		"WARNING y SUGGESTION nunca bloquean",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt does not contain %q\n%s", want, prompt)
		}
	}
	if strings.Contains(prompt, "name: risk") || strings.Contains(prompt, "description: Trigger:") {
		t.Errorf("the prompt carries the lens frontmatter, which is metadata for the registry, not for the model:\n%s", prompt)
	}
}

// TestPromptKeepsTheLensStablePrefixAndNamesLensesInTheSection: four lens
// prompts share the expensive context (brief, diff, rules), so the bytes before
// the lenses section must stay identical for provider prefix caching; the lens
// names and bodies belong in the lenses section itself.
func TestPromptKeepsTheLensStablePrefixAndNamesLensesInTheSection(t *testing.T) {
	one := promptInput()
	one.Lenses = []review.Lens{{Name: review.Readability, Body: lensBody}}
	two := promptInput()
	two.Lenses = []review.Lens{{Name: review.Reliability, Body: lensBody}}

	first := review.Prompt(one)
	second := review.Prompt(two)
	header := strings.SplitN(first, "\n", 2)[0]
	if strings.Contains(header, review.Readability) || strings.Contains(header, review.Reliability) {
		t.Errorf("the shared header names a lens: %q", header)
	}
	const marker = "## The lenses of this tree\n"
	a, b := strings.Index(first, marker), strings.Index(second, marker)
	if a < 0 || b < 0 {
		t.Fatalf("lens section missing from a prompt:\n%s\n---\n%s", first, second)
	}
	if first[:a+len(marker)] != second[:b+len(marker)] {
		t.Error("the prompts do not share a stable prefix before the lenses section")
	}
	if !strings.Contains(first[a:], review.Readability) {
		t.Errorf("the lenses section does not name %q", review.Readability)
	}
	if !strings.Contains(second[b:], review.Reliability) {
		t.Errorf("the lenses section does not name %q", review.Reliability)
	}
}

// TestPromptKeepsTheSixRulesOnce: the lenses inherit the six rules from one
// place. Printing them per lens would let them drift.
func TestPromptKeepsTheSixRulesOnce(t *testing.T) {
	in := promptInput()
	in.Lenses = []review.Lens{
		{Name: review.Risk, Body: lensBody},
		{Name: review.Readability, Body: lensBody},
	}

	prompt := review.Prompt(in)
	if count := strings.Count(prompt, "## The six rules"); count != 1 {
		t.Errorf("the six rules appear %d times, want once", count)
	}
}

// TestPromptForbidsTheReviewerFromActing: the reviewer reads the frozen tree
// and answers. A command that runs commands, edits files or reads the live
// worktree puts its work in the output, and the output is the verdict.
func TestPromptForbidsTheReviewerFromActing(t *testing.T) {
	prompt := review.Prompt(promptInput())

	for _, want := range []string{
		"not an operator",
		"Do not run commands",
		"frozen candidate is the only tree you may read",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt does not carry %q:\n%s", want, prompt)
		}
	}
}

// TestPromptTellsTheReviewerToAnswerPerLens: with more than one lens the answer
// has to be one pass per lens, not a single blurred sweep.
func TestPromptTellsTheReviewerToAnswerPerLens(t *testing.T) {
	in := promptInput()
	in.Lenses = []review.Lens{{Name: review.Risk, Body: lensBody}, {Name: review.Resilience, Body: lensBody}}

	prompt := review.Prompt(in)
	if !strings.Contains(prompt, "one pass per lens") {
		t.Errorf("the prompt does not ask for one pass per lens:\n%s", prompt)
	}
}

// TestVerdictRecordsTheLensesItCovered: the gate asks for a verdict per required
// lens, so the verdict has to say which lenses it answered.
func TestVerdictRecordsTheLensesItCovered(t *testing.T) {
	sealed, err := review.Seal(review.Verdict{
		Reviewer: "claude",
		Lenses:   []string{review.Reliability},
	}, tree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal = %v", err)
	}

	rendered := string(review.Render(sealed))
	if !strings.Contains(rendered, `"lenses"`) || !strings.Contains(rendered, review.Reliability) {
		t.Fatalf("the stored verdict does not record its lenses:\n%s", rendered)
	}

	back, err := review.Parse([]byte(rendered))
	if err != nil {
		t.Fatalf("Parse = %v", err)
	}
	if len(back.Lenses) != 1 || back.Lenses[0] != review.Reliability {
		t.Fatalf("round trip lenses = %v", back.Lenses)
	}
}

// TestVerdictRefusesAnInventedLens: the closed vocabulary holds for lenses too.
// A typo in an attached verdict must not look like coverage.
func TestVerdictRefusesAnInventedLens(t *testing.T) {
	verdict := review.Verdict{Reviewer: "humano", Lenses: []string{"seguridad"}}
	if err := verdict.Validate(); err == nil {
		t.Fatal("Validate accepted a lens that does not exist")
	}
}

// TestCoversReportsWhichLensesAreMissing: the gate and --show ask the same
// question, so it is answered in one place.
func TestCoversReportsWhichLensesAreMissing(t *testing.T) {
	verdict := review.Verdict{Lenses: []string{review.Reliability}}

	cases := map[string]struct {
		required []string
		want     []string
	}{
		"covered":             {[]string{review.Reliability}, nil},
		"one missing":         {[]string{review.Reliability, review.Risk}, []string{review.Risk}},
		"both missing":        {[]string{review.Risk, review.Resilience}, []string{review.Risk, review.Resilience}},
		"nothing is required": {nil, nil},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := verdict.Missing(tc.required)
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("Missing(%v) = %v, want %v", tc.required, got, tc.want)
			}
		})
	}
}

// TestSniffReadsThroughTheProseAroundTheAnswer: the sniff is the door the close
// walks before it picks a parser, so an answer that narrates must pass it exactly
// as a stored document does. A refuter that says what it read and leaves a
// transcript with braces after its JSON is the case the close lost.
func TestSniffReadsThroughTheProseAroundTheAnswer(t *testing.T) {
	refutation := "I'll read the frozen candidate.\n" +
		`{"refutations":[{"id":"F1","verdict":"stands","why":"internal/auth/session.go:12 no lo demuestra"}]}` +
		"\nRead {two} files."
	verdict := "I'll read the candidate.\n" + `{"reviewer":"claude","findings":[]}` + "\nRead {two} files."

	if got := review.Sniff([]byte(refutation)); got != review.KindRefutation {
		t.Errorf("Sniff(narrated refutation) = %q, want %q", got, review.KindRefutation)
	}
	if got := review.Sniff([]byte(verdict)); got != review.KindVerdict {
		t.Errorf("Sniff(narrated verdict) = %q, want %q", got, review.KindVerdict)
	}
}

// TestSniffTellsTheTwoStoredDocumentsApart: a verdict and a refutation are both
// JSON a human can write, and --attach stores either. The key is what says which.
func TestSniffTellsTheTwoStoredDocumentsApart(t *testing.T) {
	verdictJSON := `{"reviewer":"claude","findings":[]}`
	refutationJSON := `{"refutations":[{"id":"F1","verdict":"stands","why":"no alcanza"}]}`

	if got := review.Sniff([]byte(verdictJSON)); got != review.KindVerdict {
		t.Errorf("Sniff(verdict) = %q, want %q", got, review.KindVerdict)
	}
	if got := review.Sniff([]byte(refutationJSON)); got != review.KindRefutation {
		t.Errorf("Sniff(refutation) = %q, want %q", got, review.KindRefutation)
	}
	for _, text := range []string{"", "No findings.", "basura", `{"tree":"` + tree + `"}`} {
		if got := review.Sniff([]byte(text)); got != review.KindUnknown {
			t.Errorf("Sniff(%q) = %q, want %q", text, got, review.KindUnknown)
		}
	}
}
