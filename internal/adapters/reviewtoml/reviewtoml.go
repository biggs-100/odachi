// Package reviewtoml decodes and writes odd/review.toml: the project's review
// switch and, optionally, the model that judges each lens.
//
// The adapter is strict about both: a typo must be named instead of silently
// leaving the review off, or the session's model judging a lens the human paid
// another model for.
package reviewtoml

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/schema"
)

// file mirrors the keys a human writes.
type file struct {
	// Schema is the version that wrote this file. It is not a human choice: a
	// file written before the key existed carries none and reads as the first
	// schema, and a value above this binary's is refused as newer, not broken.
	Schema int               `toml:"schema"`
	Mode   string            `toml:"mode"`
	Lenses map[string]string `toml:"lenses"`
	// Verify is the model `odachi verify` substitutes for {model}. Absent means
	// the project never chose a verifier, and the session's model is the last
	// resort.
	Verify string `toml:"verify"`
	// Reviewer is the one model that fills every lens without its own line.
	// Absent means the project never chose one, and the session's model fills
	// the lenses exactly as it did before.
	Reviewer    string `toml:"reviewer"`
	MaxPromptKB int    `toml:"max_prompt_kb"`
	// The two lifetimes `odachi clean` obeys. Absent -or a zero- means the
	// defaults odachi shipped, so a file written before they existed cleans the
	// same way it always did.
	KeepVerdicts int `toml:"keep_verdicts"`
	KeepPrompts  int `toml:"keep_prompts"`
	// Checks are the deterministic tools the review runs before any lens, and
	// CheckTimeout how long one may take. A file with neither declares no tools:
	// the review runs nothing on its behalf, exactly as it did before this key
	// existed.
	CheckTimeout int     `toml:"check_timeout_s"`
	Checks       []check `toml:"check"`
	// LensTimeout is how long one lens answer may take, in seconds. Absent means
	// the shipped default; a --timeout flag still overrides it for one run.
	LensTimeout int `toml:"lens_timeout_s"`
	// ProofTimeout is how long the proof command may take, in seconds. Absent
	// means the shipped default (1800, 0498); a --timeout flag still
	// overrides it for one run.
	ProofTimeout int `toml:"proof_timeout_s"`
	// Subagents is the model each generated subagent runs with. Absent means
	// every subagent inherits the session model, which is what the generated
	// files carried before this table existed (0490).
	Subagents map[string]string `toml:"subagents"`
}

// check is one declared tool as the file writes it. The domain decides what a
// usable check is; this struct only names the keys.
type check struct {
	Name     string `toml:"name"`
	Command  string `toml:"command"`
	Severity string `toml:"severity"`
	// Remedy is what repairs this tool's red. The domain requires it: a red row
	// that names no repair is a tool that complains without teaching.
	Remedy string `toml:"remedy"`
	// Coverage is the Go cover profile the command writes, and Floor the
	// percent of executable changed lines it must cover. Both absent keeps the
	// exit status as the whole judgment.
	Coverage string `toml:"coverage"`
	Floor    int    `toml:"floor"`
}

// Decode parses the file. Unknown keys are an error naming them; an empty or
// misspelled mode is refused by the domain, which owns the vocabulary. A
// mode the file never wrote reads as unset (Mode ""), not as a typo: since
// 0495 the switch is resolved across layers and a project file is one
// layer among them, so whole-file readers -doctor's quorum among them-
// must parse a born project's silent layer instead of refusing it. An
// explicitly empty mode stays refused: writing the key and naming nothing
// is still a typo, not silence.
func Decode(data []byte) (review.ProjectConfig, error) {
	partial, err := decodeLayer(data, false)
	if err != nil {
		return review.ProjectConfig{}, err
	}
	timeout, err := review.NormalizeCheckTimeout(partial.CheckTimeout)
	if err != nil {
		return review.ProjectConfig{}, fmt.Errorf("review: %w", err)
	}
	return review.ProjectConfig{
		Mode:         partial.Mode,
		Verify:       partial.Verify,
		Reviewer:     partial.Reviewer,
		Lenses:       partial.Lenses,
		MaxPromptKB:  partial.MaxPromptKB,
		KeepVerdicts: partial.KeepVerdicts,
		KeepPrompts:  partial.KeepPrompts,
		Checks:       partial.Checks,
		CheckTimeout: timeout,
		LensTimeout:  partial.LensTimeout,
		ProofTimeout: partial.ProofTimeout,
		Subagents:    partial.Subagents,
	}, nil
}

