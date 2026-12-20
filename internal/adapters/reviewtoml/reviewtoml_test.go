package reviewtoml_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/schema"
)

// TestDecodeReadsTheSwitch: the one key the file carries, normalized by the
// domain.
func TestDecodeReadsTheSwitch(t *testing.T) {
	cases := map[string]string{
		"mode = \"on\"\n":  review.ModeOn,
		"mode = \"OFF\"\n": review.ModeOff,
	}

	for data, want := range cases {
		got, err := reviewtoml.Decode([]byte(data))
		if err != nil {
			t.Fatalf("Decode(%q) = %v", data, err)
		}
		if got.Mode != want {
			t.Errorf("Decode(%q) = %q, want %q", data, got.Mode, want)
		}
	}
}

// TestDecodeRefusesATypo: unknown keys and unknown modes are errors, because a
// switch the tool half-understands is a gate that may never open.
func TestDecodeRefusesATypo(t *testing.T) {
	cases := map[string]string{
		"unknown key": "mode = \"on\"\nrequired = true\n",
		"bad mode":    "mode = \"maybe\"\n",
		"empty mode":  "mode = \"\"\n",
		"malformed":   "mode = \"on\n",
	}

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if got, err := reviewtoml.Decode([]byte(data)); err == nil {
				t.Fatalf("Decode = %+v, want an error", got)
			}
		})
	}
}

// TestDecodeNamesTheUnknownKey: the human must know which line to remove.
func TestDecodeNamesTheUnknownKey(t *testing.T) {
	_, err := reviewtoml.Decode([]byte("mode = \"on\"\nrequired = true\n"))
	if err == nil {
		t.Fatal("Decode accepted an unknown key")
	}
	if !strings.Contains(err.Error(), "required") {
		t.Errorf("error = %q, want the unknown key named", err)
	}
}

// The lens table says who judges each lens; it is read back in the vocabulary's
// order, not in the order the human happened to write it.
func TestDecodeReadsALensTable(t *testing.T) {
	data := []byte("mode = \"on\"\n\n[lenses]\nreliability = \"cheap/model\"\nRisk = \"sharp/model\"\n")
	got, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("Decode = %v", err)
	}
	if got.Lenses["risk"] != "sharp/model" || got.Lenses["reliability"] != "cheap/model" {
		t.Fatalf("Lenses = %v, want both entries with the lens lowercased", got.Lenses)
	}

	rendered, err := reviewtoml.Render(got)
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	risk := strings.Index(string(rendered), "risk = ")
	reliability := strings.Index(string(rendered), "reliability = ")
	if risk < 0 || reliability < 0 || risk > reliability {
		t.Errorf("Render =\n%s\nwant the lens table in the fixed order", rendered)
	}

	back, err := reviewtoml.Decode(rendered)
	if err != nil {
		t.Fatalf("Decode(Render(x)) = %v", err)
	}
	if back.Lenses["risk"] != "sharp/model" || back.Lenses["reliability"] != "cheap/model" {
		t.Errorf("the table did not survive the round trip: %v", back.Lenses)
	}
}

// A lens the vocabulary does not know, or an entry with no model, is refused:
// a plan for a lens nobody asks would be a model the human pays for nothing.
func TestDecodeRefusesABrokenLensTable(t *testing.T) {
	cases := map[string]string{
		"unknown lens":  "mode = \"on\"\n[lenses]\nperformance = \"m\"\n",
		"no model":      "mode = \"on\"\n[lenses]\nrisk = \"\"\n",
		"shell code":    "mode = \"on\"\n[lenses]\nrisk = \"x; rm -rf ~\"\n",
		"command break": "mode = \"on\"\n[lenses]\nrisk = \"a && b\"\n",
		"two spellings": "mode = \"on\"\n[lenses]\nrisk = \"a\"\nRisk = \"b\"\n",
	}

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := reviewtoml.Decode([]byte(data)); err == nil {
				t.Fatal("Decode accepted a broken lens table")
			}
		})
	}
}

