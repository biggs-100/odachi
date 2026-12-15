package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/profiletoml"
	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	appconfigure "github.com/biggs-100/odachi/internal/app/configure"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
	"github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/rules"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// globalProfileRel is the machine's default, outside every repository. A
// project's odd/profile.toml still wins: a default must never rewrite a choice
// somebody committed in another folder (0357).
const globalProfileRel = ".odachi/profile.toml"

// GlobalReviewPath is the machine's review file, ~/.odachi/review.toml: the
// switch and the models this machine judges with, declared once (0495). The
// folder is ODACHI_HOME when set -an absolute path only, refused by name
// when relative- and .odachi under the home folder otherwise, through the
// same HomeDir seam the global profile reads.
func GlobalReviewPath() (string, error) {
	override := os.Getenv("ODACHI_HOME")
	home := ""
	if strings.TrimSpace(override) == "" {
		if found, err := HomeDir(); err == nil {
			home = found
		}
	}
	dir, err := layout.MachineDir(override, home)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, layout.GlobalReview), nil
}

// GlobalReviewPath is the machine layer's path, for the review resolution:
// the one place the layered read learns where the machine's file lives.
func (Files) GlobalReviewPath() (string, error) { return GlobalReviewPath() }

// CloneReviewPath is this clone's override path inside its store, or empty
// when the folder has no store to hold one: no repository, no clone layer.
func (f Files) CloneReviewPath(dir string) (string, error) {
	root := f.store
	if root == "" {
		root = StoreRoot(dir)
	}
	if root == "" {
		return "", nil
	}
	return store.Path(root, review.CloneOverrideName), nil
}

// GlobalReviewPath names the same machine file the worktree read uses: the
// staged lane layers the index's project file under the same machine and
// clone answers a plain check obeys.
func (StagedModeFiles) GlobalReviewPath() (string, error) { return GlobalReviewPath() }

// CloneReviewPath is this clone's override in its real store: a commit
// message is judged in the clone that will carry it, so its off counts here
// too.
func (f StagedModeFiles) CloneReviewPath(string) (string, error) {
	root := StoreRoot(f.Root)
	if root == "" {
		return "", nil
	}
	return store.Path(root, review.CloneOverrideName), nil
}

// layerPath says whether path is one of the two layer files the staged lane
// still reads from the real disk: the index holds the project's file, never
// the machine's or the clone's.
func (f StagedModeFiles) layerPath(path string) bool {
	if global, err := GlobalReviewPath(); err == nil && filepath.Clean(global) == filepath.Clean(path) {
		return true
	}
	if clone, err := f.CloneReviewPath(f.Root); err == nil && clone != "" && filepath.Clean(clone) == filepath.Clean(path) {
		return true
	}
	return false
}

// DecodePartial, DecodeGlobal and DecodeCloneOverride are the layered reads
// the review resolution asks for: one layer as declared, the machine's file
// without declared checks, and the clone override's two answers.
func (ReviewModeCodec) DecodePartial(data []byte) (review.PartialConfig, error) {
	return reviewtoml.DecodePartial(data)
}

func (ReviewModeCodec) DecodeGlobal(data []byte) (review.PartialConfig, error) {
	return reviewtoml.DecodeGlobal(data)
}

func (ReviewModeCodec) DecodeCloneOverride(data []byte) (bool, error) {
	return reviewtoml.DecodeCloneOverride(data)
}

func (ReviewModeCodec) RenderPartial(partial review.PartialConfig, global bool) ([]byte, error) {
	return reviewtoml.RenderPartial(partial, global)
}

func (ReviewModeCodec) RenderGlobal(partial review.PartialConfig) ([]byte, error) {
	return reviewtoml.RenderGlobal(partial)
}

func (ReviewModeCodec) RenderCloneOverride(mode string) ([]byte, error) {
	return reviewtoml.RenderCloneOverride(mode)
}

func (StagedModeFiles) Write(path string, _ []byte) error {
	return fmt.Errorf("cannot write the staged review policy %s during a commit-message check", path)
}