// DecodePartial reads one project layer as declared: a file with no mode
// says so (ModeSet false) instead of being refused, which is what lets
// per-key resolution fall through it to the layers below. A mode that is
// written is judged exactly as Decode judges it.
func DecodePartial(data []byte) (review.PartialConfig, error) {
	return decodeLayer(data, false)
}

// DecodeGlobal reads the machine's layer: the same vocabulary as the project
// file minus the declared checks, which are the project's stack and never
// the machine's. A check key there is invalid and named as such, because a
// repository must not be able to run its tools on every machine that clones
// it by way of a shared file.
func DecodeGlobal(data []byte) (review.PartialConfig, error) {
	return decodeLayer(data, true)
}

// globalFile is the file shape minus the checks: the key simply does not
// exist here, so toml reports it undecoded and the layer refuses it by name.
type globalFile struct {
	Schema       int               `toml:"schema"`
	Mode         string            `toml:"mode"`
	Lenses       map[string]string `toml:"lenses"`
	Verify       string            `toml:"verify"`
	Reviewer     string            `toml:"reviewer"`
	MaxPromptKB  int               `toml:"max_prompt_kb"`
	KeepVerdicts int               `toml:"keep_verdicts"`
	KeepPrompts  int               `toml:"keep_prompts"`
	CheckTimeout int               `toml:"check_timeout_s"`
	LensTimeout  int               `toml:"lens_timeout_s"`
	ProofTimeout int               `toml:"proof_timeout_s"`
	Subagents    map[string]string `toml:"subagents"`
}

// decodeLayer is the one reader both layers share: presence is recorded from
// the metadata, every written value is judged by the domain, and the check
// timeout stays the raw number written -the default is resolution's to
// apply, not the reader's to invent.
func decodeLayer(data []byte, global bool) (review.PartialConfig, error) {
	var f file
	var md toml.MetaData
	var err error
	if global {
		var g globalFile
		md, err = toml.Decode(string(data), &g)
		f = file{
			Schema: g.Schema, Mode: g.Mode, Lenses: g.Lenses, Verify: g.Verify, Reviewer: g.Reviewer,
			MaxPromptKB: g.MaxPromptKB, KeepVerdicts: g.KeepVerdicts, KeepPrompts: g.KeepPrompts,
			CheckTimeout: g.CheckTimeout, LensTimeout: g.LensTimeout, ProofTimeout: g.ProofTimeout, Subagents: g.Subagents,
		}
	} else {
		md, err = toml.Decode(string(data), &f)
	}
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: invalid TOML: %w", err)
	}

	// The version is asked before the unknown keys are named: a file from a newer
	// odachi carries both, and the key that makes it newer is not a typo for the
	// human to fix.
	version, err := schema.Read(f.Schema)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}

	if unknown := md.Undecoded(); len(unknown) > 0 {
		keys := make([]string, 0, len(unknown))
		declaresChecks := false
		for _, key := range unknown {
			name := key.String()
			keys = append(keys, name)
			if name == "check" || strings.HasPrefix(name, "check.") {
				declaresChecks = true
			}
		}
		if global && declaresChecks {
			return review.PartialConfig{}, fmt.Errorf("review: unknown keys: %s; the global file declares no checks: a check is the project's declared tools and lives in the project's odd/review.toml, never in the machine's file", strings.Join(keys, ", "))
		}
		return review.PartialConfig{}, fmt.Errorf("review: unknown keys: %s; this file configures mode, the model of each lens, of the reviewer, of the verifier and of each subagent, the biggest prompt you pay for, how many records and prompts you keep, how long one lens answer, one declared tool and the proof command may take, and the deterministic tools the review runs", strings.Join(keys, ", "))
	}

	partial := review.PartialConfig{
		VerifySet:       md.IsDefined("verify"),
		ReviewerSet:     md.IsDefined("reviewer"),
		MaxPromptKBSet:  md.IsDefined("max_prompt_kb"),
		LensTimeoutSet:  md.IsDefined("lens_timeout_s"),
		ProofTimeoutSet: md.IsDefined("proof_timeout_s"),
		CheckTimeoutSet: md.IsDefined("check_timeout_s"),
		KeepVerdictsSet: md.IsDefined("keep_verdicts"),
		KeepPromptsSet:  md.IsDefined("keep_prompts"),
	}
	if md.IsDefined("mode") {
		mode, err := review.NormalizeMode(f.Mode)
		if err != nil {
			return review.PartialConfig{}, fmt.Errorf("review: %w", err)
		}
		partial.Mode, partial.ModeSet = mode, true
	}
	verify, err := verifierModel(f.Verify, md.IsDefined("verify"))
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.Verify = verify
	reviewer, err := namedModel("reviewer", f.Reviewer, md.IsDefined("reviewer"))
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.Reviewer = reviewer
	lenses, err := review.NormalizeLensModels(f.Lenses)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.Lenses = lenses
	limit, err := review.NormalizeMaxPromptKB(f.MaxPromptKB)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.MaxPromptKB = limit
	verdicts, err := review.NormalizeKeepVerdicts(f.KeepVerdicts)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.KeepVerdicts = verdicts
	prompts, err := review.NormalizeKeepPrompts(f.KeepPrompts)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.KeepPrompts = prompts
	if !global {
		checks, err := review.NormalizeChecksAt(declaredChecks(f.Checks), version)
		if err != nil {
			return review.PartialConfig{}, fmt.Errorf("review: %w", err)
		}
		partial.Checks = checks
	}
	if _, err := review.NormalizeCheckTimeout(f.CheckTimeout); err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.CheckTimeout = f.CheckTimeout
	lensTimeout, err := review.NormalizeLensTimeout(f.LensTimeout)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.LensTimeout = lensTimeout
	proofTimeout, err := review.NormalizeProofTimeout(f.ProofTimeout)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.ProofTimeout = proofTimeout
	subagents, err := review.NormalizeSubagentModels(f.Subagents)
	if err != nil {
		return review.PartialConfig{}, fmt.Errorf("review: %w", err)
	}
	partial.Subagents = subagents
	return partial, nil
}

