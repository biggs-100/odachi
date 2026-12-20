package review

import (
	"fmt"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/layout"
)

// The project's review switch. It is a human decision, not an inference: a
// missing file means off, and the only way to turn the review on is to write the
// file with `odachi review mode on`. The gate reads the same file, so the switch
// is not a flag somebody has to remember on every commit.
const (
	// ModePath is where the switch lives, relative to the project root.
	ModePath = layout.Review
	// ModeOn makes `odachi check` require the verdict.
	ModeOn = "on"
	// ModeOff leaves the review optional, the same behavior as no file.
	ModeOff = "off"
)

// ProjectConfig is what odd/review.toml holds: the switch, optionally the model
// that judges each lens, the model `odachi verify` runs with, the biggest prompt
// this project pays for, and how much evidence `odachi clean` keeps. A lens
// without an entry is judged by the session's model, which is what the file meant
// before this table existed.
type ProjectConfig struct {
	Mode   string
	Lenses map[string]string
	// Verify is the model the verifier command receives: the project's choice of
	// who answers. Empty means the key was never written, and the session's model
	// is the last resort.
	Verify string
	// Reviewer is the model that fills every lens without its own line: one
	// model configured once, instead of repeating it under each lens. A lens
	// line still wins over it, and empty means the key was never written, so
	// the session's model fills the lenses exactly as before.
	Reviewer string
	// MaxPromptKB is the largest prompt size, in kilobytes, this project will
	// spend a reviewer on. Zero means no limit: a file that never wrote the key
	// reviews as it always did.
	MaxPromptKB int
	// KeepVerdicts is how many review records survive `odachi clean --apply`, and
	// KeepPrompts how many prompts. They are the project's decision, so the file
	// carries the number in force: a project that never chose reads the defaults
	// odachi shipped, and `Render` writes them.
	KeepVerdicts int
	KeepPrompts  int
	// Checks are the deterministic tools this project runs on a candidate before
	// any lens reads it, in the order the file declares them. Empty means the
	// project declared none, which is every project that never opened the file.
	Checks []Check
	// CheckTimeout is how long one check may run, in seconds. Zero on disk reads
	// as DefaultCheckTimeout, so a file written before the key existed waits the
	// same as one odachi wrote today.
	CheckTimeout int
	// LensTimeout is how long one lens answer may take, in seconds. Zero is the
	// absence of a choice: the shipped default applies, and a --timeout flag
	// still overrides whatever the file says for that one run.
	LensTimeout int
	// ProofTimeout is how long the proof command (`check --run`) may take, in
	// seconds. Zero on disk is the absence of a choice: ResolveLayers answers
	// the shipped DefaultProofTimeout, and a --timeout flag still overrides
	// whatever the layers say for that one run (0498).
	ProofTimeout int
	// Subagents is the model each generated subagent runs with, by the short
	// name the hub edits (worker, verify, reviewer). A subagent without an
	// entry inherits the session model, which is what every generated agent
	// file meant before this table existed (0490).
	Subagents map[string]string
}

// The numbers odachi ships, and the reason they are not the human's: a project
// that never opened the file must still be cleanable, and the day it opens it the
// defaults are written there so nothing changes behind its back.
const (
	// DefaultKeepVerdicts keeps the reviews of the last ten trees: the gate reads
	// the newest one, and the rest are the week's evidence.
	DefaultKeepVerdicts = 10
	// DefaultKeepPrompts keeps none. A prompt is the question, not the evidence:
	// it is the biggest file in the store -59 to 114 KB measured on this
	// repository- and nothing in the gate reads it.
	DefaultKeepPrompts = 0
	// MaxKeep is the ceiling both lifetimes share. A number nobody reaches is a
	// typo wearing a decision's clothes, and a store that never empties is what
	// the lifetimes exist to prevent.
	MaxKeep = 1000
)

// NormalizeKeepVerdicts reads the review records' lifetime. Zero is the absence
// of a choice and means the default; a negative number or one above MaxKeep is a
// typo. There is no "keep none": the gate reads the newest record, so a store
// with no verdicts is a project that has to pay for its last review twice.
func NormalizeKeepVerdicts(value int) (int, error) {
	return normalizeKeep("keep_verdicts", value, DefaultKeepVerdicts)
}

