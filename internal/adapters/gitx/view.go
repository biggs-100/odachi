package gitx

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// View errors are typed because callers decide before paying a model: an unsafe
// path or a symlink the host cannot materialize is a refusal, never a partial
// candidate.
var (
	ErrViewUnsafePath  = errors.New("view-path-escapes")
	ErrViewSymlink     = errors.New("symlink-materialization-failed")
	ErrViewUnsupported = errors.New("view-strategy-unsupported")
)

// ViewManifest is the ordered record of what one frozen view carries. It is
// written beside the candidate, never inside it, so it cannot change the bytes
// a reviewer or verifier judges or the snapshot digest.
type ViewManifest struct {
	Schema int      `json:"schema"`
	Kind   string   `json:"kind"`
	Tree   string   `json:"tree"`
	Paths  []string `json:"paths"`
}

// DependencyLink records one installed dependency directory exposed to a
// verifier or declared check without copying its bytes into the scratch.
type DependencyLink struct {
	Path     string `json:"path"`
	Target   string `json:"target"`
	Kind     string `json:"kind"`
	ReadOnly bool   `json:"read_only"`
}

// ScratchReceipt is the evidence of what a verifier or check scratch carries.
// It names linked dependencies, skipped sensitive paths, submodules and the
// prerequisites that are visibly absent so a missing tool is reported as
// unverified instead of measured against the live tree.
type ScratchReceipt struct {
	Schema           int              `json:"schema"`
	Tree             string           `json:"tree"`
	Paths            int              `json:"paths"`
	Linked           []DependencyLink `json:"linked"`
	SkippedSensitive []string         `json:"skipped_sensitive"`
	Submodules       []string         `json:"submodules"`
	Missing          []string         `json:"missing"`
	Limits           map[string]int   `json:"limits"`
}

const (
	// ViewManifestFile and ScratchReceiptFile live beside the candidate, never
	// inside it, so the materialized bytes and their digest stay pure.
	ViewManifestFile   = ".odachi-view.json"
	ScratchReceiptFile = ".odachi-scratch.json"
	viewSchema         = 1
	// ViewFileLimit and ViewByteLimit bound one frozen view so a large tree is
	// refused instead of exhausting memory while being materialized.
	ViewFileLimit = 20000
	ViewByteLimit = 128 << 20
)

type treeEntry struct {
	mode string
	kind string
	oid  string
	path string
	size int64
}

// ArchiveRun is the reviewer's frozen candidate: the exact tree materialized
// read-only from Git objects, with an ordered manifest beside it. It does not
// register a worktree, copy the repository's object database, or apply filters.
func ArchiveRun(root, tree string) (run, candidate string, err error) {
	return materializeView(root, tree, false)
}

// ArchiveScratch is the verifier and declared-check scratch: the same
// read-only view, minus sensitive paths listed in the receipt, plus read-only
// links to the workspace's installed dependency directories.
func ArchiveScratch(root, tree string) (run, candidate string, err error) {
	return materializeView(root, tree, true)
}

