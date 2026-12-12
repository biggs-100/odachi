package verify_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/verify"
)

// scopedOptions is the step-scoped form of options(): T2 judged against its
// tied requirement, while the whole-feature fields still carry the feature's
// words - the prompt must not leak them into a scoped question.
func scopedOptions() verify.Options {
	opts := options()
	opts.StepID = "T2"
	opts.StepText = "the second step lands"
	opts.StepRequirementID = "R1"
	opts.StepRequirement = "the tied requirement words"
	return opts
}

// TestAScopedPromptNamesOnlyTheStepItCloses: a verification that closes one
// step judges that step and its tied requirement, and nothing else - the
// feature's promises and the whole-feature requirement stay out, so work a
// later step owns is never cited as this step's defect.
func TestAScopedPromptNamesOnlyTheStepItCloses(t *testing.T) {
	opts := scopedOptions()

	prompt := verify.Prompt(opts, tree)

	for _, want := range []string{
		"T2",
		"the second step lands",
		"R1",
		"the tied requirement words",
		"Judge this step",
		"later steps",
		"out of scope",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the scoped prompt does not name %q:\n%s", want, prompt)
		}
	}
	for _, unwanted := range []string{
		opts.DoneWhen[0],
		"quién escribe no se verifica a sí mismo",
		"The feature promised:",
	} {
		if strings.Contains(prompt, unwanted) {
			t.Errorf("the scoped prompt still carries %q:\n%s", unwanted, prompt)
		}
	}
}

// TestAnUnscopedPromptKeepsTheWholeFeatureWords: without a step the prompt is
// the whole-feature question it always was - the requirement and the promises,
// with no step section invented around them.
func TestAnUnscopedPromptKeepsTheWholeFeatureWords(t *testing.T) {
	opts := options()

	prompt := verify.Prompt(opts, tree)

	for _, want := range []string{opts.Requirement, opts.DoneWhen[0], "The feature promised:"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the unscoped prompt no longer names %q:\n%s", want, prompt)
		}
	}
	for _, unwanted := range []string{"The step being verified:", "Judge this step"} {
		if strings.Contains(prompt, unwanted) {
			t.Errorf("the unscoped prompt gained a step section %q:\n%s", unwanted, prompt)
		}
	}
}

// TestAScopedExecRunSendsOnlyTheStepPrompt: the exec form freezes the same
// scoped question it prints bare, and the result names the step it judged.
func TestAScopedExecRunSendsOnlyTheStepPrompt(t *testing.T) {
	files := newFakeFiles()
	shell := &fakeShell{stdout: answer("")}
	opts := scopedOptions()

	result := verify.Run(opts, files, &fakeGit{tree: tree}, shell)

	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", result.Code, verify.CodeOK, result.Message)
	}
	for _, want := range []string{"T2", "the second step lands", "the tied requirement words"} {
		if !strings.Contains(shell.input, want) {
			t.Errorf("the verifier did not receive %q in its prompt:\n%s", want, shell.input)
		}
	}
	if strings.Contains(shell.input, opts.DoneWhen[0]) {
		t.Errorf("the verifier received the feature's promises in a scoped prompt:\n%s", shell.input)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "step: T2") {
		t.Errorf("the result does not name the step it judged: %v", result.Lines)
	}
	want := filepath.Join(store, "verifications", tree+".json")
	if _, ok := files.files[want]; !ok {
		t.Errorf("a scoped run stored no record; wrote %v", files.files)
	}
}

// TestAScopedPromptWithoutATiedRequirementStillJudgesOnlyTheStep: a step that
// ties no requirement is judged on its own words, and the prompt invents no
// requirement to fill the place.
func TestAScopedPromptWithoutATiedRequirementStillJudgesOnlyTheStep(t *testing.T) {
	opts := scopedOptions()
	opts.StepRequirementID = ""
	opts.StepRequirement = ""

	prompt := verify.Prompt(opts, tree)

	if !strings.Contains(prompt, "T2") || !strings.Contains(prompt, "the second step lands") {
		t.Errorf("the prompt does not name the step:\n%s", prompt)
	}
	if strings.Contains(prompt, "tied requirement") {
		t.Errorf("the prompt invented a tied requirement:\n%s", prompt)
	}
}