// NormalizeKeepPrompts reads the prompts' lifetime. Zero is a real choice here -
// it is also the default- because a prompt nobody reads has no reason to survive.
func NormalizeKeepPrompts(value int) (int, error) {
	return normalizeKeep("keep_prompts", value, DefaultKeepPrompts)
}

// normalizeKeep is the one rule both lifetimes obey, so the two keys cannot
// disagree about what a typo is.
func normalizeKeep(key string, value, fallback int) (int, error) {
	switch {
	case value < 0:
		return 0, fmt.Errorf("%s is %d: a lifetime is zero or a positive number", key, value)
	case value == 0:
		return fallback, nil
	case value > MaxKeep:
		return 0, fmt.Errorf("%s is %d: the most a project keeps is %d", key, value, MaxKeep)
	}
	return value, nil
}

// NormalizeMaxPromptKB checks the size limit. It is a size a human measured for
// their reviewer, so a negative number is a typo and not a rule; zero is the
// absence of one.
func NormalizeMaxPromptKB(value int) (int, error) {
	if value < 0 {
		return 0, fmt.Errorf("the size limit is %d KB: a limit is zero (none) or a positive number of kilobytes", value)
	}
	return value, nil
}

// MaxLensTimeout is the ceiling one lens answer may ask for. A reviewer that
// needs more than an hour is not slow, it is stuck, and naming a bigger number
// would only rent the stall.
const MaxLensTimeout = 3600

// NormalizeLensTimeout checks how long one lens answer may take. Zero is the
// absence of a choice and stays zero, so a file written before the key existed
// spends the shipped default exactly as it did yesterday; a negative number or
// one past the ceiling is a typo.
func NormalizeLensTimeout(value int) (int, error) {
	switch {
	case value < 0:
		return 0, fmt.Errorf("lens_timeout_s is %d: a budget is zero (the default) or a positive number of seconds", value)
	case value > MaxLensTimeout:
		return 0, fmt.Errorf("lens_timeout_s is %d: the most one lens answer may take is %d seconds", value, MaxLensTimeout)
	}
	return value, nil
}

// DefaultProofTimeout is how long the proof command may run when no layer
// and no --timeout flag named a budget: thirty minutes. The old shipped 900
// was measured against a suite that has since outgrown it — every close on a
// loaded machine needed --timeout 1800 by hand, and a gate that kills a real
// suite lies about a slow host. One hour is the ceiling a layer may ask for
// (MaxProofTimeout): past it a proof is not slow, it is stuck (0498).
const DefaultProofTimeout = 1800

// MaxProofTimeout is the ceiling one proof may ask for, the same hour the
// lens and check ceilings share.
const MaxProofTimeout = 3600

// NormalizeProofTimeout checks how long the proof command may take. Zero is
// the absence of a choice and stays zero here — a file written before the
// key existed spends the shipped default exactly as it did yesterday, and
// ResolveLayers is where that default is applied — a negative number or one
// past the ceiling is a typo.
func NormalizeProofTimeout(value int) (int, error) {
	switch {
	case value < 0:
		return 0, fmt.Errorf("proof_timeout_s is %d: a budget is zero (the default) or a positive number of seconds", value)
	case value > MaxProofTimeout:
		return 0, fmt.Errorf("proof_timeout_s is %d: the most a proof may run is %d seconds", value, MaxProofTimeout)
	}
	return value, nil
}

// AllLenses is the lens vocabulary in its fixed order, for a writer that has to
// render the table without inventing an order of its own.
func AllLenses() []string {
	out := make([]string, len(order))
	copy(out, order)
	return out
}

// subagentOrder is the subagent vocabulary in its fixed order: the short names
// the hub edits and the file writes. The persona key -odachi-worker and its
// kin- is that name with the tool's own prefix, and the renderer owns joining
// the two spellings, so this table never spells a file name (0490).
var subagentOrder = []string{"worker", "verify", "reviewer"}