func materializeView(root, tree string, scratch bool) (run, candidate string, err error) {
	tree = strings.TrimSpace(tree)
	if tree == "" {
		return "", "", fmt.Errorf("view: no tree to materialize")
	}
	run, err = os.MkdirTemp("", candidateRunPrefix)
	if err != nil {
		return "", "", err
	}
	startHeartbeat(run)
	cleanup := func() {
		_ = Discard(run)
	}
	candidate = filepath.Join(run, "candidate")
	if err := os.MkdirAll(candidate, 0o755); err != nil {
		cleanup()
		return "", "", err
	}

	entries, err := readTreeEntries(root, tree)
	if err != nil {
		cleanup()
		return "", "", err
	}
	if len(entries) > ViewFileLimit {
		cleanup()
		return "", "", fmt.Errorf("%w: the tree has %d paths, over the %d view limit", ErrViewUnsupported, len(entries), ViewFileLimit)
	}
	var totalBytes int64
	for _, entry := range entries {
		totalBytes += entry.size
	}
	if totalBytes > ViewByteLimit {
		cleanup()
		return "", "", fmt.Errorf("%w: the tree holds %d bytes, over the %d-byte view limit", ErrViewUnsupported, totalBytes, ViewByteLimit)
	}
	if err := validateTreeEntries(entries); err != nil {
		cleanup()
		return "", "", err
	}
	blobs, err := readTreeBlobs(root, entries)
	if err != nil {
		cleanup()
		return "", "", err
	}
	for _, entry := range entries {
		if entry.mode == "120000" {
			if err := validateSymlinkTarget(entry.path, blobs[entry.oid]); err != nil {
				cleanup()
				return "", "", err
			}
		}
	}

	skipped := []string{}
	submodules := []string{}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.path)
		if entry.kind == "commit" {
			submodules = append(submodules, entry.path)
		}
		if scratch && sensitivePath(entry.path) && entry.kind != "commit" {
			skipped = append(skipped, entry.path)
			continue
		}
		if err := writeTreeEntry(candidate, entry, blobs[entry.oid]); err != nil {
			cleanup()
			return "", "", err
		}
	}
	slices.Sort(paths)
	slices.Sort(skipped)
	slices.Sort(submodules)

	kind := "review"
	if scratch {
		kind = "scratch"
	}
	if err := writeJSON(filepath.Join(run, ViewManifestFile), ViewManifest{
		Schema: viewSchema, Kind: kind, Tree: tree, Paths: paths,
	}); err != nil {
		cleanup()
		return "", "", err
	}

	if scratch {
		linked, err := linkDependencies(root, candidate)
		if err != nil {
			cleanup()
			return "", "", err
		}
		missing := missingPrerequisites(root, linked)
		if err := writeJSON(filepath.Join(run, ScratchReceiptFile), ScratchReceipt{
			Schema:           viewSchema,
			Tree:             tree,
			Paths:            len(paths) - len(skipped),
			Linked:           linked,
			SkippedSensitive: skipped,
			Submodules:       submodules,
			Missing:          missing,
			Limits:           map[string]int{"files": ViewFileLimit},
		}); err != nil {
			cleanup()
			return "", "", err
		}
	}

	if err := makeReadOnly(candidate); err != nil {
		cleanup()
		return "", "", err
	}
	return run, candidate, nil
}

// readTreeEntries lists every leaf in one tree, in Git's path order, without
// touching an index or a worktree.
func readTreeEntries(root, tree string) ([]treeEntry, error) {
	out, err := run(root, "ls-tree", "-r", "-z", "-l", tree)
	if err != nil {
		return nil, err
	}
	records := strings.Split(out, "\x00")
	entries := make([]treeEntry, 0, len(records))
	for _, record := range records {
		if record == "" {
			continue
		}
		meta, path, ok := strings.Cut(record, "\t")
		if !ok {
			return nil, fmt.Errorf("view: malformed tree entry %q", record)
		}
		fields := strings.Fields(meta)
		if len(fields) != 4 && len(fields) != 3 {
			return nil, fmt.Errorf("view: malformed tree entry %q", record)
		}
		var size int64
		if len(fields) == 4 && fields[3] != "-" {
			if _, err := fmt.Sscanf(fields[3], "%d", &size); err != nil {
				return nil, fmt.Errorf("view: malformed tree entry size %q", record)
			}
		}
		entries = append(entries, treeEntry{mode: fields[0], kind: fields[1], oid: fields[2], path: path, size: size})
	}
	return entries, nil
}

// validateTreeEntries refuses every shape the view cannot materialize safely
// before a byte or link is created.
func validateTreeEntries(entries []treeEntry) error {
	for _, entry := range entries {
		if err := validateViewPath(entry.path); err != nil {
			return err
		}
		switch entry.mode {
		case "100644", "100755", "120000", "160000":
		default:
			return fmt.Errorf("%w: path %s carries unsupported mode %s", ErrViewUnsupported, entry.path, entry.mode)
		}
	}
	return nil
}

