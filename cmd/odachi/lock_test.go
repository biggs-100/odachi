package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/cli"
)

// lockRel is the lock, relative to the project root. Contract XI pins the name.
const lockRel = ".git/odachi/lock"

// lockPath is that file inside a throwaway project.
func lockPath(dir string) string {
	return filepath.Join(dir, filepath.FromSlash(lockRel))
}

// handLock writes a lock by hand, the way a run that died leaves one, and dates
// it age ago. A negative age leaves the date alone.
func handLock(t *testing.T, dir, content string, age time.Duration) {
	t.Helper()
	path := lockPath(dir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir .odachi: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", lockRel, err)
	}
	if age >= 0 {
		when := time.Now().Add(-age)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatalf("age %s: %v", lockRel, err)
		}
	}
}

// lockExists reports whether the lock file is on disk.
func lockExists(t *testing.T, dir string) bool {
	t.Helper()
	_, err := os.Stat(lockPath(dir))
	switch {
	case err == nil:
		return true
	case os.IsNotExist(err):
		return false
	default:
		t.Fatalf("stat %s: %v", lockRel, err)
		return false
	}
}

// TestTheLockIsOneLineAndGoesAway pins the adapter's half of Contract XI: an
// exclusive create, one line with verb/pid/instant, and a release that removes
// it.
func TestTheLockIsOneLineAndGoesAway(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	guard := &osLock{}

	held, line, err := guard.Acquire(lockPath(dir), "start")
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if !held {
		t.Fatalf("Acquire held = false on a free lock (line: %q)", line)
	}
	if line != "" {
		t.Errorf("Acquire line = %q, want empty when the lock was free", line)
	}
	if !lockExists(t, dir) {
		t.Fatal("Acquire did not leave the lock file on disk")
	}

	data, err := os.ReadFile(lockPath(dir))
	if err != nil {
		t.Fatalf("read %s: %v", lockRel, err)
	}
	content := string(data)
	if !strings.HasSuffix(content, "\n") || strings.Count(content, "\n") != 1 {
		t.Fatalf("lock content = %q, want exactly one line", content)
	}
	owner, ok := lock.ParseOwner(data)
	if !ok {
		t.Fatalf("lock content = %q, want verb, pid and instant", content)
	}
	if owner.Verb != "start" {
		t.Errorf("lock verb = %q, want start", owner.Verb)
	}
	if owner.PID != strconv.Itoa(os.Getpid()) {
		t.Errorf("lock pid = %q, want %d", owner.PID, os.Getpid())
	}
	if _, err := time.Parse(time.RFC3339, owner.Instant); err != nil {
		t.Errorf("lock instant = %q, want an RFC3339 date: %v", owner.Instant, err)
	}
	if fields := strings.Fields(content); len(fields) != 4 || fields[3] != lockHostToken(t) {
		t.Errorf("lock content = %q, want verb, pid, instant and this machine's hostname token", content)
	}

	if err := guard.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if lockExists(t, dir) {
		t.Error("Release left the lock behind")
	}
	if err := guard.Release(); err != nil {
		t.Fatalf("second Release: %v", err)
	}
}

// TestALiveLockRefusesAndIsNeverDeleted: a fresh lock is another run writing
// right now. odachi names it, refuses, and leaves it exactly where it is.
func TestALiveLockRefusesAndIsNeverDeleted(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	first := &osLock{}
	if held, _, err := first.Acquire(lockPath(dir), "start"); err != nil || !held {
		t.Fatalf("first Acquire: held=%v err=%v", held, err)
	}
	before, err := os.ReadFile(lockPath(dir))
	if err != nil {
		t.Fatalf("read %s: %v", lockRel, err)
	}

	second := &osLock{}
	held, line, err := second.Acquire(lockPath(dir), "undo")
	if err != nil {
		t.Fatalf("second Acquire: %v", err)
	}
	if held {
		t.Fatal("second Acquire held a lock another run is holding")
	}
	for _, want := range []string{
		"another odachi run is writing to this project",
		"start, pid " + strconv.Itoa(os.Getpid()),
		" ago",
		lockPath(dir),
	} {
		if !strings.Contains(line, want) {
			t.Errorf("refusal = %q, want it to contain %q", line, want)
		}
	}

	// Never deleted, and never rewritten: the owner is still there for whoever
	// comes next.
	after, err := os.ReadFile(lockPath(dir))
	if err != nil {
		t.Fatalf("read %s after the refusal: %v", lockRel, err)
	}
	if string(after) != string(before) {
		t.Errorf("the refusal rewrote %s: %q -> %q", lockRel, before, after)
	}
	if err := second.Release(); err != nil {
		t.Fatalf("Release on a refusal: %v", err)
	}
	if !lockExists(t, dir) {
		t.Error("the refusal deleted the owner's lock")
	}

	if err := first.Release(); err != nil {
		t.Fatalf("first Release: %v", err)
	}
	if lockExists(t, dir) {
		t.Error("the owner's Release left the lock behind")
	}
}