// cloneOverrideFile is the clone store file's whole shape: one key, because
// the clone may only say off or inherit (0495).
type cloneOverrideFile struct {
	Mode string `toml:"mode"`
}

// DecodeCloneOverride reads the clone's override: off answers true, inherit
// and silence answer false, and on is refused naming the global file -a
// clone cannot turn review on, and pretending it merely inherited would hide
// a decision nobody above it made.
func DecodeCloneOverride(data []byte) (bool, error) {
	var f cloneOverrideFile
	md, err := toml.Decode(string(data), &f)
	if err != nil {
		return false, fmt.Errorf("review clone override: invalid TOML: %w", err)
	}
	if unknown := md.Undecoded(); len(unknown) > 0 {
		keys := make([]string, 0, len(unknown))
		for _, key := range unknown {
			keys = append(keys, key.String())
		}
		return false, fmt.Errorf("review clone override: unknown keys: %s; a clone override only ever says mode = \"off\" or mode = \"inherit\"", strings.Join(keys, ", "))
	}
	switch review.NormalizeCloneMode(f.Mode) {
	case review.ModeOff:
		return true, nil
	case "", review.CloneModeInherit:
		return false, nil
	case review.ModeOn:
		return false, fmt.Errorf("review clone override: a clone cannot turn review on; the mode lives in the global review file (~/.odachi/review.toml) or the project's odd/review.toml")
	default:
		return false, fmt.Errorf("review clone override: invalid mode %q: use off or inherit", strings.TrimSpace(f.Mode))
	}
}

// RenderGlobal writes one machine layer as declared: only the keys its
// presence flags carry, in the canonical order Render uses, and never a
// declared check -a partial that carries checks asked for the wrong file,
// and refusing beats dropping the project's tools in silence. Every scalar
// renders by presence, zero included: an explicit zero is a declared
// answer resolution honors over the layer below, so dropping it here
// would resurrect that layer's number on the next read.
func RenderGlobal(partial review.PartialConfig) ([]byte, error) {
	if len(partial.Checks) > 0 {
		return nil, fmt.Errorf("review: the global file declares no checks: a check is the project's declared tools and lives in the project's odd/review.toml, never in the machine's file")
	}
	return RenderPartial(partial, true)
}