func validateSymlinkTarget(path string, target []byte) error {
	value := string(target)
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("%w: symlink %s carries a NUL byte", ErrViewUnsafePath, path)
	}
	if filepath.IsAbs(value) || strings.HasPrefix(value, "/") || strings.HasPrefix(value, `\`) || filepath.VolumeName(value) != "" {
		return fmt.Errorf("%w: symlink %s targets an absolute path", ErrViewUnsafePath, path)
	}
	clean := filepath.Clean(filepath.Join(filepath.Dir(filepath.FromSlash(path)), filepath.FromSlash(value)))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%w: symlink %s targets outside the candidate", ErrViewUnsafePath, path)
	}
	return nil
}

func validateViewPath(path string) error {
	if path == "" || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`) || filepath.IsAbs(path) || filepath.VolumeName(path) != "" {
		return fmt.Errorf("%w: %q is not a relative path", ErrViewUnsafePath, path)
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." || strings.ContainsRune(part, 0) {
			return fmt.Errorf("%w: %q has an unsafe segment", ErrViewUnsafePath, path)
		}
	}
	return nil
}

// readTreeBlobs streams every needed blob through one git cat-file process,
// reading stored bytes directly: no smudge filter, export-ignore or LFS lookup.
func readTreeBlobs(root string, entries []treeEntry) (map[string][]byte, error) {
	oids := make([]string, 0, len(entries))
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.mode == "160000" {
			continue
		}
		if !seen[entry.oid] {
			seen[entry.oid] = true
			oids = append(oids, entry.oid)
		}
	}
	if len(oids) == 0 {
		return map[string][]byte{}, nil
	}
	var input strings.Builder
	for _, oid := range oids {
		input.WriteString(oid)
		input.WriteByte('\n')
	}
	out, err := runInput(root, input.String(), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	blobs := make(map[string][]byte, len(oids))
	pos := 0
	for _, oid := range oids {
		lineEnd := strings.IndexByte(out[pos:], '\n')
		if lineEnd < 0 {
			return nil, fmt.Errorf("view: cat-file answered no header for %s", oid)
		}
		header := out[pos : pos+lineEnd]
		pos += lineEnd + 1
		fields := strings.Fields(header)
		if len(fields) < 2 || fields[1] == "missing" {
			return nil, fmt.Errorf("view: object %s is missing", oid)
		}
		if len(fields) < 3 {
			return nil, fmt.Errorf("view: malformed cat-file header %q", header)
		}
		var size int
		if _, err := fmt.Sscanf(fields[2], "%d", &size); err != nil || size < 0 {
			return nil, fmt.Errorf("view: malformed cat-file size %q", header)
		}
		if pos+size > len(out) {
			return nil, fmt.Errorf("view: object %s is truncated", oid)
		}
		blobs[oid] = []byte(out[pos : pos+size])
		pos += size
		if pos < len(out) && out[pos] == '\n' {
			pos++
		}
	}
	return blobs, nil
}

func writeTreeEntry(candidate string, entry treeEntry, data []byte) error {
	target := filepath.Join(candidate, filepath.FromSlash(entry.path))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	switch entry.mode {
	case "120000":
		if err := validateSymlinkTarget(entry.path, data); err != nil {
			return err
		}
		if err := os.Symlink(string(data), target); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrViewSymlink, entry.path, err)
		}
	case "160000":
		return os.MkdirAll(target, 0o755)
	default:
		perm := os.FileMode(0o644)
		if entry.mode == "100755" {
			perm = 0o755
		}
		return os.WriteFile(target, data, perm)
	}
	return nil
}

