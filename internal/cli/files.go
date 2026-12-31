package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/agentstoml"
	"github.com/biggs-100/odachi/internal/adapters/engramcli"
	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/adapters/hostmodel"
	"github.com/biggs-100/odachi/internal/adapters/profiletoml"
	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/adapters/shellcmd"
	"github.com/biggs-100/odachi/internal/app/clean"
	"github.com/biggs-100/odachi/internal/app/projectstate"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/start"
	verifyapp "github.com/biggs-100/odachi/internal/app/verify"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
	"github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// Files is the Files adapter: the only place the verbs reach the disk. Writes
// are atomic and an existing file is backed up first.
//
// project and store are the two roots a backup needs: the artifact lives under
// project, the version under store. They are separate because the worktree
// travels with the repository and the store does not.
type Files struct {
	project string
	store   string
	// docs routes project documents to Engram's cached project store for a new
	// repository that carries no legacy tracked artifacts.
	docs *projectstate.Store
}

// StoreRoot resolves the root of the clone's state, or the empty string when the
// folder is not a git repository. The verbs that only read evidence treat an
// empty root as "nothing on file"; the ones that write it refuse before writing.
func StoreRoot(dir string) string {
	if root, err := store.Root(dir, Git{}); err == nil {
		return root
	}
	return ""
}

// Disk is the Files adapter for a verb that writes: the project root, and the
// clone's store when the folder is a git repository. A folder with no repository
// has no store, and a backup there stays beside the artifact - the one case
// where the old shape survives, because there is nowhere else to put it.
func Disk(dir string) Files {
	root := StoreRoot(dir)
	files := Files{project: dir, store: root}
	if root != "" && externalProjectState(dir) {
		files.docs = newProjectState(dir, root)
	}
	return files
}

// newProjectState is the seam tests use to supply an in-memory Engram backend;
// the binary builds the real CLI-backed store.
var newProjectState = func(dir, root string) *projectstate.Store {
	project := engramcli.ProjectName(gitx.OriginURL(dir), dir)
	backend := engramcli.Store{Project: project, Dir: dir}
	return projectstate.New(backend, store.Path(root, projectstate.CacheDirName))
}

// externalProjectState says whether this repository stores its project
// documents in Engram. A repository that still carries brief.md or odd/ stays on
// the legacy files until it is migrated; ODACHI_PROJECT_STORE=legacy or =engram
// overrides the detection for tests and explicit runs.
func externalProjectState(dir string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ODACHI_PROJECT_STORE"))) {
	case "legacy", "off", "repo":
		return false
	case "engram", "external":
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "brief.md")); err == nil {
		return false
	}
	// A legacy repository carries rules or memory under odd/; odd/tasks alone
	// belongs to the external layout and must not flip a started repository back
	// to the legacy files.
	legacyFiles := []string{
		"odd/fence.toml", "odd/profile.toml", "odd/review.toml", "odd/rules.toml",
		"odd/flaky.toml", "odd/memory", "odd/roles",
	}
	for _, rel := range legacyFiles {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err == nil {
			return false
		}
	}
	return true
}

// routed reports whether path is one of the project documents the external
// store owns, and returns its slash path relative to the project.
func (f Files) routed(path string) (string, bool) {
	if f.docs == nil {
		return "", false
	}
	rel, err := filepath.Rel(f.project, path)
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	if rel == "brief.md" || rel == "docs/next-session.md" || rel == "odd" || strings.HasPrefix(rel, "odd/") {
		// Task documents stay in the repository so a collaborator can read the
		// plan without odachi; every other project document lives in the store.
		if rel == "odd/tasks" || strings.HasPrefix(rel, "odd/tasks/") {
			return "", false
		}
		// The profile lives in the user's odachi home, never in the project
		// store; profileRedirect handles it before this check.
		if rel == "odd/profile.toml" {
			return "", false
		}
		return rel, true
	}
	return "", false
}

// ProjectStateExternal reports whether dir uses the Engram-backed project store
// instead of legacy repository artifacts; callers at the TUI boundary use it to
// label the global profile path.
func ProjectStateExternal(dir string) bool {
	return StoreRoot(dir) != "" && externalProjectState(dir)
}

// NewFiles builds the Files adapter from explicit roots. Disk resolves them
// from a folder; this is for the caller that already holds both.
func NewFiles(project, store string) Files {
	return Files{project: project, store: store}
}

// profileRedirect maps the project's odd/profile.toml to the user's machine
// profile when the project store is active, so the profile lives in ~/.odachi
// like gentle-ai's user state instead of in the repository or Engram.
// proofRedirect maps the project's proof/ folder to the clone's git store when
// the external project store is active, so proofs never live in the worktree.
func (f Files) proofRedirect(path string) (string, bool) {
	if f.docs == nil || strings.TrimSpace(f.project) == "" || strings.TrimSpace(f.store) == "" {
		return "", false
	}
	rel, err := filepath.Rel(f.project, path)
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	if rel == "proof" || strings.HasPrefix(rel, "proof/") {
		return rel, true
	}
	return "", false
}

