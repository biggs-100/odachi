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

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// serveCanvas starts a real canvas on a loopback port and keeps the server
// handle, so a test can ask the watcher directly.
func serveCanvas(t *testing.T, root string) (*Server, string) {
	t.Helper()
	server := New(Options{Dir: root, Canvas: []byte("<!doctype html><title>canvas</title>")})
	_, url, err := server.Listen(0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	return server, strings.TrimSuffix(url, "/")
}

// Implement this from the canvas writes the same handoff state the command
// writes (chosen, sent, sentAt, updatedAt, feature, note) and logs the choice
// in the linked feature document.
func TestTheCanvasRecordsAHandoffDecision(t *testing.T) {
	root := project(t)
	manifest := `{"title":"Pricing page","brief":"b","feature":"odd/tasks/pricing.md","artboards":[{"file":"01-a.html","title":"A","tradeoff":"dense","width":1440,"height":900}]}`
	if err := os.WriteFile(filepath.Join(root, "design", "pricing", "design.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "odd", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	feature := filepath.Join(root, "odd", "tasks", "pricing.md")
	if err := os.WriteFile(feature, []byte("# pricing\n\n## History\nL1 · \"start\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/handoff", "application/json", strings.NewReader(`{"file":"01-a.html","note":"only the hero"}`))
	if err != nil {
		t.Fatalf("POST handoff: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST handoff = %d, want 200", response.StatusCode)
	}

	var design Design
	get(t, base+"/api/design/pricing", &design)
	entry := design.Handoffs.Handoffs["01-a.html"]
	if design.Handoffs.Chosen != "01-a.html" || entry.Status != domain.HandoffSent {
		t.Fatalf("handoffs = %+v", design.Handoffs)
	}
	if entry.SentAt == "" || entry.UpdatedAt == "" || entry.Feature != "odd/tasks/pricing.md" || entry.Note != "only the hero" {
		t.Errorf("handoff entry = %+v", entry)
	}
	raw, err := os.ReadFile(feature)
	if err != nil {
		t.Fatal(err)
	}
	if want := `L2 · "design/pricing/01-a.html chosen for this feature; it is the only artboard"`; !strings.Contains(string(raw), want) {
		t.Errorf("the feature document does not carry %s:\n%s", want, raw)
	}

	// An artboard the manifest does not list is refused and writes nothing.
	before, err := os.ReadFile(filepath.Join(root, "design", "pricing", "handoffs.json"))
	if err != nil {
		t.Fatal(err)
	}
	response, err = http.Post(base+"/api/design/pricing/handoff", "application/json", strings.NewReader(`{"file":"nope.html"}`))
	if err != nil {
		t.Fatalf("POST bad handoff: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("POST unknown artboard = %d, want 400", response.StatusCode)
	}
	after, _ := os.ReadFile(filepath.Join(root, "design", "pricing", "handoffs.json"))
	if string(before) != string(after) {
		t.Error("a refused handoff changed handoffs.json")
	}
}

// A feature link outside odd/tasks/ is refused before anything is written.
func TestTheCanvasHandoffRefusesAFeatureOutsideOddTasks(t *testing.T) {
	root := project(t)
	manifest := `{"title":"Pricing page","brief":"b","feature":"scripts/run.md","artboards":[{"file":"01-a.html","title":"A","tradeoff":"dense","width":1440,"height":900}]}`
	if err := os.WriteFile(filepath.Join(root, "design", "pricing", "design.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/handoff", "application/json", strings.NewReader(`{"file":"01-a.html"}`))
	if err != nil {
		t.Fatalf("POST handoff: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("POST handoff with a bad feature = %d, want 400", response.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(root, "design", "pricing", "handoffs.json")); !os.IsNotExist(err) {
		t.Errorf("a refused handoff wrote handoffs.json (stat err = %v)", err)
	}
}

// Implement only this saves a part, queues it through the existing design queue
// when a session is open, lists it in the design payload, and can be resolved and
// reopened without losing its other fields.
func TestTheCanvasRecordsAndResolvesParts(t *testing.T) {
	t.Setenv("OPENCODE_SESSION_ID", "s1")
	root := project(t)
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/parts", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"h1","excerpt":"Ship faster","note":"only the title","send":true}`))
	if err != nil {
		t.Fatalf("POST part: %v", err)
	}
	raw, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST part = %d: %s", response.StatusCode, raw)
	}
	var created domain.Part
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("decode part: %v", err)
	}
	if created.ID == "" || created.Status != domain.PartStatusOpen || created.Note != "only the title" || created.SentAt == nil {
		t.Fatalf("created part = %+v", created)
	}

	queue := filepath.Join(root, ".git", "odachi", "design-queue")
	entries, err := os.ReadDir(queue)
	if err != nil || len(entries) != 1 {
		t.Fatalf("queue entries = %v (%v), want 1", entries, err)
	}
	queued, err := os.ReadFile(filepath.Join(queue, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if want := "Design part on design/pricing/01-a.html (h1): only the title"; !strings.Contains(string(queued), want) {
		t.Errorf("queued message does not carry %q:\n%s", want, queued)
	}
	if want := "queue-" + created.ID + ".json"; entries[0].Name() != want {
		t.Errorf("queue file = %q, want %q", entries[0].Name(), want)
	}

	var design Design
	get(t, base+"/api/design/pricing", &design)
	if len(design.Parts.Parts) != 1 || design.Parts.Parts[0].ID != created.ID {
		t.Fatalf("design parts = %+v", design.Parts.Parts)
	}

	response, err = http.Post(base+"/api/design/pricing/parts/"+created.ID, "application/json", nil)
	if err != nil {
		t.Fatalf("POST resolve part: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST resolve part = %d, want 200", response.StatusCode)
	}
	get(t, base+"/api/design/pricing", &design)
	part := design.Parts.Parts[0]
	if part.Status != domain.PartStatusResolved || part.ResolvedAt == nil || part.SentAt == nil || *part.SentAt != *created.SentAt {
		t.Errorf("resolved part = %+v", part)
	}
	if part.Note != "only the title" || part.Excerpt != "Ship faster" {
		t.Errorf("resolving changed a field: %+v", part)
	}

	response, err = http.Post(base+"/api/design/pricing/parts/"+created.ID+"/reopen", "application/json", nil)
	if err != nil {
		t.Fatalf("POST reopen part: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST reopen part = %d, want 200", response.StatusCode)
	}
	get(t, base+"/api/design/pricing", &design)
	part = design.Parts.Parts[0]
	if part.Status != domain.PartStatusOpen || part.ResolvedAt != nil || part.SentAt == nil || *part.SentAt != *created.SentAt {
		t.Errorf("reopened part = %+v", part)
	}

	for _, suffix := range []string{"/parts/nope", "/parts/nope/reopen"} {
		response, err = http.Post(base+"/api/design/pricing"+suffix, "application/json", nil)
		if err != nil {
			t.Fatalf("POST %s: %v", suffix, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusNotFound {
			t.Errorf("POST %s = %d, want 404", suffix, response.StatusCode)
		}
	}
}

// Without a session a part is saved unsent, with the default note when the
// text field is empty; a part without its artboard or element is refused.
func TestAPartWithoutASessionIsSavedUnsent(t *testing.T) {
	t.Setenv("OPENCODE_SESSION_ID", "")
	root := project(t)
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/parts", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"h1","send":true}`))
	if err != nil {
		t.Fatalf("POST part: %v", err)
	}
	raw, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST part = %d: %s", response.StatusCode, raw)
	}
	var created domain.Part
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("decode part: %v", err)
	}
	if created.SentAt != nil {
		t.Errorf("a part without a session was marked sent: %+v", created)
	}
	if created.Note != "Implement only this element." {
		t.Errorf("note = %q, want the default", created.Note)
	}
	if _, err := os.Stat(filepath.Join(root, ".git", "odachi", "design-queue")); !os.IsNotExist(err) {
		t.Errorf("a canvas with no session wrote a queue: %v", err)
	}

	response, err = http.Post(base+"/api/design/pricing/parts", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"   ","note":"x"}`))
	if err != nil {
		t.Fatalf("POST empty selector: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("POST part without a selector = %d, want 400", response.StatusCode)
	}
}

// parts.json is watched like comments and handoffs: creating or changing it is
// announced as "parts", so the canvas refreshes the Parts tab live.
func TestTheWatcherAnnouncesParts(t *testing.T) {
	root := project(t)
	server := New(Options{Dir: root, Canvas: []byte("canvas")})
	server.changed() // seed

	path := filepath.Join(root, "design", "pricing", "parts.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"parts":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if moved := server.changed(); !strings.Contains(strings.Join(moved, ","), "parts") {
		t.Errorf("moved = %v, want parts", moved)
	}

	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if moved := server.changed(); !strings.Contains(strings.Join(moved, ","), "parts") {
		t.Errorf("moved = %v, want the parts change", moved)
	}
}

// The /api/designs answer is the baseline for the watcher: a system board
// created after it is announced even before the first ticker poll, and one
// already present is not a change.
func TestTheFirstDesignsReadSeedsTheSystemBoardBaseline(t *testing.T) {
	t.Run("created after the answer", func(t *testing.T) {
		root := project(t)
		server, base := serveCanvas(t, root)
		response, err := http.Get(base + "/api/designs")
		if err != nil {
			t.Fatalf("GET designs: %v", err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET designs = %d, want 200", response.StatusCode)
		}

		if err := os.WriteFile(filepath.Join(root, "design", "system.html"), []byte("<h1>tokens</h1>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if moved := server.changed(); !strings.Contains(strings.Join(moved, ","), "system.html") {
			t.Errorf("moved = %v, want the system board created after the first designs read", moved)
		}
	})

	t.Run("already present", func(t *testing.T) {
		root := project(t)
		system := filepath.Join(root, "design", "system.html")
		if err := os.WriteFile(system, []byte("<h1>tokens</h1>"), 0o644); err != nil {
			t.Fatal(err)
		}
		server, base := serveCanvas(t, root)
		raw := getText(t, base+"/api/designs")
		if !strings.Contains(raw, "/system") {
			t.Errorf("/api/designs does not name the system board: %s", raw)
		}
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
	})
}
