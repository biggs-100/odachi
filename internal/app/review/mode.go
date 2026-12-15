package review

import (
	"fmt"
	"path/filepath"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// The actions `odachi review mode` understands. Status is the default,
// because asking the question without an action should answer it, not change it.
// Inherit is the clone scope's other answer: this clone decides nothing.
const (
	ModeStatus  = "status"
	ModeOn      = "on"
	ModeOff     = "off"
	ModeInherit = "inherit"
)

// ModeOptions is one `odachi review mode` invocation.
type ModeOptions struct {
	Dir    string
	Action string
	// Clone scopes the write to this clone's store override instead of the
	// machine's global file. The clone may only say off or inherit: turning
	// review on is refused here, naming the global file it lives in (0495).
	Clone bool
}

// ModeFiles is the disk port for the switch: read it, back it up before
// replacing it, and write it. It is narrower than Files on purpose; the mode
// command never touches the verdict store.
type ModeFiles interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
	Write(path string, data []byte) error
	Backup(path string) (string, error)
}

// ModeCodec is the format port: the app knows the actions, the adapter knows
// TOML. A malformed file must be an error, never a silent "off".
type ModeCodec interface {
	Decode(data []byte) (domain.ProjectConfig, error)
	Render(config domain.ProjectConfig) ([]byte, error)
}

// Mode answers or changes the review switch. With the layered ports the
// writer is the machine's global file (or, with Clone, this clone's store
// override) and status names the layer that resolved; a caller on the
// narrow ports keeps the old project-file behavior whole (0495).
func Mode(opts ModeOptions, files ModeFiles, codec ModeCodec) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	layers, hasCodec := codec.(partialCodec)
	paths, hasFiles := files.(layerFiles)
	if hasCodec && hasFiles {
		return layeredMode(opts, files, codec, layers, paths)
	}
	return legacyMode(opts, files, codec)
}

// layeredMode is the machine-scoped grammar: status reads the resolved
// chain, on/off write the global switch preserving every other declared
// key, and the clone scope writes only what a clone may say -off or
// inherit- into the store.
func layeredMode(opts ModeOptions, files ModeFiles, codec ModeCodec, layers partialCodec, paths layerFiles) Result {
	action := strings.ToLower(strings.TrimSpace(opts.Action))
	if action == "" {
		action = ModeStatus
	}

	switch action {
	case ModeStatus:
		resolved, err := ResolvedConfig(opts.Dir, files, codec)
		if err != nil {
			return modeBlocked(err)
		}
		return Result{Code: CodeOK, Message: statusMessage(resolved), Lines: []string{statusMessage(resolved)}}
	case ModeOn:
		if opts.Clone {
			return modeBlocked(fmt.Errorf("review mode on --clone: a clone cannot turn review on; turn it on in the global review file with odachi review mode on (no --clone)"))
		}
		return writeGlobalMode(opts.Dir, action, files, layers, paths)
	case ModeOff:
		if opts.Clone {
			return writeCloneMode(opts.Dir, domain.ModeOff, files, layers, paths)
		}
		return writeGlobalMode(opts.Dir, action, files, layers, paths)
	case ModeInherit:
		if !opts.Clone {
			return modeBlocked(fmt.Errorf("review mode inherit: inherit is this clone's answer; run odachi review mode inherit --clone to decide nothing here, or remove the mode line from the global review file"))
		}
		return writeCloneMode(opts.Dir, domain.CloneModeInherit, files, layers, paths)
	default:
		return modeBlocked(fmt.Errorf("unknown review mode: %q; use status, on or off (on and off take --clone for this clone only)", opts.Action))
	}
}

// statusMessage is the resolved mode with the layer that decided it, in the
// words a human reads at the command: one phrasing per layer, so status and
// a later --show cannot tell the story two ways.
func statusMessage(resolved domain.ResolvedConfig) string {
	return DescribeResolvedMode(resolved)
}