func (f Files) proofTarget(rel string) string {
	if rel == "proof" {
		return store.Path(f.store, store.Proof)
	}
	return store.Path(f.store, store.Proof+"/"+strings.TrimPrefix(rel, "proof/"))
}

func (f Files) profileRedirect(path string) (string, bool) {
	if f.docs == nil || strings.TrimSpace(f.project) == "" {
		return "", false
	}
	rel, err := filepath.Rel(f.project, path)
	if err != nil || filepath.ToSlash(rel) != layout.Profile {
		return "", false
	}
	target, err := globalProfilePath()
	if err != nil || strings.TrimSpace(target) == "" {
		return "", false
	}
	return target, true
}

func (f Files) Exists(path string) (bool, error) {
	if rel, ok := f.proofRedirect(path); ok {
		_, err := os.Stat(f.proofTarget(rel))
		switch {
		case err == nil:
			return true, nil
		case os.IsNotExist(err):
			return false, nil
		default:
			return false, err
		}
	}
	if target, ok := f.profileRedirect(path); ok {
		_, err := os.Stat(target)
		switch {
		case err == nil:
			return true, nil
		case os.IsNotExist(err):
			return false, nil
		default:
			return false, err
		}
	}
	if rel, ok := f.routed(path); ok {
		return f.docs.Exists(rel)
	}
	_, err := os.Stat(path)
	switch {
	case err == nil:
		return true, nil
	case os.IsNotExist(err):
		return false, nil
	default:
		return false, err
	}
}

// SameFile asks the filesystem whether two paths name one file. Case folding,
// symlinks and hard links make a string comparison the wrong question: on Windows
// and macOS `--brief Brief.md` names the very brief.md it must not rewrite. Two
// paths that do not both exist are not the same file, which is not an error.
func (f Files) SameFile(a, b string) (bool, error) {
	if aProfile, ok := f.profileRedirect(a); ok {
		if bProfile, okB := f.profileRedirect(b); okB {
			return filepath.Clean(aProfile) == filepath.Clean(bProfile), nil
		}
	}
	if relA, okA := f.routed(a); okA {
		relB, okB := f.routed(b)
		return okB && relA == relB, nil
	}
	if _, okB := f.routed(b); okB {
		return false, nil
	}
	first, err := os.Stat(a)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	second, err := os.Stat(b)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return os.SameFile(first, second), nil
}

func (f Files) IsDir(path string) (bool, error) {
	if rel, ok := f.proofRedirect(path); ok {
		info, err := os.Stat(f.proofTarget(rel))
		if err != nil {
			if os.IsNotExist(err) {
				return false, nil
			}
			return false, err
		}
		return info.IsDir(), nil
	}
	if rel, ok := f.routed(path); ok {
		return f.docs.IsDir(rel)
	}
	info, err := os.Stat(path)
	switch {
	case err == nil:
		return info.IsDir(), nil
	case os.IsNotExist(err):
		return false, nil
	default:
		return false, err
	}
}

func (f Files) Read(path string) ([]byte, error) {
	if rel, ok := f.proofRedirect(path); ok {
		return os.ReadFile(f.proofTarget(rel))
	}
	if target, ok := f.profileRedirect(path); ok {
		return os.ReadFile(target)
	}
	if rel, ok := f.routed(path); ok {
		return f.docs.Read(rel)
	}
	return os.ReadFile(path)
}

// List returns the entries of dir; a missing directory has no entries, which is
// exactly right for the first task document.
func (f Files) List(dir string) ([]string, error) {
	if rel, ok := f.proofRedirect(dir); ok {
		target := f.proofTarget(rel)
		entries, err := os.ReadDir(target)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, nil
			}
			return nil, err
		}
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		return names, nil
	}
	if rel, ok := f.routed(dir); ok {
		return f.docs.List(rel)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			// Windows reports a file opened as a directory as "not found", so
			// "missing" and "it is a file" have to be told apart before saying
			// the directory is empty: an empty catalog and an unreadable one
			// are not the same thing.
			if info, statErr := os.Stat(dir); statErr == nil && !info.IsDir() {
				return nil, fmt.Errorf("%s is not a directory", dir)
			}
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

// Backup keeps a version before a rewrite. The version belongs to the clone, so
// it goes under the store's backups directory with the artifact's path
// preserved; a file outside the project keeps the backup beside it, because it
// has no project to belong to. With no store resolved — the binary always
// resolves one inside a repository, so this is a test or a folder with no git —
// the backup lands beside the file rather than in an invented location.
func (f Files) Backup(path string) (string, error) {
	if rel, ok := f.proofRedirect(path); ok {
		return fsx.Backup(f.proofTarget(rel))
	}
	if target, ok := f.profileRedirect(path); ok {
		return fsx.Backup(target)
	}
	if rel, ok := f.routed(path); ok {
		if _, err := f.docs.Read(rel); err != nil {
			return "", err
		}
		cached := filepath.Join(f.docs.Cache, filepath.FromSlash(rel))
		if f.store == "" {
			return fsx.Backup(cached)
		}
		return fsx.BackupIn(f.docs.Cache, f.store, cached)
	}
	if f.store == "" {
		return fsx.Backup(path)
	}
	return fsx.BackupIn(f.project, f.store, path)
}

func (f Files) Remove(path string) error {
	if rel, ok := f.proofRedirect(path); ok {
		return os.Remove(f.proofTarget(rel))
	}
	if rel, ok := f.routed(path); ok {
		return os.Remove(filepath.Join(f.docs.Cache, filepath.FromSlash(rel)))
	}
	return os.Remove(path)
}

// RemoveTree empties a folder odachi wrote: the subtree goes whole, including the
// files a report could not enumerate, which is what makes the switch work when a
// nested repository lives inside the class.
func (f Files) RemoveTree(path string) error {
	if rel, ok := f.proofRedirect(path); ok {
		return os.RemoveAll(f.proofTarget(rel))
	}
	return os.RemoveAll(path)
}

// Rename moves a backup into the store without rewriting it: the file keeps its
// bytes and its mtime, so `undo` still knows which version is the newest.
func (Files) Rename(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return fmt.Errorf("could not create the directory of %s: %w", to, err)
	}
	return os.Rename(from, to)
}