func makeReadOnly(candidate string) error {
	var dirs []string
	err := filepath.WalkDir(candidate, func(path string, item os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if item.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if item.IsDir() {
			dirs = append(dirs, path)
			return nil
		}
		mode := os.FileMode(0o444)
		if info, err := item.Info(); err == nil && info.Mode()&0o111 != 0 {
			mode = 0o555
		}
		if err := os.Chmod(path, mode); err != nil {
			return fmt.Errorf("view: could not make %s read-only: %w", path, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// Deepest first, so child traversal is finished before the parent closes.
	slices.SortFunc(dirs, func(a, b string) int { return len(b) - len(a) })
	for _, dir := range dirs {
		if err := os.Chmod(dir, 0o555); err != nil {
			return fmt.Errorf("view: could not make %s read-only: %w", dir, err)
		}
	}
	return nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".odachi-json-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, 0o644); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func sensitivePath(path string) bool {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		lower := strings.ToLower(part)
		if lower == ".ssh" || lower == ".aws" || lower == ".gnupg" || lower == "secrets" {
			if i < len(parts)-1 {
				return true
			}
		}
		if i != len(parts)-1 {
			continue
		}
		switch lower {
		case ".env", ".envrc", ".netrc", "auth.json", "credentials", "credentials.json":
			return true
		}
		if strings.HasPrefix(lower, ".env.") {
			return true
		}
		switch strings.ToLower(filepath.Ext(part)) {
		case ".pem", ".key", ".p12", ".pfx":
			return true
		}
	}
	return false
}

func linkDependencies(root, candidate string) ([]DependencyLink, error) {
	relDeps, err := findDependencyDirs(root)
	if err != nil {
		return nil, err
	}
	linked := make([]DependencyLink, 0, len(relDeps))
	for _, rel := range relDeps {
		source := filepath.Join(root, filepath.FromSlash(rel))
		target := filepath.Join(candidate, filepath.FromSlash(rel))
		if _, err := os.Lstat(target); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		kind, err := linkDir(source, target)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrViewSymlink, rel, err)
		}
		linked = append(linked, DependencyLink{Path: rel, Target: filepath.ToSlash(source), Kind: kind, ReadOnly: true})
	}
	return linked, nil
}

func findDependencyDirs(root string) ([]string, error) {
	found := map[string]bool{}
	names := map[string]bool{"node_modules": true, ".venv": true, "venv": true, "vendor": true}
	err := filepath.WalkDir(root, func(path string, item os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path == root {
			return nil
		}
		if item.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if !item.IsDir() {
			return nil
		}
		name := item.Name()
		if name == ".git" {
			return filepath.SkipDir
		}
		if names[name] {
			rel, relErr := filepath.Rel(root, path)
			if relErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				found[filepath.ToSlash(rel)] = true
			}
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if configured := strings.TrimSpace(os.Getenv("ODACHI_SHARED_DEPS")); configured != "" {
		for _, raw := range filepath.SplitList(configured) {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			if !filepath.IsAbs(raw) {
				raw = filepath.Join(root, raw)
			}
			rel, relErr := filepath.Rel(root, raw)
			if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
				return nil, fmt.Errorf("%w: configured dependency %q is outside the workspace", ErrViewUnsafePath, raw)
			}
			info, statErr := os.Lstat(filepath.Join(root, rel))
			if statErr != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				continue
			}
			found[filepath.ToSlash(rel)] = true
		}
	}
	out := make([]string, 0, len(found))
	for rel := range found {
		out = append(out, rel)
	}
	slices.Sort(out)
	return out, nil
}

func linkDir(source, target string) (string, error) {
	if runtime.GOOS != "windows" {
		if err := os.Symlink(source, target); err != nil {
			return "", err
		}
		return "symlink", nil
	}
	if err := os.Symlink(source, target); err == nil {
		return "symlink", nil
	}
	// A directory junction needs no administrator privilege, unlike a Windows
	// symlink, and keeps packages and probe tools resolving from the scratch.
	cmd := exec.Command("cmd", "/c", "mklink", "/J", target, source)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("symlink and junction both failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return "junction", nil
}

func missingPrerequisites(root string, linked []DependencyLink) []string {
	has := map[string]bool{}
	for _, link := range linked {
		has[filepath.ToSlash(link.Path)] = true
	}
	var missing []string
	exists := func(rel string) bool {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil
	}
	if exists("package.json") && !has["node_modules"] {
		missing = append(missing, "node_modules")
	}
	if (exists("pyproject.toml") || exists("requirements.txt")) && !has[".venv"] && !has["venv"] {
		missing = append(missing, ".venv or venv")
	}
	return missing
}

// ReadScratchReceipt reads the receipt written beside a scratch run.
func ReadScratchReceipt(run string) (ScratchReceipt, error) {
	data, err := os.ReadFile(filepath.Join(run, ScratchReceiptFile))
	if err != nil {
		return ScratchReceipt{}, err
	}
	var receipt ScratchReceipt
	if err := json.Unmarshal(data, &receipt); err != nil {
		return ScratchReceipt{}, fmt.Errorf("view: scratch receipt cannot be read: %w", err)
	}
	return receipt, nil
}
