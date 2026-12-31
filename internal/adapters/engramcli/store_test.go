package engramcli_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/engramcli"
)

func encoded(content string) string {
	return "odachi-doc/v1:" + base64.StdEncoding.EncodeToString([]byte(content))
}

// fakeRunner records every engram invocation and answers from its hooks.
type fakeRunner struct {
	calls  [][]string
	dirs   []string
	saved  []map[string]string
	export func(path string) error
	runErr error
}

func (f *fakeRunner) Run(dir string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string(nil), args...))
	f.dirs = append(f.dirs, dir)
	if f.runErr != nil {
		return nil, f.runErr
	}
	if len(args) == 0 {
		return []byte("ok\n"), nil
	}
	switch args[0] {
	case "save":
		flags := map[string]string{}
		for i := 3; i+1 < len(args); i += 2 {
			flags[args[i]] = args[i+1]
		}
		f.saved = append(f.saved, map[string]string{
			"topic": flags["--topic"], "title": args[1], "content": args[2], "type": flags["--type"], "project": flags["--project"],
		})
		return []byte("Memory saved\n"), nil
	case "export":
		if f.export != nil {
			if err := f.export(args[1]); err != nil {
				return nil, err
			}
			return nil, nil
		}
		observations := make([]map[string]string, 0, len(f.saved))
		for _, doc := range f.saved {
			observations = append(observations, map[string]string{
				"title": doc["title"], "type": doc["type"], "content": doc["content"],
				"project": doc["project"], "scope": "project", "topic_key": doc["topic"],
			})
		}
		body, err := json.Marshal(map[string]any{"observations": observations})
		if err != nil {
			return nil, err
		}
		return nil, os.WriteFile(args[1], body, 0o644)
	}
	return []byte("ok\n"), nil
}

func store(runner engramcli.Runner) engramcli.Store {
	return engramcli.Store{Project: "odachi", Dir: "/proyecto", Runner: runner}
}

// TestSaveSendsProjectTopicAndScopeToEngram pins the exact CLI contract: the
// document is saved under the project, as a project-scoped memory, with its
// topic key, so Engram upserts the same document instead of piling copies.
func TestSaveSendsProjectTopicAndScopeToEngram(t *testing.T) {
	runner := &fakeRunner{}
	err := store(runner).Save("odachi/file/brief.md", "odachi brief", "architecture", "line one\nline two\n")
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if len(runner.calls) != 1 {
		t.Fatalf("engram called %d times, want 1", len(runner.calls))
	}
	got := runner.calls[0]
	want := []string{
		"save", "odachi brief", encoded("line one\nline two\n"),
		"--project", "odachi", "--scope", "project", "--type", "architecture",
		"--topic", "odachi/file/brief.md",
	}
	if !slices.Equal(got, want) {
		t.Errorf("engram args = %q, want %q", got, want)
	}
	if runner.dirs[0] != "/proyecto" {
		t.Errorf("engram dir = %q, want /proyecto", runner.dirs[0])
	}
}

// TestSaveRefusesATopicOutsideTheOdachiPrefix: a document whose topic is not
// under odachi/ would be indistinguishable from the project's own memories, so
// the adapter refuses it before invoking the CLI.
func TestSaveRefusesATopicOutsideTheOdachiPrefix(t *testing.T) {
	runner := &fakeRunner{}
	err := store(runner).Save("feature/task", "title", "architecture", "content")
	if err == nil {
		t.Fatal("Save accepted a topic outside odachi/")
	}
	if !strings.Contains(err.Error(), "odachi/") || !strings.Contains(err.Error(), "feature/task") {
		t.Errorf("error = %q, want it to name the prefix and the topic", err)
	}
	if len(runner.calls) != 0 {
		t.Errorf("engram was called for a refused topic: %v", runner.calls)
	}
}

