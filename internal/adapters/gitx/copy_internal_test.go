package gitx

import (
	"archive/tar"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestExtractTarRefusesAnEntryThatEscapesTheCopy is the guard the whole row
// rests on: a tar from git carries repository paths, and a name with `..` would
// write outside the copy the row judges. Windows is the case that motivated it:
// `..\` and `../` are the same escape after one normalization each.
func TestExtractTarRefusesAnEntryThatEscapesTheCopy(t *testing.T) {
	dir := t.TempDir()
	tarPath := filepath.Join(t.TempDir(), "malicious.tar")

	file, err := os.Create(tarPath)
	if err != nil {
		t.Fatalf("create tar: %v", err)
	}
	writer := tar.NewWriter(file)
	if err := writer.WriteHeader(&tar.Header{Name: "../escape.txt", Mode: 0o644, Size: 4}); err != nil {
		t.Fatalf("header: %v", err)
	}
	if _, err := writer.Write([]byte("evil")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}

	err = extractTar(tarPath, dir)
	if err == nil {
		t.Fatal("an entry that escapes the copy was extracted")
	}
	if !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("the refusal does not name the escape: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(filepath.Dir(dir), "escape.txt")); statErr == nil {
		t.Fatal("the entry was written outside the copy")
	}
}

// failingRemoval replaces the deletion and the wait Discard retries through:
// the two failures first, a success after, and every wait recorded instead of
// paid, so the backoff is asserted in nanoseconds of test time.
func failingRemoval(t *testing.T, failuresBeforeSuccess int) (attempts *int, slept *[]time.Duration) {
	t.Helper()
	count := 0
	waits := []time.Duration{}
	release := errors.New("the process cannot access the file because it is being used by another process")
	originalRemove, originalSleep := removeAll, sleep
	removeAll = func(string) error {
		count++
		if count <= failuresBeforeSuccess {
			return release
		}
		return nil
	}
	sleep = func(wait time.Duration) { waits = append(waits, wait) }
	t.Cleanup(func() { removeAll, sleep = originalRemove, originalSleep })
	return &count, &waits
}

// TestDiscardRetriesUntilTheRemovalSucceeds: on Windows a stopped reviewer
// can still hold a handle when the run ends, so the first removal fails and
// the copy would leak under %TEMP% — a retry after a growing wait is what
// closes those handles enough times for the removal to land.
func TestDiscardRetriesUntilTheRemovalSucceeds(t *testing.T) {
	attempts, slept := failingRemoval(t, 2)

	if err := Discard(filepath.Join("some", "candidate")); err != nil {
		t.Fatalf("Discard after two failures: %v, want the third try to land", err)
	}
	if *attempts != 3 {
		t.Fatalf("attempts = %d, want 3: two refusals and the removal that lands", *attempts)
	}
	if len(*slept) != 2 || (*slept)[1] <= (*slept)[0] {
		t.Fatalf("waits = %v, want two growing waits between the three tries", *slept)
	}
}

// TestDiscardTakesACandidateAStrayReviewerGrandchildHeldPastTheOldWindow:
// a reviewer shell can return while its grandchildren still hold the frozen
// candidate, so the tenth refusal — the old last try — is not yet the end
// of the story. Twelve refusals and the removal that lands on the
// thirteenth try is the widened window doing its one job: patience a stray
// handle needs, named in waits counted instead of time paid, with the
// waits capped once the doubling ramp reaches the cap.
func TestDiscardTakesACandidateAStrayReviewerGrandchildHeldPastTheOldWindow(t *testing.T) {
	attempts, slept := failingRemoval(t, 12)

	if err := Discard(filepath.Join("some", "candidate")); err != nil {
		t.Fatalf("Discard after twelve failures: %v, want the thirteenth try to land", err)
	}
	if *attempts != 13 {
		t.Fatalf("attempts = %d, want 13: twelve refusals and the removal that lands", *attempts)
	}
	if len(*slept) != 12 || (*slept)[8] != discardMaxDelay || (*slept)[11] != discardMaxDelay {
		t.Fatalf("waits = %v, want twelve waits with the last ones capped at %v", *slept, discardMaxDelay)
	}
}

// TestDiscardGivesUpAfterBoundedAttemptsAndReturnsTheLastError: a copy whose
// handles never close must not hang the verb that owned it — the tries are
// bounded, the waits grow between them, and the last failure is the error
// the caller names, never a success the removal did not earn. The bound is
// counted, not felt: twenty tries, the waits doubling to their cap and
// then holding it, about sixty-one seconds of patience in all (0501; the
// old window was ten tries and about thirteen seconds).
func TestDiscardGivesUpAfterBoundedAttemptsAndReturnsTheLastError(t *testing.T) {
	attempts, slept := failingRemoval(t, discardAttempts)

	err := Discard(filepath.Join("some", "candidate"))
	if err == nil {
		t.Fatal("Discard answered success over a removal that never landed")
	}
	if !strings.Contains(err.Error(), "being used by another process") {
		t.Fatalf("err = %v, want the last removal failure", err)
	}
	if *attempts != discardAttempts {
		t.Fatalf("attempts = %d, want the bounded %d", *attempts, discardAttempts)
	}
	wantWaits := []time.Duration{
		25 * time.Millisecond, 50 * time.Millisecond, 100 * time.Millisecond,
		200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond,
		1600 * time.Millisecond, 3200 * time.Millisecond,
		5000 * time.Millisecond, 5000 * time.Millisecond, 5000 * time.Millisecond,
		5000 * time.Millisecond, 5000 * time.Millisecond, 5000 * time.Millisecond,
		5000 * time.Millisecond, 5000 * time.Millisecond, 5000 * time.Millisecond,
		5000 * time.Millisecond, 5000 * time.Millisecond,
	}
	if len(*slept) != len(wantWaits) {
		t.Fatalf("waits = %v, want the %d doubling waits %v", *slept, len(wantWaits), wantWaits)
	}
	for i, want := range wantWaits {
		if (*slept)[i] != want {
			t.Fatalf("waits = %v, want %v: each wait doubles the one before", *slept, wantWaits)
		}
	}
}

// TestDiscardWaitsOutAHolderPastTheOldWindow: twelve refusals before the
// removal lands is past every try the old ten-attempt window had and past
// its whole ~12.7s of waits — the widened bounded window (0501) is what
// takes the candidate on the thirteenth try, with the waits counted and
// capped instead of paid.
func TestDiscardWaitsOutAHolderPastTheOldWindow(t *testing.T) {
	attempts, slept := failingRemoval(t, 12)

	if err := Discard(filepath.Join("some", "candidate")); err != nil {
		t.Fatalf("Discard after twelve failures: %v, want the thirteenth try to land inside the widened window", err)
	}
	if *attempts != 13 {
		t.Fatalf("attempts = %d, want 13: twelve refusals and the removal that lands", *attempts)
	}
	var total time.Duration
	for _, wait := range *slept {
		total += wait
	}
	if total <= 12775*time.Millisecond {
		t.Fatalf("waits total %v, want past the old window's ~12.7s", total)
	}
	if total > 70*time.Second {
		t.Fatalf("waits total %v, want the bounded ~60s window, not an open-ended wait", total)
	}
}

// TestDiscardUncontendedSucceedsOnTheFirstAttempt: the happy path pays no
// patience at all — one removal, no waits — so the wider window costs
// nothing when nothing holds the candidate (0501).
func TestDiscardUncontendedSucceedsOnTheFirstAttempt(t *testing.T) {
	attempts, slept := failingRemoval(t, 0)

	if err := Discard(filepath.Join("some", "candidate")); err != nil {
		t.Fatalf("Discard uncontended: %v, want nil on the first try", err)
	}
	if *attempts != 1 {
		t.Fatalf("attempts = %d, want 1", *attempts)
	}
	if len(*slept) != 0 {
		t.Fatalf("waits = %v, want none on the uncontended path", *slept)
	}
}

// TestTheSweepRemovesOnlyTheStaleFrozenCandidates: a failed cleanup leaves
// its run directory in the temp folder, named like every candidate this
// package makes. A later run removes the ones old enough that no live run
// can still be reading them — and only those: a fresh candidate, one just
// inside the age, and a directory odachi does not own all stay untouched.
// The seeded runs carry no heartbeat: they are leftovers from before runs
// kept one, and the root's own age is the only liveness they have.
func TestTheSweepRemovesOnlyTheStaleFrozenCandidates(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	seed := func(name string, modified time.Time) string {
		path := filepath.Join(dir, name)
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		if err := os.Chtimes(path, modified, modified); err != nil {
			t.Fatalf("age %s: %v", name, err)
		}
		return path
	}
	stale := seed("odachi-review-stale", now.Add(-2*time.Hour))
	fresh := seed("odachi-review-fresh", now)
	inside := seed("odachi-review-inside-the-age", now.Add(-staleCandidateAge+time.Minute))
	unrelated := seed("someone-elses-old-directory", now.Add(-2*time.Hour))

	removed := sweepStaleCandidates(dir, now)

	if len(removed) != 1 || removed[0] != stale {
		t.Fatalf("removed = %v, want only the stale frozen candidate %q", removed, stale)
	}
	for _, kept := range []string{fresh, inside, unrelated} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("%q was removed (%v), want it untouched", kept, err)
		}
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("the stale candidate survived the sweep: %v", err)
	}
}

