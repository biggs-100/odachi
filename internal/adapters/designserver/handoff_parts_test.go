package designserver

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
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

	// A retried handoff is idempotent: no second History line.
	response, err = http.Post(base+"/api/design/pricing/handoff", "application/json", strings.NewReader(`{"file":"01-a.html","note":"only the hero"}`))
	if err != nil {
		t.Fatalf("POST repeated handoff: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Errorf("POST repeated handoff = %d, want 200", response.StatusCode)
	}
	raw, err = os.ReadFile(feature)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(raw), "chosen for this feature"); count != 1 {
		t.Errorf("the feature document carries %d History lines for the same handoff:\n%s", count, raw)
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

// Choosing A, then B, then A again logs every decision in order; retrying the
// last one still adds nothing.
func TestChoosingAnotherArtboardThenAgainLogsEveryDecision(t *testing.T) {
	root := project(t)
	manifest := `{"title":"Pricing page","brief":"b","feature":"odd/tasks/pricing.md","artboards":[{"file":"01-a.html","title":"A","tradeoff":"dense","width":1440,"height":900},{"file":"02-b.html","title":"B","tradeoff":"bold","width":1440,"height":900}]}`
	if err := os.WriteFile(filepath.Join(root, "design", "pricing", "design.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "design", "pricing", "02-b.html"), []byte("<!doctype html><h1>B</h1>"), 0o644); err != nil {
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

	for _, file := range []string{"01-a.html", "02-b.html", "01-a.html", "01-a.html"} {
		response, err := http.Post(base+"/api/design/pricing/handoff", "application/json", strings.NewReader(`{"file":"`+file+`"}`))
		if err != nil {
			t.Fatalf("POST handoff %s: %v", file, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("POST handoff %s = %d, want 200", file, response.StatusCode)
		}
	}
	raw, err := os.ReadFile(feature)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`L2 · "design/pricing/01-a.html chosen for this feature; the alternatives are 02-b.html"`,
		`L3 · "design/pricing/02-b.html chosen for this feature; the alternatives are 01-a.html"`,
		`L4 · "design/pricing/01-a.html chosen for this feature; the alternatives are 02-b.html"`,
	} {
		if !strings.Contains(string(raw), line) {
			t.Errorf("the feature document does not carry %s:\n%s", line, raw)
		}
	}
	if count := strings.Count(string(raw), "chosen for this feature"); count != 3 {
		t.Errorf("the feature document carries %d History lines, want 3 (a retry adds none):\n%s", count, raw)
	}
}

// In a repository the canvas handoff keeps its backups in the clone's store
// (fsx.BackupIn), like `odachi design handoff`, and never leaves .bak files in
// the project tree; the linked feature's History gets the line once.
func TestTheCanvasHandoffBacksUpIntoTheCloneStore(t *testing.T) {
	root := project(t)
	manifest := `{"title":"Pricing page","brief":"b","feature":"odd/tasks/pricing.md","artboards":[{"file":"01-a.html","title":"A","tradeoff":"dense","width":1440,"height":900}]}`
	if err := os.WriteFile(filepath.Join(root, "design", "pricing", "design.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "odd", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "odd", "tasks", "pricing.md"), []byte("# pricing\n\n## History\nL1 · \"start\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/handoff", "application/json", strings.NewReader(`{"file":"01-a.html"}`))
	if err != nil {
		t.Fatalf("POST handoff: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST handoff = %d, want 200", response.StatusCode)
	}

	backups := filepath.Join(root, ".git", "odachi", "backups")
	var found []string
	if err := filepath.Walk(backups, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.Contains(filepath.Base(path), ".bak-") {
			found = append(found, path)
		}
		return nil
	}); err != nil && !os.IsNotExist(err) {
		t.Fatalf("walking the store backups: %v", err)
	}
	if len(found) != 1 || !strings.Contains(found[0], "pricing.md.bak-") {
		t.Errorf("store backups = %v, want the feature document's backup under %s", found, backups)
	}
	for _, dir := range []string{filepath.Join(root, "design", "pricing"), filepath.Join(root, "odd", "tasks")} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.Contains(entry.Name(), ".bak-") {
				t.Errorf("a backup was left in the project tree: %s", filepath.Join(dir, entry.Name()))
			}
		}
	}
	doc, err := os.ReadFile(filepath.Join(root, "odd", "tasks", "pricing.md"))
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(doc), "chosen for this feature"); count != 1 {
		t.Errorf("History lines = %d, want 1:\n%s", count, doc)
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
	var reply partReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("decode part reply: %v", err)
	}
	created := reply.Part
	if created.ID == "" || created.Status != domain.PartStatusOpen || created.Note != "only the title" || created.SentAt == nil {
		t.Fatalf("created part = %+v", created)
	}
	if !reply.Queued || !reply.Session || reply.QueueError != "" {
		t.Errorf("part reply = %+v, want queued with a session and no queue error", reply)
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
	var reply partReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("decode part reply: %v", err)
	}
	created := reply.Part
	if created.SentAt != nil {
		t.Errorf("a part without a session was marked sent: %+v", created)
	}
	if created.Note != "Implement only this element." {
		t.Errorf("note = %q, want the default", created.Note)
	}
	if reply.Queued || reply.Session || reply.QueueError != "" {
		t.Errorf("part reply without a session = %+v", reply)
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

// An unsent part can be sent later in a batch (Send (N) in the Parts tab),
// exactly like comments' Send all; a queue write failure is reported, not hidden.
func TestUnsentPartsCanBeSentInABatch(t *testing.T) {
	t.Setenv("OPENCODE_SESSION_ID", "")
	root := project(t)
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/parts", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"h1","note":"later","send":true}`))
	if err != nil {
		t.Fatalf("POST part: %v", err)
	}
	raw, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST part = %d: %s", response.StatusCode, raw)
	}
	var created partReply
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("decode part reply: %v", err)
	}
	if created.Part.SentAt != nil || created.Queued {
		t.Fatalf("a part with no session was sent: %+v", created)
	}

	t.Setenv("OPENCODE_SESSION_ID", "s2")
	response, err = http.Post(base+"/api/design/pricing/parts/send", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST send parts: %v", err)
	}
	raw, _ = io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST send parts = %d: %s", response.StatusCode, raw)
	}
	var result struct {
		Queued  int  `json:"queued"`
		Session bool `json:"session"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("decode send result: %v", err)
	}
	if result.Queued != 1 || !result.Session {
		t.Errorf("send result = %+v, want 1 queued with a session", result)
	}
	var design Design
	get(t, base+"/api/design/pricing", &design)
	if design.Parts.Parts[0].SentAt == nil {
		t.Errorf("the part was not marked sent: %+v", design.Parts.Parts[0])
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
	if !strings.Contains(string(queued), "Design part on design/pricing/01-a.html (h1): later") {
		t.Errorf("queued message = %s", queued)
	}

	// A second send finds nothing unsent and queues nothing.
	response, err = http.Post(base+"/api/design/pricing/parts/send", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST send parts again: %v", err)
	}
	raw, _ = io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST send parts again = %d: %s", response.StatusCode, raw)
	}
	var second struct {
		Queued int `json:"queued"`
	}
	if err := json.Unmarshal(raw, &second); err != nil {
		t.Fatalf("decode second send result: %v", err)
	}
	if second.Queued != 0 {
		t.Errorf("a second send queued %d, want 0", second.Queued)
	}
	if entries, _ := os.ReadDir(queue); len(entries) != 1 {
		t.Errorf("queue entries = %d, want still 1", len(entries))
	}
}

// A retried part creation with the same id returns the saved part and sends
// nothing twice; a malformed id is refused.
func TestARetriedPartWithTheSameIDIsNotDuplicated(t *testing.T) {
	t.Setenv("OPENCODE_SESSION_ID", "s4")
	root := project(t)
	base := canvas(t, root)

	body := `{"id":"abcdef12","file":"01-a.html","selector":"h1","note":"once","send":true}`
	for attempt := 1; attempt <= 2; attempt++ {
		response, err := http.Post(base+"/api/design/pricing/parts", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST part attempt %d: %v", attempt, err)
		}
		raw, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("POST part attempt %d = %d: %s", attempt, response.StatusCode, raw)
		}
		var reply partReply
		if err := json.Unmarshal(raw, &reply); err != nil {
			t.Fatalf("decode reply: %v", err)
		}
		if reply.Part.ID != "abcdef12" || reply.Part.Note != "once" || reply.Part.SentAt == nil {
			t.Errorf("attempt %d reply = %+v", attempt, reply)
		}
	}

	var design Design
	get(t, base+"/api/design/pricing", &design)
	if len(design.Parts.Parts) != 1 {
		t.Errorf("parts = %+v, want one", design.Parts.Parts)
	}
	entries, err := os.ReadDir(filepath.Join(root, ".git", "odachi", "design-queue"))
	if err != nil || len(entries) != 1 {
		t.Errorf("queue entries = %v (%v), want 1", entries, err)
	}

	response, err := http.Post(base+"/api/design/pricing/parts", "application/json",
		strings.NewReader(`{"id":"not-hex!","file":"01-a.html","selector":"h1"}`))
	if err != nil {
		t.Fatalf("POST bad id: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("POST bad id = %d, want 400", response.StatusCode)
	}
}

// When the design queue cannot be written, a comment is still saved and the
// answer names the queue error instead of silently dropping it.
func TestACommentWhoseQueueWriteFailsSaysSo(t *testing.T) {
	t.Setenv("OPENCODE_SESSION_ID", "s5")
	root := project(t)
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/comments", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"h1","comment":"queued?","send":true}`))
	if err != nil {
		t.Fatalf("POST comment: %v", err)
	}
	raw, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST comment = %d: %s", response.StatusCode, raw)
	}
	var reply struct {
		ID         string  `json:"id"`
		Comment    string  `json:"comment"`
		SentAt     *string `json:"sentAt"`
		QueueError string  `json:"queueError"`
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("decode comment reply: %v", err)
	}
	if reply.QueueError == "" || reply.SentAt != nil || reply.ID == "" || reply.Comment != "queued?" {
		t.Errorf("comment reply on queue failure = %+v, want the queue error named and sentAt nil", reply)
	}
	var design Design
	get(t, base+"/api/design/pricing", &design)
	if len(design.Comments.Comments) != 1 || design.Comments.Comments[0].Comment != "queued?" {
		t.Errorf("the comment was not saved: %+v", design.Comments.Comments)
	}
}

