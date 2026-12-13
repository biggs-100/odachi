package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/biggs-100/odachi/internal/app/lock"
)

// pidAlive is the liveness probe Acquire asks about the lock's pid: a variable
// so a test can fake the answer the way the lock tests fake the port. The real
// probe is per-OS — pidalive_windows.go and pidalive_unix.go beside this file,
// the same build-tagged-sibling convention detach.go uses.
var pidAlive = probePidAlive

// PidAlive reports whether pid names a living process on this machine — the
// same probe the lock's dead-pid rule relies on, exported so a caller (and the
// end-to-end lock tests) can ask the identical question instead of a
// look-alike. It is namespace-local by nature: a pid from another namespace
// answers about this one, which is why Acquire never acts on a gone answer
// until the lock has also outlived the heartbeat grace.
func PidAlive(pid int) bool { return pidAlive(pid) }

// hostnameOf is this machine's hostname as the lock line records it: a seam so
// a test can stage recorded-host, hostless and lookup-failed runs the way it
// fakes the probe. An empty result — including a failed lookup — writes the
// legacy three-field line; Acquire's decision never reads it either way.
var hostnameOf = func() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return ""
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, host)
}

// HostToken is this machine's hostname as the lock line records it — the one
// implementation of the token rule (lookup, whitespace stripped, empty when
// the machine cannot name itself). The write path asks it through hostnameOf's
// seam; exported so a caller staging a lock by hand records the identical
// token instead of re-deriving a look-alike rule.
func HostToken() string { return hostnameOf() }

// Lock is the Lock adapter: the `lock` file inside the clone's store, created
// with O_EXCL so two runs
// cannot both believe they created it, dated by the filesystem so a lock left by
// a run that died can be told apart from a live one, and removed by the run that
// took it.
//
// Nothing here decides policy. Age is measured here because only the disk knows
// it; whether ten minutes is "abandoned", and what the human reads, belongs to
// internal/app/lock.
type Lock struct {
	// path and mine are what this run wrote. Release compares before removing:
	// a run longer than the staleness window can have its lock taken over by a
	// newer one, and deleting that would break the rule that a live lock is
	// never removed by someone else.
	path string
	mine []byte
	held bool

	// stop is closed once when the refresher must go quiet — on Release, or when
	// the file stops being ours — and done is closed when the ticker goroutine
	// has returned, so Release never leaves it behind.
	stop     chan struct{}
	done     chan struct{}
	stopOnce sync.Once
}

// take records the lock this run wrote and starts restating its date, so a verb
// whose own budget outlives lock.StaleAfter does not read as abandoned halfway.
func (l *Lock) take(path string, line []byte) {
	l.path, l.mine, l.held = path, line, true
	l.startRefresher()
}

// startRefresher keeps the lock young while this run works. One ticker
// goroutine, stopped once and waited for by Release.
func (l *Lock) startRefresher() {
	l.stop = make(chan struct{})
	l.done = make(chan struct{})
	go func() {
		defer close(l.done)
		ticker := time.NewTicker(lock.Heartbeat)
		defer ticker.Stop()
		for {
			select {
			case <-l.stop:
				return
			case <-ticker.C:
				l.Refresh()
			}
		}
	}()
}

// refresh restates the lock's modification time once, and only while the file
// still holds the bytes this run wrote. A missing file was released; a changed
// one was taken over. Either way this run stops dating a file that is no longer
// its own.
func (l *Lock) Refresh() {
	current, err := os.ReadFile(l.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		l.stopRefresher()
		return
	case err != nil:
		return
	}
	if !bytes.Equal(current, l.mine) {
		l.stopRefresher()
		return
	}
	now := time.Now()
	_ = os.Chtimes(l.path, now, now)
}

// stopRefresher closes the stop channel exactly once: Release and a takeover
// both ask for it, and a double close would panic.
func (l *Lock) stopRefresher() {
	l.stopOnce.Do(func() {
		if l.stop != nil {
			close(l.stop)
		}
	})
}

