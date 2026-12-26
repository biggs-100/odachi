package designserver

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The watcher polls design/system.html too: the system board is the first board
// of the canvas and must reload live when sync rewrites it.
func TestTheWatcherAnnouncesTheSystemBoard(t *testing.T) {
	root := project(t)
	system := filepath.Join(root, "design", "system.html")
	if err := os.WriteFile(system, []byte("<h1>tokens</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := New(Options{Dir: root, Canvas: []byte("canvas")})
	server.changed() // seed: the first look records what is already there

	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(system, later, later); err != nil {
		t.Fatal(err)
	}
	moved := server.changed()
	if !strings.Contains(strings.Join(moved, ","), "system.html") {
		t.Errorf("moved = %v, want the system board change", moved)
	}
}

// A system board created after the canvas opened (for example by
// `odachi design sync`) is announced like any other first appearance.
func TestTheWatcherAnnouncesACreatedSystemBoard(t *testing.T) {
	root := project(t)
	server := New(Options{Dir: root, Canvas: []byte("canvas")})
	server.changed() // seed: no system board yet

	if err := os.WriteFile(filepath.Join(root, "design", "system.html"), []byte("<h1>tokens</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	moved := server.changed()
	if !strings.Contains(strings.Join(moved, ","), "system.html") {
		t.Errorf("moved = %v, want the new system board", moved)
	}
}

// A canvas can open before design/ exists: the first look still counts as
// seeding, so a design folder and system board created later are announced.
func TestTheWatcherAnnouncesASystemBoardCreatedAfterAnEmptyProject(t *testing.T) {
	root := t.TempDir()
	server := New(Options{Dir: root, Canvas: []byte("canvas")})
	if moved := server.changed(); len(moved) != 0 {
		t.Errorf("the first poll on an empty project announced %v", moved)
	}

	designDir := filepath.Join(root, "design")
	if err := os.MkdirAll(designDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(designDir, "system.html"), []byte("<h1>tokens</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if moved := server.changed(); !strings.Contains(strings.Join(moved, ","), "system.html") {
		t.Errorf("moved = %v, want the new system board", moved)
	}
}

// A system board that already existed when the canvas connected is not a change:
// the first poll records it silently so the canvas does not reload it on connect.
func TestTheFirstWatcherPollDoesNotAnnounceAnExistingSystemBoard(t *testing.T) {
	root := project(t)
	system := filepath.Join(root, "design", "system.html")
	if err := os.WriteFile(system, []byte("<h1>tokens</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := New(Options{Dir: root, Canvas: []byte("canvas")})
	if moved := server.changed(); strings.Contains(strings.Join(moved, ","), "system.html") {
		t.Errorf("the first poll announced an existing system board: %v", moved)
	}

	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(system, later, later); err != nil {
		t.Fatal(err)
	}
	if moved := server.changed(); !strings.Contains(strings.Join(moved, ","), "system.html") {
		t.Errorf("moved = %v, want the system board change", moved)
	}
}

// The system board gets only the Shift+Esc bridge: it takes no comments, so it
// must not carry the picker that would turn its clicks into comments.
func TestTheSystemBoardCarriesTheBlurBridgeAndNotThePicker(t *testing.T) {
	root := project(t)
	if err := os.WriteFile(filepath.Join(root, "design", "system.html"), []byte("<!doctype html><body><h1>tokens</h1></body>"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	body := getText(t, base+"/system")
	for _, want := range []string{"odachi:blur", "event.shiftKey", "</body>"} {
		if !strings.Contains(body, want) {
			t.Errorf("the system board does not carry %q: %q", want, body)
		}
	}
	for _, forbidden := range []string{"odachi:pick", "odachi:measured", "odachi:quality"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("the system board carries the picker %q: %q", forbidden, body)
		}
	}
}

// A resolved comment can be put back to open from the canvas, and reopening
// keeps every other field of the entry.
func TestResolvedCommentCanBeReopened(t *testing.T) {
	t.Setenv("OPENCODE_SESSION_ID", "session-test")
	root := project(t)
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/comments", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"h1","excerpt":"Ship faster","comment":"shorter","send":true}`))
	if err != nil {
		t.Fatalf("POST comment: %v", err)
	}
	raw, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST comment = %d, want 201", response.StatusCode)
	}
	var created struct {
		ID        string  `json:"id"`
		CreatedAt string  `json:"createdAt"`
		SentAt    *string `json:"sentAt"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("decode created comment: %v", err)
	}
	if created.SentAt == nil || *created.SentAt == "" {
		t.Fatalf("the comment was not sent: %+v", created)
	}

	resolve, err := http.Post(base+"/api/design/pricing/comments/"+created.ID, "application/json", nil)
	if err != nil {
		t.Fatalf("POST resolve: %v", err)
	}
	_ = resolve.Body.Close()
	if resolve.StatusCode != http.StatusOK {
		t.Fatalf("POST resolve = %d, want 200", resolve.StatusCode)
	}

	reopen, err := http.Post(base+"/api/design/pricing/comments/"+created.ID+"/reopen", "application/json", nil)
	if err != nil {
		t.Fatalf("POST reopen: %v", err)
	}
	_ = reopen.Body.Close()
	if reopen.StatusCode != http.StatusOK {
		t.Fatalf("POST reopen = %d, want 200", reopen.StatusCode)
	}

	var design Design
	get(t, base+"/api/design/pricing", &design)
	if len(design.Comments.Comments) != 1 {
		t.Fatalf("comments = %+v", design.Comments.Comments)
	}
	comment := design.Comments.Comments[0]
	if comment.Status != "open" || comment.ResolvedAt != nil {
		t.Errorf("the comment was not reopened: %+v", comment)
	}
	if comment.CreatedAt != created.CreatedAt || comment.Comment != "shorter" {
		t.Errorf("reopening changed another field: %+v", comment)
	}
	if comment.SentAt == nil || *comment.SentAt != *created.SentAt {
		t.Errorf("reopening changed sentAt: got %v, want %q", comment.SentAt, *created.SentAt)
	}

	missing, err := http.Post(base+"/api/design/pricing/comments/nope/reopen", "application/json", nil)
	if err != nil {
		t.Fatalf("POST reopen missing: %v", err)
	}
	_ = missing.Body.Close()
	if missing.StatusCode != http.StatusNotFound {
		t.Errorf("reopen of an unknown comment = %d, want 404", missing.StatusCode)
	}
}

// The screenshot route serves only a bare image name from the design's own
// .screenshots folder: no traversal, no symlink escape and no other type.
func TestTheScreenshotRouteServesOnlyBareImagesInsideTheDesign(t *testing.T) {
	root := project(t)
	shots := filepath.Join(root, "design", "pricing", ".screenshots")
	if err := os.MkdirAll(shots, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shots, "abcd1234.png"), []byte("\x89PNG\r\n\x1a\nimage"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shots, "notes.txt"), []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.png"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	base := canvas(t, root)

	response, err := http.Get(base + "/api/design/pricing/screenshots/abcd1234.png")
	if err != nil {
		t.Fatalf("GET screenshot: %v", err)
	}
	body, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || string(body) != "\x89PNG\r\n\x1a\nimage" {
		t.Errorf("GET screenshot = %d %q, want 200 with the stored bytes", response.StatusCode, body)
	}
	if got := response.Header.Get("Content-Type"); got != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", got)
	}

	for _, name := range []string{"notes.txt", ".hidden.png", "missing.png", "..%2F..%2Fsecret.png"} {
		response, err := http.Get(base + "/api/design/pricing/screenshots/" + name)
		if err != nil {
			t.Fatalf("GET %s: %v", name, err)
		}
		_ = response.Body.Close()
		if response.StatusCode == http.StatusOK {
			t.Errorf("GET %s answered 200, want a refusal", name)
		}
	}
}

// A symlink inside .screenshots that points outside the design is refused;
// the test skips, not logs, on a machine where symlinks are unavailable.
func TestTheScreenshotRouteRefusesASymlinkThatLeavesTheDesign(t *testing.T) {
	root := project(t)
	shots := filepath.Join(root, "design", "pricing", ".screenshots")
	if err := os.MkdirAll(shots, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.png"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "secret.png"), filepath.Join(shots, "evil.png")); err != nil {
		t.Skipf("symlinks are unavailable here: %v", err)
	}

	base := canvas(t, root)
	response, err := http.Get(base + "/api/design/pricing/screenshots/evil.png")
	if err != nil {
		t.Fatalf("GET evil.png: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode == http.StatusOK {
		t.Error("GET evil.png answered 200, want a refusal")
	}
}