// TestTheSweepSkipsALeftOverWhoseRemovalFails: a leftover still locked by a
// dying process is the sweep's best-effort case, not its failure — skipping
// it silently is what lets the run that sweeps go on and make its candidate.
func TestTheSweepSkipsALeftOverWhoseRemovalFails(t *testing.T) {
	_, _ = failingRemoval(t, discardAttempts)
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	stuck := filepath.Join(dir, "odachi-review-stuck")
	if err := os.Mkdir(stuck, 0o755); err != nil {
		t.Fatalf("seed the stuck leftover: %v", err)
	}
	old := now.Add(-2 * time.Hour)
	if err := os.Chtimes(stuck, old, old); err != nil {
		t.Fatalf("age the stuck leftover: %v", err)
	}

	removed := sweepStaleCandidates(dir, now)

	if len(removed) != 0 {
		t.Fatalf("removed = %v, want nothing: the only stale leftover refused removal", removed)
	}
	if _, err := os.Stat(stuck); err != nil {
		t.Fatalf("the stuck leftover is gone (%v), want the failed removal to leave it reported as not removed", err)
	}
}

// seedHeartbeat writes one run's heartbeat file at the age the test gives
// it: fresh when the test's instant is close, dead when it is far.
func seedHeartbeat(t *testing.T, run string, modified time.Time) {
	t.Helper()
	path := filepath.Join(run, heartbeatFileName)
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatalf("seed the heartbeat of %s: %v", run, err)
	}
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatalf("age the heartbeat of %s: %v", run, err)
	}
}

