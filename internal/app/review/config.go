package review

import (
	"fmt"
	"path/filepath"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// CheckEdit is one declared tool the wizard changed. Identity is the name read
// from the file: it locates the entry even when the human renames it, because the
// name is both the row and the key. Name, Command and Remedy are the new values.
// There is deliberately no Severity field: severity fixes the verdict, it is not
// editable from the wizard, and SetConfig copies it from the file it read (0346).
type CheckEdit struct {
	Identity string
	Name     string
	Command  string
	Remedy   string
}

// ConfigOptions is one write of the review file from the wizard: the switch, the
// model of each lens, the model the verifier runs with, the five scalars the
// limits section edits and the declared checks the checks section edits. A field
// left at its zero value keeps what the file has.
type ConfigOptions struct {
	Dir    string
	Mode   string            // empty: keep the switch
	Models map[string]string // nil: keep the lens table; non-nil: replace it
	// Verify is the model `odachi verify` substitutes for {model}. Nil keeps the
	// key; a value replaces it, and an empty value removes the line, because a
	// project that names no verifier pays for the session's model (0337).
	Verify *string
	// Subagents is the model each generated subagent runs with, by short name.
	// Nil keeps the table; non-nil replaces it, and an empty map clears it, so
	// every subagent inherits the session model again (0490).
	Subagents map[string]string
	// The five scalars are pointers because several of them have a meaningful
	// zero: no prompt limit, keep no prompts, the shipped check timeout and no
	// lens budget. Nil means the caller never named the field, so the file's
	// value survives (0342).
	MaxPromptKB  *int
	KeepVerdicts *int
	KeepPrompts  *int
	CheckTimeout *int
	LensTimeout  *int
	// Checks are the entries the wizard edited, keyed by Identity. Empty keeps the
	// whole [[check]] array byte for byte (0342, 0346).
	Checks []CheckEdit
}

// SetConfig writes the switch, the lens table, any of the five scalars and any
// declared check the caller names, preserving the fields the wizard does not
// touch: the schema, the mode, the lenses and the verifier. A check edit may
// change its name, command or remedy, never its severity -that fixes the verdict
// and stays the file's decision (0342, 0346)-. The file is read once, changed in
// memory and rendered by the same codec the mode command uses, so the two verbs
// cannot disagree about the format.
func SetConfig(opts ConfigOptions, files ModeFiles, codec ModeCodec) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	layers, hasCodec := codec.(partialCodec)
	paths, hasFiles := files.(layerFiles)
	if hasCodec && hasFiles {
		return layeredSetConfig(opts, files, layers, paths)
	}
	return legacySetConfig(opts, files, codec)
}

