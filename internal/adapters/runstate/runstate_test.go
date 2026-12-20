package runstate_test

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/runstate"
	domain "github.com/biggs-100/odachi/internal/domain/runstate"
)

func TestBeginWritesSanitizedStateHeartbeatsAndCleansUp(t *testing.T) {
	store := filepath.Join(t.TempDir(), "store")
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	clock := &atomic.Int64{}
	clock.Store(now.Unix())
	stop, err := runstate.Begin(runstate.Options{
		Store: store, Purpose: "verify", Command: "opencode run --model x token=super-secret-value", Tree: "abc123",
		PID: 12345, Now: func() time.Time { return time.Unix(clock.Load(), 0).UTC() }, Interval: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	path := filepath.Join(store, domain.Dir, "verify-12345.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("status file: %v", err)
	}
	state, err := domain.Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if state.Purpose != "verify" || state.Tree != "abc123" || state.PID != 12345 || state.Schema != domain.Schema {
		t.Errorf("state = %+v", state)
	}
	if strings.Contains(state.Command, "super-secret-value") {
		t.Errorf("command leaked a credential: %q", state.Command)
	}
	first := state.UpdatedAt
	clock.Store(now.Add(15 * time.Second).Unix())
	deadline := time.Now().Add(time.Second)
	for {
		data, _ := os.ReadFile(path)
		if parsed, err := domain.Parse(data); err == nil && parsed.UpdatedAt != first {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("heartbeat did not update UpdatedAt")
		}
		time.Sleep(3 * time.Millisecond)
	}
	stop()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("status file stayed after stop: %v", err)
	}
}

func TestBeginRefusesASymlinkedStatusDirectory(t *testing.T) {
	store := filepath.Join(t.TempDir(), "store")
	if err := os.MkdirAll(store, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(store, domain.Dir)); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := runstate.Begin(runstate.Options{Store: store, Purpose: "review", Command: "revisor", PID: 9}); err == nil {
		t.Fatal("Begin accepted a symlinked status directory")
	}
}

func TestHealthDistinguishesRunningStuckAndOrphan(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 1, 0, 0, time.UTC)
	state := domain.State{
		Purpose: "review", PID: 7,
		StartedAt: now.Add(-2 * time.Minute).Format(time.RFC3339),
		UpdatedAt: now.Add(-10 * time.Second).Format(time.RFC3339),
	}
	if got := domain.Health(state, true, now, time.Minute); got != "running" {
		t.Errorf("live fresh = %q, want running", got)
	}
	state.UpdatedAt = now.Add(-2 * time.Minute).Format(time.RFC3339)
	if got := domain.Health(state, true, now, time.Minute); got != "stuck" {
		t.Errorf("live stale = %q, want stuck", got)
	}
	if got := domain.Health(state, false, now, time.Minute); got != "orphan" {
		t.Errorf("dead = %q, want orphan", got)
	}
}