// RenderPartial writes one declared layer in the canonical order: the
// global flag drops the checks array and writes the retention only when
// the layer declared it, while a project layer writes the retention as
// Render always has. An unset mode writes no switch line, so a writer
// that never decided the mode cannot invent one into the file.
func RenderPartial(partial review.PartialConfig, global bool) ([]byte, error) {
	var out strings.Builder
	out.WriteString("# odachi: the schema that wrote this file; an older binary says upgrade instead of calling it broken\n")
	out.WriteString("schema = " + strconv.Itoa(schema.Current) + "\n")

	if partial.ModeSet {
		mode, err := review.NormalizeMode(partial.Mode)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# odachi: the review is the human's decision; on requires review and named-risk verification at the local close, off leaves both optional, and --no-review bypasses one run\n")
		out.WriteString("mode = \"" + mode + "\"\n")
	}
	if partial.VerifySet {
		verify, err := verifierModel(partial.Verify, true)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# odachi: the model the verifier runs with, where its command writes {model}; when a provider retires one, the run names the model and this line is the fix\n")
		out.WriteString("verify = \"" + verify + "\"\n")
	}
	if partial.ReviewerSet {
		reviewer, err := namedModel("reviewer", partial.Reviewer, true)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# odachi: the one model that fills every lens without its own line; a lens line still wins, and when a provider retires it this line is the fix\n")
		out.WriteString("reviewer = \"" + reviewer + "\"\n")
	}
	// Presence renders, zero included: an explicit max_prompt_kb = 0 is a
	// declared "no limit" that resolution honors over the layer below, and
	// dropping it on a read-modify-write would silently resurrect that
	// layer's number. Clearing the key is the writer's job (it unsets the
	// flag), never the renderer's omission.
	if partial.MaxPromptKBSet {
		limit, err := review.NormalizeMaxPromptKB(partial.MaxPromptKB)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# the biggest prompt this project pays a reviewer for; a reviewer that stalls at a size does not answer late\n")
		out.WriteString("max_prompt_kb = " + strconv.Itoa(limit) + "\n")
	}

	verdicts, err := review.NormalizeKeepVerdicts(partial.KeepVerdicts)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	prompts, err := review.NormalizeKeepPrompts(partial.KeepPrompts)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if !global || partial.KeepVerdictsSet || partial.KeepPromptsSet {
		out.WriteString("# odachi clean --apply keeps this many review records -the newest trees- and this many prompts\n")
		if !global || partial.KeepVerdictsSet {
			out.WriteString("keep_verdicts = " + strconv.Itoa(verdicts) + "\n")
		}
		if !global || partial.KeepPromptsSet {
			out.WriteString("keep_prompts = " + strconv.Itoa(prompts) + "\n")
		}
	}

	checks := partial.Checks
	if !global && len(checks) > 0 {
		normalized, err := review.NormalizeChecks(checks)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		checks = normalized
		timeout, err := review.NormalizeCheckTimeout(partial.CheckTimeout)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# how long one declared tool may run before the review stops waiting for it\n")
		out.WriteString("check_timeout_s = " + strconv.Itoa(timeout) + "\n")
	} else if global && partial.CheckTimeoutSet {
		timeout, err := review.NormalizeCheckTimeout(partial.CheckTimeout)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		// A global ceiling of the shipped default is still a declared
		// choice once written; NormalizeCheckTimeout(0) renders the
		// default the layer effectively named.
		out.WriteString("# how long one declared tool may run before the review stops waiting for it\n")
		out.WriteString("check_timeout_s = " + strconv.Itoa(timeout) + "\n")
	} else if partial.CheckTimeoutSet || partial.CheckTimeout != 0 {
		if _, err := review.NormalizeCheckTimeout(partial.CheckTimeout); err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
	}

	// Presence renders here too: an explicit lens_timeout_s = 0 is the
	// layer declaring the shipped budget over the layer below, and the
	// render must not drop it for the same reason max_prompt_kb renders.
	if partial.LensTimeoutSet {
		lensTimeout, err := review.NormalizeLensTimeout(partial.LensTimeout)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# how long one lens answer may take before the review stops waiting for it; a --timeout flag still overrides it for one run\n")
		out.WriteString("lens_timeout_s = " + strconv.Itoa(lensTimeout) + "\n")
	}

	// Presence renders here too, for the same reason: an explicit
	// proof_timeout_s = 0 declares the shipped budget over the layer below,
	// and dropping it would resurrect that layer's number on the next read.
	if partial.ProofTimeoutSet {
		proofTimeout, err := review.NormalizeProofTimeout(partial.ProofTimeout)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# how long the proof command may run before check stops waiting for it; a --timeout flag still overrides it for one run\n")
		out.WriteString("proof_timeout_s = " + strconv.Itoa(proofTimeout) + "\n")
	}

	lenses, err := review.NormalizeLensModels(partial.Lenses)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if len(lenses) > 0 {
		out.WriteString("# odachi: the model that judges each lens; when a provider retires one, the run names the model and the lens it served, and this line is the fix\n")
		out.WriteString("\n[lenses]\n")
		for _, lens := range review.AllLenses() {
			if model, ok := lenses[lens]; ok {
				out.WriteString(lens + " = \"" + model + "\"\n")
			}
		}
	}
	subagents, err := review.NormalizeSubagentModels(partial.Subagents)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if len(subagents) > 0 {
		out.WriteString("# odachi: the model each generated subagent runs with; when a provider retires one, the generated file names it and this line is the fix\n")
		out.WriteString("\n[subagents]\n")
		for _, name := range review.AllSubagents() {
			if model, ok := subagents[name]; ok {
				out.WriteString(name + " = \"" + model + "\"\n")
			}
		}
	}
	if !global && len(checks) > 0 {
		out.WriteString("# odachi: the deterministic tools a review runs on the candidate before any lens; a failure is filed at this severity, and the project that declares none runs none\n")
		for _, one := range checks {
			out.WriteString("\n[[check]]\n")
			out.WriteString("name = \"" + tomlString(one.Name) + "\"\n")
			out.WriteString("command = \"" + tomlString(one.Command) + "\"\n")
			out.WriteString("severity = \"" + string(one.Severity) + "\"\n")
			out.WriteString("remedy = \"" + tomlString(one.Remedy) + "\"\n")
			if one.Coverage != "" {
				out.WriteString("coverage = \"" + tomlString(one.Coverage) + "\"\n")
			}
			if one.Floor != 0 {
				out.WriteString("floor = " + strconv.Itoa(one.Floor) + "\n")
			}
		}
	}
	return []byte(out.String()), nil
}