// ModTime is what `odachi undo` chooses by: the date the filesystem recorded
// for a backup, so the newest one is the last thing odachi wrote and not a
// counter odachi would have to keep in sync with the disk.
func (f Files) ModTime(path string) (time.Time, error) {
	if rel, ok := f.proofRedirect(path); ok {
		info, err := os.Stat(f.proofTarget(rel))
		if err != nil {
			return time.Time{}, err
		}
		return info.ModTime(), nil
	}
	if target, ok := f.profileRedirect(path); ok {
		info, err := os.Stat(target)
		if err != nil {
			return time.Time{}, err
		}
		return info.ModTime(), nil
	}
	if rel, ok := f.routed(path); ok {
		return f.docs.ModTime(rel)
	}
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

// Size is how many bytes a file holds. `odachi clean` adds them up, and a path
// it cannot stat is an error there: a size nobody could read is not zero.
func (f Files) Size(path string) (int64, error) {
	if rel, ok := f.proofRedirect(path); ok {
		info, err := os.Stat(f.proofTarget(rel))
		if err != nil {
			return 0, err
		}
		return info.Size(), nil
	}
	if target, ok := f.profileRedirect(path); ok {
		info, err := os.Stat(target)
		if err != nil {
			return 0, err
		}
		return info.Size(), nil
	}
	if rel, ok := f.routed(path); ok {
		return f.docs.Size(rel)
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// HomeDir is where the Home adapter reads the human's home from. It is a
// variable so a test can point it at a directory it owns: `pack` writes outside
// the project, and no test may touch the real home of whoever runs the suite.
var HomeDir = os.UserHomeDir

// Home is the Home adapter for `odachi pack`: the one place the command asks
// where the human lives. The destination inside it comes from the domain table.
type Home struct{}

func (Home) Home() (string, error) {
	home, err := HomeDir()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(home) == "" {
		return "", fmt.Errorf("the system reported no home")
	}
	return home, nil
}

// ensureHistory creates the version history odachi needs, because owning a project
// does not require knowing what git is. Refusing with "run git init" in front of
// somebody who has never heard of git is the opposite of this tool: creating the
// history is dirty work, and dirty work is the agent's job.
//
// It returns whether it created one, so the caller can say so in plain English and
// name git only in parentheses, next to what it is for.
func EnsureHistory(dir string) (bool, error) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return false, nil
	}
	git, err := exec.LookPath("git")
	if err != nil {
		return false, errors.New("could not find git, the program that keeps the project history: install it (git-scm.com) and run odachi init again")
	}
	cmd := exec.Command(git, "init", dir)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Run(); err != nil {
		return false, fmt.Errorf("could not create the project history: %s", OneLine(err.Error()))
	}
	return true, nil
}

// repositoryLives answers the one fact that decides the footprint: does this
// repository already have a commit? A folder whose history this run just created
// does not, and neither does one the human made with no commit yet - those are
// states. A repository git cannot read is not a state but a failure, and the
// answer built from it would install a footprint nobody chose, so it is refused
// with the path and git's own words.
func RepositoryLives(dir string, created bool) (bool, error) {
	if created {
		return false, nil
	}
	history := Git{}
	if _, err := history.Head(dir); err == nil {
		return true, nil
	}
	if _, err := history.CommonDir(dir); err != nil {
		return false, fmt.Errorf("could not read this repository's history: %s; check that .git is a working repository and run odachi init again", OneLine(err.Error()))
	}
	return false, nil
}

// hookExe is how the commit-msg hook will reach this binary: the name when it is
// on PATH, otherwise the absolute path of the running executable. A downloaded
// binary is the normal case for a beginner, and a hook that cannot find it
// blocks every commit without explaining why.
func HookExe() string {
	if _, err := exec.LookPath("odachi"); err == nil {
		return "odachi"
	}
	self, err := os.Executable()
	if err != nil {
		return "odachi"
	}
	return filepath.ToSlash(self)
}

// pathMissing reports whether a shell cannot resolve `odachi` by name. The rules
// block names that command, so an unreachable name leaves the agent unable to
// obey a single rule — which is what happened in a real run, where the agent
// spent seven shell calls looking for the binary.
func PathMissing() bool {
	_, err := exec.LookPath("odachi")
	return err != nil
}

// MakeExecutable is what the commit-msg hook needs: git only runs a hook that
// is executable, and WriteAtomic writes 0644 on purpose.
func (Files) MakeExecutable(path string) error {
	return os.Chmod(path, 0o755)
}

// ProfileState answers whether a shell startup file may be edited safely: a
// symlink is never followed, a non-regular file is never replaced, and a
// read-only file is never chmodded. "absent" is a file that can be created.
func (f Files) ProfileState(path string) (string, error) {
	if target, ok := f.profileRedirect(path); ok {
		if _, err := os.Stat(target); err != nil {
			if os.IsNotExist(err) {
				return "absent", nil
			}
			return "", err
		}
		return "file", nil
	}
	if rel, ok := f.routed(path); ok {
		exists, err := f.docs.Exists(rel)
		if err != nil {
			return "", err
		}
		if exists {
			return "file", nil
		}
		return "absent", nil
	}
	info, err := os.Lstat(path)
	switch {
	case os.IsNotExist(err):
		return "absent", nil
	case err != nil:
		return "", err
	case info.Mode()&os.ModeSymlink != 0:
		return "symlink", nil
	case !info.Mode().IsRegular():
		return "not a regular file", nil
	case info.Mode().Perm()&0o200 == 0:
		return "read-only", nil
	default:
		return "file", nil
	}
}

func (f Files) Write(path string, data []byte) error {
	if rel, ok := f.proofRedirect(path); ok {
		target := f.proofTarget(rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("could not create the directory of %s: %w", target, err)
		}
		return fsx.WriteAtomic(target, data, 0o644)
	}
	if target, ok := f.profileRedirect(path); ok {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("could not create the directory of %s: %w", target, err)
		}
		return fsx.WriteAtomic(target, data, 0o644)
	}
	if rel, ok := f.routed(path); ok {
		return f.docs.Write(rel, string(data))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("could not create the directory of %s: %w", path, err)
	}
	return fsx.WriteAtomic(path, data, 0o644)
}