// DescribeResolvedMode is the effective mode with its deciding layer in one
// phrase -what status prints, what --show prepends, and what the gate's
// source line names when it decides (0495).
func DescribeResolvedMode(resolved domain.ResolvedConfig) string {
	return "review: " + resolved.Config.Mode + " (" + ModeSourcePhrase(resolved.Sources.Mode, resolved.Config.Mode) + ")"
}

// ModeSourcePhrase names the layer that decided the mode in the words every
// surface shares: the clone's off, the machine's global declaration, the
// project's file, or the shipped default when no layer decided.
func ModeSourcePhrase(source domain.Source, mode string) string {
	switch source {
	case domain.SourceClone:
		return "this clone declares off"
	case domain.SourceGlobal:
		return "the global review file declares " + mode
	case domain.SourceProject:
		return domain.ModePath + " declares " + mode
	default:
		return "no layer decided: the default is on"
	}
}

// writeGlobalMode flips only the switch in the machine's file: every other
// declared key survives the read-modify-write, a corrupt file refuses
// naming its path instead of being overwritten blind, and the project's
// file is never touched.
func writeGlobalMode(dir, action string, files ModeFiles, layers partialCodec, paths layerFiles) Result {
	path, err := paths.GlobalReviewPath()
	if err != nil {
		return modeBlocked(err)
	}
	global, exists, err := readGlobalForWrite(files, layers, path)
	if err != nil {
		return modeBlocked(err)
	}
	if exists && global.ModeSet && global.Mode == action {
		return Result{Code: CodeOK, Message: fmt.Sprintf("review: %s (unchanged)", action), Lines: []string{fmt.Sprintf("review: %s (unchanged)", action)}}
	}
	global.Mode, global.ModeSet = action, true
	data, err := layers.RenderGlobal(global)
	if err != nil {
		return modeBlocked(fmt.Errorf("%s: %w", path, err))
	}
	if exists {
		if _, err := files.Backup(path); err != nil {
			return modeBlocked(fmt.Errorf("could not back up %s before changing it: %w", path, err))
		}
	}
	if err := files.Write(path, data); err != nil {
		return modeBlocked(fmt.Errorf("could not write %s: %w", path, err))
	}
	return Result{Code: CodeOK, Message: fmt.Sprintf("review: %s", action), Lines: []string{fmt.Sprintf("review: %s", action)}, Files: []string{path}}
}

// writeCloneMode writes the one answer a clone may say into its store. The
// write goes through the same backup-then-atomic-write the other writers
// use; a folder with no store names the repository it needs instead of
// inventing a location.
func writeCloneMode(dir, value string, files ModeFiles, layers partialCodec, paths layerFiles) Result {
	path, err := paths.CloneReviewPath(dir)
	if err != nil {
		return modeBlocked(err)
	}
	if path == "" {
		return modeBlocked(fmt.Errorf("this folder has no clone store, so there is nowhere to write the clone override: run odachi review mode inside a git repository"))
	}
	data, err := layers.RenderCloneOverride(value)
	if err != nil {
		return modeBlocked(err)
	}
	exists, err := files.Exists(path)
	if err != nil {
		return modeBlocked(fmt.Errorf("could not check %s: %w", path, err))
	}
	if exists {
		if _, err := files.Backup(path); err != nil {
			return modeBlocked(fmt.Errorf("could not back up %s before changing it: %w", path, err))
		}
	}
	if err := files.Write(path, data); err != nil {
		return modeBlocked(fmt.Errorf("could not write %s: %w", path, err))
	}
	message := "review: off (this clone declares off)"
	if value == domain.CloneModeInherit {
		message = "review: inherit (this clone decides nothing)"
	}
	return Result{Code: CodeOK, Message: message, Lines: []string{message}, Files: []string{path}}
}

