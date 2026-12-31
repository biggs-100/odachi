// Package projectstate stores a project's odachi documents in Engram and
// mirrors them in a local cache under the clone's store. Engram is the source
// of truth for writes and sharing; the cache keeps check and proof reads
// deterministic and offline.
package projectstate

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/engramcli"
	"github.com/biggs-100/odachi/internal/adapters/fsx"
)

// CacheDirName is the folder inside the clone's store that holds the cache of
// project documents.
const CacheDirName = "project"

const hydratedMarker = ".hydrated"

// Backend is the Engram project memory the store reads and writes.
type Backend interface {
	Save(topic, title, kind, content string) error
	Documents() ([]engramcli.Document, error)
}

// Store mirrors project documents from Engram into Cache. Reads work from the
// cache once hydrated, even when Engram is unreachable; a write goes to Engram
// first and only then updates the cache, so a failure never diverges silently.
type Store struct {
	Backend Backend
	Cache   string
	synced  bool
}

// New builds a project store over one Engram backend and one cache folder.
func New(backend Backend, cache string) *Store {
	return &Store{Backend: backend, Cache: cache}
}

func (s *Store) validate() error {
	if s.Backend == nil {
		return fmt.Errorf("project store has no Engram backend")
	}
	if strings.TrimSpace(s.Cache) == "" {
		return fmt.Errorf("project store has no cache folder")
	}
	return nil
}

// Hydrate pulls every odachi/file/ document of the project into the cache,
// removes cached documents Engram no longer has, and marks the cache complete.
func (s *Store) Hydrate() error {
	if err := s.validate(); err != nil {
		return err
	}
	docs, err := s.Backend.Documents()
	if err != nil {
		return fmt.Errorf("could not read the project state from Engram: %w", err)
	}
	if err := os.MkdirAll(s.Cache, 0o755); err != nil {
		return fmt.Errorf("could not create the project cache %s: %w", s.Cache, err)
	}

	keep := map[string]bool{}
	for _, doc := range docs {
		rel, ok := relFromTopic(doc.Topic)
		if !ok {
			continue
		}
		target, clean, err := s.pathFor(rel)
		if err != nil {
			return fmt.Errorf("engram document %s has an unsafe path: %w", doc.Topic, err)
		}
		keep[clean] = true
		if existing, err := os.ReadFile(target); err == nil && string(existing) == doc.Content {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("could not create the folder for %s in the project cache: %w", clean, err)
		}
		if err := fsx.WriteAtomic(target, []byte(doc.Content), 0o644); err != nil {
			return fmt.Errorf("could not write %s into the project cache: %w", clean, err)
		}
	}

	var dirs []string
	err = filepath.WalkDir(s.Cache, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if current != s.Cache {
				dirs = append(dirs, current)
			}
			return nil
		}
		rel, err := filepath.Rel(s.Cache, current)
		if err != nil {
			return err
		}
		clean := filepath.ToSlash(rel)
		if clean == hydratedMarker || keep[clean] {
			return nil
		}
		if err := os.Remove(current); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("could not prune the project cache: %w", err)
	}
	// Remove folders emptied by the prune, deepest first; a folder with a kept
	// file refuses removal on its own.
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, dir := range dirs {
		_ = os.Remove(dir)
	}

	if err := fsx.WriteAtomic(filepath.Join(s.Cache, hydratedMarker), []byte("engram\n"), 0o644); err != nil {
		return fmt.Errorf("could not mark the project cache hydrated: %w", err)
	}
	s.synced = true
	return nil
}

func (s *Store) ensureHydrated() error {
	if s.synced {
		return nil
	}
	if err := s.validate(); err != nil {
		return err
	}
	// Refresh from Engram so a teammate's synced document reaches an already
	// hydrated clone; an unreachable Engram still falls back to the cached copy.
	if err := s.Hydrate(); err != nil {
		if _, statErr := os.Stat(filepath.Join(s.Cache, hydratedMarker)); statErr == nil {
			s.synced = true
			return nil
		}
		return err
	}
	return nil
}