// WriteProfile replaces a shell startup file keeping the mode an existing file
// already has: a profile that is 0600 because it exports a secret is never
// widened to 0644. A file that does not exist yet is created 0644.
func (f Files) WriteProfile(path string, data []byte) error {
	if _, ok := f.profileRedirect(path); ok {
		return f.Write(path, data)
	}
	if _, ok := f.routed(path); ok {
		return f.Write(path, data)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("could not create the directory of %s: %w", path, err)
	}
	mode := os.FileMode(0o644)
	if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
		mode = info.Mode().Perm()
	}
	return fsx.WriteAtomic(path, data, mode)
}

// AgentSelection is the store adapter for init's --agents and for the verbs that
// read the choice: the app owns the names, this type owns the TOML and the disk.
//
// The git port is a field so a test can drive both answers the adapter has to
// tell apart - "this folder has no repository" and "git failed" - without
// breaking the machine it runs on. The binary always leaves it nil, and nil means
// the real repository.
type AgentSelection struct {
	Git store.Git
}

// repository is the git port this adapter asks: the real one unless a test put
// another here.
func (a AgentSelection) repository() store.Git {
	if a.Git != nil {
		return a.Git
	}
	return Git{}
}

// Written returns the stored selection, or empty when the project never chose.
// The file lives in the clone's store: the choice belongs to the person, and a
// teammate clones the rules, not somebody else's clients.
func (a AgentSelection) Written(dir string) (persona.Store, error) {
	path, _, err := a.Target(dir)
	switch {
	case errors.Is(err, gitx.ErrNoRepository):
		// No repository, no store: a project that never chose, which is both.
		return persona.Store{}, nil
	case err != nil:
		return persona.Store{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return persona.Store{}, nil
		}
		return persona.Store{}, err
	}
	return agentstoml.Decode(data)
}

// Target names the file the choice lives in, and the label a human reads. A
// folder with no repository has no store, and that is ErrNoRepository, not an
// empty answer: the caller that reads treats it as "the project never chose", and
// the caller that writes names the store it could not find.
func (a AgentSelection) Target(dir string) (path, label string, err error) {
	root, err := store.Root(dir, a.repository())
	if err != nil {
		return "", "", err
	}
	path = filepath.Join(root, filepath.FromSlash(persona.SelectionPath))
	return path, storeLabel(dir, path), nil
}

// storeLabel names a file inside the store the way a human reads it: relative to
// the project when it can be, so the usual answer is `.git/odachi/agents.toml`,
// and absolute when the store lives outside the worktree.
func storeLabel(dir, path string) string {
	if out, err := filepath.Rel(dir, path); err == nil && out != ".." && !strings.HasPrefix(out, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(out)
	}
	return filepath.ToSlash(path)
}

func (AgentSelection) Render(store persona.Store) ([]byte, error) { return agentstoml.Render(store) }

