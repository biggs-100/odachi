package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/lock"
)

// writeExistingLock puts a lock file where a dead or distant run left it: the
// given content, dated age ago. The adapter reads both the way a second run
// would, so a test names the content and the age and nothing else.
func writeExistingLock(t *testing.T, content string, age time.Duration) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), lock.File)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing the existing lock: %v", err)
	}
	when := time.Now().Add(-age)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatalf("aging the existing lock: %v", err)
	}
	return path
}

// fakePidAlive replaces the liveness probe for one test and records every pid
// it was asked about, so a case can pin both the answer and whether the probe
// was consulted at all.
func fakePidAlive(t *testing.T, alive bool) *[]int {
	t.Helper()
	asked := &[]int{}
	orig := pidAlive
	pidAlive = func(pid int) bool {
		*asked = append(*asked, pid)
		return alive
	}
	t.Cleanup(func() { pidAlive = orig })
	return asked
}

// takeLock acquires path with one Lock and releases it at test end, so the
// heartbeat goroutine never outlives the test.
func takeLock(t *testing.T, path string) (*Lock, bool, string) {
	t.Helper()
	l := &Lock{}
	held, line, err := l.Acquire(path, "start")
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if held {
		t.Cleanup(func() {
			if err := l.Release(); err != nil {
				t.Errorf("Release: %v", err)
			}
		})
	}
	return l, held, line
}

// TestADeadPidLockWaitsOutTheGrace: a run killed mid-review leaves a lock
// whose pid no longer exists. A gone pid is proven only in this namespace, so
// it never shortens the grace: fresh, the lock refuses naming the pid and when
// the takeover opens; past the grace, the heartbeat's silence is the proof and
// the lock is taken, the notice naming the dead pid because taking a lock that
// is not yours is something the human sees.
func TestADeadPidLockWaitsOutTheGrace(t *testing.T) {
	asked := fakePidAlive(t, false)
	path := writeExistingLock(t, lock.NewLine("review", 4242, time.Now()), 3*time.Second)

	_, held, line := takeLock(t, path)
	if held {
		t.Fatalf("Acquire took a fresh dead-pid lock inside the grace on pid evidence alone: %q", line)
	}
	for _, want := range []string{"pid 4242", "is gone on this machine", lock.Age(lock.GoneGrace)} {
		if !strings.Contains(line, want) {
			t.Errorf("grace refusal = %q, want it to contain %q", line, want)
		}
	}
	if len(*asked) != 1 || (*asked)[0] != 4242 {
		t.Errorf("probe asked about %v, want exactly [4242]", *asked)
	}
	if owner, ok := readOwner(path); !ok || owner.PID != "4242" {
		t.Errorf("lock after grace refusal names pid %q (ok=%v), want the untouched 4242", owner.PID, ok)
	}

	old := writeExistingLock(t, lock.NewLine("review", 4242, time.Now()), lock.GoneGrace+time.Minute)
	_, held, line = takeLock(t, old)
	if !held {
		t.Fatalf("Acquire refused a dead-pid lock past the grace: %q", line)
	}
	for _, want := range []string{"pid 4242 is gone", "I took it"} {
		if !strings.Contains(line, want) {
			t.Errorf("takeover line = %q, want it to contain %q", line, want)
		}
	}
	owner, ok := readOwner(old)
	if !ok || owner.PID != strconv.Itoa(os.Getpid()) {
		t.Errorf("lock after takeover names pid %q (ok=%v), want this run's %d", owner.PID, ok, os.Getpid())
	}
}

// TestALivePidLockKeepsRefusingWhileYoung: a living writer — or a pid since
// reused by another process — keeps the heartbeat rule exactly as before: a
// young lock refuses, naming the writer, and the file is left alone.
func TestALivePidLockKeepsRefusingWhileYoung(t *testing.T) {
	asked := fakePidAlive(t, true)
	path := writeExistingLock(t, lock.NewLine("review", 4242, time.Now()), 3*time.Second)

	_, held, line := takeLock(t, path)
	if held {
		t.Fatalf("Acquire took a young lock whose pid lives: %q", line)
	}
	for _, want := range []string{"another odachi run is writing", "pid 4242", "wait and try again"} {
		if !strings.Contains(line, want) {
			t.Errorf("refusal = %q, want it to contain %q", line, want)
		}
	}
	if len(*asked) != 1 || (*asked)[0] != 4242 {
		t.Errorf("probe asked about %v, want exactly [4242]", *asked)
	}
	owner, ok := readOwner(path)
	if !ok || owner.PID != "4242" {
		t.Errorf("lock after refusal names pid %q (ok=%v), want the untouched 4242", owner.PID, ok)
	}
}

// TestALivePidLockWhoseHeartbeatWentStaleIsStillTakenOverByAge: liveness only
// accelerates dead detection; the age rule remains the backstop for a writer
// whose pid lives on (reused, or a run that stopped heartbeating).
func TestALivePidLockWhoseHeartbeatWentStaleIsStillTakenOverByAge(t *testing.T) {
	fakePidAlive(t, true)
	path := writeExistingLock(t, lock.NewLine("review", 4242, time.Now()), lock.StaleAfter+time.Minute)

	_, held, line := takeLock(t, path)
	if !held {
		t.Fatalf("Acquire refused a stale lock: %q", line)
	}
	if strings.Contains(line, "is gone") {
		t.Errorf("takeover line = %q, want the age announcement, not a dead-pid one", line)
	}
	for _, want := range []string{"there was an old lock from review", "I took it"} {
		if !strings.Contains(line, want) {
			t.Errorf("takeover line = %q, want it to contain %q", line, want)
		}
	}
}