// Read returns the cached bytes of rel after ensuring the cache exists.
func (s *Store) Read(rel string) ([]byte, error) {
	target, clean, err := s.pathFor(rel)
	if err != nil {
		return nil, err
	}
	if err := s.ensureHydrated(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return nil, fmt.Errorf("could not read %s from the project store: %w", clean, err)
	}
	return data, nil
}

// Write persists rel's content in Engram first and then updates the cache.
func (s *Store) Write(rel, content string) error {
	target, clean, err := s.pathFor(rel)
	if err != nil {
		return err
	}
	if err := s.ensureHydrated(); err != nil {
		return err
	}
	topic := engramcli.TopicPrefix + clean
	if err := s.Backend.Save(topic, docTitle(clean), docKind(clean), content); err != nil {
		return fmt.Errorf("could not save %s to Engram: %w", clean, err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("could not create the folder for %s in the project cache: %w", clean, err)
	}
	if err := fsx.WriteAtomic(target, []byte(content), 0o644); err != nil {
		return fmt.Errorf("could not write %s into the project cache: %w", clean, err)
	}
	return nil
}

// Exists reports whether rel exists in the project store.
func (s *Store) Exists(rel string) (bool, error) {
	target, _, err := s.pathFor(rel)
	if err != nil {
		return false, err
	}
	if err := s.ensureHydrated(); err != nil {
		return false, err
	}
	if _, err := os.Stat(target); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// List returns the entry names of a cached project folder.
func (s *Store) List(dirRel string) ([]string, error) {
	target, _, err := s.pathFor(dirRel)
	if err != nil {
		return nil, err
	}
	if err := s.ensureHydrated(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Name() == hydratedMarker {
			continue
		}
		names = append(names, entry.Name())
	}
	return names, nil
}

// IsDir reports whether rel is a cached folder in the project store.
func (s *Store) IsDir(rel string) (bool, error) {
	target, _, err := s.pathFor(rel)
	if err != nil {
		return false, err
	}
	if err := s.ensureHydrated(); err != nil {
		return false, err
	}
	info, err := os.Stat(target)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

// ModTime returns when the cached document was last written.
func (s *Store) ModTime(rel string) (time.Time, error) {
	target, _, err := s.pathFor(rel)
	if err != nil {
		return time.Time{}, err
	}
	if err := s.ensureHydrated(); err != nil {
		return time.Time{}, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

// Size returns the cached document's byte length.
func (s *Store) Size(rel string) (int64, error) {
	target, _, err := s.pathFor(rel)
	if err != nil {
		return 0, err
	}
	if err := s.ensureHydrated(); err != nil {
		return 0, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (s *Store) pathFor(rel string) (target, clean string, err error) {
	raw := strings.TrimSpace(rel)
	if raw == "" {
		return "", "", fmt.Errorf("project store path is empty")
	}
	if filepath.IsAbs(raw) || filepath.VolumeName(raw) != "" || hasDrivePrefix(raw) {
		return "", "", fmt.Errorf("project store path %q must be relative to the project", rel)
	}
	slashed := filepath.ToSlash(raw)
	clean = path.Clean(slashed)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", "", fmt.Errorf("project store path %q escapes the project store", rel)
	}
	if strings.TrimSpace(s.Cache) == "" {
		return "", "", fmt.Errorf("project store has no cache folder")
	}
	return filepath.Join(s.Cache, filepath.FromSlash(clean)), clean, nil
}

func hasDrivePrefix(raw string) bool {
	return len(raw) >= 2 && raw[1] == ':' && ((raw[0] >= 'a' && raw[0] <= 'z') || (raw[0] >= 'A' && raw[0] <= 'Z'))
}

func relFromTopic(topic string) (string, bool) {
	if !strings.HasPrefix(topic, engramcli.TopicPrefix) {
		return "", false
	}
	rel := strings.TrimPrefix(topic, engramcli.TopicPrefix)
	if rel == "" {
		return "", false
	}
	return rel, true
}

func docTitle(rel string) string {
	return "odachi document: " + rel
}

func docKind(rel string) string {
	if strings.HasPrefix(rel, "odd/memory/") {
		return "discovery"
	}
	return "architecture"
}
