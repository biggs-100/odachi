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

// TestReadAndMaintenanceCommandsUseTheProjectStore: summary, recall, resume,
// doctor, clean, review checks and check read or write project documents in the
// Engram store instead of the worktree.
func TestReadAndMaintenanceCommandsUseTheProjectStore(t *testing.T) {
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
	files := Disk(root)
	if err := files.Write(filepath.Join(root, "odd", "memory", "lesson", "engram.md"), []byte("# Engram lesson\n\nMemories live in Engram.\n")); err != nil {
		t.Fatalf("seed memory note: %v", err)
	}

	var out, errOut bytes.Buffer
	code = RunSummary(root, []string{"--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("summary code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	if !strings.Contains(out.String(), "book-appointments") {
		t.Errorf("summary did not read the task doc from Engram:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	code = RunRecall(root, []string{"--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("recall code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	for _, want := range []string{"odd/memory/lesson/engram.md", "Engram lesson"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("recall card does not include %q:\n%s", want, out.String())
		}
	}
	out.Reset()
	errOut.Reset()
	code = RunRecall(root, []string{"Memories", "--json"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "odd/memory/lesson/engram.md") {
		t.Errorf("recall query did not search the Engram memory note: code=%d\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	code = RunResume(root, []string{"--write", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("resume --write code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	if _, ok := backend.docs["odachi/file/docs/next-session.md"]; !ok {
		t.Errorf("resume did not store docs/next-session.md in Engram: %v", keys(backend.docs))
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "next-session.md")); !os.IsNotExist(err) {
		t.Errorf("resume --write created docs/next-session.md in the worktree (err %v)", err)
	}

	out.Reset()
	errOut.Reset()
	code = RunReviewChecks(root, []string{"status", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("review checks status code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	code = RunReview(root, []string{"--show", "--json"}, &out, &errOut)
	if code != 1 || !strings.Contains(out.String(), "no review for this tree") || !strings.Contains(out.String(), "review: on") {
		t.Fatalf("review --show did not read the review policy: code=%d\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	code = RunDoctor(root, []string{"--json"}, &out, &errOut)
	// The new repository has no AGENTS.md or hook yet (that is 0570 T6), but
	// doctor must read brief, profile and next-session from the Engram store.
	if !strings.Contains(out.String(), "ok 8 ") || !strings.Contains(out.String(), "ok 14 ") {
		t.Fatalf("doctor did not read brief and next-session from the project store: code=%d\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	if strings.Contains(out.String(), "could not read the project state") {
		t.Errorf("doctor reported a project-store failure:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	code = RunClean(root, []string{"--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("clean code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	code = RunCheck(root, []string{"--run", "echo ok", "--no-review", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("check --run code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(root, "odd")); !os.IsNotExist(err) {
		t.Errorf("a read or maintenance command wrote odd/ into the worktree (err %v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "brief.md")); !os.IsNotExist(err) {
		t.Errorf("a read or maintenance command wrote brief.md into the worktree (err %v)", err)
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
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