// TestADeadPidLockWithAHostTokenWaitsOutTheGrace: an interim build wrote a
// fourth host token; the tolerant reader still parses such a line, and the
// decision never consults the token — a dead pid simply waits out the grace
// exactly like every other lock. This pins only that refusal.
func TestADeadPidLockWithAHostTokenWaitsOutTheGrace(t *testing.T) {
	fakePidAlive(t, false)

	path := writeExistingLock(t, "review 4242 2026-10-21T15:47:03Z otherbox\n", 3*time.Second)
	_, held, line := takeLock(t, path)
	if held {
		t.Fatalf("Acquire took a fresh lock inside the grace on pid evidence alone: %q", line)
	}
	for _, want := range []string{"pid 4242", "is gone on this machine", lock.Age(lock.GoneGrace)} {
		if !strings.Contains(line, want) {
			t.Errorf("grace refusal = %q, want it to contain %q", line, want)
		}
	}
}

// TestAWrittenLockIsExactlyThreeFields: the line this code writes is verb, pid
// and instant and nothing else — the shape every binary sharing the clone,
// including one that predates the dead-pid rule, must be able to read.
func TestAWrittenLockIsExactlyThreeFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), lock.File)
	_, held, _ := takeLock(t, path)
	if !held {
		t.Fatal("Acquire refused a free lock")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the written lock: %v", err)
	}
	if fields := strings.Fields(string(data)); len(fields) != 3 {
		t.Errorf("written lock = %q, want exactly three fields (verb, pid, instant)", data)
	}
	if owner, ok := readOwner(path); !ok || owner.PID != strconv.Itoa(os.Getpid()) {
		t.Errorf("written lock owner = %+v ok=%v, want this run's pid %d", owner, ok, os.Getpid())
	}
}

// TestAnUnreadableLockKeepsTheAgeRuleAndNeverAsksTheProbe: content that is not
// a lock line — a legacy file, a note, a half-written crash — has no pid to
// trust, so no guessing: young refuses, stale is taken over by age, and the
// probe is never consulted.
func TestAnUnreadableLockKeepsTheAgeRuleAndNeverAsksTheProbe(t *testing.T) {
	const junk = "basura sin forma ni pid\n"

	asked := fakePidAlive(t, false)
	young := writeExistingLock(t, junk, 3*time.Second)
	_, held, line := takeLock(t, young)
	if held {
		t.Fatalf("Acquire took a young unreadable lock: %q", line)
	}
	if !strings.Contains(line, young) {
		t.Errorf("refusal = %q, want it to name the file %q", line, young)
	}

	stale := writeExistingLock(t, junk, lock.StaleAfter+time.Minute)
	_, held, line = takeLock(t, stale)
	if !held {
		t.Fatalf("Acquire refused a stale unreadable lock: %q", line)
	}
	if !strings.Contains(line, stale) || !strings.Contains(line, "I took it") {
		t.Errorf("takeover line = %q, want it to name %q as taken", line, stale)
	}
	if len(*asked) != 0 {
		t.Errorf("probe asked about %v for an unreadable lock, want never consulted", *asked)
	}
}

// TestANonPositivePidLockKeepsTheAgeRule: a parsed line can still carry pid 0
// or a negative from a foreign writer. Zero is not a process; the probe is not
// asked, and the age rule alone decides.
func TestANonPositivePidLockKeepsTheAgeRule(t *testing.T) {
	asked := fakePidAlive(t, false)
	path := writeExistingLock(t, lock.NewLine("review", 0, time.Now()), 3*time.Second)

	_, held, line := takeLock(t, path)
	if held {
		t.Fatalf("Acquire took a young lock with pid 0: %q", line)
	}
	if len(*asked) != 0 {
		t.Errorf("probe asked about %v for pid 0, want never consulted", *asked)
	}
}

// TestPidAliveHelperProcess is the child half of the real-probe test: under the
// test binary's own -test.run it returns at once, leaving a pid that no longer
// exists. It returns normally, never os.Exit, so a TestMain cleanup — here or
// added later — still runs before the child dies. Run without the env flag it
// does nothing, which is its whole job in the parent suite.
func TestPidAliveHelperProcess(t *testing.T) {
	if os.Getenv("ODACHI_TEST_PID_HELPER") != "1" {
		return
	}
}

// TestTheRealProbeSeesThisProcessAliveAndAReapedChildDead: the fake can lie
// by construction, so the platform probe itself is pinned once against the OS
// — this process alive, a spawned-then-reaped child's pid dead. The dead leg
// retries with a fresh child a bounded number of times: the OS may recycle
// the reaped pid into a living process before the probe looks, and reaping
// another child costs a process spawn, not a flake.
func TestTheRealProbeSeesThisProcessAliveAndAReapedChildDead(t *testing.T) {
	if !probePidAlive(os.Getpid()) {
		t.Errorf("probePidAlive(%d) = false for this very process", os.Getpid())
	}

	const attempts = 6
	for attempt := 1; attempt <= attempts; attempt++ {
		cmd := exec.Command(os.Args[0], "-test.run=^TestPidAliveHelperProcess$")
		cmd.Env = append(os.Environ(), "ODACHI_TEST_PID_HELPER=1")
		if err := cmd.Start(); err != nil {
			t.Fatalf("starting the helper child: %v", err)
		}
		pid := cmd.Process.Pid
		if err := cmd.Wait(); err != nil {
			t.Fatalf("reaping the helper child: %v", err)
		}
		if !probePidAlive(pid) {
			return
		}
	}
	t.Errorf("probePidAlive kept reporting reaped children alive after %d attempts (pid recycled each time?)", attempts)
}
