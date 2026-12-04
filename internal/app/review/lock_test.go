package review_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/app/review"
)

// fakeLock is the Lock port in memory: it answers with what the test decides and
// records what the review asked for.
type fakeLock struct {
	held bool
	line string

	paths    []string
	owners   []string
	releases int
}

func (f *fakeLock) Acquire(path, owner string) (bool, string, error) {
	f.paths = append(f.paths, path)
	f.owners = append(f.owners, owner)
	return f.held, f.line, nil
}

func (f *fakeLock) Release() error {
	f.releases++
	return nil
}

// runWithLock performs one run with the ports the project already holds and the
// lock the test decides. runWith is the same run without a guard.
func (p *project) runWithLock(opts review.Options, guard lock.Lock) review.Result {
	if opts.Now.IsZero() {
		opts.Now = now
	}
	if p.lenses == nil {
		p.lenses = &fakeLenses{}
	}
	if p.host == nil {
		p.host = &fakeHost{}
	}
	return review.Run(opts, p.files, p.git, p.shell, p.lenses, p.host, guard)
}

// TestReviewIsRefusedWhileAnotherRunHoldsTheLock: a review writes the verdict
// under a tree's name, so a second run that cannot take the store's lock is
// refused before it writes anything, and the line names the run that holds it.
func TestReviewIsRefusedWhileAnotherRunHoldsTheLock(t *testing.T) {
	refusal := lock.Refusal(filepath.Join(store, lock.File), lock.Owner{Verb: "review", PID: "5150", Instant: "2026-10-21T15:47:03Z"}, 12*time.Second)
	port := &fakeLock{held: false, line: refusal}
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	res := p.runWithLock(review.Options{Dir: dir, Store: store, Exec: "revisor"}, port)

	if res.Code != review.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, review.CodeBlocked, res.Message)
	}
	for _, want := range []string{"another odachi run is writing to this project", "review, pid 5150", "12s ago", filepath.Join(store, lock.File)} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q, want it to contain %q", res.Message, want)
		}
	}
	if len(p.files.written()) != 0 {
		t.Errorf("the refused run wrote %v, want nothing", p.files.written())
	}
	if port.releases != 0 {
		t.Errorf("a refusal released the lock %d times; it was never ours", port.releases)
	}
	if len(port.owners) != 1 || port.owners[0] != "review" {
		t.Errorf("Acquire owners = %v, want one call with %q", port.owners, "review")
	}
}

// TestReviewTakesAndReleasesTheLock: a free lock is taken for the whole write and
// released exactly once when the run ends.
func TestReviewTakesAndReleasesTheLock(t *testing.T) {
	port := &fakeLock{held: true}
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	res := p.runWithLock(review.Options{Dir: dir, Store: store, Exec: "revisor"}, port)

	if res.Code != review.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, review.CodeOK, res.Message)
	}
	if len(port.paths) != 1 || port.paths[0] != filepath.Join(store, lock.File) {
		t.Errorf("Acquire paths = %v, want one call at %s", port.paths, filepath.Join(store, lock.File))
	}
	if len(port.owners) != 1 || port.owners[0] != "review" {
		t.Errorf("Acquire owners = %v, want one call with %q", port.owners, "review")
	}
	if port.releases != 1 {
		t.Errorf("port released %d times, want 1", port.releases)
	}
}

// TestReviewAnnouncesAStaleLock: an abandoned lock is taken over and the line is
// what the human sees first.
func TestReviewAnnouncesAStaleLock(t *testing.T) {
	const notice = "there was an old lock from start, 31m12s ago; I took it"
	port := &fakeLock{held: true, line: notice}
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	res := p.runWithLock(review.Options{Dir: dir, Store: store, Exec: "revisor"}, port)

	if res.Code != review.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, review.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, notice) {
		t.Errorf("Message = %q, want the announcement %q", res.Message, notice)
	}
	if len(res.Lines) == 0 || res.Lines[0] != notice {
		t.Errorf("Lines = %v, want the announcement first", res.Lines)
	}
	if port.releases != 1 {
		t.Errorf("port released %d times, want 1", port.releases)
	}
}

// TestTheReadOnlyLanesDoNotTakeTheLock: --show and --all only read the store, so
// they never create or wait on the lock.
func TestTheReadOnlyLanesDoNotTakeTheLock(t *testing.T) {
	for name, opts := range map[string]review.Options{
		"--show": {Dir: dir, Store: store, Show: true},
		"--all":  {Dir: dir, Store: store, All: true},
	} {
		t.Run(name, func(t *testing.T) {
			port := &fakeLock{}
			p := newProject()

			_ = p.runWithLock(opts, port)

			if len(port.paths) != 0 {
				t.Errorf("Acquire was called %v, want never", port.paths)
			}
			if port.releases != 0 {
				t.Errorf("Release was called %d times, want never", port.releases)
			}
		})
	}
}