// Acquire takes the lock at path, or reports the one that is already there.
func (l *Lock) Acquire(path, owner string) (bool, string, error) {
	line := []byte(lock.NewLine(owner, os.Getpid(), time.Now(), HostToken()))

	// Two passes at most: the second one exists for the race where the other run
	// released (or was taken over) between the exclusive create and the stat.
	for attempt := 0; attempt < 2; attempt++ {
		err := createExclusive(path, line)
		if err == nil {
			l.take(path, line)
			return true, "", nil
		}
		if !errors.Is(err, os.ErrExist) {
			return false, "", err
		}

		info, statErr := os.Stat(path)
		switch {
		case errors.Is(statErr, os.ErrNotExist):
			continue
		case statErr != nil:
			// The lock is there and its age cannot be measured. It is never
			// ignored, so the run stops and the message names the file.
			return false, lock.Refusal(path, lock.Owner{}, lock.UnknownAge), nil
		}

		// The decision, by the facts only this adapter can measure — the lock's
		// age and whether its pid names a living process here:
		//
		//   pid alive, reused, unparsable or zero → the age rule: refuse until
		//     StaleAfter, then take over announcing the age.
		//   pid proven gone (a positive parsed pid the probe cannot find) →
		//     refuse until GoneGrace, then take over announcing the dead pid.
		//
		// "Gone" is proven only for THIS pid namespace, and no recorded host
		// proves sharing one — WSL inherits the Windows computer name — so the
		// host token never shortens anything; it is evidence for the human.
		// What decides across namespaces is the heartbeat travelling through
		// the filesystem: a writer alive in any namespace keeps dating its
		// lock, so a lock older than GoneGrace (two heartbeats) belongs to a
		// writer that has stopped beating. That is the safety property, and it
		// holds for a matching host, a foreign one and a legacy lock alike.
		age := time.Since(info.ModTime())
		who, known := readOwner(path)
		if !known {
			who = lock.Owner{}
		}
		gone := false
		if pid, err := strconv.Atoi(who.PID); err == nil && pid > 0 && !pidAlive(pid) {
			gone = true
		}

		if gone {
			if age <= lock.GoneGrace {
				return false, lock.GoneRefusal(path, who, age), nil
			}
		} else if age <= lock.StaleAfter {
			// Exactly ten minutes is still a live lock: when the age is the
			// boundary, waiting one more second costs nothing and refusing a
			// live run costs an incoherent project.
			return false, lock.Refusal(path, who, age), nil
		}
		// Past the relevant threshold — grace for a gone pid, StaleAfter for a
		// living or unreadable one — the lock below is taken over.

		// Abandoned. Taking it over is remove-then-exclusive-create, so two runs
		// that find the same old lock cannot both win: the one that loses the
		// create looks again and sees the winner's lock.
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return false, "", err
		}
		if err := createExclusive(path, line); err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return false, "", err
		}
		l.take(path, line)
		if gone {
			return true, lock.GoneLine(path, who), nil
		}
		return true, lock.StaleLine(path, who, age), nil
	}

	return false, lock.Refusal(path, lock.Owner{}, lock.UnknownAge), nil
}

// Release removes the lock, and only if it is still the one this run wrote.
// Stopped reports the channel the refresher closes when it goes quiet: on
// Release, or when another run has taken the lock over.
func (l *Lock) Stopped() <-chan struct{} { return l.stop }

func (l *Lock) Release() error {
	if !l.held {
		return nil
	}
	l.held = false
	l.stopRefresher()
	if l.done != nil {
		<-l.done
	}

	current, err := os.ReadFile(l.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return err
	}
	if !bytes.Equal(current, l.mine) {
		return nil
	}
	if err := os.Remove(l.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// createExclusive writes line to path in one exclusive step. The lock's parent
// directory is the first thing odachi writes in a fresh project, so it is
// created here; a failure to create it is a failure to take the lock.
func createExclusive(path string, line []byte) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(line); err != nil {
		_ = file.Close()
		// A half-written lock would say the wrong owner for ten minutes; the
		// create was ours, so undoing it is safe.
		_ = os.Remove(path)
		return err
	}
	return file.Close()
}

// readOwner reads the lock's one line. A file that cannot be read is as unknown
// as one that says something unexpected: both are still locks.
func readOwner(path string) (lock.Owner, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return lock.Owner{}, false
	}
	return lock.ParseOwner(data)
}
