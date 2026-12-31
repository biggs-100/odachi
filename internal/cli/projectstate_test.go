package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/engramcli"
	"github.com/biggs-100/odachi/internal/app/projectstate"
	"github.com/biggs-100/odachi/internal/app/tasks"
)

// memBackend is the Engram project memory for the external-store tests.
type memBackend struct {
	docs map[string]string
}

func newMemBackend() *memBackend {
	return &memBackend{docs: map[string]string{}}
}

func (m *memBackend) Save(topic, title, kind, content string) error {
	m.docs[topic] = content
	return nil
}

func (m *memBackend) Documents() ([]engramcli.Document, error) {
	topics := make([]string, 0, len(m.docs))
	for topic := range m.docs {
		topics = append(topics, topic)
	}
	sort.Strings(topics)
	out := make([]engramcli.Document, 0, len(topics))
	for _, topic := range topics {
		out = append(out, engramcli.Document{Topic: topic, Title: "doc " + topic, Type: "architecture", Content: m.docs[topic]})
	}
	return out, nil
}

// TestNewRepositoryStoresItsPlanningDocsInEngram: start, plan, ask and the
// tasks reader use the project store for a repository with no legacy artifacts,
// so the worktree receives no brief, odd folder or task document.
func TestNewRepositoryStoresItsPlanningDocsInEngram(t *testing.T) {
	root := newBaseRepo(t, true)
	backend := newMemBackend()
	cache := filepath.Join(StoreRoot(root), projectstate.CacheDirName)
	previous := newProjectState
	newProjectState = func(dir, storeRoot string) *projectstate.Store {
		return projectstate.New(backend, cache)
	}
	t.Cleanup(func() { newProjectState = previous })
	t.Setenv("ODACHI_PROJECT_STORE", "engram")

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	for _, rel := range []string{"brief.md", "odd"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s was written into the worktree (err %v)", rel, err)
		}
	}
	for _, topic := range []string{"odachi/file/brief.md", "odachi/file/odd/fence.toml", "odachi/file/odd/profile.toml"} {
		if _, ok := backend.docs[topic]; !ok {
			t.Errorf("Engram backend has no %s", topic)
		}
	}
	taskTopic := ""
	for topic := range backend.docs {
		if strings.HasPrefix(topic, "odachi/file/odd/tasks/") {
			taskTopic = topic
		}
	}
	if taskTopic == "" {
		t.Fatalf("no task document was stored in Engram: %v", backend.docs)
	}

	var out, errOut bytes.Buffer
	code = RunPlan(root, []string{"Add the next step", "--req", "R1", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("plan add code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	if !strings.Contains(backend.docs[taskTopic], "Add the next step") {
		t.Errorf("Engram task doc did not receive the new step:\n%s", backend.docs[taskTopic])
	}

	out.Reset()
	errOut.Reset()
	code = RunAsk(root, []string{"--craft", "chose Engram", "--because", "one project store", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("ask code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	if !strings.Contains(backend.docs[taskTopic], "chose Engram") {
		t.Errorf("Engram task doc did not receive the craft decision:\n%s", backend.docs[taskTopic])
	}

	out.Reset()
	errOut.Reset()
	code = RunPlan(root, []string{"--done", "T1", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("plan done code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	joined := out.String() + errOut.String()
	if !strings.Contains(joined, "lives in Engram") || strings.Contains(joined, "could not stage") {
		t.Errorf("plan done guidance does not match the external task doc:\n%s", joined)
	}
	if _, err := os.Stat(filepath.Join(root, "odd")); !os.IsNotExist(err) {
		t.Errorf("plan or ask wrote odd/ into the worktree (err %v)", err)
	}

	doc, err := tasks.Current(Disk(root), root)
	if err != nil {
		t.Fatalf("tasks.Current: %v", err)
	}
	if doc.Number != 1 {
		t.Errorf("tasks.Current number = %d, want 1", doc.Number)
	}
}

// TestLegacyRepositoryKeepsUsingItsTrackedFiles: a repository that still carries
// brief.md or odd/ stays on the legacy files until migration.
func TestLegacyRepositoryKeepsUsingItsTrackedFiles(t *testing.T) {
	root := newBaseRepo(t, false)
	if err := os.WriteFile(filepath.Join(root, "brief.md"), []byte("legacy brief\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ODACHI_PROJECT_STORE", "")
	if files := Disk(root); files.docs != nil {
		t.Fatal("a repository with brief.md was routed to the Engram store")
	}
	files := Disk(root)
	got, err := files.Read(filepath.Join(root, "brief.md"))
	if err != nil || string(got) != "legacy brief\n" {
		t.Errorf("legacy Read = %q, %v; want the tracked file", got, err)
	}
}