// legacyMode is the pre-layer switch whole: the project's file, a missing
// file off. Only a caller whose ports never promised the layers takes it.
func legacyMode(opts ModeOptions, files ModeFiles, codec ModeCodec) Result {
	path := filepath.Join(opts.Dir, filepath.FromSlash(domain.ModePath))
	current, exists, err := readConfig(path, files, codec)
	if err != nil {
		return modeBlocked(err)
	}

	action := strings.ToLower(strings.TrimSpace(opts.Action))
	if action == "" {
		action = ModeStatus
	}

	switch action {
	case ModeStatus:
		// Status names the effective mode and the source that decided it: a
		// born project's on and an adopted project's off-by-absence are two
		// different stories, and the word alone reported them as one. When
		// the file exists the message carries its declaration; when it does
		// not, modeResult appends the absence, as it always has.
		message := fmt.Sprintf("review: %s", current.Mode)
		if exists {
			message = fmt.Sprintf("review: %s", domain.DescribeMode(current.Mode, exists))
		}
		return modeResult(message, exists, nil)
	case ModeOn, ModeOff:
		if exists && current.Mode == action {
			return modeResult(fmt.Sprintf("review: %s (unchanged)", action), true, nil)
		}

		// The switch is one field of the file: flipping it keeps the human's lens
		// table, which is the other one.
		current.Mode = action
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
		return modeResult(fmt.Sprintf("review: %s", action), true, []string{domain.ModePath})
	default:
		return modeBlocked(fmt.Errorf("unknown review mode: %q; use status, on or off", opts.Action))
	}
}

// Enabled reports whether review is required for this clone, resolved per
// key: the clone's off, the machine's global switch, the project's, then the
// shipped on. A global file that cannot be read blocks naming it instead of
// quietly turning the gate off -or on- with invented values (0495).
func Enabled(dir string, files ModeFiles, codec ModeCodec) (bool, error) {
	resolved, err := ResolvedConfig(dir, files, codec)
	if err != nil {
		return false, err
	}
	return resolved.Config.Mode == domain.ModeOn, nil
}

// Config is the effective configuration: the switch and the model of each
// lens as resolved across the layers, with the project's declared checks and
// retention carried through. ResolvedConfig also names the layer each group
// came from, for the outputs that print it.
func Config(dir string, files ModeFiles, codec ModeCodec) (domain.ProjectConfig, error) {
	resolved, err := ResolvedConfig(dir, files, codec)
	if err != nil {
		return domain.ProjectConfig{}, err
	}
	return resolved.Config, nil
}

// readConfig reads and validates the file. The boolean says whether it exists,
// so status can name the default instead of pretending the human wrote it.
func readConfig(path string, files ModeFiles, codec ModeCodec) (domain.ProjectConfig, bool, error) {
	exists, err := files.Exists(path)
	if err != nil {
		return domain.ProjectConfig{}, false, fmt.Errorf("could not check %s: %w", domain.ModePath, err)
	}
	if !exists {
		return domain.ProjectConfig{Mode: domain.ModeOff}, false, nil
	}

	data, err := files.Read(path)
	if err != nil {
		return domain.ProjectConfig{}, true, fmt.Errorf("could not read %s: %w", domain.ModePath, err)
	}

	config, err := codec.Decode(data)
	if err != nil {
		return domain.ProjectConfig{}, true, fmt.Errorf("%s: %w; fix the file or write the mode again with odachi review mode on|off", domain.ModePath, err)
	}
	return config, true, nil
}

// modeResult is the one-line answer the command prints. A switch change also
// names the file it wrote; a status writes nothing. A missing file is named
// here, once, for every caller whose message does not already carry it.
func modeResult(message string, exists bool, files []string) Result {
	lines := []string{message}
	if !exists {
		lines[0] = message + " (without " + domain.ModePath + ": the default is off)"
	}
	return Result{Code: CodeOK, Message: lines[0], Lines: lines, Files: files}
}

// modeBlocked is a switch that cannot be read or written. It is an actionable
// error, not a gate result: the human has to fix the file or the permissions.
func modeBlocked(err error) Result {
	return Result{Code: CodeBlocked, Message: err.Error()}
}