// RenderCloneOverride writes the clone store file: the one key a clone may
// say, off or inherit. On is refused here as DecodeCloneOverride refuses it,
// so no writer can persist a clone turning review on.
func RenderCloneOverride(mode string) ([]byte, error) {
	switch review.NormalizeCloneMode(mode) {
	case review.ModeOff:
		return []byte("# odachi: this clone only -the review is off here whatever the layers above say\nmode = \"off\"\n"), nil
	case review.CloneModeInherit:
		return []byte("# odachi: this clone only -this clone decides nothing; the layers below decide\nmode = \"inherit\"\n"), nil
	case review.ModeOn:
		return nil, fmt.Errorf("review clone override: a clone cannot turn review on; the mode lives in the global review file (~/.odachi/review.toml) or the project's odd/review.toml")
	default:
		return nil, fmt.Errorf("review clone override: invalid mode %q: use off or inherit", strings.TrimSpace(mode))
	}
}

// verifierModel reads the model `odachi verify` runs with. It obeys the rule a
// lens model obeys -the value replaces {model} inside a command, so it is an
// identifier and not shell code- and a key written with no value is refused with
// the line that fixes it. A file that never wrote the key declares nothing, which
// is not the same decision as writing it empty.
func verifierModel(value string, declared bool) (string, error) {
	return namedModel("verify", value, declared)
}

// namedModel reads one model-valued key: the value replaces {model} inside a
// command, so it is an identifier and not shell code, and a key written with no
// value is refused with the line that fixes it. A key the file never wrote
// declares nothing, which is not the same decision as writing it empty.
func namedModel(key, value string, declared bool) (string, error) {
	if !declared {
		return "", nil
	}
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf(`the %s key names no model: write %s = "provider/model#variant" or remove the line`, key, key)
	}
	checked, err := review.NormalizeModel(value)
	if err != nil {
		return "", fmt.Errorf("the %s key: %w", key, err)
	}
	return checked, nil
}