// AllSubagents is the subagent vocabulary in its fixed order, for a writer that
// has to render the table without inventing an order of its own.
func AllSubagents() []string {
	out := make([]string, len(subagentOrder))
	copy(out, subagentOrder)
	return out
}

// IsSubagent answers whether a name is one of the generated subagents, folded
// the way a human writes it in the file.
func IsSubagent(name string) bool {
	for _, known := range subagentOrder {
		if strings.EqualFold(strings.TrimSpace(name), known) {
			return true
		}
	}
	return false
}

// NormalizeSubagentModels checks a subagent table and lowercases its keys, the
// lens table's rule carried to the subagents: an unknown name is refused
// naming the three, an empty model is refused saying to write one or remove
// the line, and a value that is not an identifier is refused because it ends
// up in a file a client parses (0490).
func NormalizeSubagentModels(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	out := make(map[string]string, len(raw))
	for name, model := range raw {
		key := strings.ToLower(strings.TrimSpace(name))
		if !IsSubagent(key) {
			return nil, fmt.Errorf("%q is not a subagent: the subagents are %s", name, strings.Join(AllSubagents(), ", "))
		}
		if _, twice := out[key]; twice {
			return nil, fmt.Errorf("the subagent %q appears twice: write it once", key)
		}
		model = strings.TrimSpace(model)
		if model == "" {
			return nil, fmt.Errorf("the subagent %q names no model: write one or remove the line", name)
		}
		checked, err := NormalizeModel(model)
		if err != nil {
			return nil, fmt.Errorf("the subagent %q: %w", name, err)
		}
		out[key] = checked
	}
	return out, nil
}

// ModelIdentity is the model behind a model value: the provider and the name, with
// any #variant cut off. A variant is an effort or a setting of the same model, so
// two values that differ only there are the same judge -and calling them different
// is how a review gets accepted as a second opinion it never was.
func ModelIdentity(model string) string {
	trimmed := strings.ToLower(strings.TrimSpace(model))
	if cut, _, found := strings.Cut(trimmed, "#"); found {
		return strings.TrimSpace(cut)
	}
	return trimmed
}

// NormalizeModel checks a model identity. The value replaces {model} inside a
// reviewer command, so it is an identifier and not shell code: a space, a quote or
// a semicolon would change the command, and a repository's review.toml must not be
// able to run anything. The accepted alphabet is what model ids use:
// provider/name#variant, with dots, colons, plus and dashes.
func NormalizeModel(value string) (string, error) {
	model := strings.TrimSpace(value)
	for _, r := range model {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("._/#@:+-", r):
		default:
			return "", fmt.Errorf("model %q contains %q: a model is an identifier (provider/name#variant), and it replaces {model} inside a command", value, r)
		}
	}
	return model, nil
}

// NormalizeLensModels checks a lens table and lowercases its keys. An unknown
// lens is refused naming the four: a model assigned to a lens that does not exist
// would be a plan nobody follows. An empty model is a human who meant to remove
// the line, and a table with no entries is no table.
func NormalizeLensModels(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	out := make(map[string]string, len(raw))
	for lens, model := range raw {
		name := strings.ToLower(strings.TrimSpace(lens))
		if !IsLens(name) {
			return nil, fmt.Errorf("%q is not a lens: the lenses are %s", lens, strings.Join(AllLenses(), ", "))
		}
		if _, twice := out[name]; twice {
			// A map is iterated in no fixed order, so two spellings of one lens
			// would make the winner random: refuse instead of choosing.
			return nil, fmt.Errorf("the lens %q appears twice: write it once", name)
		}
		model = strings.TrimSpace(model)
		if model == "" {
			return nil, fmt.Errorf("the lens %q names no model: write one or remove the line", lens)
		}
		checked, err := NormalizeModel(model)
		if err != nil {
			return nil, fmt.Errorf("the lens %q: %w", lens, err)
		}
		out[name] = checked
	}
	return out, nil
}