// seedRun makes one candidate run directory at a root age, optionally with
// a heartbeat at its own age, so a sweep test states both facts that judge
// a run's liveness.
func seedRun(t *testing.T, dir, name string, rootAge, heartbeatAge *time.Time) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatalf("seed %s: %v", name, err)
	}
	if rootAge != nil {
		if err := os.Chtimes(path, *rootAge, *rootAge); err != nil {
			t.Fatalf("age the root of %s: %v", name, err)
		}
	}
	if heartbeatAge != nil {
		seedHeartbeat(t, path, *heartbeatAge)
		if rootAge != nil {
			// Writing the heartbeat under the root refreshes the root's own
			// time; put the seeded age back so the test ages what it says.
			if err := os.Chtimes(path, *rootAge, *rootAge); err != nil {
				t.Fatalf("re-age the root of %s: %v", name, err)
			}
		}
	}
	return path
}

func at(t time.Time, delta time.Duration) *time.Time {
	when := t.Add(delta)
	return &when
}

// TestTheSweepKeepsACandidateWhoseHeartbeatIsFresh: a review runs long —
// lenses are allowed ten minutes, a timeout is the caller's to raise — and
// nothing about its candidate changes while it judges, so the root's age
// alone cannot tell a live run from a leftover. The heartbeat can: a run
// that keeps refreshing it survives any sweep, however old its root is.
func TestTheSweepKeepsACandidateWhoseHeartbeatIsFresh(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	live := seedRun(t, dir, "odachi-review-live", at(now, -2*time.Hour), at(now, 0))
	recent := seedRun(t, dir, "odachi-review-recent", at(now, -2*time.Hour), at(now, -time.Minute))

	removed := sweepStaleCandidates(dir, now)

	if len(removed) != 0 {
		t.Fatalf("removed = %v, want nothing: both candidates answered a fresh heartbeat", removed)
	}
	for _, kept := range []string{live, recent} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("live candidate %q was swept (%v), want it untouched while its heartbeat is fresh", kept, err)
		}
	}
}

// TestTheSweepRemovesACandidateWhoseHeartbeatIsThreeMinutesStale: a failed
// Discard stops the heartbeat before it retries, so the leftover's heartbeat
// ages from that final failure — three minutes between the shortened two-
// minute dead age and the old five is already a leftover a later freeze
// may take, even on a young root.
func TestTheSweepRemovesACandidateWhoseHeartbeatIsThreeMinutesStale(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	stale := seedRun(t, dir, "odachi-review-three-minutes-stale", at(now, 0), at(now, -3*time.Minute))

	removed := sweepStaleCandidates(dir, now)

	if len(removed) != 1 || removed[0] != stale {
		t.Fatalf("removed = %v, want only the three-minutes-stale candidate %q", removed, stale)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("the three-minutes-stale candidate survived the sweep: %v", err)
	}
}