// declaredChecks copies the file's tables into the domain's vocabulary. The
// severity arrives as the text the human wrote and the domain decides whether it
// is one of the four.
func declaredChecks(raw []check) []review.Check {
	if len(raw) == 0 {
		return nil
	}
	out := make([]review.Check, 0, len(raw))
	for _, one := range raw {
		out = append(out, review.Check{
			Name:     one.Name,
			Command:  one.Command,
			Severity: review.Severity(one.Severity),
			Remedy:   one.Remedy,
			Coverage: one.Coverage,
			Floor:    one.Floor,
		})
	}
	return out
}

// Render writes the canonical file: the comment, the switch, and the lens table
// when there is one. The comment is part of the artifact: the human who opens it
// must see that the switch is theirs, not the agent's.
func Render(config review.ProjectConfig) ([]byte, error) {
	normalized, err := review.NormalizeMode(config.Mode)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}

	var out strings.Builder
	out.WriteString("# odachi: the schema that wrote this file; an older binary says upgrade instead of calling it broken\n")
	out.WriteString("schema = " + strconv.Itoa(schema.Current) + "\n")
	out.WriteString("# odachi: the review is the human's decision; on requires review and named-risk verification at the local close, off leaves both optional, and --no-review bypasses one run\n")
	out.WriteString("mode = \"" + normalized + "\"\n")
	// The verifier's model is written only when the project chose one: a file that
	// never declared it keeps the bytes it always had.
	if value := strings.TrimSpace(config.Verify); value != "" {
		verify, err := review.NormalizeModel(value)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# odachi: the model the verifier runs with, where its command writes {model}; when a provider retires one, the run names the model and this line is the fix\n")
		out.WriteString("verify = \"" + verify + "\"\n")
	}
	if value := strings.TrimSpace(config.Reviewer); value != "" {
		reviewer, err := review.NormalizeModel(value)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# odachi: the one model that fills every lens without its own line; a lens line still wins, and when a provider retires it this line is the fix\n")
		out.WriteString("reviewer = \"" + reviewer + "\"\n")
	}
	limit, err := review.NormalizeMaxPromptKB(config.MaxPromptKB)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if limit > 0 {
		out.WriteString("# the biggest prompt this project pays a reviewer for; a reviewer that stalls at a size does not answer late\n")
		out.WriteString("max_prompt_kb = " + strconv.Itoa(limit) + "\n")
	}
	verdicts, err := review.NormalizeKeepVerdicts(config.KeepVerdicts)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	prompts, err := review.NormalizeKeepPrompts(config.KeepPrompts)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	out.WriteString("# odachi clean --apply keeps this many review records -the newest trees- and this many prompts\n")
	out.WriteString("keep_verdicts = " + strconv.Itoa(verdicts) + "\n")
	out.WriteString("keep_prompts = " + strconv.Itoa(prompts) + "\n")
	checks, err := review.NormalizeChecks(config.Checks)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if len(checks) > 0 {
		timeout, err := review.NormalizeCheckTimeout(config.CheckTimeout)
		if err != nil {
			return nil, fmt.Errorf("review: %w", err)
		}
		out.WriteString("# how long one declared tool may run before the review stops waiting for it\n")
		out.WriteString("check_timeout_s = " + strconv.Itoa(timeout) + "\n")
	}
	lensTimeout, err := review.NormalizeLensTimeout(config.LensTimeout)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if lensTimeout > 0 {
		out.WriteString("# how long one lens answer may take before the review stops waiting for it; a --timeout flag still overrides it for one run\n")
		out.WriteString("lens_timeout_s = " + strconv.Itoa(lensTimeout) + "\n")
	}
	proofTimeout, err := review.NormalizeProofTimeout(config.ProofTimeout)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if proofTimeout > 0 {
		out.WriteString("# how long the proof command may run before check stops waiting for it; a --timeout flag still overrides it for one run\n")
		out.WriteString("proof_timeout_s = " + strconv.Itoa(proofTimeout) + "\n")
	}
	if len(config.Lenses) > 0 {
		out.WriteString("# odachi: the model that judges each lens; when a provider retires one, the run names the model and the lens it served, and this line is the fix\n")
		out.WriteString("\n[lenses]\n")
		for _, lens := range review.AllLenses() {
			if model, ok := config.Lenses[lens]; ok {
				out.WriteString(lens + " = \"" + model + "\"\n")
			}
		}
	}
	// The subagent table is written only when the project named a model: a file
	// that never declared it keeps the bytes it always had, and every generated
	// subagent keeps inheriting the session model (0490).
	subagents, err := review.NormalizeSubagentModels(config.Subagents)
	if err != nil {
		return nil, fmt.Errorf("review: %w", err)
	}
	if len(subagents) > 0 {
		out.WriteString("# odachi: the model each generated subagent runs with; when a provider retires one, the generated file names it and this line is the fix\n")
		out.WriteString("\n[subagents]\n")
		for _, name := range review.AllSubagents() {
			if model, ok := subagents[name]; ok {
				out.WriteString(name + " = \"" + model + "\"\n")
			}
		}
	}
	if len(checks) > 0 {
		out.WriteString("# odachi: the deterministic tools a review runs on the candidate before any lens; a failure is filed at this severity, and the project that declares none runs none\n")
		for _, check := range checks {
			out.WriteString("\n[[check]]\n")
			out.WriteString("name = \"" + tomlString(check.Name) + "\"\n")
			out.WriteString("command = \"" + tomlString(check.Command) + "\"\n")
			out.WriteString("severity = \"" + string(check.Severity) + "\"\n")
			out.WriteString("remedy = \"" + tomlString(check.Remedy) + "\"\n")
			if check.Coverage != "" {
				out.WriteString("coverage = \"" + tomlString(check.Coverage) + "\"\n")
			}
			if check.Floor != 0 {
				out.WriteString("floor = " + strconv.Itoa(check.Floor) + "\n")
			}
		}
	}
	return []byte(out.String()), nil
}