// NormalizeModelSources checks the per-lens provenance table and lowercases its
// keys. A lens that does not exist and a layer that cannot decide a model are
// refused, because a source nobody can map would make --show print a lie.
func NormalizeModelSources(raw map[string]Source) (map[string]Source, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make(map[string]Source, len(raw))
	for lens, source := range raw {
		name := strings.ToLower(strings.TrimSpace(lens))
		if !IsLens(name) {
			return nil, fmt.Errorf("the model source names %q, which is not a lens: the lenses are %s", lens, strings.Join(AllLenses(), ", "))
		}
		if !source.Valid() {
			return nil, fmt.Errorf("the model source for %s is %q, which is not a layer that decides a model", lens, source)
		}
		out[name] = source
	}
	return out, nil
}

// SessionModelLabel is what a forecast line says when no model is declared:
// no flag, no line in this file, and a session that cannot name its own. The
// words are the honest answer -the model the session runs with, unnamed- and
// inventing an identifier would put a name in the plan that nobody pays for.
const SessionModelLabel = "session model"

// ResolveLensModel is the one order a lens model is chosen in, for a run and
// for its --show forecast alike: the --model flag for this one invocation,
// then the lens's own line in this file, then the reviewer that fills every
// unnamed lens, then the session's model. An empty answer means nobody
// declared one; the caller decides how to say that.
func ResolveLensModel(flagModel string, lensModels map[string]string, reviewer, lens, sessionModel string) string {
	if model := strings.TrimSpace(flagModel); model != "" {
		return model
	}
	name := strings.ToLower(strings.TrimSpace(lens))
	for key, model := range lensModels {
		if strings.ToLower(strings.TrimSpace(key)) == name {
			if model = strings.TrimSpace(model); model != "" {
				return model
			}
		}
	}
	if model := strings.TrimSpace(reviewer); model != "" {
		return model
	}
	return strings.TrimSpace(sessionModel)
}

// ModeSource names where the effective mode came from, in the words a human
// reads at status and at the gate: the file that declares it, or its absence,
// which is the adopted project's off. One phrasing for both places, so the
// gate and status cannot tell the story two ways. The mode is the validated
// value Decode returns -on, or off for a missing file-; anything that is not
// on is the off the file declares.
func ModeSource(mode string, exists bool) string {
	if !exists {
		return "without " + ModePath + ": the default is off"
	}
	if strings.EqualFold(strings.TrimSpace(mode), ModeOn) {
		return ModePath + " declares on"
	}
	return ModePath + " declares off"
}

// DescribeMode is the effective mode with its source in one phrase -what
// status prints and what the gate names when it decides.
func DescribeMode(mode string, exists bool) string {
	return mode + " (" + ModeSource(mode, exists) + ")"
}

// CloneOverrideName is the file inside the clone's store that can only turn
// the review off for this clone: its presence with mode = "off" outranks the
// machine and the project, and its absence -or mode = "inherit"- decides
// nothing. The writer is a later step; the reader and the name are this one
// (0495).
const CloneOverrideName = "review-mode.toml"

// CloneModeInherit is the clone override's other answer: decide nothing here,
// let the layers below speak.
const CloneModeInherit = "inherit"