// TestTheSweepRemovesACandidateWhoseHeartbeatWentStale: a heartbeat no
// longer refreshed means the process that owned the candidate is gone,
// whatever the root's age says — a run that died young leaves a fresh root
// and a dying heartbeat, and the sweep takes it on the heartbeat's age
// alone once the dead threshold passes.
func TestTheSweepRemovesACandidateWhoseHeartbeatWentStale(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	deadOld := seedRun(t, dir, "odachi-review-dead-a", at(now, -2*time.Hour), at(now, -deadHeartbeatAge-5*time.Minute))
	deadYoung := seedRun(t, dir, "odachi-review-dead-b", at(now, 0), at(now, -deadHeartbeatAge-5*time.Minute))

	removed := sweepStaleCandidates(dir, now)

	if len(removed) != 2 || removed[0] != deadOld || removed[1] != deadYoung {
		t.Fatalf("removed = %v, want both dead-heartbeat candidates %q and %q", removed, deadOld, deadYoung)
	}
	for _, gone := range []string{deadOld, deadYoung} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("candidate %q survived the sweep: %v", gone, err)
		}
	}
}

// TestTheHeartbeatRefreshesWhileTheRunLives: the goroutine is the signal —
// at the test's shortened interval the heartbeat's time must advance on its
// own, and stopping it must leave the registry empty, so a discarded run
// cannot keep answering sweeps from beyond its removal.
func TestTheHeartbeatRefreshesWhileTheRunLives(t *testing.T) {
	original := heartbeatInterval
	heartbeatInterval = 5 * time.Millisecond
	t.Cleanup(func() { heartbeatInterval = original })

	run := t.TempDir()
	startsBefore := heartbeatStarts.Load()
	stopsBefore := heartbeatStops.Load()
	startHeartbeat(run)
	t.Cleanup(func() { stopHeartbeat(run) })
	if heartbeatStarts.Load() != startsBefore+1 {
		t.Fatalf("starts = %d, want the counter to record this heartbeat", heartbeatStarts.Load())
	}
	path := filepath.Join(run, heartbeatFileName)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("the run has no heartbeat after starting one: %v", err)
	}
	first := info.ModTime()
	refreshed := false
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
		info, err := os.Stat(path)
		if err == nil && info.ModTime().After(first) {
			refreshed = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !refreshed {
		t.Fatal("the heartbeat was never refreshed while its run lives")
	}

	stopHeartbeat(run)
	if heartbeatStops.Load() != stopsBefore+1 {
		t.Fatalf("stops = %d, want the counter to record this stop", heartbeatStops.Load())
	}
	if _, ok := heartbeatRegistry.Load(run); ok {
		t.Fatal("the run is still registered after its heartbeat stopped")
	}
	// Stopping twice is the second Discard's shape: not an error, and the
	// registry does not count a stop it did not make.
	stopHeartbeat(run)
	if heartbeatStops.Load() != stopsBefore+1 {
		t.Fatalf("stops = %d after a repeated stop, want it unchanged", heartbeatStops.Load())
	}
}

// TestDiscardStopsTheHeartbeatBeforeRemovingTheRun: Discard is the end of a
// run's life, so the heartbeat stops there — after Discard the run is gone
// and nothing keeps refreshing a directory that no longer stands, and a
// Discard of a directory this process never started stops nothing.
func TestDiscardStopsTheHeartbeatBeforeRemovingTheRun(t *testing.T) {
	run := t.TempDir()
	startHeartbeat(run)
	t.Cleanup(func() { stopHeartbeat(run) })
	stopsBefore := heartbeatStops.Load()

	if err := Discard(run); err != nil {
		t.Fatalf("Discard: %v", err)
	}
	if heartbeatStops.Load() != stopsBefore+1 {
		t.Fatalf("stops = %d, want Discard to have stopped this run's heartbeat once", heartbeatStops.Load())
	}
	if _, ok := heartbeatRegistry.Load(run); ok {
		t.Fatal("the discarded run is still registered")
	}
	if _, err := os.Stat(run); !os.IsNotExist(err) {
		t.Fatalf("the run survived Discard: %v", err)
	}

	if err := Discard(filepath.Join("never", "started")); err != nil {
		t.Fatalf("Discard of an unknown directory: %v, want no error", err)
	}
	if heartbeatStops.Load() != stopsBefore+1 {
		t.Fatalf("stops = %d after discarding an unknown directory, want it unchanged", heartbeatStops.Load())
	}
}
