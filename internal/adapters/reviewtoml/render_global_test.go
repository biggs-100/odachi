package reviewtoml_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestRenderGlobalWritesOnlyTheDeclaredKeys: a read-modify-write of the
// machine file must not invent keys the human never wrote -an unset mode
// stays unset, and an undeclared retention line stays unwritten- or the
// writer would manufacture layers resolution then obeys.
func TestRenderGlobalWritesOnlyTheDeclaredKeys(t *testing.T) {
	data, err := reviewtoml.RenderGlobal(review.PartialConfig{
		Lenses:      map[string]string{"risk": "machine/judge"},
		LensTimeout: 1200, LensTimeoutSet: true,
	})
	if err != nil {
		t.Fatalf("RenderGlobal = %v", err)
	}
	text := string(data)
	for _, banned := range []string{"mode =", "keep_verdicts", "keep_prompts", "verify =", "max_prompt_kb", "[[check]]"} {
		if strings.Contains(text, banned) {
			t.Errorf("RenderGlobal wrote %q the layer never declared:\n%s", banned, text)
		}
	}
	for _, want := range []string{`risk = "machine/judge"`, "lens_timeout_s = 1200"} {
		if !strings.Contains(text, want) {
			t.Errorf("RenderGlobal = %q, want %q", text, want)
		}
	}

	back, err := reviewtoml.DecodeGlobal(data)
	if err != nil {
		t.Fatalf("DecodeGlobal(RenderGlobal) = %v", err)
	}
	if back.ModeSet || back.Lenses["risk"] != "machine/judge" || back.LensTimeout != 1200 || !back.LensTimeoutSet {
		t.Errorf("round trip = %+v, want the same declared layer back", back)
	}
}

// TestRenderGlobalRefusesDeclaredChecksInsteadOfDroppingThem: a partial that
// carries checks asked for the machine file -the writer must refuse rather
// than silently lose the project's tools on the way to disk.
func TestRenderGlobalRefusesDeclaredChecksInsteadOfDroppingThem(t *testing.T) {
	_, err := reviewtoml.RenderGlobal(review.PartialConfig{
		Checks: []review.Check{{Name: "lint", Command: "lint ./...", Severity: review.Warning, Remedy: "fix it"}},
	})
	if err == nil {
		t.Fatal("RenderGlobal accepted declared checks for the machine file")
	}
	if !strings.Contains(err.Error(), "check") {
		t.Errorf("error = %q, want checks named", err)
	}
}

// TestRenderCloneOverrideWritesTheTwoAnswersTheCloneMaySay: off turns this
// clone off, inherit decides nothing -and on is refused here too, because
// the format owner names the rule wherever the bytes are made.
func TestRenderCloneOverrideWritesTheTwoAnswersTheCloneMaySay(t *testing.T) {
	off, err := reviewtoml.RenderCloneOverride("off")
	if err != nil || !strings.Contains(string(off), `mode = "off"`) {
		t.Errorf("off = %q, %v; want mode = \"off\"", off, err)
	}
	inherit, err := reviewtoml.RenderCloneOverride("inherit")
	if err != nil || !strings.Contains(string(inherit), `mode = "inherit"`) {
		t.Errorf("inherit = %q, %v; want mode = \"inherit\"", inherit, err)
	}
	if _, err := reviewtoml.RenderCloneOverride("on"); err == nil {
		t.Error("RenderCloneOverride accepted on from a clone")
	}
}