// storedAgents is the choice a verb that refreshes the mirror reads. No file
// means both; a file the tool cannot read is named instead of guessed, because
// guessing which client the human chose is what the switch exists to prevent.
func StoredAgents(dir, verb string) (string, int, string) {
	stored, err := AgentSelection{}.Written(dir)
	if err != nil {
		return "", start.CodeBlocked, "could not read " + persona.SelectionPath + ": " + OneLine(err.Error()) +
			"; fix the file or run odachi init --agents both, and run " + verb + " again"
	}
	return stored.Agents, start.CodeOK, ""
}

// CleanLimits reads the effective review configuration the hub opens with
// and `odachi clean` obeys: the resolved chain, so a machine-global model
// or switch shows beside the project's own, while the retention and the
// declared checks still come from the project layer resolution carries
// through. The from-label names odd/review.toml when the project file
// exists -the retention's home- and the shipped defaults when it does not.
// A layer that cannot be read or parsed is a refusal naming that file.
func CleanLimits(dir string) (review.ProjectConfig, string, string) {
	const defaults = "odachi's defaults"

	resolved, err := reviewapp.ResolvedConfig(dir, Disk(dir), ReviewModeCodec{})
	if err != nil {
		return review.ProjectConfig{}, "", OneLine(err.Error()) + "; fix the file named above and run the command again"
	}
	from := defaults
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(layout.Review))); err == nil {
		from = filepath.ToSlash(layout.Review)
	}
	return resolved.Config, from, ""
}

// StoreGrowth is check's port to the verb that owns the store's policy: the
// numbers a close names, read with the retention odd/review.toml declares, and
// without removing anything.
type StoreGrowth struct{ Dir string }

func (g StoreGrowth) Measure(store string) (clean.Growth, error) {
	config, from, problem := CleanLimits(g.Dir)
	if problem != "" {
		return clean.Growth{}, errors.New(problem)
	}
	return clean.Measure(clean.Options{
		Dir:          g.Dir,
		Store:        store,
		KeepVerdicts: config.KeepVerdicts,
		KeepPrompts:  config.KeepPrompts,
		LimitsFrom:   from,
	}, Disk(g.Dir))
}

// StagedModeFiles reads the review switch from the index a commit will carry.
// It implements the mode command's disk port without being able to mutate either
// the worktree policy or the staged index.
type StagedModeFiles struct {
	Root string
}

// Exists reads the project file from the index and the two layer files from
// the disk they live on, so a commit is judged under the same resolution.
func (f StagedModeFiles) Exists(path string) (bool, error) {
	if f.layerPath(path) {
		return Files{}.Exists(path)
	}
	if _, err := f.policyPath(path); err != nil {
		return false, err
	}
	_, found, err := gitx.StagedFile(f.Root, filepath.ToSlash(layout.Review))
	return found, err
}

func (f StagedModeFiles) Read(path string) ([]byte, error) {
	if f.layerPath(path) {
		return Files{}.Read(path)
	}
	if _, err := f.policyPath(path); err != nil {
		return nil, err
	}
	data, found, err := gitx.StagedFile(f.Root, filepath.ToSlash(layout.Review))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrNotExist}
	}
	return data, nil
}

func (f StagedModeFiles) policyPath(path string) (string, error) {
	want := filepath.Join(f.Root, filepath.FromSlash(layout.Review))
	rel, err := filepath.Rel(want, path)
	if err != nil || rel != "." {
		return "", fmt.Errorf("staged mode files only read %s", layout.Review)
	}
	return filepath.ToSlash(layout.Review), nil
}

// ReviewModeCodec is the format adapter for `odachi review mode`: the app owns
// the actions and the disk port, this type owns TOML.
type ReviewModeCodec struct{}

func (ReviewModeCodec) Decode(data []byte) (review.ProjectConfig, error) {
	return reviewtoml.Decode(data)
}
func (ReviewModeCodec) Render(config review.ProjectConfig) ([]byte, error) {
	return reviewtoml.Render(config)
}

// ReviewDefault is the file a project is born with: the review on, and no model
// pinned, so the reviewer uses the session's. The mode is the domain's word and
// the format is the adapter's; init only asks for the bytes.
type ReviewDefault struct{}

func (ReviewDefault) Default() ([]byte, error) {
	return reviewtoml.Seed(review.ProjectConfig{Mode: review.ModeOn})
}

// HasLensModels answers init's question with the adapter that owns the format:
// the file names a judge only when it decodes to at least one lens model. The
// seeded template's commented rows decode to none, which is the point of them.
func (ReviewDefault) HasLensModels(data []byte) bool {
	config, err := reviewtoml.Decode(data)
	return err == nil && len(config.Lenses) > 0
}

