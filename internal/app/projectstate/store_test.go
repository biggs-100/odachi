package projectstate_test

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/engramcli"
	"github.com/biggs-100/odachi/internal/app/projectstate"
)

type saveCall struct {
	topic, title, kind, content string
}

// fakeBackend is an in-memory Engram project memory: documents map topic key
// to stored content, and pushes make failure paths observable.
type fakeBackend struct {
	docs     map[string]string
	titles   map[string]string
	saves    []saveCall
	saveErr  error
	docsErr  error
	docCalls int
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{docs: map[string]string{}, titles: map[string]string{}}
}

func (f *fakeBackend) seed(topic, content string) {
	f.docs[topic] = content
	f.titles[topic] = "odachi document: " + strings.TrimPrefix(topic, engramcli.TopicPrefix)
}

func (f *fakeBackend) Save(topic, title, kind, content string) error {
	f.saves = append(f.saves, saveCall{topic: topic, title: title, kind: kind, content: content})
	if f.saveErr != nil {
		return f.saveErr
	}
	f.docs[topic] = content
	f.titles[topic] = title
	return nil
}

func (f *fakeBackend) Documents() ([]engramcli.Document, error) {
	f.docCalls++
	if f.docsErr != nil {
		return nil, f.docsErr
	}
	topics := make([]string, 0, len(f.docs))
	for topic := range f.docs {
		topics = append(topics, topic)
	}
	sort.Strings(topics)
	out := make([]engramcli.Document, 0, len(topics))
	for _, topic := range topics {
		out = append(out, engramcli.Document{Topic: topic, Title: f.titles[topic], Type: "architecture", Content: f.docs[topic]})
	}
	return out, nil
}

func newStore(t *testing.T, backend *fakeBackend) (*projectstate.Store, string) {
	cache := t.TempDir()
	return projectstate.New(backend, cache), cache
}

