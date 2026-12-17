package fsx_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
)

// entries names the files a directory holds, sorted by the OS, so a test can
// say what a publication left behind.
func entries(t *testing.T, dir string) []string {
	t.Helper()
	found, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	names := make([]string, 0, len(found))
	for _, entry := range found {
		names = append(names, entry.Name())
	}
	return names
}

// TestPublishOnceCreatesAFreshArtifactComplete: a new name is created with the
// exact bytes, its directory is created when missing, and nothing else is left
// beside it - no staging file survives a successful publication.
func TestPublishOnceCreatesAFreshArtifactComplete(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reviews", "tree.json")
	content := []byte(`{"tree":"4a1c","verdict":"approved"}`)

	if err := fsx.PublishOnce(path, content, 0o644); err != nil {
		t.Fatalf("PublishOnce: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read after PublishOnce: %v", err)
	}
	if string(data) != string(content) {
		t.Errorf("content = %q, want %q", data, content)
	}
	if want := []string{"tree.json"}; !slices.Equal(entries(t, filepath.Dir(path)), want) {
		t.Errorf("directory after PublishOnce = %v, want exactly %v", entries(t, filepath.Dir(path)), want)
	}
}

// TestPublishOnceRefusesAnExistingArtifactAndKeepsItsBytes: the first artifact
// is the evidence its name promised. A second publication is refused with the
// sentinel a caller branches on, the bytes stay the first writer's, and the
// refusal leaves no staging file behind.
func TestPublishOnceRefusesAnExistingArtifactAndKeepsItsBytes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tree.json")
	if err := fsx.PublishOnce(path, []byte("first"), 0o644); err != nil {
		t.Fatalf("first PublishOnce: %v", err)
	}

	err := fsx.PublishOnce(path, []byte("second"), 0o644)

	if !errors.Is(err, fsx.ErrRecordExists) {
		t.Fatalf("second PublishOnce error = %v, want ErrRecordExists", err)
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("read after the refused publication: %v", readErr)
	}
	if string(data) != "first" {
		t.Errorf("content = %q, want the first writer's %q", data, "first")
	}
	if want := []string{"tree.json"}; !slices.Equal(entries(t, dir), want) {
		t.Errorf("directory after the refusal = %v, want exactly %v (no staging file left)", entries(t, dir), want)
	}
}

// TestPublishOnceConcurrentWritersLeaveExactlyOneArtifact: the no-replace step
// is the kernel's. Several writers race for one name with different bytes;
// exactly one succeeds, the file is that writer's complete payload - never a
// mix of two - and every loser is refused with ErrRecordExists.
func TestPublishOnceConcurrentWritersLeaveExactlyOneArtifact(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tree.json")

	const writers = 8
	payloads := make([][]byte, writers)
	for i := range payloads {
		// Long and distinct, so a torn or interleaved file would not match
		// any writer's payload.
		payloads[i] = []byte(fmt.Sprintf("writer-%d-begin-%04096d-end-%d", i, i, i))
	}

	errs := make([]error, writers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = fsx.PublishOnce(path, payloads[i], 0o644)
		}(i)
	}
	close(start)
	wg.Wait()

	winner := -1
	for i, err := range errs {
		switch {
		case err == nil && winner == -1:
			winner = i
		case err == nil:
			t.Fatalf("writers %d and %d both published; the store holds one artifact", winner, i)
		case !errors.Is(err, fsx.ErrRecordExists):
			t.Fatalf("writer %d failed with %v, want only ErrRecordExists for the losers", i, err)
		}
	}
	if winner == -1 {
		t.Fatal("no writer published")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read after the race: %v", err)
	}
	if string(data) != string(payloads[winner]) {
		t.Errorf("the artifact is not writer %d's complete payload: got %d bytes, want %d", winner, len(data), len(payloads[winner]))
	}
	if want := []string{"tree.json"}; !slices.Equal(entries(t, dir), want) {
		t.Errorf("directory after the race = %v, want exactly %v (no staging files left)", entries(t, dir), want)
	}
}