// TestDecodeReadsTheVerifierModel: the file may name the model `odachi verify`
// runs with, as one key beside the switch. A project that never wrote it reads as
// no choice of its own, and the session's model stays the last resort.
func TestDecodeReadsTheVerifierModel(t *testing.T) {
	cases := []struct {
		name string
		data string
		want string
	}{
		{name: "absent", data: "mode = \"on\"\n", want: ""},
		{name: "declared", data: "mode = \"on\"\nverify = \"openai/gpt-5#high\"\n", want: "openai/gpt-5#high"},
		{name: "surrounding space", data: "mode = \"on\"\nverify = \"  cheap/model  \"\n", want: "cheap/model"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := reviewtoml.Decode([]byte(c.data))
			if err != nil {
				t.Fatalf("Decode(%q) = %v", c.data, err)
			}
			if got.Verify != c.want {
				t.Errorf("Verify = %q, want %q", got.Verify, c.want)
			}
		})
	}
}

// TestDecodeRefusesABrokenVerifierModel: the value replaces {model} inside the
// verifier's command, so it obeys the same rule a lens model obeys -an identifier,
// not shell code- and a line with no value is refused saying what to write.
func TestDecodeRefusesABrokenVerifierModel(t *testing.T) {
	cases := map[string]string{
		"empty":        "mode = \"on\"\nverify = \"\"\n",
		"blank":        "mode = \"on\"\nverify = \"   \"\n",
		"space inside": "mode = \"on\"\nverify = \"a b\"\n",
		"shell code":   "mode = \"on\"\nverify = \"x; rm -rf ~\"\n",
		"not a string": "mode = \"on\"\nverify = 3\n",
	}

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := reviewtoml.Decode([]byte(data))
			if err == nil {
				t.Fatal("Decode accepted a verifier model that cannot be one")
			}
			if !strings.Contains(err.Error(), "verify") {
				t.Errorf("error = %q, want the key named", err)
			}
		})
	}

	for _, data := range []string{"mode = \"on\"\nverify = \"\"\n", "mode = \"on\"\nverify = \"   \"\n"} {
		_, err := reviewtoml.Decode([]byte(data))
		if err == nil || !strings.Contains(err.Error(), "provider/model") {
			t.Errorf("Decode(%q) = %v, want the message to say what to write", data, err)
		}
	}
}

// TestRenderWritesTheVerifierModelOnlyWhenItIsDeclared: the line is the project's
// choice, it sits above the tables, and it survives the round trip. A file that
// never chose it carries the same bytes it did before the key existed, which the
// test below pins.
func TestRenderWritesTheVerifierModelOnlyWhenItIsDeclared(t *testing.T) {
	rendered, err := reviewtoml.Render(review.ProjectConfig{
		Mode:   review.ModeOn,
		Verify: "cheap/model",
		Lenses: map[string]string{"risk": "sharp/model"},
	})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	if !strings.Contains(string(rendered), `verify = "cheap/model"`) {
		t.Fatalf("Render =\n%s\nwant the verifier model written", rendered)
	}
	line := strings.Index(string(rendered), "verify = ")
	table := strings.Index(string(rendered), "[lenses]")
	if line < 0 || table < 0 || line > table {
		t.Errorf("Render =\n%s\nwant the verify line above the lens table", rendered)
	}

	back, err := reviewtoml.Decode(rendered)
	if err != nil {
		t.Fatalf("Decode(Render(x)) = %v", err)
	}
	if back.Verify != "cheap/model" || back.Lenses["risk"] != "sharp/model" {
		t.Errorf("the round trip kept %q and %v, want both choices", back.Verify, back.Lenses)
	}
}