// LoadProfile reads odd/profile.toml when it exists. The human owns that
// file: it wins over inference, and a malformed one blocks with a sentence
// instead of being silently replaced. The verb is the command the human has to
// run again, so the message never sends them to the wrong one.
func LoadProfile(dir, verb string) (*profile.Profile, int, string) {
	rel := filepath.FromSlash(layout.Profile)
	path := filepath.Join(dir, rel)
	files := Disk(dir)

	exists, err := files.Exists(path)
	if err != nil {
		return nil, start.CodeBlocked, "could not check " + rel + ": " + OneLine(err.Error()) + "; check the permissions and run " + verb + " again"
	}
	if !exists {
		return nil, start.CodeOK, ""
	}
	data, err := files.Read(path)
	if err != nil {
		return nil, start.CodeBlocked, "could not read " + rel + ": " + OneLine(err.Error()) + "; fix the file and run " + verb + " again"
	}
	loaded, err := profiletoml.Decode(data)
	if err != nil {
		return nil, start.CodeBlocked, "could not read " + rel + ": " + OneLine(err.Error()) + "; fix the file and run " + verb + " again"
	}
	if strings.TrimSpace(loaded.Name) == "" {
		return nil, start.CodeBlocked, fmt.Sprintf(
			`the profile %s does not say name; add name = "novato" (or "senior", "ci", "office-peru") and run %s again`, rel, verb)
	}
	// A name nobody shipped and that inherits from nothing resolves to a profile
	// with every field empty: it validates field by field and configures nothing.
	// That is the broken-ceremony case, and it is refused here because this is the
	// one place that knows which profiles exist.
	if _, shipped := profile.Builtin()[loaded.Name]; !shipped && strings.TrimSpace(loaded.Extends) == "" {
		return nil, start.CodeBlocked, fmt.Sprintf(
			`the profile %s says name = %q, which does not exist and inherits from nobody: use "novato", "senior", "ci" or "office-peru", or set extends to point at one of them, and run %s again`,
			rel, loaded.Name, verb)
	}

	// The human's file overrides the built-in profile of the same name, but a
	// field left out keeps the built-in default: a profile may change ceremony,
	// and "not mentioned" is not "blank".
	known := profile.Builtin()
	known[loaded.Name] = withDefaults(loaded, known)

	resolved, err := profile.Resolve(known, loaded.Name)
	if err != nil {
		return nil, start.CodeBlocked, "could not resolve the profile of " + rel + ": " + OneLine(err.Error()) + "; fix the file and run " + verb + " again"
	}
	return &resolved, start.CodeOK, ""
}

// WrittenProfile answers init's one question: the profile the human wrote down,
// or none. It is not the profile in force — init must not infer one, because
// inferring a voice is guessing who the person is, and the tool's default
// audience is the person who does not know yet.
type WrittenProfile struct{}

func (WrittenProfile) Written(dir string) (string, error) {
	loaded, code, message := LoadProfile(dir, "odachi init")
	switch {
	case code != start.CodeOK:
		return "", errors.New(message)
	case loaded == nil:
		return "", nil
	default:
		return loaded.Name, nil
	}
}

// CurrentProfile is the profile in force for a verb that does not ask anything:
// the human's file when there is one, otherwise what `odachi start` would have
// inferred from what the tool can see.
func CurrentProfile(dir, verb string, machine bool) (*profile.Profile, int, string) {
	loaded, _, err := ResolveProfile(dir, verb, machine)
	if err != nil {
		return nil, start.CodeBlocked, OneLine(err.Error()) + "; run " + verb + " again"
	}
	return loaded, start.CodeOK, ""
}

// withDefaults fills every field the human left empty from the built-in profile
// of the same name.
func withDefaults(loaded profile.Profile, known map[string]profile.Profile) profile.Profile {
	defaults, ok := known[loaded.Name]
	if !ok {
		return loaded
	}
	fill := func(field *string, fallback string) {
		if *field == "" {
			*field = fallback
		}
	}
	fill(&loaded.Extends, defaults.Extends)
	fill(&loaded.BriefSource, defaults.BriefSource)
	fill(&loaded.Questions, defaults.Questions)
	fill(&loaded.Assumptions, defaults.Assumptions)
	fill(&loaded.Output, defaults.Output)
	fill(&loaded.Proof, defaults.Proof)
	fill(&loaded.Explain, defaults.Explain)
	return loaded
}

// Git is the Git adapter for `odachi check` and `odachi review`: every
// repository fact comes from gitx, which runs git locally and never touches the
// network. Both verbs read the same tree and the same diff, so they share one
// adapter and a review can never be produced for a candidate `check` did not see.
type Git struct{}

// Archive exports the tree into a directory the undo row judges, and Discard
// removes it. The repository is read, never written (0052).
func (Git) Archive(root, tree string) (string, error) { return gitx.Archive(root, tree) }
func (Git) Discard(dir string) error                  { return gitx.Discard(dir) }
func (Git) SweepStaleCandidates() []string            { return gitx.SweepStaleCandidates() }

// ArchiveInto is the probe's form: the caller names the directory, because the
// reviewer has to read the copy beside the arms it is measured against.
func (Git) ArchiveInto(root, tree, dir string) error { return gitx.ArchiveInto(root, tree, dir) }

// ArchiveRun is the review's form: a directory this run owns, with the candidate
// inside it and room beside the candidate for the rule that confines the model.
func (Git) ArchiveRun(root, tree string) (string, string, error) {
	return gitx.ArchiveRun(root, tree)
}