// TestHydrateMaterializesDocumentsInTheCache: Engram documents become files in
// the clone's cache with their full bytes, and a stale cached document that no
// longer exists in Engram is removed.
func TestHydrateMaterializesDocumentsInTheCache(t *testing.T) {
	backend := newFakeBackend()
	backend.seed("odachi/file/brief.md", "vision\nline two\n")
	backend.seed("odachi/file/odd/fence.toml", "rules\n")
	store, cache := newStore(t, backend)
	stale := filepath.Join(cache, "odd", "tasks", "old.md")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("stale\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := store.Hydrate(); err != nil {
		t.Fatalf("Hydrate: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(cache, "brief.md"))
	if err != nil || string(got) != "vision\nline two\n" {
		t.Fatalf("cached brief = %q, %v", got, err)
	}
	got, err = os.ReadFile(filepath.Join(cache, "odd", "fence.toml"))
	if err != nil || string(got) != "rules\n" {
		t.Fatalf("cached fence = %q, %v", got, err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale cached document was not removed: err=%v", err)
	}
	if data, err := store.Read("brief.md"); err != nil || string(data) != "vision\nline two\n" {
		t.Errorf("Read(brief.md) = %q, %v", data, err)
	}
	if ok, err := store.Exists("odd/fence.toml"); err != nil || !ok {
		t.Errorf("Exists(odd/fence.toml) = %v, %v; want true", ok, err)
	}
	names, err := store.List("odd")
	if err != nil || len(names) != 1 || names[0] != "fence.toml" {
		t.Errorf("List(odd) = %v, %v; want [fence.toml]", names, err)
	}
}

// TestReadsWorkOfflineFromTheCache: once hydrated, a new store over the same
// cache reads the project documents without calling Engram; the gate stays
// deterministic and offline.
func TestReadsWorkOfflineFromTheCache(t *testing.T) {
	backend := newFakeBackend()
	backend.seed("odachi/file/brief.md", "cached\n")
	first, cache := newStore(t, backend)
	if err := first.Hydrate(); err != nil {
		t.Fatalf("Hydrate: %v", err)
	}

	backend.docsErr = errors.New("engram is down")
	offline := projectstate.New(backend, cache)
	if data, err := offline.Read("brief.md"); err != nil || string(data) != "cached\n" {
		t.Fatalf("offline Read = %q, %v; want the cache", data, err)
	}
	if ok, err := offline.Exists("brief.md"); err != nil || !ok {
		t.Errorf("offline Exists = %v, %v; want true", ok, err)
	}
	if backend.docCalls < 2 {
		t.Errorf("offline read tried Engram %d times, want a refresh attempt after the initial hydrate", backend.docCalls)
	}
}

// TestHydrateRefreshesADocumentChangedInEngram: a document added or updated by
// a teammate after the first hydrate is pulled into an already hydrated clone.
func TestHydrateRefreshesADocumentChangedInEngram(t *testing.T) {
	backend := newFakeBackend()
	backend.seed("odachi/file/brief.md", "old\n")
	first, cache := newStore(t, backend)
	if err := first.Hydrate(); err != nil {
		t.Fatalf("Hydrate: %v", err)
	}
	backend.docs["odachi/file/brief.md"] = "shared update\n"
	backend.seed("odachi/file/odd/memory/lesson/new.md", "# new lesson\n")

	refreshed := projectstate.New(backend, cache)
	if data, err := refreshed.Read("brief.md"); err != nil || string(data) != "shared update\n" {
		t.Fatalf("Read after a remote update = %q, %v; want the refreshed brief", data, err)
	}
	if data, err := refreshed.Read("odd/memory/lesson/new.md"); err != nil || string(data) != "# new lesson\n" {
		t.Fatalf("Read of a new remote document = %q, %v; want the new lesson", data, err)
	}
}

// TestWritePersistsToEngramBeforeUpdatingCache: a write goes to Engram first
// as an odachi/file/ topic, then lands in the cache, and a new path creates its
// cache directories.
func TestWritePersistsToEngramBeforeUpdatingCache(t *testing.T) {
	backend := newFakeBackend()
	backend.seed("odachi/file/brief.md", "old\n")
	store, cache := newStore(t, backend)
	if err := store.Hydrate(); err != nil {
		t.Fatalf("Hydrate: %v", err)
	}

	if err := store.Write("brief.md", "new\n"); err != nil {
		t.Fatalf("Write(brief): %v", err)
	}
	if err := store.Write("odd/tasks/0001-a.md", "task\n"); err != nil {
		t.Fatalf("Write(task): %v", err)
	}
	if len(backend.saves) != 2 {
		t.Fatalf("backend saves = %d, want 2: %+v", len(backend.saves), backend.saves)
	}
	if backend.saves[0].topic != "odachi/file/brief.md" || backend.saves[0].content != "new\n" || backend.saves[0].kind == "" || !strings.Contains(backend.saves[0].title, "brief.md") {
		t.Errorf("first save = %+v", backend.saves[0])
	}
	if backend.saves[1].topic != "odachi/file/odd/tasks/0001-a.md" {
		t.Errorf("second save topic = %q", backend.saves[1].topic)
	}
	got, err := os.ReadFile(filepath.Join(cache, "odd", "tasks", "0001-a.md"))
	if err != nil || string(got) != "task\n" {
		t.Errorf("cached task = %q, %v", got, err)
	}
	if data, err := store.Read("brief.md"); err != nil || string(data) != "new\n" {
		t.Errorf("Read(brief) = %q, %v; want new", data, err)
	}
}

// TestWriteFailureLeavesTheCacheUntouched: when Engram refuses the save, the
// local cache keeps the last agreed bytes instead of diverging silently.
func TestWriteFailureLeavesTheCacheUntouched(t *testing.T) {
	backend := newFakeBackend()
	backend.seed("odachi/file/brief.md", "old\n")
	store, _ := newStore(t, backend)
	if err := store.Hydrate(); err != nil {
		t.Fatalf("Hydrate: %v", err)
	}
	backend.saveErr = errors.New("engram is down")

	err := store.Write("brief.md", "new\n")
	if err == nil {
		t.Fatal("Write succeeded while Engram was down")
	}
	for _, want := range []string{"Engram", "engram is down"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to name %q", err, want)
		}
	}
	if data, err := store.Read("brief.md"); err != nil || string(data) != "old\n" {
		t.Errorf("cache after failed write = %q, %v; want the old bytes", data, err)
	}
}

// TestHydrateReportsAnEngramFailure: an unreachable Engram is a named error,
// never an empty project that looks fresh.
func TestHydrateReportsAnEngramFailure(t *testing.T) {
	backend := newFakeBackend()
	backend.docsErr = errors.New("engram: connection refused")
	store, _ := newStore(t, backend)
	err := store.Hydrate()
	if err == nil || !strings.Contains(err.Error(), "Engram") || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("Hydrate error = %v, want it to name Engram and the failure", err)
	}
}

// TestPathsOutsideTheProjectStoreAreRefused: a relative path escaping the cache
// is rejected before it can read or write another file.
func TestPathsOutsideTheProjectStoreAreRefused(t *testing.T) {
	backend := newFakeBackend()
	store, _ := newStore(t, backend)
	for _, bad := range []string{"", "../escape.md", "odd/../../escape.md", "/etc/passwd", "C:/escape.md"} {
		if _, err := store.Read(bad); err == nil {
			t.Errorf("Read(%q) accepted a path outside the store", bad)
		}
		if err := store.Write(bad, "x"); err == nil {
			t.Errorf("Write(%q) accepted a path outside the store", bad)
		}
	}
	if len(backend.saves) != 0 {
		t.Errorf("backend received saves for refused paths: %+v", backend.saves)
	}
}