// TestDocumentsReadsFullContentFromExportAcrossOdachiTopics: an export carries
// every observation of the project; the adapter keeps only this project's
// odachi/ documents, preserves their full content and order, and never leaks
// another topic or another project.
func TestDocumentsReadsFullContentFromExportAcrossOdachiTopics(t *testing.T) {
	runner := &fakeRunner{export: func(path string) error {
		body := `{
  "observations": [
    {"id": 3, "title": "odachi task", "type": "architecture", "content": "` + encoded("second\nline\n") + `", "project": "odachi", "scope": "project", "topic_key": "odachi/file/odd/tasks/0001-a.md"},
    {"id": 2, "title": "odachi brief", "type": "architecture", "content": "` + encoded("the whole brief\n") + `", "project": "odachi", "scope": "project", "topic_key": "odachi/file/brief.md"},
    {"id": 4, "title": "memory", "type": "discovery", "content": "a lesson", "project": "odachi", "scope": "project", "topic_key": "session-summary"},
    {"id": 5, "title": "other project", "type": "architecture", "content": "` + encoded("other") + `", "project": "gentle-ai", "scope": "project", "topic_key": "odachi/file/brief.md"}
  ]
}`
		return os.WriteFile(path, []byte(body), 0o644)
	}}

	docs, err := store(runner).Documents()
	if err != nil {
		t.Fatalf("Documents: %v", err)
	}
	if len(docs) != 2 {
		t.Fatalf("Documents = %d docs, want 2: %+v", len(docs), docs)
	}
	if docs[0].Topic != "odachi/file/brief.md" || docs[0].Content != "the whole brief\n" || docs[0].Type != "architecture" || docs[0].Title != "odachi brief" {
		t.Errorf("docs[0] = %+v", docs[0])
	}
	if docs[1].Topic != "odachi/file/odd/tasks/0001-a.md" || docs[1].Content != "second\nline\n" {
		t.Errorf("docs[1] = %+v", docs[1])
	}
	if len(runner.calls) != 1 || runner.calls[0][0] != "export" {
		t.Fatalf("engram args = %v, want one export call", runner.calls)
	}
	if !slices.Contains(runner.calls[0], "odachi") || !slices.Contains(runner.calls[0], "--project") {
		t.Errorf("export did not name the project: %v", runner.calls[0])
	}
	if runner.dirs[0] != "/proyecto" {
		t.Errorf("export dir = %q, want /proyecto", runner.dirs[0])
	}
}

// TestGetFindsOneDocumentOrReportsAbsent: Get is the per-topic lookup the
// project store uses; an unknown topic is absent, not an error.
func TestGetFindsOneDocumentOrReportsAbsent(t *testing.T) {
	runner := &fakeRunner{export: func(path string) error {
		body := `{"observations":[{"title":"fence","type":"architecture","content":"` + encoded("rules\n") + `","project":"odachi","topic_key":"odachi/file/odd/fence.toml"}]}`
		return os.WriteFile(path, []byte(body), 0o644)
	}}
	doc, ok, err := store(runner).Get("odachi/file/odd/fence.toml")
	if err != nil || !ok || doc.Content != "rules\n" {
		t.Fatalf("Get(fence) = %+v, %v, %v; want the fence content", doc, ok, err)
	}
	if _, ok, err := store(runner).Get("odachi/file/brief.md"); err != nil || ok {
		t.Fatalf("Get(missing) = ok %v, err %v; want absent, nil", ok, err)
	}
}

// TestDocumentsReportsAnEngramFailure: a failed CLI call is an error that
// names Engram, never an empty success that would look like a fresh project.
func TestDocumentsReportsAnEngramFailure(t *testing.T) {
	runner := &fakeRunner{runErr: fmt.Errorf("engram: database is locked")}
	docs, err := store(runner).Documents()
	if err == nil {
		t.Fatalf("Documents with a failing CLI = %d docs, nil error", len(docs))
	}
	if !strings.Contains(err.Error(), "engram") || !strings.Contains(err.Error(), "database is locked") {
		t.Errorf("error = %q, want it to name engram and the CLI failure", err)
	}
}