// NormalizeCloneMode folds the clone override's word the way a human writes
// it -case and surrounding space aside- without judging it: the switch
// vocabulary belongs to NormalizeMode, and inherit is not a switch value.
func NormalizeCloneMode(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// Source names the layer one resolved value came from, in the words a later
// step prints beside it. One layer per value, because resolution is per key:
// the machine may supply the switch while the project still supplies a lens.
type Source string

// The config layers, highest first: the clone's off, the machine's global file,
// the project's file, and the defaults odachi ships when nobody decided. The
// model-provenance values sit beside them: flag is the highest layer for one
// run, session is the host's answer when no file declared a lens model, and
// answer is a model the reviewer's own answer declared.
const (
	SourceClone   Source = "clone"
	SourceGlobal  Source = "global"
	SourceProject Source = "project"
	SourceDefault Source = "default"
	SourceFlag    Source = "flag"
	SourceSession Source = "session"
	SourceAnswer  Source = "answer"
)

// Valid reports whether the source names a layer that can decide a model.
func (s Source) Valid() bool {
	switch s {
	case SourceClone, SourceGlobal, SourceProject, SourceDefault, SourceFlag, SourceSession, SourceAnswer:
		return true
	}
	return false
}

// ModelSourceLabel is the human phrase for the layer a lens model came from.
func ModelSourceLabel(s Source) string {
	switch s {
	case SourceFlag:
		return "the flag"
	case SourceGlobal:
		return "the global file"
	case SourceProject:
		return "odd/review.toml"
	case SourceClone:
		return "this clone"
	case SourceSession:
		return "the session model"
	case SourceAnswer:
		return "the reviewer's answer"
	default:
		return "the default"
	}
}

// PartialConfig is one layer as it was declared: only the keys the file
// actually wrote, so an absent key can fall through to the next layer instead
// of arriving as a zero that looks like a decision. The scalars carry their
// presence beside their value because zero is a real answer for two of them
// (no prompt limit, keep no prompts) and the shipped default for the third.
type PartialConfig struct {
	Mode      string
	ModeSet   bool
	Lenses    map[string]string
	Verify    string
	VerifySet bool
	// Reviewer is the one model that fills the lenses without a line, and
	// ReviewerSet says whether this layer wrote the key at all: an absent key
	// falls through to the next layer instead of arriving as an empty
	// decision.
	Reviewer    string
	ReviewerSet bool
	// MaxPromptKB, LensTimeout, ProofTimeout and CheckTimeout are the raw
	// numbers the layer wrote: zero with the Set flag is an explicit answer,
	// zero without it is silence.
	MaxPromptKB     int
	MaxPromptKBSet  bool
	LensTimeout     int
	LensTimeoutSet  bool
	ProofTimeout    int
	ProofTimeoutSet bool
	CheckTimeout    int
	CheckTimeoutSet bool
	Subagents       map[string]string
	// Checks and the retention stay the project's in this step: the layer
	// that carries them is the project file, and Resolve passes them
	// through untouched.
	Checks       []Check
	KeepVerdicts int
	// KeepVerdictsSet and KeepPromptsSet say whether the layer wrote a
	// retention number at all: a global writer preserving an untouched
	// layer must not invent the defaults into a file that never declared
	// them, while Resolve keeps reading the project's numbers either way.
	KeepVerdictsSet bool
	KeepPrompts     int
	KeepPromptsSet  bool
}

// Sources is where each resolved group came from: the mode's own layer, one
// per lens and per subagent that resolved, and one per number. A group with
// no entry resolved to the session model or to nothing, and needs no source.
type Sources struct {
	Mode         Source
	Lenses       map[string]Source
	Verify       Source
	Reviewer     Source
	Subagents    map[string]Source
	MaxPromptKB  Source
	LensTimeout  Source
	ProofTimeout Source
	CheckTimeout Source
}

// ResolvedConfig is the effective configuration and the layer each group of
// it came from: the value a run obeys, and the provenance a later step
// prints. Nothing here prints.
type ResolvedConfig struct {
	Config  ProjectConfig
	Sources Sources
}

// ResolveLayers applies the one order resolution obeys, per key: the clone's
// off, then the machine's global file, then the project's file, then the
// shipped defaults. A key one layer never wrote falls through to the next
// without disturbing the keys it did write. The mode's chain is the same
// order with the shipped answer on at the end: no layer deciding means the
// review is on, which is what a born project has always been seeded with.
func ResolveLayers(cloneOff bool, global, project PartialConfig) ResolvedConfig {
	config := ProjectConfig{
		Checks:       project.Checks,
		KeepVerdicts: project.KeepVerdicts,
		KeepPrompts:  project.KeepPrompts,
	}
	if config.KeepVerdicts == 0 {
		config.KeepVerdicts = DefaultKeepVerdicts
	}
	sources := Sources{
		Lenses:    map[string]Source{},
		Subagents: map[string]Source{},
	}

	switch {
	case cloneOff:
		config.Mode, sources.Mode = ModeOff, SourceClone
	case global.ModeSet:
		config.Mode, sources.Mode = global.Mode, SourceGlobal
	case project.ModeSet:
		config.Mode, sources.Mode = project.Mode, SourceProject
	default:
		config.Mode, sources.Mode = ModeOn, SourceDefault
	}

	// The lens and subagent tables resolve one name at a time: the global
	// table wins the names it writes, the project's keep the rest.
	config.Lenses = mergeModels(project.Lenses, global.Lenses, sources.Lenses)
	config.Subagents = mergeModels(project.Subagents, global.Subagents, sources.Subagents)

	switch {
	case global.VerifySet:
		config.Verify, sources.Verify = global.Verify, SourceGlobal
	case project.VerifySet:
		config.Verify, sources.Verify = project.Verify, SourceProject
	default:
		sources.Verify = SourceDefault
	}

	// The reviewer obeys the verifier's order: the machine's file wins the key
	// it wrote, the project's keeps the rest, and silence is no decision.
	switch {
	case global.ReviewerSet:
		config.Reviewer, sources.Reviewer = global.Reviewer, SourceGlobal
	case project.ReviewerSet:
		config.Reviewer, sources.Reviewer = project.Reviewer, SourceProject
	default:
		sources.Reviewer = SourceDefault
	}

	config.MaxPromptKB, sources.MaxPromptKB = pickNumber(global.MaxPromptKB, global.MaxPromptKBSet, project.MaxPromptKB, project.MaxPromptKBSet)
	config.LensTimeout, sources.LensTimeout = pickNumber(global.LensTimeout, global.LensTimeoutSet, project.LensTimeout, project.LensTimeoutSet)

	// The proof budget resolves like the check ceiling below it, not like
	// the lens budget: zero —silence, or an explicit layer zero declaring
	// the shipped default over the layer below (0495 presence)— answers
	// DefaultProofTimeout here, so a resolved config never carries zero
	// and the handler hands the runner the number itself (0498). The lens
	// budget keeps its own rule: zero stays zero at resolution and the
	// review app applies its shipped budget downstream.
	proofTimeout, proofSource := pickNumber(global.ProofTimeout, global.ProofTimeoutSet, project.ProofTimeout, project.ProofTimeoutSet)
	if normalized, err := NormalizeProofTimeout(proofTimeout); err == nil && normalized == 0 {
		proofTimeout = DefaultProofTimeout
	}
	config.ProofTimeout, sources.ProofTimeout = proofTimeout, proofSource

	checkTimeout, checkSource := pickNumber(global.CheckTimeout, global.CheckTimeoutSet, project.CheckTimeout, project.CheckTimeoutSet)
	if normalized, err := NormalizeCheckTimeout(checkTimeout); err == nil {
		checkTimeout = normalized
	}
	config.CheckTimeout, sources.CheckTimeout = checkTimeout, checkSource

	return ResolvedConfig{Config: config, Sources: sources}
}

// Resolve is ResolveLayers under the name the callers read first.
func Resolve(cloneOff bool, global, project PartialConfig) ResolvedConfig {
	return ResolveLayers(cloneOff, global, project)
}

// mergeModels overlays the global table on the project's, recording each
// name's layer. A name neither layer wrote has no entry and no source: the
// session model answers for it, as it always did.
func mergeModels(project, global map[string]string, sources map[string]Source) map[string]string {
	if len(project) == 0 && len(global) == 0 {
		return nil
	}
	out := make(map[string]string, len(project)+len(global))
	for name, model := range project {
		out[name] = model
		sources[name] = SourceProject
	}
	for name, model := range global {
		out[name] = model
		sources[name] = SourceGlobal
	}
	return out
}

// pickNumber is the scalar form of the order: global's written number wins,
// then the project's, then silence -zero with the default as its source.
func pickNumber(global int, globalSet bool, project int, projectSet bool) (int, Source) {
	switch {
	case globalSet:
		return global, SourceGlobal
	case projectSet:
		return project, SourceProject
	default:
		return 0, SourceDefault
	}
}

// NormalizeMode accepts the two values the switch knows. Matching is case
// insensitive and ignores surrounding space because a human writes this file;
// anything else is refused, naming the two values, instead of being guessed.
func NormalizeMode(value string) (string, error) {
	switch normalized := strings.ToLower(strings.TrimSpace(value)); normalized {
	case ModeOn:
		return ModeOn, nil
	case ModeOff:
		return ModeOff, nil
	default:
		return "", fmt.Errorf("invalid review mode %q: use on or off", strings.TrimSpace(value))
	}
}
