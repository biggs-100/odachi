package review_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestAConcurrentVerdictIsNeverOverwritten: two writers judged the same tree at
// once. The store is immutable by name, so the run that finds the name taken
// refuses and the first verdict stays on disk, byte for byte.
func TestAConcurrentVerdictIsNeverOverwritten(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)
	other := []byte(`{"reviewer":"otro","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)
	p.files.beforeWrite = func(path string) {
		if path == storePath(currentTree) {
			p.files.files[path] = other
		}
	}

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1: the verdict that appeared under the run was replaced (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "already has a verdict") {
		t.Errorf("message = %q, want it to name the tree's verdict", result.Message)
	}
	if got := p.files.files[storePath(currentTree)]; !bytes.Equal(got, other) {
		t.Errorf("the other writer's verdict was overwritten:\n got %s\nwant %s", got, other)
	}
}

// TestAConcurrentRefutationIsNeverOverwritten: a refutation is written once,
// and the same race is refused by the same rule - the first file is evidence.
func TestAConcurrentRefutationIsNeverOverwritten(t *testing.T) {
	p := refutationProject()
	p.files.files[storePath(currentTree)] = []byte(blockedVerdict(t))
	p.files.files[fullPath("refutacion.json")] = []byte(`{"refuter":"humano","refutations":[{"id":"F1","verdict":"refuted","why":"internal/auth/session.go:12 el diff +nuevo muestra que la firma ya se validaba en la línea 12"}]}`)

	rel, err := domainreview.RefutationPath(currentTree, 1)
	if err != nil {
		t.Fatalf("refutation path: %v", err)
	}
	other := []byte(`{"refuter":"otro","refutations":[]}`)
	p.files.beforeWrite = func(path string) {
		if path == storeFile(rel) {
			p.files.files[path] = other
		}
	}

	result := p.run(review.Options{Attach: "refutacion.json"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1: the refutation that appeared under the run was replaced (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "already has a refutation") {
		t.Errorf("message = %q, want it to name the tree's refutation", result.Message)
	}
	if got := p.files.files[storeFile(rel)]; !bytes.Equal(got, other) {
		t.Errorf("the other writer's refutation was overwritten:\n got %s\nwant %s", got, other)
	}
}

// TestAnAlreadyFiledPromptIsKeptNotReplaced: a prompt is the question a verdict
// answered, filed once under the tree. A second run keeps the first file and
// says so, instead of replacing the record with a later spelling.
func TestAnAlreadyFiledPromptIsKeptNotReplaced(t *testing.T) {
	p := newLensProject()

	first := p.run(review.Options{})
	if first.Code != review.CodeOK {
		t.Fatalf("first run: code = %d, want 0 (%s)", first.Code, first.Message)
	}
	rel, err := domainreview.PromptPath(currentTree)
	if err != nil {
		t.Fatalf("prompt path: %v", err)
	}
	filed := append([]byte{}, p.files.files[storeFile(rel)]...)
	if len(filed) == 0 {
		t.Fatal("the first run filed no prompt")
	}

	second := p.run(review.Options{})

	if second.Code != review.CodeOK {
		t.Fatalf("second run: code = %d, want 0 (%s)", second.Code, second.Message)
	}
	if got := p.files.files[storeFile(rel)]; !bytes.Equal(got, filed) {
		t.Errorf("the filed prompt was replaced:\n got %q\nwant %q", got, filed)
	}
	if lines := strings.Join(second.Lines, "\n"); !strings.Contains(lines, "already filed") {
		t.Errorf("the run does not name the kept prompt:\n%s", lines)
	}
}

// TestAnAckSealsTheVerdictItFindsNotTheOneItRead: the ack is the one mutation a
// store artifact allows. A writer that lands a top-up between the read and the
// seal is not lost: the seal re-reads and seals the newer file, keeping its rows.
func TestAnAckSealsTheVerdictItFindsNotTheOneItRead(t *testing.T) {
	p := newProject()
	stored, _ := attachApproved(t, p)
	token := stored.AckToken()

	path := storePath(currentTree)
	topped, err := domainreview.Parse(p.files.files[path])
	if err != nil {
		t.Fatalf("seeded verdict: %v", err)
	}
	topped.Passes = append(topped.Passes, domainreview.Pass{Path: "b.go", Lens: "reliability"})
	toppedBytes := domainreview.Render(topped)

	fired := false
	p.files.afterRead = func(read string) {
		if read != path || fired {
			return
		}
		fired = true
		p.files.files[path] = toppedBytes
	}

	result := p.run(review.Options{Ack: token})
	if result.Code != review.CodeOK {
		t.Fatalf("ack: code = %d, want 0 (%s)", result.Code, result.Message)
	}

	final, err := domainreview.Parse(p.files.files[path])
	if err != nil {
		t.Fatalf("the sealed verdict does not parse: %v", err)
	}
	if final.Pending() {
		t.Error("the verdict is still pending after its exact ack")
	}
	found := false
	for _, pass := range final.Passes {
		if pass.Path == "b.go" {
			found = true
		}
	}
	if !found {
		t.Errorf("the ack sealed the bytes it read and lost the concurrent top-up: passes = %v", final.Passes)
	}
}