// TestSaveChunksALargeDocumentAndDocumentsReassemblesIt: a document larger than
// one CLI argument (a real brief is hundreds of KB) is split into bounded chunk
// observations plus a manifest, and Documents joins the chunks back exactly.
func TestSaveChunksALargeDocumentAndDocumentsReassemblesIt(t *testing.T) {
	runner := &fakeRunner{}
	content := strings.Repeat("abcdefghij", 3500) + "\n"
	if err := store(runner).Save("odachi/file/brief.md", "odachi brief", "architecture", content); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if len(runner.calls) != 4 {
		t.Fatalf("engram saves = %d, want 3 chunks and a manifest: %v", len(runner.calls), runner.calls)
	}
	wantTopics := []string{
		"odachi/file/brief.md#part-0001",
		"odachi/file/brief.md#part-0002",
		"odachi/file/brief.md#part-0003",
		"odachi/file/brief.md",
	}
	for i, want := range wantTopics {
		if runner.saved[i]["topic"] != want {
			t.Errorf("save %d topic = %q, want %q", i, runner.saved[i]["topic"], want)
		}
		if len(runner.saved[i]["content"]) > 16000 {
			t.Errorf("chunk %d carries %d bytes, over the 16000 argument bound", i, len(runner.saved[i]["content"]))
		}
	}
	if !strings.HasPrefix(runner.saved[3]["content"], "odachi-doc/v1:") {
		t.Errorf("manifest content = %q, want the document envelope", runner.saved[3]["content"])
	}

	docs, err := store(runner).Documents()
	if err != nil {
		t.Fatalf("Documents: %v", err)
	}
	if len(docs) != 1 {
		t.Fatalf("Documents = %d docs, want 1: %+v", len(docs), docs)
	}
	if docs[0].Topic != "odachi/file/brief.md" || docs[0].Content != content {
		t.Errorf("reassembled doc topic=%q len=%d, want topic odachi/file/brief.md and len %d", docs[0].Topic, len(docs[0].Content), len(content))
	}
}

// TestSaveShrinkingDocumentIgnoresOldChunks: after a large document shrinks to
// one argument, the stale chunk observations left in Engram are ignored and the
// new bytes win.
func TestSaveShrinkingDocumentIgnoresOldChunks(t *testing.T) {
	runner := &fakeRunner{}
	s := store(runner)
	if err := s.Save("odachi/file/brief.md", "odachi brief", "architecture", strings.Repeat("x", 30000)); err != nil {
		t.Fatalf("large Save: %v", err)
	}
	if err := s.Save("odachi/file/brief.md", "odachi brief", "architecture", "small\n"); err != nil {
		t.Fatalf("small Save: %v", err)
	}
	docs, err := s.Documents()
	if err != nil {
		t.Fatalf("Documents: %v", err)
	}
	if len(docs) != 1 || docs[0].Content != "small\n" {
		t.Errorf("Documents = %+v, want the small content", docs)
	}
}

// TestProjectNameNormalizesTheGitRemote: Engram keys project memory by the
// normalized repository name, so odachi uses the same rule for every CLI call.
func TestProjectNameNormalizesTheGitRemote(t *testing.T) {
	cases := []struct {
		remote string
		dir    string
		want   string
	}{
		{"https://github.com/Biggs-100/Odachi.git", "/x", "odachi"},
		{"git@github.com:Biggs-100/Odachi.git", "/x", "odachi"},
		{"https://github.com/Biggs-100/Odachi/", "/x", "odachi"},
		{"", "/work/My Project", "my project"},
	}
	for _, c := range cases {
		if got := engramcli.ProjectName(c.remote, c.dir); got != c.want {
			t.Errorf("ProjectName(%q, %q) = %q, want %q", c.remote, c.dir, got, c.want)
		}
	}
}

// TestStoreRoundTripWithRealEngramCLI exercises the real binary against an
// isolated data directory when the machine has Engram installed.
func TestStoreRoundTripWithRealEngramCLI(t *testing.T) {
	if _, err := exec.LookPath("engram"); err != nil {
		t.Skip("engram CLI is not on PATH on this machine; install engram to run the real-CLI round trip (the fake runner tests cover the adapter)")
	}
	t.Setenv("ENGRAM_DATA_DIR", t.TempDir())
	s := engramcli.Store{Project: "odachi-engramcli-test", Dir: t.TempDir()}
	if err := s.Save("odachi/file/brief.md", "odachi brief", "architecture", "line one\nline two\n"); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := s.Save("odachi/file/brief.md", "odachi brief", "architecture", "updated\n"); err != nil {
		t.Fatalf("Save update: %v", err)
	}
	doc, ok, err := s.Get("odachi/file/brief.md")
	if err != nil || !ok {
		t.Fatalf("Get = %+v, %v, %v", doc, ok, err)
	}
	if doc.Content != "updated\n" {
		t.Errorf("content = %q, want the upserted value", doc.Content)
	}
	docs, err := s.Documents()
	if err != nil || len(docs) != 1 || docs[0].Topic != "odachi/file/brief.md" {
		t.Errorf("Documents = %+v, %v; want one document", docs, err)
	}
	_ = filepath.Separator
}