// TestAStaleLockIsTakenOver: older than ten minutes means the run that wrote it
// died. It is taken over — one line says so — and the new run owns the file.
func TestAStaleLockIsTakenOver(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	handLock(t, dir, "start 111 2026-10-21T10:00:00Z\n", lock.StaleAfter+time.Minute)

	guard := &osLock{}
	held, line, err := guard.Acquire(lockPath(dir), "undo")
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if !held {
		t.Fatalf("Acquire held = false on an abandoned lock (line: %q)", line)
	}
	for _, want := range []string{"there was an old lock from start", "I took it"} {
		if !strings.Contains(line, want) {
			t.Errorf("announcement = %q, want it to contain %q", line, want)
		}
	}

	data, err := os.ReadFile(lockPath(dir))
	if err != nil {
		t.Fatalf("read %s: %v", lockRel, err)
	}
	if owner, ok := lock.ParseOwner(data); !ok || owner.Verb != "undo" || owner.PID != strconv.Itoa(os.Getpid()) {
		t.Errorf("lock content = %q, want the new owner (undo, %d)", data, os.Getpid())
	}

	if err := guard.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if lockExists(t, dir) {
		t.Error("Release left the taken-over lock behind")
	}
}

// TestAnUnreadableLockIsJudgedByItsAge: a lock with unexpected content is never
// ignored. Old, it is taken over with a line; fresh, it blocks naming the file.
func TestAnUnreadableLockIsJudgedByItsAge(t *testing.T) {
	t.Parallel()
	fresh := t.TempDir()
	handLock(t, fresh, "basura sin forma\n", 30*time.Second)

	guard := &osLock{}
	held, line, err := guard.Acquire(lockPath(fresh), "start")
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if held {
		t.Fatal("Acquire took a fresh lock it could not read")
	}
	for _, want := range []string{"another odachi run is writing to this project", "could not read " + lockPath(fresh), " ago"} {
		if !strings.Contains(line, want) {
			t.Errorf("refusal = %q, want it to contain %q", line, want)
		}
	}
	if !lockExists(t, fresh) {
		t.Error("the refusal deleted a lock it could not read")
	}

	old := t.TempDir()
	handLock(t, old, "basura sin forma\n", 30*time.Minute)
	taken := &osLock{}
	held, line, err = taken.Acquire(lockPath(old), "start")
	if err != nil {
		t.Fatalf("Acquire on the old lock: %v", err)
	}
	if !held {
		t.Fatalf("Acquire held = false on an old lock with unexpected content (line: %q)", line)
	}
	for _, want := range []string{"there was an old lock", lockPath(old), "I took it"} {
		if !strings.Contains(line, want) {
			t.Errorf("announcement = %q, want it to contain %q", line, want)
		}
	}
	if err := taken.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
}

// TestReleaseNeverDeletesSomebodyElsesLock: a run that outlives the staleness
// window can have its lock taken over. Its Release must not remove the new
// owner's lock.
func TestReleaseNeverDeletesSomebodyElsesLock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	guard := &osLock{}
	if held, _, err := guard.Acquire(lockPath(dir), "start"); err != nil || !held {
		t.Fatalf("Acquire: held=%v err=%v", held, err)
	}

	// Another run took it over after ten minutes of interview.
	taken := "undo 999 2026-10-21T16:00:00Z\n"
	if err := os.WriteFile(lockPath(dir), []byte(taken), 0o644); err != nil {
		t.Fatalf("write %s: %v", lockRel, err)
	}

	if err := guard.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	data, err := os.ReadFile(lockPath(dir))
	if err != nil {
		t.Fatalf("read %s after Release: %v", lockRel, err)
	}
	if string(data) != taken {
		t.Errorf("lock content after Release = %q, want the other run's %q", data, taken)
	}
}