// Seed writes the file a project is born with: only what stays per-project
// -the retention defaults and any declared checks the caller seeds, with
// their ceiling as Render writes them- plus the lens table as commented
// example rows. Since 0495 the switch and the models are the machine's:
// a born project inherits them from the global layer (or the shipped
// default, on), so the seed writes no mode, no lens or verifier or
// subagent model, and no budget or timeout -whatever configuration the
// caller hands it. The template is born with the project because birth is
// when the choice is cheapest: the human sees how independence is bought
// and what unset means, and no model is seeded for them. Comments only,
// so the seed still parses to a silent partial layer. Render itself never
// gains the template: a rewrite that toggles the mode or clears the table
// writes the configuration that is, not the example it replaced.
func Seed(config review.ProjectConfig) ([]byte, error) {
	partial := review.PartialConfig{
		Checks:          config.Checks,
		CheckTimeout:    config.CheckTimeout,
		CheckTimeoutSet: len(config.Checks) > 0,
		KeepVerdicts:    config.KeepVerdicts,
		KeepVerdictsSet: true,
		KeepPrompts:     config.KeepPrompts,
		KeepPromptsSet:  true,
	}
	rendered, err := RenderPartial(partial, false)
	if err != nil {
		return nil, err
	}
	if len(config.Lenses) > 0 {
		return rendered, nil
	}

	var template strings.Builder
	template.WriteString("# odachi: one model per lens buys independence; left unset, the session model judges every lens\n")
	template.WriteString("\n# [lenses]\n")
	for _, lens := range review.AllLenses() {
		template.WriteString("# " + lens + " = \"provider/model\"\n")
	}

	text := string(rendered)
	if at := strings.Index(text, "# odachi: the deterministic tools"); at >= 0 {
		text = text[:at] + template.String() + text[at:]
	} else {
		text += template.String()
	}
	return []byte(text), nil
}

// tomlString escapes what a TOML basic string cannot carry as itself: a
// backslash, a quote, and every control character. The command is a human's shell
// line, and a two-line one is ordinary; writing it raw would produce a file this
// same reader refuses, so the writer escapes instead of losing the project's
// configuration.
func tomlString(value string) string {
	var out strings.Builder
	for _, r := range value {
		switch r {
		case '\\':
			out.WriteString(`\\`)
		case '"':
			out.WriteString(`\"`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&out, `\u%04X`, r)
				continue
			}
			out.WriteRune(r)
		}
	}
	return out.String()
}