// layeredSetConfig is the hub's write under resolution: the keys that
// globalized -the switch, the lens and verifier models, the subagent table
// and the timeouts and budget- are read-modify-written into the machine's
// file preserving every other declared key, while the retention and the
// declared checks stay in the project's file. Everything is validated and
// rendered before the first write, so a refusal -a corrupt global above
// all- moves no file at all.
func layeredSetConfig(opts ConfigOptions, files ModeFiles, layers partialCodec, paths layerFiles) Result {
	projectPath := filepath.Join(opts.Dir, filepath.FromSlash(domain.ModePath))
	project, err := readPartialLayer(opts.Dir, files, layers)
	if err != nil {
		return modeBlocked(err)
	}
	globalPath, err := paths.GlobalReviewPath()
	if err != nil {
		return modeBlocked(err)
	}
	global, globalExists, err := readGlobalForWrite(files, layers, globalPath)
	if err != nil {
		return modeBlocked(err)
	}

	touchesGlobal := opts.Mode != "" || opts.Models != nil || opts.Verify != nil || opts.Subagents != nil ||
		opts.MaxPromptKB != nil || opts.LensTimeout != nil || opts.CheckTimeout != nil

	if opts.Mode != "" {
		mode, err := domain.NormalizeMode(opts.Mode)
		if err != nil {
			return modeBlocked(err)
		}
		global.Mode, global.ModeSet = mode, true
	}
	if opts.Models != nil {
		models, err := domain.NormalizeLensModels(opts.Models)
		if err != nil {
			return modeBlocked(err)
		}
		global.Lenses = models
	}
	if opts.Verify != nil {
		value := strings.TrimSpace(*opts.Verify)
		if value == "" {
			global.Verify, global.VerifySet = "", false
		} else {
			checked, err := domain.NormalizeModel(value)
			if err != nil {
				return modeBlocked(err)
			}
			global.Verify, global.VerifySet = checked, true
		}
	}
	if opts.Subagents != nil {
		subagents, err := domain.NormalizeSubagentModels(opts.Subagents)
		if err != nil {
			return modeBlocked(err)
		}
		global.Subagents = subagents
	}
	// A pointer names a chosen limits value, zero included: 0 written to
	// the global file is the shipped no-limit / shipped-budget decision
	// resolution honors over the project, exactly as check_timeout_s
	// below and as a hand-written global zero. Unsetting the flag here
	// would resurrect the project's number under the human's choice; a
	// visit that never chose (nil pointer) leaves the key absent, which
	// is how the limits rows are told from every other hub visit.
	if opts.MaxPromptKB != nil {
		limit, err := domain.NormalizeMaxPromptKB(*opts.MaxPromptKB)
		if err != nil {
			return modeBlocked(err)
		}
		global.MaxPromptKB, global.MaxPromptKBSet = limit, true
	}
	if opts.LensTimeout != nil {
		timeout, err := domain.NormalizeLensTimeout(*opts.LensTimeout)
		if err != nil {
			return modeBlocked(err)
		}
		global.LensTimeout, global.LensTimeoutSet = timeout, true
	}
	if opts.CheckTimeout != nil {
		timeout, err := domain.NormalizeCheckTimeout(*opts.CheckTimeout)
		if err != nil {
			return modeBlocked(err)
		}
		global.CheckTimeout, global.CheckTimeoutSet = timeout, true
	}

	// The project's share follows the same validate-first rule the legacy
	// writer obeyed: every edited check is resolved against the list as
	// read and normalized before any byte moves.
	if opts.KeepVerdicts != nil {
		verdicts, err := domain.NormalizeKeepVerdicts(*opts.KeepVerdicts)
		if err != nil {
			return modeBlocked(err)
		}
		project.KeepVerdicts, project.KeepVerdictsSet = verdicts, true
	}
	if opts.KeepPrompts != nil {
		prompts, err := domain.NormalizeKeepPrompts(*opts.KeepPrompts)
		if err != nil {
			return modeBlocked(err)
		}
		project.KeepPrompts, project.KeepPromptsSet = prompts, true
	}
	if len(opts.Checks) > 0 {
		edited, err := applyCheckEdits(project.Checks, opts.Checks)
		if err != nil {
			return modeBlocked(err)
		}
		project.Checks = edited
	}

	var globalData, projectData []byte
	if touchesGlobal {
		data, err := layers.RenderGlobal(global)
		if err != nil {
			return modeBlocked(fmt.Errorf("%s: %w", globalPath, err))
		}
		globalData = data
	}
	projectExists := false
	if touchedProject(opts) {
		exists, err := files.Exists(projectPath)
		if err != nil {
			return modeBlocked(fmt.Errorf("could not check %s: %w", domain.ModePath, err))
		}
		projectExists = exists
		data, err := layers.RenderPartial(project, false)
		if err != nil {
			return modeBlocked(err)
		}
		projectData = data
	}

	var written []string
	if touchesGlobal {
		if globalExists {
			if _, err := files.Backup(globalPath); err != nil {
				return modeBlocked(fmt.Errorf("could not back up %s before changing it: %w", globalPath, err))
			}
		}
		if err := files.Write(globalPath, globalData); err != nil {
			return modeBlocked(fmt.Errorf("could not write %s: %w", globalPath, err))
		}
		written = append(written, globalPath)
	}
	if projectData != nil {
		if projectExists {
			if _, err := files.Backup(projectPath); err != nil {
				// Name the file whose backup failed -the project's- and
				// state the split accurately: the global half already
				// landed in this visit, this one did not. Claiming the
				// global keeps the values when nothing global was
				// written would be its own falsehood, so the clause
				// rides only on a landed global write.
				if len(written) > 0 {
					return modeBlocked(fmt.Errorf("could not back up %s before changing it: %w; the global review file %s already keeps the new values, this one does not", domain.ModePath, err, globalPath))
				}
				return modeBlocked(fmt.Errorf("could not back up %s before changing it: %w", domain.ModePath, err))
			}
		}
		if err := files.Write(projectPath, projectData); err != nil {
			return modeBlocked(fmt.Errorf("could not write %s: %w", domain.ModePath, err))
		}
		written = append(written, domain.ModePath)
	}

	resolved := domain.ResolveLayers(false, global, project)
	return Result{Code: CodeOK, Message: fmt.Sprintf("review: %s", resolved.Config.Mode), Lines: []string{fmt.Sprintf("review: %s", resolved.Config.Mode)}, Files: written}
}