func (StagedModeFiles) Backup(path string) (string, error) {
	return "", fmt.Errorf("cannot back up the staged review policy %s during a commit-message check", path)
}

func globalProfilePath() (string, error) {
	home, err := HomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return "", fmt.Errorf("could not find the home folder for %s: check the environment and run the command again", globalProfileRel)
	}
	return filepath.Join(home, filepath.FromSlash(globalProfileRel)), nil
}

// loadGlobalProfile answers the name the human chose for this machine, if any.
func LoadGlobalProfile() (string, bool, error) {
	path, err := globalProfilePath()
	if err != nil {
		return "", false, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("global profile: could not read %s: %w", path, err)
	}
	loaded, err := profiletoml.Decode(data)
	if err != nil {
		return "", false, fmt.Errorf("global profile: %w", err)
	}
	if _, ok := profile.Builtin()[loaded.Name]; !ok {
		return "", false, fmt.Errorf("global profile: %q is not a profile this binary ships", loaded.Name)
	}
	return loaded.Name, true, nil
}

// saveGlobalProfile writes the machine's default. It touches no repository.
func SaveGlobalProfile(name string) error {
	if _, ok := profile.Builtin()[name]; !ok {
		return fmt.Errorf("%q is not a profile this binary ships", name)
	}
	path, err := globalProfilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("global profile: could not create %s: %w", filepath.Dir(path), err)
	}
	body := "# odachi: the default profile for this machine; odd/profile.toml wins in a project\n" +
		"name = " + strconv.Quote(name) + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return fmt.Errorf("global profile: could not write %s: %w", path, err)
	}
	return nil
}

// voiceScopeFor is where the TUI starts: a project that already chose keeps its
// scope, and a machine with a default but no project file starts on machine.
func VoiceScopeFor(dir string) string {
	if loaded, code, _ := LoadProfile(dir, "odachi tui"); code == start.CodeOK && loaded != nil {
		return appconfigure.VoiceProject
	}
	if _, found, _ := LoadGlobalProfile(); found {
		return appconfigure.VoiceMachine
	}
	return appconfigure.VoiceProject
}

// profileNameForVoice maps the text in AGENTS.md back to a shipped profile by
// comparing the one canonical source, the voice, instead of keeping a second
// table of names.
func profileNameForVoice(text string) string {
	for name := range profile.Builtin() {
		voice, err := persona.Voice(name)
		if err == nil && strings.TrimSpace(voice) == strings.TrimSpace(text) {
			return name
		}
	}
	return ""
}

// ResolveProfile is the one owner of the answer "which profile is in force".
// Order: the project's file, then a voice already published in AGENTS.md, then
// the machine's default, then the old inference. The bool says whether the
// project itself chose; doctor uses it to decide whether to compare the block.
func ResolveProfile(dir, verb string, machine bool) (*profile.Profile, bool, error) {
	loaded, code, message := LoadProfile(dir, verb)
	if code != start.CodeOK {
		return nil, false, errors.New(message)
	}
	if loaded != nil {
		return loaded, true, nil
	}

	if content, err := os.ReadFile(filepath.Join(dir, "AGENTS.md")); err == nil {
		if voice, has := rules.VoiceIn(string(content)); has {
			if name := profileNameForVoice(voice); name != "" {
				resolved, err := profile.Resolve(profile.Builtin(), name)
				return &resolved, true, err
			}
		}
	}

	if name, found, err := LoadGlobalProfile(); err != nil {
		return nil, false, err
	} else if found {
		resolved, err := profile.Resolve(profile.Builtin(), name)
		return &resolved, false, err
	}

	exists, err := os.Stat(filepath.Join(dir, "brief.md"))
	hasBrief := err == nil && !exists.IsDir()
	if err != nil && !os.IsNotExist(err) {
		return nil, false, fmt.Errorf("could not check brief.md: %w", err)
	}
	name := profile.Infer(profile.Facts{HasBrief: hasBrief, Machine: machine})
	resolved, err := profile.Resolve(profile.Builtin(), name)
	return &resolved, false, err
}