func (Git) ArchiveScratch(root, tree string) (string, string, error) {
	return gitx.ArchiveScratch(root, tree)
}

func (Git) PatchReverse(dir, diff string, paths []string) error {
	return gitx.PatchReverse(dir, diff, paths)
}

func (Git) TreeHash(root string) (string, error) { return gitx.TreeHash(root) }
func (Git) Head(root string) (string, error)     { return gitx.Head(root) }

// RemoteBase is the ref CI builds its gate from: the remote's default branch as
// this clone sees it. --ci is the only caller; nothing else may decide a base.
func (Git) RemoteBase(root string) (string, error) { return gitx.RemoteBase(root) }

// Messages and MergeBase are what the trailer lane reads: the commits since a
// base, and the fork point a change is measured from.
func (Git) Messages(root, base string) ([]string, error) { return gitx.Messages(root, base) }

func (Git) MergeBase(root, ref string) (string, error) { return gitx.MergeBase(root, ref) }

// Ancestor answers whether a verdict's base came before the feature's: it did,
// and the verdict saw the feature's whole diff.
func (Git) Ancestor(root, older, newer string) (bool, error) {
	return gitx.Ancestor(root, older, newer)
}

// Branch names the branch HEAD is on, or "" for a detached HEAD: the message lane
// reads the feature from it so the hook and a plain check agree (0373).
func (Git) Branch(root string) (string, error) { return gitx.Branch(root) }

// OnDefaultBranch answers whether HEAD sits on the branch this clone follows for
// a base, and names it: a detached HEAD has no name, so the answer comes from the
// commits, and a clone with no local default branch answers no.
func (Git) OnDefaultBranch(root, base string) (string, bool, error) {
	return gitx.OnDefaultBranch(root, base)
}

// CommonDir is where the clone's store hangs from: the directory every worktree
// of this clone shares, which is what makes the store one per clone.
func (Git) CommonDir(root string) (string, error) { return gitx.CommonDir(root) }

// HeadTree is the tree the step's commit carries: the bytes plan records, because
// a rebase rewrites the commit and never the tree.
func (Git) HeadTree(root string) (string, error) { return gitx.HeadTree(root) }

// WorktreeTree is the tree the worktree holds right now; plan compares it with
// HEAD so a step is only marked with bytes a commit can back.
func (Git) WorktreeTree(root string) (string, error) { return gitx.TreeHash(root) }

// Stage adds the task doc a close just wrote to the index, so one proof run on
// the resulting tree is enough and no stale proof can be suggested instead.
func (Git) Stage(root, path string) error { return gitx.Stage(root, path) }

// TreeOf, Has and CommitWithTree are how progress finds the commit a step landed
// in: a rebase rewrites the commit and keeps the tree, so the tree is the search.
func (Git) TreeOf(root, commit string) (string, error) { return gitx.TreeOf(root, commit) }

func (Git) Has(root, commit string) (bool, error) { return gitx.Has(root, commit) }

func (Git) CommitWithTree(root, tree string) (string, error) {
	return gitx.CommitWithTree(root, tree)
}

// RepairedBase is the shared repair both seal lanes read (0488): a stored
// symbolic base anchors to the parent of the commit that landed its tree,
// a hex spelling resolves as a sha, in gitx where both verbs read it one
// way.
func (Git) RepairedBase(root, tree, base string) (string, bool) {
	return gitx.RepairedBase(root, tree, base)
}

// Resolve is the gate's question "which commit does this spelling name": a base
// is a commit, and two spellings of it are one diff.
func (Git) Resolve(root, ref string) (string, error) { return gitx.Resolve(root, ref) }

// Candidate is the one read both verbs share: the tree, the changed paths and
// the diff of the same worktree, from one throwaway index.
func (Git) Candidate(root, base string) (string, []string, string, error) {
	return gitx.Candidate(root, base)
}

// StagedCandidate reads the index that will become the commit, independent of
// unstaged worktree changes.
func (Git) StagedCandidate(root, base string) (string, []string, string, error) {
	return gitx.StagedCandidate(root, base)
}

// StagedFile and StagedList read project artifacts from the index tree a commit
// will carry, without changing the human's index.
func (Git) StagedFile(root, path string) ([]byte, bool, error) {
	return gitx.StagedFile(root, path)
}

// StagedFiles reads several artifacts in one question: one batched read is one
// git process instead of one per file (0377).
func (Git) StagedFiles(root string, paths []string) (map[string][]byte, error) {
	return gitx.StagedFiles(root, paths)
}

func (Git) StagedList(root, dir string) ([]string, error) {
	return gitx.StagedList(root, dir)
}

// Diff is Candidate's diff alone: what the plan weighs before a feature opens
// another step, counted by the same port the close measures (0334).
func (g Git) Diff(root, base string) (string, error) {
	_, _, diff, err := g.Candidate(root, base)
	return diff, err
}

func (Git) Correction(root, tree string) (string, []string, string, error) {
	return gitx.Correction(root, tree)
}