func touchedProject(opts ConfigOptions) bool {
	return opts.KeepVerdicts != nil || opts.KeepPrompts != nil || len(opts.Checks) > 0
}

// applyCheckEdits is the checks section's rule, shared by both writers:
// resolve every identity against the list as read, keep the severity the
// file declared, and normalize the edited row before it lands.
func applyCheckEdits(original []domain.Check, edits []CheckEdit) ([]domain.Check, error) {
	edited := make([]domain.Check, len(original))
	copy(edited, original)
	for _, edit := range edits {
		found := -1
		for i := range original {
			if original[i].Name == edit.Identity {
				found = i
				break
			}
		}
		if found < 0 {
			return nil, fmt.Errorf("the check %q the wizard edited is not declared in %s", edit.Identity, domain.ModePath)
		}
		next := domain.Check{
			Name:     edit.Name,
			Command:  edit.Command,
			Severity: original[found].Severity,
			Remedy:   edit.Remedy,
		}
		normalized, err := domain.NormalizeChecks([]domain.Check{next})
		if err != nil {
			return nil, err
		}
		edited[found] = normalized[0]
	}
	return edited, nil
}

// legacySetConfig is the pre-layer writer whole: every key in the project's
// file through the canonical Render. Only a caller whose ports never
// promised the layers takes it.
func legacySetConfig(opts ConfigOptions, files ModeFiles, codec ModeCodec) Result {
	path := filepath.Join(opts.Dir, filepath.FromSlash(domain.ModePath))
	current, exists, err := readConfig(path, files, codec)
	if err != nil {
		return modeBlocked(err)
	}

	if opts.Mode != "" {
		mode, err := domain.NormalizeMode(opts.Mode)
		if err != nil {
			return modeBlocked(err)
		}
		current.Mode = mode
	}
	if opts.Models != nil {
		models, err := domain.NormalizeLensModels(opts.Models)
		if err != nil {
			return modeBlocked(err)
		}
		current.Lenses = models
	}
	// The verifier is one key of the same file: it follows the lens table's rule
	// -the value replaces {model} inside a command- and an empty value is the
	// project writing that it names no verifier, which Render omits (0337).
	if opts.Verify != nil {
		value := strings.TrimSpace(*opts.Verify)
		if value != "" {
			checked, err := domain.NormalizeModel(value)
			if err != nil {
				return modeBlocked(err)
			}
			value = checked
		}
		current.Verify = value
	}
	// The subagent table follows the lens table's rule: nil keeps what the file
	// has, a table replaces it, and an empty table is the project writing that
	// every subagent inherits the session model (0490).
	if opts.Subagents != nil {
		subagents, err := domain.NormalizeSubagentModels(opts.Subagents)
		if err != nil {
			return modeBlocked(err)
		}
		current.Subagents = subagents
	}
	// The five scalars follow the rule the verifier set: a caller that names one
	// has the domain check it before the codec writes it, and a caller that names
	// none keeps the file's value. Nothing here offers the checks array -that is
	// the project's gate severity, owned by the file (0342).
	if opts.MaxPromptKB != nil {
		limit, err := domain.NormalizeMaxPromptKB(*opts.MaxPromptKB)
		if err != nil {
			return modeBlocked(err)
		}
		current.MaxPromptKB = limit
	}
	if opts.KeepVerdicts != nil {
		verdicts, err := domain.NormalizeKeepVerdicts(*opts.KeepVerdicts)
		if err != nil {
			return modeBlocked(err)
		}
		current.KeepVerdicts = verdicts
	}
	if opts.KeepPrompts != nil {
		prompts, err := domain.NormalizeKeepPrompts(*opts.KeepPrompts)
		if err != nil {
			return modeBlocked(err)
		}
		current.KeepPrompts = prompts
	}
	if opts.CheckTimeout != nil {
		timeout, err := domain.NormalizeCheckTimeout(*opts.CheckTimeout)
		if err != nil {
			return modeBlocked(err)
		}
		current.CheckTimeout = timeout
	}
	// The lens budget follows max_prompt_kb's zero: NormalizeLensTimeout keeps
	// zero as zero and Render omits a zero, so naming it with 0 removes the
	// line and the shipped default applies again; a value past the domain
	// ceiling blocks before anything is written (0490).
	if opts.LensTimeout != nil {
		timeout, err := domain.NormalizeLensTimeout(*opts.LensTimeout)
		if err != nil {
			return modeBlocked(err)
		}
		current.LensTimeout = timeout
	}
	// The checks section may rename a tool, fix its command or reword its remedy,
	// but not change the severity that fixes the verdict. Each edit names the entry
	// it replaces by the identity read from the file, so a rename still finds its
	// row; the severity is copied from the file, never from the edit, which carries
	// no severity field at all. The domain owns the rule for each edited value, so
	// a blank name, command or remedy blocks before any byte reaches the disk
	// (0346).
	// Resolve every identity against the list as read, never against a list being
	// mutated: two edits in one visit may rename a row onto another row's name, and
	// an edit naming the original second row must still land on that row. Building
	// the result apart keeps a failed normalization from half-writing the array
	// (0346, reliability review).
	original := current.Checks
	edited := make([]domain.Check, len(original))
	copy(edited, original)
	for _, edit := range opts.Checks {
		found := -1
		for i := range original {
			if original[i].Name == edit.Identity {
				found = i
				break
			}
		}
		if found < 0 {
			return modeBlocked(fmt.Errorf("the check %q the wizard edited is not declared in %s", edit.Identity, domain.ModePath))
		}
		next := domain.Check{
			Name:     edit.Name,
			Command:  edit.Command,
			Severity: original[found].Severity, // the verdict's decision stays the file's
			Remedy:   edit.Remedy,
		}
		normalized, err := domain.NormalizeChecks([]domain.Check{next})
		if err != nil {
			return modeBlocked(err)
		}
		edited[found] = normalized[0]
	}
	current.Checks = edited

	data, err := codec.Render(current)
	if err != nil {
		return modeBlocked(err)
	}
	if exists {
		if _, err := files.Backup(path); err != nil {
			return modeBlocked(fmt.Errorf("could not back up %s before changing it: %w", domain.ModePath, err))
		}
	}
	if err := files.Write(path, data); err != nil {
		return modeBlocked(fmt.Errorf("could not write %s: %w", domain.ModePath, err))
	}
	return modeResult(fmt.Sprintf("review: %s", current.Mode), true, []string{domain.ModePath})
}