// TestTheLockRefresherRestatesItsAge: a verb whose budget outlives StaleAfter
// must keep its lock young, or a second run reads a live lock as abandoned.
func TestTheLockRefresherRestatesItsAge(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	guard := &osLock{}
	if held, _, err := guard.Acquire(lockPath(dir), "review"); err != nil || !held {
		t.Fatalf("Acquire: held=%v err=%v", held, err)
	}
	t.Cleanup(func() { _ = guard.Release() })

	old := time.Now().Add(-2 * lock.StaleAfter)
	if err := os.Chtimes(lockPath(dir), old, old); err != nil {
		t.Fatalf("back-date %s: %v", lockRel, err)
	}

	guard.Refresh()

	info, err := os.Stat(lockPath(dir))
	if err != nil {
		t.Fatalf("stat %s: %v", lockRel, err)
	}
	if age := time.Since(info.ModTime()); age > time.Minute {
		t.Errorf("lock age after refresh = %s, want it restated to now", age)
	}
}

// TestTheLockRefresherStopsWhenTheLockIsTakenOver: another run replaced the
// file, so its mtime belongs to that run; the old run's refresher must not date
// it and must stop.
func TestTheLockRefresherStopsWhenTheLockIsTakenOver(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	guard := &osLock{}
	if held, _, err := guard.Acquire(lockPath(dir), "review"); err != nil || !held {
		t.Fatalf("Acquire: held=%v err=%v", held, err)
	}
	t.Cleanup(func() { _ = guard.Release() })

	taken := "undo 999 2026-10-21T16:00:00Z\n"
	if err := os.WriteFile(lockPath(dir), []byte(taken), 0o644); err != nil {
		t.Fatalf("write %s: %v", lockRel, err)
	}
	old := time.Now().Add(-2 * lock.StaleAfter)
	if err := os.Chtimes(lockPath(dir), old, old); err != nil {
		t.Fatalf("back-date %s: %v", lockRel, err)
	}

	guard.Refresh()

	info, err := os.Stat(lockPath(dir))
	if err != nil {
		t.Fatalf("stat %s: %v", lockRel, err)
	}
	if age := time.Since(info.ModTime()); age < lock.StaleAfter {
		t.Errorf("the refresher re-dated another run's lock: age = %s, want it untouched", age)
	}
	select {
	case <-guard.Stopped():
		// stopped, as it must after the takeover
	default:
		t.Error("the refresher kept running after its lock was taken over")
	}
}

// TestTheHeartbeatFitsInsideTheStalenessWindow: the heartbeat has to fire
// several times before a live lock would be read as abandoned.
func TestTheHeartbeatFitsInsideTheStalenessWindow(t *testing.T) {
	t.Parallel()
	if lock.Heartbeat <= 0 || lock.Heartbeat >= lock.StaleAfter {
		t.Fatalf("Heartbeat = %s, want 0 < Heartbeat < StaleAfter (%s)", lock.Heartbeat, lock.StaleAfter)
	}
}

// startArgs is a full `start` invocation with every answer as a flag. JSON is
// left out so the test reads the human line.
func startArgs(extra ...string) []string {
	args := []string{"start"}
	args = append(args, extra...)
	for _, flag := range allFlags() {
		if flag != "--json" {
			args = append(args, flag)
		}
	}
	return args
}

// TestStartLeavesNoLockBehind is the ordinary case end to end: the lock exists
// while start writes and is gone when it returns.
func TestStartLeavesNoLockBehind(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)

	if code, _, stderr := runDir(t, dir, startArgs(), ""); code != 0 {
		t.Fatalf("start: exit %d, stderr=%s", code, stderr)
	}
	if lockExists(t, dir) {
		t.Error("start left the store lock behind")
	}
}

// lockHostToken is this machine's hostname token, asked of the one
// implementation the lock writer uses (cli.HostToken) — a test that
// re-derived the rule could agree with a broken writer. A machine that cannot
// name itself cannot stage the host-naming cases; the skip names the
// condition and what unblocks it.
func lockHostToken(t *testing.T) string {
	t.Helper()
	host := cli.HostToken()
	if host == "" {
		t.Skipf("os.Hostname unavailable: the host-naming lock cases need a hostname token; unblocks on a machine that can name itself")
	}
	return host
}