// When the design queue cannot be written, the part is still saved and the
// answer says so instead of pretending there was no session.
func TestAPartWhoseQueueWriteFailsSaysSo(t *testing.T) {
	t.Setenv("OPENCODE_SESSION_ID", "s3")
	root := project(t)
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/pricing/parts", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"h1","note":"cannot queue","send":true}`))
	if err != nil {
		t.Fatalf("POST part: %v", err)
	}
	raw, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST part = %d: %s", response.StatusCode, raw)
	}
	var reply partReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("decode part reply: %v", err)
	}
	if reply.QueueError == "" || reply.Queued || reply.Part.SentAt != nil || !reply.Session {
		t.Errorf("part reply on queue failure = %+v, want the queue error named", reply)
	}
	var design Design
	get(t, base+"/api/design/pricing", &design)
	if len(design.Parts.Parts) != 1 {
		t.Errorf("the part was not saved: %+v", design.Parts.Parts)
	}
}

// A part must name an existing design and a listed artboard, and sending parts
// for a missing design is a 404, not an empty success.
func TestPartsRequireAnExistingDesignAndArtboard(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	response, err := http.Post(base+"/api/design/missing/parts", "application/json",
		strings.NewReader(`{"file":"01-a.html","selector":"h1"}`))
	if err != nil {
		t.Fatalf("POST part on missing design: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("POST part on missing design = %d, want 404", response.StatusCode)
	}

	response, err = http.Post(base+"/api/design/missing/parts/send", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST send parts on missing design: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("POST send parts on missing design = %d, want 404", response.StatusCode)
	}

	response, err = http.Post(base+"/api/design/missing/handoff", "application/json", strings.NewReader(`{"file":"01-a.html"}`))
	if err != nil {
		t.Fatalf("POST handoff on missing design: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("POST handoff on missing design = %d, want 404", response.StatusCode)
	}

	response, err = http.Post(base+"/api/design/pricing/parts", "application/json",
		strings.NewReader(`{"file":"nope.html","selector":"h1"}`))
	if err != nil {
		t.Fatalf("POST part on unlisted artboard: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("POST part on unlisted artboard = %d, want 400", response.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(root, "design", "pricing", "parts.json")); !os.IsNotExist(err) {
		t.Errorf("a refused part wrote parts.json (stat err = %v)", err)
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