// TestDecodeReadsTheReviewerModel: one model configured once fills the lenses
// that have no line of their own. A project that never wrote the key reads as no
// choice, so the session model fills them exactly as before.
func TestDecodeReadsTheReviewerModel(t *testing.T) {
	cases := []struct {
		name string
		data string
		want string
	}{
		{name: "absent", data: "mode = \"on\"\n", want: ""},
		{name: "declared", data: "mode = \"on\"\nreviewer = \"openai/gpt-5#high\"\n", want: "openai/gpt-5#high"},
		{name: "surrounding space", data: "mode = \"on\"\nreviewer = \"  cheap/model  \"\n", want: "cheap/model"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := reviewtoml.Decode([]byte(c.data))
			if err != nil {
				t.Fatalf("Decode(%q) = %v", c.data, err)
			}
			if got.Reviewer != c.want {
				t.Errorf("Reviewer = %q, want %q", got.Reviewer, c.want)
			}
		})
	}
}

// TestDecodeRefusesABrokenReviewerModel: the reviewer replaces {model} inside a
// command like every other model value, so it obeys the identifier alphabet, and
// a line with no value is refused saying what to write.
func TestDecodeRefusesABrokenReviewerModel(t *testing.T) {
	cases := map[string]string{
		"empty":        "mode = \"on\"\nreviewer = \"\"\n",
		"blank":        "mode = \"on\"\nreviewer = \"   \"\n",
		"space inside": "mode = \"on\"\nreviewer = \"a b\"\n",
		"shell code":   "mode = \"on\"\nreviewer = \"x; rm -rf ~\"\n",
		"not a string": "mode = \"on\"\nreviewer = 3\n",
	}

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := reviewtoml.Decode([]byte(data))
			if err == nil {
				t.Fatal("Decode accepted a reviewer model that cannot be one")
			}
			if !strings.Contains(err.Error(), "reviewer") {
				t.Errorf("error = %q, want the key named", err)
			}
		})
	}

	for _, data := range []string{"mode = \"on\"\nreviewer = \"\"\n", "mode = \"on\"\nreviewer = \"   \"\n"} {
		_, err := reviewtoml.Decode([]byte(data))
		if err == nil || !strings.Contains(err.Error(), "provider/model") {
			t.Errorf("Decode(%q) = %v, want the message to say what to write", data, err)
		}
	}
}

// TestRenderWritesTheReviewerModelOnlyWhenItIsDeclared: the line sits above the
// tables and survives the round trip; a project that never chose it keeps the
// bytes it had.
func TestRenderWritesTheReviewerModelOnlyWhenItIsDeclared(t *testing.T) {
	rendered, err := reviewtoml.Render(review.ProjectConfig{
		Mode:     review.ModeOn,
		Reviewer: "cheap/model",
		Lenses:   map[string]string{"risk": "sharp/model"},
	})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	if !strings.Contains(string(rendered), `reviewer = "cheap/model"`) {
		t.Fatalf("Render =\n%s\nwant the reviewer model written", rendered)
	}
	line := strings.Index(string(rendered), "reviewer = ")
	table := strings.Index(string(rendered), "[lenses]")
	if line < 0 || table < 0 || line > table {
		t.Errorf("Render =\n%s\nwant the reviewer line above the lens table", rendered)
	}

	back, err := reviewtoml.Decode(rendered)
	if err != nil {
		t.Fatalf("Decode(Render(x)) = %v", err)
	}
	if back.Reviewer != "cheap/model" || back.Lenses["risk"] != "sharp/model" {
		t.Errorf("the round trip kept %q and %v, want both choices", back.Reviewer, back.Lenses)
	}
}

