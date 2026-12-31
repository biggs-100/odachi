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
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/store"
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

// TestNewRepositoryStoresItsPlanningDocsOutsideTheRepo: start, plan and ask keep
// brief, fence and profile in the project store while task documents stay in
// the repository's odd/tasks folder, readable without odachi.
func TestNewRepositoryStoresItsPlanningDocsOutsideTheRepo(t *testing.T) {
	root := newBaseRepo(t, true)
	backend := newMemBackend()
	cache := filepath.Join(StoreRoot(root), projectstate.CacheDirName)
	previous := newProjectState
	newProjectState = func(dir, storeRoot string) *projectstate.Store {
		return projectstate.New(backend, cache)
	}
	t.Cleanup(func() { newProjectState = previous })
	// Detection is not bypassed: after the first start odd/tasks exists and the
	// repository must still route the rest of its state to the external store.
	t.Setenv("ODACHI_PROJECT_STORE", "")

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if Disk(root).docs == nil {
		t.Fatal("after start, a repository with odd/tasks was treated as legacy")
	}
	for _, rel := range []string{"brief.md", "odd/fence.toml", "odd/profile.toml"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s was written into the worktree (err %v)", rel, err)
		}
	}
	for _, topic := range []string{"odachi/file/brief.md", "odachi/file/odd/fence.toml"} {
		if _, ok := backend.docs[topic]; !ok {
			t.Errorf("Engram backend has no %s", topic)
		}
	}
	if _, ok := backend.docs["odachi/file/odd/profile.toml"]; ok {
		t.Error("the profile was stored in the project Engram store")
	}
	taskFiles, err := filepath.Glob(filepath.Join(root, "odd", "tasks", "*.md"))
	if err != nil || len(taskFiles) != 1 {
		t.Fatalf("task documents in the repository = %v (err %v), want one", taskFiles, err)
	}
	taskPath := taskFiles[0]

	var out, errOut bytes.Buffer
	code = RunPlan(root, []string{"Add the next step", "--req", "R1", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("plan add code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	updated, err := os.ReadFile(taskPath)
	if err != nil || !strings.Contains(string(updated), "Add the next step") {
		t.Errorf("repository task doc did not receive the new step (%v):\n%s", err, updated)
	}

	out.Reset()
	errOut.Reset()
	code = RunAsk(root, []string{"--craft", "kept tasks in the repo", "--because", "readable without odachi", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("ask code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	updated, _ = os.ReadFile(taskPath)
	if !strings.Contains(string(updated), "kept tasks in the repo") {
		t.Errorf("repository task doc did not receive the craft decision:\n%s", updated)
	}

	out.Reset()
	errOut.Reset()
	head := baseGit(t, root, "rev-parse", "HEAD")
	code = RunPlan(root, []string{"--done", "T1", "--commit", head, "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("plan done code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	joined := out.String() + errOut.String()
	if strings.Contains(joined, "could not stage") || !strings.Contains(joined, "the task doc is staged") {
		t.Errorf("plan done did not stage the repository task doc:\n%s", joined)
	}
	for topic := range backend.docs {
		if strings.HasPrefix(topic, "odachi/file/odd/tasks/") {
			t.Errorf("task document was stored in Engram: %s", topic)
		}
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
	if taskFiles, err := filepath.Glob(filepath.Join(root, "odd", "tasks", "*.md")); err != nil || len(taskFiles) != 1 {
		t.Fatalf("repository task documents = %v (err %v), want one", taskFiles, err)
	}
	for topic := range backend.docs {
		if strings.HasPrefix(topic, "odachi/file/odd/tasks/") {
			t.Errorf("task document was stored in Engram: %s", topic)
		}
	}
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
	if _, err := os.Stat(filepath.Join(root, "brief.md")); !os.IsNotExist(err) {
		t.Errorf("a read or maintenance command wrote brief.md into the worktree (err %v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "proof")); !os.IsNotExist(err) {
		t.Errorf("check --run wrote proof/ into the worktree (err %v)", err)
	}
	proofEntries, err := os.ReadDir(filepath.Join(StoreRoot(root), store.Proof))
	if err != nil || len(proofEntries) == 0 {
		t.Errorf("the proof was not stored in the clone store: %v (err %v)", proofEntries, err)
	}
	out.Reset()
	errOut.Reset()
	code = RunResume(root, nil, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "proof: tree ") {
		t.Errorf("resume did not read the proof from the clone store: code=%d\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(root, "odd", "fence.toml")); !os.IsNotExist(err) {
		t.Errorf("a read or maintenance command wrote odd/fence.toml into the worktree (err %v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "odd", "profile.toml")); !os.IsNotExist(err) {
		t.Errorf("a read or maintenance command wrote odd/profile.toml into the worktree (err %v)", err)
	}
}

// TestProfileLivesInTheHomeAndReviewChecksInEngram: start writes no project
// profile, level --to updates the user's ~/.odachi/profile.toml, and the
// project's declared review checks live in the Engram project store.
func TestProfileLivesInTheHomeAndReviewChecksInEngram(t *testing.T) {
	root := newBaseRepo(t, true)
	backend := newMemBackend()
	cache := filepath.Join(StoreRoot(root), projectstate.CacheDirName)
	previous := newProjectState
	newProjectState = func(dir, storeRoot string) *projectstate.Store {
		return projectstate.New(backend, cache)
	}
	t.Cleanup(func() { newProjectState = previous })
	t.Setenv("ODACHI_PROJECT_STORE", "engram")
	home := t.TempDir()
	previousHome := HomeDir
	HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { HomeDir = previousHome })

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	globalProfile := filepath.Join(home, ".odachi", "profile.toml")
	if _, err := os.Stat(globalProfile); !os.IsNotExist(err) {
		t.Errorf("start created a global profile (err %v)", err)
	}
	if _, ok := backend.docs["odachi/file/odd/profile.toml"]; ok {
		t.Error("start stored the profile in Engram")
	}
	if _, err := os.Stat(filepath.Join(root, "odd", "profile.toml")); !os.IsNotExist(err) {
		t.Errorf("start wrote odd/profile.toml in the worktree (err %v)", err)
	}

	var out, errOut bytes.Buffer
	code = RunLevel(root, []string{"--to", "senior", "--json"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("level --to code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(globalProfile)
	if err != nil || !strings.Contains(string(data), `name         = "senior"`) {
		t.Fatalf("global profile after level --to = %q, %v; want senior", data, err)
	}
	if _, err := os.Stat(filepath.Join(root, "odd", "profile.toml")); !os.IsNotExist(err) {
		t.Errorf("level --to wrote odd/profile.toml in the worktree (err %v)", err)
	}
	if _, ok := backend.docs["odachi/file/odd/profile.toml"]; ok {
		t.Error("level --to stored the profile in Engram")
	}
	loaded, loadCode, loadMessage := LoadProfile(root, "test")
	if loadCode != 0 || loaded == nil || loaded.Name != "senior" {
		t.Fatalf("LoadProfile = %+v, code %d, %q; want the senior global profile", loaded, loadCode, loadMessage)
	}

	files := Disk(root)
	reviewBody := "schema = 11\nmode = \"on\"\n[[check]]\nname = \"lint\"\ncommand = \"echo ok\"\nseverity = \"CRITICAL\"\nremedy = \"fix it\"\n"
	if err := files.Write(filepath.Join(root, "odd", "review.toml"), []byte(reviewBody)); err != nil {
		t.Fatalf("write review.toml: %v", err)
	}
	if _, ok := backend.docs["odachi/file/odd/review.toml"]; !ok {
		t.Error("the project review checks were not stored in Engram")
	}
	if _, err := os.Stat(filepath.Join(root, "odd", "review.toml")); !os.IsNotExist(err) {
		t.Errorf("odd/review.toml was written in the worktree (err %v)", err)
	}
	out.Reset()
	errOut.Reset()
	code = RunReviewChecks(root, []string{"status", "--json"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "lint") {
		t.Fatalf("review checks status did not read the checks from Engram: code=%d\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
}

// TestExternalInitLeavesTheRepositoryCleanAndInstallsFullGuidance: init in an
// external-store repository writes no AGENTS.md, .gitignore or .gitattributes,
// keeps project review config in Engram, and installs the full odachi rules in
// the chosen client's user-level instruction file.
func TestExternalInitLeavesTheRepositoryCleanAndInstallsFullGuidance(t *testing.T) {
	root := newBaseRepo(t, false)
	backend := newMemBackend()
	cache := filepath.Join(StoreRoot(root), projectstate.CacheDirName)
	previous := newProjectState
	newProjectState = func(dir, storeRoot string) *projectstate.Store {
		return projectstate.New(backend, cache)
	}
	t.Cleanup(func() { newProjectState = previous })
	t.Setenv("ODACHI_PROJECT_STORE", "engram")
	home := t.TempDir()
	previousHome := HomeDir
	HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { HomeDir = previousHome })
	t.Setenv("ODACHI_HOME", filepath.Join(home, ".odachi"))

	var out, errOut bytes.Buffer
	code := RunInit(root, []string{"--agents", "opencode", "--skills", "home", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("init code = %d, want 0\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	for _, rel := range []string{"AGENTS.md", ".gitignore", ".gitattributes", "odd/review.toml", "odd/profile.toml", ".agents"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s was written into the worktree during init (err %v)", rel, err)
		}
	}
	if _, ok := backend.docs["odachi/file/odd/review.toml"]; !ok {
		t.Errorf("init did not store the project review config in Engram: %v", keys(backend.docs))
	}
	if _, ok := backend.docs["odachi/file/odd/profile.toml"]; ok {
		t.Error("init stored a project profile in Engram")
	}

	data, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "AGENTS.md"))
	if err != nil {
		t.Fatalf("read global runtime file: %v", err)
	}
	for _, want := range []string{
		persona.RuntimeBegin, "odachi runtime (OpenCode)",
		"# Project rules (odachi)", "Four hard rules", "## The six verbs", "## How you speak",
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("global runtime file does not carry %q:\n%s", want, data)
		}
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
