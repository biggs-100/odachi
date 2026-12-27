package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestThePromptNamesTheFrozenCandidate: a reviewer allowed to read gets one
// exact tree - the tree the verdict names - and no other source. The candidate
// is the command's working directory, so the prompt reads it by relative path
// and never prints the absolute snapshot path a client's permission gate
// refuses. Without a frozen tree the printed form must not claim the reviewer
// can read files. The frozen copy carries no installed dependencies, so the
// prompt must not invite a compiler to run inside it: a command that needs one
// names its absence instead of quietly measuring the live tree.
func TestThePromptNamesTheFrozenCandidate(t *testing.T) {
	in := promptInput()
	in.FrozenTree = "C:/temp/odachi-candidate-abc"
	prompt := review.Prompt(in)

	if strings.Contains(prompt, in.FrozenTree) {
		t.Errorf("the prompt carries the absolute frozen path %q:\n%s", in.FrozenTree, prompt)
	}
	for _, want := range []string{
		"## The frozen candidate",
		"working directory",
		"relative path",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt does not carry %q:\n%s", want, prompt)
		}
	}

	// The wording is wrapped to the section's line width, so the phrases are
	// checked against the prompt with its whitespace collapsed: a rewrap must
	// not read as a lost sentence.
	flat := strings.Join(strings.Fields(prompt), " ")
	for _, want := range []string{
		"read-only dependency links",
		"never install into them",
		"names that absence instead of measuring the live tree",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("the frozen candidate section does not say %q:\n%s", want, prompt)
		}
	}
}

// TestTheFrozenCandidateCostsAPathNotATree: the prompt grows by one directory
// name, not by the bytes of the files the reviewer will read. A prompt that
// carried the tree would grow with every candidate and press the same wall.
func TestTheFrozenCandidateCostsAPathNotATree(t *testing.T) {
	bare := review.Prompt(promptInput())
	in := promptInput()
	in.FrozenTree = "C:/temp/odachi-candidate-with-a-deliberately-long-name-0123456789"
	frozen := review.Prompt(in)

	growth := len(frozen) - len(bare)
	if growth > 1024 {
		t.Errorf("the frozen candidate added %d bytes; it must describe the working directory, not carry the tree", growth)
	}
	if strings.Contains(frozen, in.FrozenTree) {
		t.Errorf("the prompt carries the absolute frozen path %q:\n%s", in.FrozenTree, frozen)
	}
	if strings.Contains(frozen, "package main") || strings.Contains(frozen, "func ") {
		t.Error("the prompt carries file contents instead of the directory to read")
	}
}

// TestThePromptWithoutAFrozenTreeDoesNotInventOne: the bare form prepares no
// snapshot, so its prompt stays the question it always was.
func TestThePromptWithoutAFrozenTreeDoesNotInventOne(t *testing.T) {
	prompt := review.Prompt(promptInput())
	if strings.Contains(prompt, "## The frozen candidate") {
		t.Error("the prompt names a frozen tree that does not exist")
	}
}

// TestThePromptForbidsCommandsButAllowsFrozenReads: no shell and no edits, but
// the clause that banned all reads is gone when there is a frozen tree to read.
func TestThePromptForbidsCommandsButAllowsFrozenReads(t *testing.T) {
	in := promptInput()
	in.FrozenTree = "C:/temp/odachi-candidate-abc"
	prompt := review.Prompt(in)

	for _, want := range []string{"Do not run commands", "edit anything"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt lost %q:\n%s", want, prompt)
		}
	}
	if strings.Contains(prompt, "do not edit or read other files") {
		t.Error("the prompt still forbids reading the frozen candidate")
	}
}