// TestRenderWithoutAVerifierModelKeepsTheSameBytes: the key is optional, and a
// project that never declared it must not gain a line from this binary. The pin is
// the canonical file itself, so any edit to it moves here on purpose.
func TestRenderWithoutAVerifierModelKeepsTheSameBytes(t *testing.T) {
	plain, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}

	want := strings.Join([]string{
		"# odachi: the schema that wrote this file; an older binary says upgrade instead of calling it broken",
		"schema = " + strconv.Itoa(schema.Current),
		"# odachi: the review is the human's decision; on requires review and named-risk verification at the local close, off leaves both optional, and --no-review bypasses one run",
		`mode = "on"`,
		"# odachi clean --apply keeps this many review records -the newest trees- and this many prompts",
		"keep_verdicts = " + strconv.Itoa(review.DefaultKeepVerdicts),
		"keep_prompts = " + strconv.Itoa(review.DefaultKeepPrompts),
		"",
	}, "\n")

	if string(plain) != want {
		t.Errorf("Render =\n%q\nwant the file unchanged by the new key:\n%q", plain, want)
	}
}

// TestSeedWithoutLensesShowsCommentedLensRows: a project born with no lens model
// must see how independence is bought and what unset means, without any active
// key being seeded for it. The commented rows parse back to no lenses: a template
// is not a choice. Render never carries the template -only the seed does- so a
// rewrite that clears the table stays cleared.
func TestSeedWithoutLensesShowsCommentedLensRows(t *testing.T) {
	rendered, err := reviewtoml.Seed(review.ProjectConfig{Mode: review.ModeOn})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	text := string(rendered)

	for _, want := range []string{
		"one model per lens buys independence",
		"the session model judges every lens",
		"# [lenses]",
		`# risk = "provider/model"`,
		`# readability = "provider/model"`,
		`# reliability = "provider/model"`,
		`# resilience = "provider/model"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Seed =\n%s\nwant the commented row %q", text, want)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		for _, lens := range review.AllLenses() {
			if strings.HasPrefix(trimmed, lens+" =") {
				t.Errorf("Seed writes an active lens row %q: the template must be comments only:\n%s", line, text)
			}
		}
		if trimmed == "[lenses]" {
			t.Errorf("Seed writes an active [lenses] header: the template must be comments only:\n%s", text)
		}
		if strings.HasPrefix(trimmed, "mode =") {
			t.Errorf("Seed writes an active mode line %q: a born project inherits the machine's switch (0495):\n%s", line, text)
		}
	}

	// The seeded file is a valid partial layer that decided nothing: no
	// mode, no lenses -resolution falls through it to the machine and the
	// shipped default, which is on.
	back, err := reviewtoml.DecodePartial(rendered)
	if err != nil {
		t.Fatalf("DecodePartial(Seed(x)) = %v", err)
	}
	if back.ModeSet || len(back.Lenses) != 0 {
		t.Errorf("the seed parsed to mode set=%v and lenses %v, want silence on both", back.ModeSet, back.Lenses)
	}
	if back.KeepVerdicts != review.DefaultKeepVerdicts || back.KeepPrompts != review.DefaultKeepPrompts {
		t.Errorf("the seed parsed to retention %d/%d, want the shipped defaults exactly as before", back.KeepVerdicts, back.KeepPrompts)
	}
}

// TestSeedNeverSeedsModeModelsOrTimeouts: Seed is the born file's writer,
// and since 0495 a born project inherits the machine's judges - whatever
// configuration the caller hands it, the seed carries only what stays
// per-project: the retention it was given and the declared checks, with
// their ceiling as Render writes them today. Mode, lens models, verifier,
// subagents, budgets and timeouts never reach a newborn file.
func TestSeedNeverSeedsModeModelsOrTimeouts(t *testing.T) {
	config := review.ProjectConfig{
		Mode:         review.ModeOn,
		Verify:       "seed/verifier",
		Lenses:       map[string]string{"risk": "seed/judge"},
		Subagents:    map[string]string{"worker": "seed/worker"},
		MaxPromptKB:  96,
		LensTimeout:  1200,
		KeepVerdicts: 3,
		KeepPrompts:  1,
		Checks: []review.Check{
			{Name: "lint", Command: "lint ./...", Severity: review.Warning, Remedy: "fix it"},
		},
	}
	seeded, err := reviewtoml.Seed(config)
	if err != nil {
		t.Fatalf("Seed = %v", err)
	}
	text := string(seeded)
	for _, banned := range []string{
		`mode = "on"`, `verify = "seed/verifier"`, `risk = "seed/judge"`,
		`worker = "seed/worker"`, "max_prompt_kb", "lens_timeout_s",
	} {
		if strings.Contains(text, banned) {
			t.Errorf("Seed writes %q, a machine-layer key a born project must inherit instead (0495):\n%s", banned, text)
		}
	}
	for _, want := range []string{"keep_verdicts = 3", "keep_prompts = 1", `name = "lint"`, `command = "lint ./..."`} {
		if !strings.Contains(text, want) {
			t.Errorf("Seed = %q, want the per-project key %q preserved as today", text, want)
		}
	}

	back, err := reviewtoml.DecodePartial(seeded)
	if err != nil {
		t.Fatalf("DecodePartial(Seed) = %v", err)
	}
	if back.ModeSet || len(back.Lenses) != 0 || back.VerifySet || len(back.Subagents) != 0 || back.MaxPromptKBSet || back.LensTimeoutSet {
		t.Errorf("the seed parsed to a layer that decided machine keys: %+v", back)
	}
	if back.KeepVerdicts != 3 || back.KeepPrompts != 1 || len(back.Checks) != 1 {
		t.Errorf("the seed parsed to retention %d/%d and %d checks, want the project's own", back.KeepVerdicts, back.KeepPrompts, len(back.Checks))
	}
}

// TestDecodeReadsTheRetention: the file says how much review evidence survives.
// A project that never wrote the keys keeps the numbers odachi shipped, and a
// zero on keep_verdicts is that same absence -the gate reads the newest record,
// so "keep none" is not a lifetime a project can choose-.
func TestDecodeReadsTheRetention(t *testing.T) {
	cases := []struct {
		data   string
		keep   int
		prompt int
	}{
		{data: "mode = \"on\"\n", keep: review.DefaultKeepVerdicts, prompt: review.DefaultKeepPrompts},
		{data: "mode = \"on\"\nkeep_verdicts = 3\nkeep_prompts = 1\n", keep: 3, prompt: 1},
		{data: "mode = \"on\"\nkeep_verdicts = 0\n", keep: review.DefaultKeepVerdicts, prompt: review.DefaultKeepPrompts},
		{data: "mode = \"on\"\nkeep_prompts = 0\n", keep: review.DefaultKeepVerdicts, prompt: 0},
	}

	for _, c := range cases {
		got, err := reviewtoml.Decode([]byte(c.data))
		if err != nil {
			t.Fatalf("Decode(%q) = %v", c.data, err)
		}
		if got.KeepVerdicts != c.keep || got.KeepPrompts != c.prompt {
			t.Errorf("Decode(%q) = %d/%d, want %d/%d", c.data, got.KeepVerdicts, got.KeepPrompts, c.keep, c.prompt)
		}
	}
}

// TestDecodeRefusesARetentionThatCannotBeOne: a negative number is a typo, not a
// lifetime, and a number nobody would ever reach is one too.
func TestDecodeRefusesARetentionThatCannotBeOne(t *testing.T) {
	cases := map[string]string{
		"negative records": "mode = \"on\"\nkeep_verdicts = -1\n",
		"negative prompts": "mode = \"on\"\nkeep_prompts = -2\n",
		"absurd records":   "mode = \"on\"\nkeep_verdicts = 100000\n",
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := reviewtoml.Decode([]byte(data))
			if err == nil {
				t.Fatal("Decode accepted a lifetime that cannot be one")
			}
			if !strings.Contains(err.Error(), "keep_") {
				t.Errorf("error = %q, want the key named", err)
			}
		})
	}
}

// TestRenderKeepsTheRetention: the numbers survive the round trip, and a project
// that never chose gets them written, so the file says what is in force instead
// of leaving it to a default nobody reads.
func TestRenderKeepsTheRetention(t *testing.T) {
	rendered, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn, KeepVerdicts: 3, KeepPrompts: 1})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	back, err := reviewtoml.Decode(rendered)
	if err != nil {
		t.Fatalf("Decode(Render(x)) = %v", err)
	}
	if back.KeepVerdicts != 3 || back.KeepPrompts != 1 {
		t.Errorf("the retention did not survive the round trip: %d/%d", back.KeepVerdicts, back.KeepPrompts)
	}

	empty, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOff})
	if err != nil {
		t.Fatalf("Render(off) = %v", err)
	}
	back, err = reviewtoml.Decode(empty)
	if err != nil {
		t.Fatalf("Decode(Render(off)) = %v", err)
	}
	if back.KeepVerdicts != review.DefaultKeepVerdicts || back.KeepPrompts != review.DefaultKeepPrompts {
		t.Errorf("a file that never chose writes %d/%d, want the defaults %d/%d",
			back.KeepVerdicts, back.KeepPrompts, review.DefaultKeepVerdicts, review.DefaultKeepPrompts)
	}
}

// TestRenderWritesACanonicalSwitch: the comment tells the human whose switch it
// is, and the value is the normalized one.
func TestRenderWritesACanonicalSwitch(t *testing.T) {
	data, err := reviewtoml.Render(review.ProjectConfig{Mode: " ON "})
	if err != nil {
		t.Fatalf("Render(ON) = %v", err)
	}
	rendered := string(data)
	for _, want := range []string{
		"the human's decision",
		"on requires review and named-risk verification at the local close",
		"off leaves both optional",
		"--no-review bypasses one run",
		`mode = "on"`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Render = %q, want %q", rendered, want)
		}
	}

	decoded, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("Decode(Render(on)) = %v", err)
	}
	if decoded.Mode != review.ModeOn {
		t.Errorf("Decode(Render(on)) = %q, want %q", decoded.Mode, review.ModeOn)
	}
}

// TestTheSizeLimitSurvivesARoundTrip: the limit is the human's measurement of
// what their reviewer takes, and `review mode on|off` rewrites this file. A writer
// that dropped the key would erase the measurement the first time somebody flipped
// the switch.
func TestTheSizeLimitSurvivesARoundTrip(t *testing.T) {
	data, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn, MaxPromptKB: 96})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	if !strings.Contains(string(data), "max_prompt_kb = 96") {
		t.Errorf("Render = %q, want the limit written", data)
	}

	decoded, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("Decode(Render) = %v", err)
	}
	if decoded.MaxPromptKB != 96 {
		t.Errorf("MaxPromptKB = %d, want 96", decoded.MaxPromptKB)
	}

	// A file that never wrote the key is no limit, and Render writes no line for
	// it: absence and zero are the same decision.
	plain, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn})
	if err != nil {
		t.Fatalf("Render(no limit) = %v", err)
	}
	if strings.Contains(string(plain), "max_prompt_kb") {
		t.Errorf("Render = %q, want no limit line for zero", plain)
	}
}

// TestTheSizeLimitRefusesANegative: a negative size is a typo, not a rule.
func TestTheSizeLimitRefusesANegative(t *testing.T) {
	if _, err := reviewtoml.Decode([]byte("mode = \"on\"\nmax_prompt_kb = -3\n")); err == nil {
		t.Fatal("a negative limit passed")
	}
}

// TestTheLensTimeoutSurvivesARoundTrip: the budget is the human's measurement of
// what their reviewer takes, and `review mode on|off` rewrites this file. A
// writer that dropped the key would erase it the first time somebody flipped the
// switch (0440).
func TestTheLensTimeoutSurvivesARoundTrip(t *testing.T) {
	data, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn, LensTimeout: 1200})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	if !strings.Contains(string(data), "lens_timeout_s = 1200") {
		t.Errorf("Render = %q, want the budget written", data)
	}

	decoded, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("Decode(Render) = %v", err)
	}
	if decoded.LensTimeout != 1200 {
		t.Errorf("LensTimeout = %d, want 1200", decoded.LensTimeout)
	}

	// A file that never wrote the key is no budget, and Render writes no line
	// for it: absence and zero are the same decision.
	plain, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn})
	if err != nil {
		t.Fatalf("Render(no budget) = %v", err)
	}
	if strings.Contains(string(plain), "lens_timeout_s") {
		t.Errorf("Render = %q, want no budget line for zero", plain)
	}
}

// TestTheProofTimeoutSurvivesARoundTrip: the proof budget is the human's
// measurement of what their suite takes, and every rewrite of this file must
// carry it (0498).
func TestTheProofTimeoutSurvivesARoundTrip(t *testing.T) {
	data, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn, ProofTimeout: 2400})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	if !strings.Contains(string(data), "proof_timeout_s = 2400") {
		t.Errorf("Render = %q, want the proof budget written", data)
	}

	decoded, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("Decode(Render) = %v", err)
	}
	if decoded.ProofTimeout != 2400 {
		t.Errorf("ProofTimeout = %d, want 2400", decoded.ProofTimeout)
	}

	plain, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn})
	if err != nil {
		t.Fatalf("Render(no budget) = %v", err)
	}
	if strings.Contains(string(plain), "proof_timeout_s") {
		t.Errorf("Render = %q, want no proof budget line for zero", plain)
	}
}

// TestTheProofTimeoutRefusesWhatCannotBeOne: a negative or unaffordable
// budget is a typo, refused naming the key and the range like its siblings
// (0498).
func TestTheProofTimeoutRefusesWhatCannotBeOne(t *testing.T) {
	if _, err := reviewtoml.Decode([]byte("mode = \"on\"\nproof_timeout_s = -3\n")); err == nil {
		t.Fatal("Decode accepted proof_timeout_s = -3")
	} else if !strings.Contains(err.Error(), "proof_timeout_s") {
		t.Errorf("refusal = %q, want the key named", err)
	}
	if _, err := reviewtoml.Decode([]byte("mode = \"on\"\nproof_timeout_s = 3601\n")); err == nil {
		t.Fatal("Decode accepted proof_timeout_s above the ceiling")
	} else if !strings.Contains(err.Error(), "3600") {
		t.Errorf("refusal = %q, want the ceiling named", err)
	}
	if _, err := reviewtoml.DecodeGlobal([]byte("proof_timeout_s = -1\n")); err == nil {
		t.Fatal("DecodeGlobal accepted a negative proof_timeout_s")
	}
}

// TestDecodeReadsASubagentTable: the file may name the model each generated
// subagent runs with, keyed by the short names the hub edits. The table reads
// back lowercased and survives the round trip in the fixed order (0490).
func TestDecodeReadsASubagentTable(t *testing.T) {
	data := []byte("mode = \"on\"\n\n[subagents]\nReviewer = \"sharp/judge\"\nworker = \"acme/worker-x\"\n")
	got, err := reviewtoml.Decode(data)
	if err != nil {
		t.Fatalf("Decode = %v", err)
	}
	if got.Subagents["worker"] != "acme/worker-x" || got.Subagents["reviewer"] != "sharp/judge" {
		t.Fatalf("Subagents = %v, want both entries with the name lowercased", got.Subagents)
	}

	rendered, err := reviewtoml.Render(got)
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	worker := strings.Index(string(rendered), "worker = ")
	reviewer := strings.Index(string(rendered), "reviewer = ")
	if worker < 0 || reviewer < 0 || worker > reviewer {
		t.Errorf("Render =\n%s\nwant the subagent table in the fixed order", rendered)
	}
	back, err := reviewtoml.Decode(rendered)
	if err != nil {
		t.Fatalf("Decode(Render(x)) = %v", err)
	}
	if back.Subagents["worker"] != "acme/worker-x" || back.Subagents["reviewer"] != "sharp/judge" {
		t.Errorf("the table did not survive the round trip: %v", back.Subagents)
	}
}

// TestDecodeRefusesABrokenSubagentTable: an unknown subagent is refused naming
// the three that exist, and an entry with no model or shell code is refused the
// same way a lens entry is (0490).
func TestDecodeRefusesABrokenSubagentTable(t *testing.T) {
	cases := map[string]string{
		"unknown subagent": "mode = \"on\"\n[subagents]\nbuilder = \"m\"\n",
		"no model":         "mode = \"on\"\n[subagents]\nworker = \"\"\n",
		"shell code":       "mode = \"on\"\n[subagents]\nworker = \"x; rm -rf ~\"\n",
		"two spellings":    "mode = \"on\"\n[subagents]\nworker = \"a\"\nWorker = \"b\"\n",
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := reviewtoml.Decode([]byte(data)); err == nil {
				t.Fatal("Decode accepted a broken subagent table")
			}
		})
	}
	_, err := reviewtoml.Decode([]byte("mode = \"on\"\n[subagents]\nbuilder = \"m\"\n"))
	if err == nil || !strings.Contains(err.Error(), "worker") || !strings.Contains(err.Error(), "verify") || !strings.Contains(err.Error(), "reviewer") {
		t.Errorf("error = %v, want the three valid subagents named", err)
	}
}

// TestRenderRefusesASubagentTableItCannotWrite: a table built by code, not
// read from a file, is judged by the same rule on the way out -an unknown
// subagent never reaches the file (0490).
func TestRenderRefusesASubagentTableItCannotWrite(t *testing.T) {
	cfg := review.ProjectConfig{Mode: review.ModeOn, Subagents: map[string]string{"builder": "acme/x"}}
	if _, err := reviewtoml.Render(cfg); err == nil {
		t.Fatal("Render wrote a subagent table naming an unknown subagent")
	}
}

// TestRenderWithoutSubagentsKeepsTheSameBytes: the section is optional, and a
// project that never declared it must not gain a line from this binary -the
// session model answers for every subagent, as it did before the table existed
// (0490).
func TestRenderWithoutSubagentsKeepsTheSameBytes(t *testing.T) {
	plain, err := reviewtoml.Render(review.ProjectConfig{Mode: review.ModeOn})
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	if strings.Contains(string(plain), "[subagents]") {
		t.Errorf("Render =\n%s\nwant no subagent section for an empty table", plain)
	}
	decoded, err := reviewtoml.Decode([]byte("mode = \"on\"\n"))
	if err != nil {
		t.Fatalf("Decode of a file with no section = %v", err)
	}
	if len(decoded.Subagents) != 0 {
		t.Errorf("Subagents = %v, want none for a file that never declared the section", decoded.Subagents)
	}
	// An older-schema file (no schema line at all) still parses beside the new
	// section: the table rides without a schema move, the way lens_timeout_s
	// did, and an absent section from an older writer reads as no assignment.
	// A file with no mode line at all parses to an unset switch since 0495:
	// the project file is one layer of the resolution, and a born project
	// seeds exactly that silence -only an explicitly empty mode is refused.
	old, err := reviewtoml.Decode([]byte("[subagents]\nverify = \"cheap/checker\"\n"))
	if err != nil {
		t.Fatalf("Decode without a mode = %v, want the unset switch read, not a refusal", err)
	}
	if old.Mode != "" || old.Subagents["verify"] != "cheap/checker" {
		t.Errorf("Decode without a mode = %+v, want unset mode with its subagent table", old)
	}
}

// TestTheLensTimeoutRefusesWhatCannotBeOne: a negative or unaffordable budget
// is a typo, not a rule.
func TestTheLensTimeoutRefusesWhatCannotBeOne(t *testing.T) {
	if _, err := reviewtoml.Decode([]byte("mode = \"on\"\nlens_timeout_s = -3\n")); err == nil {
		t.Fatal("a negative budget passed")
	}
}