// TestStartIsRefusedByALiveLockAndTouchesNothing: the run stops before reading
// an artifact, and every byte in the project is exactly as it was. The planted
// writer is this test process: runDir drives the CLI in-process, so its pid is
// provably alive for the whole run — an invented pid would prove nothing about
// a live lock now that a dead one is taken over.
func TestStartIsRefusedByALiveLockAndTouchesNothing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	if code, _, stderr := runDir(t, dir, startArgs(), ""); code != 0 {
		t.Fatalf("first start: exit %d, stderr=%s", code, stderr)
	}
	handLock(t, dir, fmt.Sprintf("start %d 2026-10-21T15:47:03Z %s\n", os.Getpid(), lockHostToken(t)), 30*time.Second)
	before := tree(t, dir)

	code, stdout, stderr := runDir(t, dir, startArgs("--force"), "")
	if code != 1 {
		t.Fatalf("second start: exit %d, want 1 (stdout=%s stderr=%s)", code, stdout, stderr)
	}
	for _, want := range []string{
		"another odachi run is writing to this project",
		"start, pid " + strconv.Itoa(os.Getpid()),
		" ago",
		lockPath(dir),
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
	if strings.Count(strings.TrimSpace(stderr), "\n") != 0 {
		t.Errorf("the refusal must be one line: %q", stderr)
	}

	after := tree(t, dir)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("the refused run changed the project:\nbefore: %v\nafter:  %v", keys(before), keys(after))
		for path, content := range after {
			if before[path] != content {
				t.Errorf("  %s: %q -> %q", path, before[path], content)
			}
		}
	}

	// --json carries the same message.
	code, stdout, _ = runDir(t, dir, append(startArgs("--force"), "--json"), "")
	if code != 1 {
		t.Fatalf("start --json: exit %d, want 1 (stdout=%s)", code, stdout)
	}
	if !strings.Contains(stdout, "another odachi run is writing to this project") {
		t.Errorf("--json = %q, want the same refusal", stdout)
	}
}

// TestLockPidHelperProcess is the child half of deadChildPid: under the test
// binary's own -test.run it returns at once, leaving a pid that no longer
// exists. It must return normally, never os.Exit: the child's TestMain
// cleanup (its temp home and git template dirs) runs only after m.Run
// returns, and an exit here would leak both dirs on every spawn. Without the
// env flag it does nothing, which is its whole job in the parent suite.
func TestLockPidHelperProcess(t *testing.T) {
	if os.Getenv("ODACHI_TEST_LOCK_PID_HELPER") != "1" {
		return
	}
}

// deadChildPid returns a pid the lock adapter's own probe proves dead right
// now: spawn the helper, reap it, ask the probe. The OS may recycle the pid
// into a living process before the probe looks, so a bounded number of fresh
// children are tried — a respawn costs a process, a flake costs trust.
func deadChildPid(t *testing.T) int {
	t.Helper()
	const attempts = 6
	for attempt := 1; attempt <= attempts; attempt++ {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLockPidHelperProcess$")
		cmd.Env = append(os.Environ(), "ODACHI_TEST_LOCK_PID_HELPER=1")
		if err := cmd.Start(); err != nil {
			t.Fatalf("starting the helper child: %v", err)
		}
		pid := cmd.Process.Pid
		if err := cmd.Wait(); err != nil {
			t.Fatalf("reaping the helper child: %v", err)
		}
		if !cli.PidAlive(pid) {
			return pid
		}
	}
	t.Fatalf("no reaped child's pid stayed dead across %d attempts (recycled each time?)", attempts)
	return 0
}

// TestStartTakesOverALockWhosePidIsGone: a run killed a while ago left a lock
// naming a pid that no longer exists, untouched past the
// grace — the heartbeat's silence is the proof no namespace trick can fake.
// Through the real adapter wiring, start proceeds, the notice names the dead
// pid, and the project gets its artifacts with no lock left behind.
func TestStartTakesOverALockWhosePidIsGone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	pid := deadChildPid(t)
	host := lockHostToken(t)
	handLock(t, dir, fmt.Sprintf("start %d 2026-10-21T15:47:03Z %s\n", pid, host), lock.GoneGrace+time.Minute)

	code, stdout, stderr := runDir(t, dir, startArgs(), "")
	if code != 0 {
		t.Fatalf("start with a dead pid's lock past the grace: exit %d, stderr=%s", code, stderr)
	}
	for _, want := range []string{"on " + host, "pid " + strconv.Itoa(pid) + " is gone", "I took it"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout = %q, want it to contain %q", stdout, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "brief.md")); err != nil {
		t.Errorf("start did not write brief.md after taking over: %v", err)
	}
	if lockExists(t, dir) {
		t.Error("start left the store lock behind after taking over a dead pid's lock")
	}
}