func (Git) Between(root, from, to string) ([]string, error) { return gitx.Between(root, from, to) }

// CommitTrees names the tree of each commit in a range, newest first: the record a
// documents-only close may reuse is one of them (0382).
func (Git) CommitTrees(root, base string) ([]string, error) { return gitx.CommitTrees(root, base) }

func (Git) AddedDeps(root, base string) ([]string, error) {
	return gitx.AddedDeps(root, base)
}

// StagedAddedDeps applies the dependency fence to the staged go.mod.
func (Git) StagedAddedDeps(root, base string) ([]string, error) {
	return gitx.StagedAddedDeps(root, base)
}

// FileAt reads a file from a git ref: the gate uses it to obey the fence of a
// base branch the candidate cannot edit.
func (Git) FileAt(root, rev, path string) ([]byte, bool, error) {
	return gitx.FileAt(root, rev, path)
}

// BlobHash gives the review its content receipts: the blob id of the bytes each
// finding judged, computed by git from the worktree file.
func (Git) BlobHash(root, path string) (string, error) { return gitx.BlobHash(root, path) }

// StagedBlobHash gives coverage receipts for the staged entry; a staged deletion
// answers an empty hash.
func (Git) StagedBlobHash(root, path string) (string, error) {
	return gitx.StagedBlobHash(root, path)
}

// Ignored is how both verbs ask whether the project already keeps its own
// evidence out of the tree: `odachi init` writes that rule into .gitignore, and
// the lazy per-directory file is only the fallback for a project that never ran it.
func (Git) Ignored(root, path string) (bool, error) { return gitx.Ignored(root, path) }

// Shell is the Shell adapter for `odachi check` and `odachi review`: the
// platform shell lives in internal/adapters/shellcmd, one file per platform, and
// refuses where there is no known shell.
type Shell struct{}

func (Shell) Run(dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	return shellcmd.Run(dir, command, timeoutSeconds)
}

// RunStream is check's form: the proof command's output reaches the human while
// it runs. The reviewer keeps Run and RunInput, which stay quiet until they answer.
func (Shell) RunStream(dir, command string, timeoutSeconds int, w io.Writer) (string, string, int, bool, error) {
	return shellcmd.RunStream(dir, command, timeoutSeconds, w)
}

// Quote is how this platform's shell spells one path, so a token the verb
// substitutes is quoted exactly like {prompt}.
func (Shell) Quote(path string) string { return shellcmd.Quote(path) }

// RunInput is the review's form: the reviewer receives the prompt the verb built.
func (Shell) RunInput(dir, command, input string, timeoutSeconds int) (string, string, int, bool, error) {
	return shellcmd.RunInput(dir, command, input, timeoutSeconds)
}

// RunInputStopped is verify's form: the verb prints a sentence about the clock
// that stopped the run, so the cause leaves the adapter as itself and not as a
// boolean.
func (Shell) RunInputStopped(dir, command, input string, timeoutSeconds int, firstOutput, idle time.Duration) (string, string, int, verifyapp.Stop, error) {
	stdout, stderr, exitCode, stop, err := shellcmd.RunInputStopped(dir, command, input, timeoutSeconds, firstOutput, idle)
	return stdout, stderr, exitCode, RunInputStop(stop), err
}

func (Shell) RunVerifyProbe(dir, command, input string, timeoutSeconds int, firstOutput, idle time.Duration, passEnv []string, receiptPath string) (string, string, int, verifyapp.Stop, error) {
	outcome := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: dir, Command: command, Input: input, TimeoutSeconds: timeoutSeconds,
		FirstOutput: firstOutput, Idle: idle, PassEnv: passEnv, ReceiptPath: receiptPath,
	})
	return outcome.Stdout, outcome.Stderr, outcome.ExitCode, RunInputStop(outcome.Stop), outcome.Err
}

func (Shell) RunProbe(dir, command string, timeoutSeconds int, firstOutput, idle time.Duration, receiptPath string) (string, string, int, bool, error) {
	outcome := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: dir, Command: command, TimeoutSeconds: timeoutSeconds,
		FirstOutput: firstOutput, Idle: idle, ReceiptPath: receiptPath,
	})
	return outcome.Stdout, outcome.Stderr, outcome.ExitCode, outcome.Stop.TimedOut(), outcome.Err
}

// RunInputStop is the one place the adapter's cause and the verb's word meet.
// It maps by name: the two packages own their vocabularies, and the order of
// either constant block is not a promise the other one can lean on.
func RunInputStop(stop shellcmd.Stop) verifyapp.Stop {
	switch stop {
	case shellcmd.StopDeadline:
		return verifyapp.StopDeadline
	case shellcmd.StopSilence:
		return verifyapp.StopSilence
	default:
		return verifyapp.StopNone
	}
}

// HostModel is the Host adapter: the model of the session odachi runs in, read
// from the host's own contract and never from odachi's imagination.
type HostModel struct{}

func (HostModel) Model(dir string) string { return hostmodel.Model(dir) }

func (HostModel) Models(dir string) ([]string, bool) { return hostmodel.Models(dir) }
