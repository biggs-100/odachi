package runstore

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// writerResults collects what one concurrent Apply returned.
type writerResults []struct {
	run   run.Run
	event run.Event
	err   error
}

// race runs one Apply per command at the same instant and returns every result.
func race(t *testing.T, root string, commands []run.Command) writerResults {
	t.Helper()
	results := make(writerResults, len(commands))
	var wait sync.WaitGroup
	start := make(chan struct{})
	for i, cmd := range commands {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			results[i].run, results[i].event, results[i].err = Apply(root, cmd)
		}()
	}
	close(start)
	wait.Wait()
	return results
}

// TestSameKeyWritersConvergeOnOneAttempt: eight writers with one key produce one
// attempt and one pair; every writer reports the recorded result.
func TestSameKeyWritersConvergeOnOneAttempt(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	cmd := dispatchCommand(t, planned, "dispatch-1")

	const writers = 8
	commands := make([]run.Command, writers)
	for i := range commands {
		commands[i] = cmd
	}
	results := race(t, root, commands)

	for i, result := range results {
		if result.err != nil {
			t.Fatalf("writer %d: %v", i, result.err)
		}
		if result.run.Revision != 3 || result.event.Sequence != 3 {
			t.Fatalf("writer %d = revision %d event %d, want revision 3", i, result.run.Revision, result.event.Sequence)
		}
		if len(result.run.Attempts) != 1 || result.run.Attempts[0].ID != cmd.Attempt.ID {
			t.Fatalf("writer %d attempts = %+v, want the one dispatched attempt", i, result.run.Attempts)
		}
	}
	if got := records(t, recordDir(t, root, planned.ID, eventDir)); !slices.Equal(got, []string{"00000002.json", "00000003.json"}) {
		t.Fatalf("events = %v, want one link per revision and no duplicate", got)
	}
	if got := records(t, recordDir(t, root, planned.ID, snapshotDir)); !slices.Equal(got, []string{"00000001.json", "00000002.json", "00000003.json"}) {
		t.Fatalf("snapshots = %v", got)
	}
}

// TestDifferentKeyWritersLeaveOneWinner: different keys are different intents,
// so one writer wins the cell and the rest are stale, never a fork.
func TestDifferentKeyWritersLeaveOneWinner(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)

	const writers = 8
	commands := make([]run.Command, writers)
	for i := range commands {
		commands[i] = dispatchCommand(t, planned, fmt.Sprintf("dispatch-%d", i+1))
	}
	results := race(t, root, commands)

	winners, conflicts := 0, 0
	for i, result := range results {
		switch {
		case result.err == nil:
			winners++
		case errors.Is(result.err, run.ErrRevisionConflict):
			conflicts++
		default:
			t.Fatalf("writer %d error = %v, want a revision conflict", i, result.err)
		}
	}
	if winners != 1 {
		t.Fatalf("winners = %d, want exactly one", winners)
	}
	if conflicts != writers-1 {
		t.Fatalf("conflicts = %d, want %d", conflicts, writers-1)
	}
	latest, err := Latest(root, planned.ID)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	if latest.Revision != 3 || len(latest.Attempts) != 1 {
		t.Fatalf("Latest() = revision %d with %d attempts, want one attempt at revision 3", latest.Revision, len(latest.Attempts))
	}
}