// TestStartRefusedByAFreshDeadPidLockInsideTheGrace: a seconds-old lock whose
// pid is gone here still refuses while inside the grace — the pid proves
// nothing across namespaces, and a live foreign writer's heartbeat keeps its
// lock this young. The refusal names the dead pid and when the takeover opens;
// the lock stays where it was.
func TestStartRefusedByAFreshDeadPidLockInsideTheGrace(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	pid := deadChildPid(t)
	host := lockHostToken(t)
	handLock(t, dir, fmt.Sprintf("start %d 2026-10-21T15:47:03Z %s\n", pid, host), 3*time.Second)

	code, _, stderr := runDir(t, dir, startArgs(), "")
	if code != 1 {
		t.Fatalf("start with a fresh dead-pid lock: exit %d, want 1 (stderr=%s)", code, stderr)
	}
	for _, want := range []string{
		"pid " + strconv.Itoa(pid),
		"is gone on this machine",
		"on " + host,
		lock.Age(lock.GoneGrace),
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
	if !lockExists(t, dir) {
		t.Error("the grace refusal deleted the dead pid's lock")
	}
}

// keys lists a snapshot's paths, sorted: a failure reads better than a map dump.
func keys(files map[string]string) []string {
	out := make([]string, 0, len(files))
	for path := range files {
		out = append(out, path)
	}
	slices.Sort(out)
	return out
}

// TestAnOldLockIsTakenOverEndToEnd: the line reaches the human and the run
// completes with the lock released.
func TestAnOldLockIsTakenOverEndToEnd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	handLock(t, dir, "start 111 2026-10-21T10:00:00Z\n", 30*time.Minute)

	code, stdout, stderr := runDir(t, dir, startArgs(), "")
	if code != 0 {
		t.Fatalf("start with an old lock: exit %d, stderr=%s", code, stderr)
	}
	for _, want := range []string{"there was an old lock from start", "I took it"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout = %q, want it to contain %q", stdout, want)
		}
	}
	if lockExists(t, dir) {
		t.Error("start left the store lock behind after taking over an old one")
	}
}

// TestTheSingleFileVerbsTakeNoLock: plan, ask and level write one file each,
// atomically, so a lock would protect nothing and only add friction.
func TestTheSingleFileVerbsTakeNoLock(t *testing.T) {
	t.Parallel()
	dir, _ := startedProject(t)
	if lockExists(t, dir) {
		t.Fatal("the project started with a lock on disk")
	}

	commands := [][]string{
		{"plan", "un paso más"},
		{"ask", "¿Los turnos se pueden cancelar?"},
		{"level"},
	}
	for _, args := range commands {
		if code, _, stderr := runDir(t, dir, args, ""); code != 0 {
			t.Fatalf("%v: exit %d, stderr=%s", args, code, stderr)
		}
		if lockExists(t, dir) {
			t.Errorf("%v created %s", args, lockRel)
		}
	}
}

// TestAFailingStartLeavesNoLockBehind: a flag error never reaches the verb, and
// a verb-level failure releases with defer. Neither leaves a lock that would
// block the project for ten minutes.
func TestAFailingStartLeavesNoLockBehind(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)

	// A flag the command does not have: start never runs.
	if code, _, stderr := runDir(t, dir, []string{"start", "--no-existe"}, ""); code != 1 {
		t.Fatalf("start --no-existe: exit %d, want 1 (stderr=%s)", code, stderr)
	}
	if lockExists(t, dir) {
		t.Error("a failed flag parse created the store lock")
	}

	// A run that starts, takes the lock and then stops on its own rule.
	if code, _, stderr := runDir(t, dir, startArgs(), ""); code != 0 {
		t.Fatalf("first start: exit %d, stderr=%s", code, stderr)
	}
	code, _, stderr := runDir(t, dir, startArgs(), "") // brief.md exists, no --force
	if code != 1 {
		t.Fatalf("second start without --force: exit %d, want 1 (stderr=%s)", code, stderr)
	}
	if !strings.Contains(stderr, "--force") {
		t.Errorf("stderr = %q, want it to name --force", stderr)
	}
	if lockExists(t, dir) {
		t.Error("a start that failed on its own rule left the store lock behind")
	}
}
