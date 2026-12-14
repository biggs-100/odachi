// Package lock is the write lock that `odachi start` and `odachi undo` hold
// while they write more than one file.
//
// Atomic writes protect each file; they do not protect the set. Two runs that
// interleave can leave the brief of one beside the fence of the other — every
// file valid, the project incoherent. The lock is the only thing that makes a
// multi-file verb exclusive, and only the multi-file verbs take it: `plan`, `ask`
// and `level --to` write a single file atomically, so a lock there would protect
// nothing and be pure friction.
//
// The domain takes no part: there is no business rule here, only exclusion.
// Everything that touches the filesystem — O_EXCL, the modification time, the
// removal — belongs to the adapter behind the Lock port.
package lock

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/domain/oneline"
)

// File is the lock's name inside the store. One name, so every message that
// names the file names the same one; the store root is the caller's, because
// only the verb knows where the clone's state lives.
const File = "lock"

// StaleAfter is when a lock stops meaning "someone is writing right now" and
// starts meaning "someone was writing and never finished". Ten minutes: longer
// than any interview, shorter than a coffee break.
const StaleAfter = 10 * time.Minute

// Heartbeat is how often a live run restates its lock's modification time. A
// verb whose own budget outlives StaleAfter — a review that waits an hour for a
// slow lens — must keep dating the file while it works; otherwise a second run
// reads the live lock as abandoned, takes it over and the two write the same
// store. A quarter of the window leaves room for three missed beats.
const Heartbeat = StaleAfter / 4

// GoneGrace is how long a lock whose pid is gone must age before it may be
// taken over on the pid evidence. A pid names a process only in its own
// namespace, and nothing in the lock line proves which namespace the writer
// ran in — a hostname does not (WSL inherits the Windows computer name) — so
// the pid evidence never shortens the wait on its own. What travels through
// the filesystem is the heartbeat: a live writer in any namespace keeps
// dating its lock, so its lock never grows older than the grace while it
// lives, while a dead writer's lock ages past it and is taken — still well
// inside StaleAfter, so the grace only accelerates the old rule. See ADR 0061.
const GoneGrace = StaleAfter / 2

// UnknownAge is the age of a lock whose date could not be measured. It is
// negative on purpose: no real age can compare with it by accident, and Age
// says so in words instead of printing "-1s".
const UnknownAge = time.Duration(-1)

// Lock is the exclusivity port. The adapter creates the file with O_EXCL, reads
// its modification time and removes it; this package only ever sees the outcome.
type Lock interface {
	// Acquire tries to take the lock at path for owner (the verb's name).
	// held reports whether the lock is ours now.
	//
	// stale carries the one line the human has to see about the lock that was
	// already there: the announcement when an abandoned lock was taken over
	// ("there was an old lock from …, … ago; I took it"), or the refusal when a
	// live one blocks the run. It is empty only when the file was free.
	Acquire(path, owner string) (held bool, stale string, err error)

	// Release frees the lock, and only the lock this port took: a lock another
	// run took over in the meantime is never removed.
	Release() error
}

// Owner is what the lock file says: who is writing, and since when. Host is
// the writer's hostname when the line records one; a lock written when the
// hostname could not be read has none, and Host is empty.
type Owner struct {
	Verb    string
	PID     string
	Instant string
	Host    string
}

// NewLine is the whole content of a fresh lock: the verb, the pid and the
// instant, on one line, because the refusal has to name a verb, a pid and an
// age, and a file with more than one line is a file no message can summarise.
// The optional fourth token is the writer's hostname when it was readable:
// registered evidence for the human reading a refusal — never a namespace
// proof, and never a gate on the grace (ADR 0061). A binary older than the
// dead-pid rule reads a four-token line as content it cannot read and falls
// back to the full age rule: the safe direction, by construction.
func NewLine(verb string, pid int, now time.Time, host ...string) string {
	line := fmt.Sprintf("%s %d %s", verb, pid, now.UTC().Format(time.RFC3339))
	if len(host) > 0 && host[0] != "" {
		line += " " + host[0]
	}
	return line + "\n"
}

// ParseOwner reads the line NewLine writes: three fields, or four when the
// writer recorded its hostname. ok is false when the content is not that
// shape — a truncated file, a note a human left. The pid and the instant are
// checked, not only counted: three words that are not a pid and an instant are
// exactly the "content we cannot read" the refusal is supposed to name. The
// lock is still a lock: its age still decides, and the messages name the file
// instead of inventing a verb and a pid.
func ParseOwner(data []byte) (Owner, bool) {
	fields := strings.Fields(string(data))
	if len(fields) != 3 && len(fields) != 4 {
		return Owner{}, false
	}
	if _, err := strconv.Atoi(fields[1]); err != nil {
		return Owner{}, false
	}
	if _, err := time.Parse(time.RFC3339, fields[2]); err != nil {
		return Owner{}, false
	}
	owner := Owner{Verb: fields[0], PID: fields[1], Instant: fields[2]}
	if len(fields) == 4 {
		owner.Host = fields[3]
	}
	return owner, true
}

// Age is how an age reads in a message: seconds below a minute, minutes above
// it, and "a while" when the date could not be measured. A human reading "42s
// ago" knows to wait; one reading "900s ago" has to do arithmetic.
func Age(age time.Duration) string {
	if age < 0 {
		return "a while"
	}
	if age < time.Second {
		return "0s"
	}
	return age.Round(time.Second).String()
}

// StaleLine is the announcement a run prints when it took over an abandoned
// lock: one line, because taking a lock that is not yours is something the human
// has to know. path is the lock itself, so the line names the file that was
// found and not a relative guess.
func StaleLine(path string, owner Owner, age time.Duration) string {
	if owner.Verb == "" {
		return fmt.Sprintf("there was an old lock at %s, %s ago; I took it", path, Age(age))
	}
	return fmt.Sprintf("there was an old lock from %s, %s ago; I took it", owner.Verb, Age(age))
}

// GoneLine is the announcement a run prints when it took over the lock of a
// writer whose pid no longer exists and whose lock outlived GoneGrace: one
// line in the same shape as StaleLine, with the dead pid as the cause instead
// of the age. The age is not named because it is not the reason — the pid
// being gone is, and the grace is what made that evidence safe to act on.
func GoneLine(path string, owner Owner) string {
	if owner.PID == "" {
		return fmt.Sprintf("there was an old lock at %s, its pid is gone; I took it", path)
	}
	switch {
	case owner.Verb != "" && owner.Host != "":
		return fmt.Sprintf("there was an old lock from %s on %s, pid %s is gone; I took it", owner.Verb, owner.Host, owner.PID)
	case owner.Verb != "":
		return fmt.Sprintf("there was an old lock from %s, pid %s is gone; I took it", owner.Verb, owner.PID)
	case owner.Host != "":
		return fmt.Sprintf("there was an old lock at %s on %s, pid %s is gone; I took it", path, owner.Host, owner.PID)
	default:
		return fmt.Sprintf("there was an old lock at %s, pid %s is gone; I took it", path, owner.PID)
	}
}

// GoneRefusal is the message when the lock's pid is gone on this machine but
// the lock has not outlived GoneGrace, so the pid proves nothing yet about
// the writer: it may be alive in another namespace, sharing the clone over a
// mount or a share. The sentence claims only what was proved — gone here —
// names the recorded host when the lock has one (evidence for the human
// deciding about that hand deletion, not a namespace proof), names when the
// takeover opens (once the lock has outlived GoneGrace, which a beating
// heartbeat never lets it do), and offers the deletion.
func GoneRefusal(path string, owner Owner, age time.Duration) string {
	where := fmt.Sprintf("pid %s, which is gone on this machine", owner.PID)
	switch {
	case owner.Verb != "" && owner.Host != "":
		where += fmt.Sprintf(" (from %s on %s, %s ago)", owner.Verb, owner.Host, Age(age))
	case owner.Verb != "":
		where += fmt.Sprintf(" (from %s, %s ago)", owner.Verb, Age(age))
	case owner.Host != "":
		where += fmt.Sprintf(" (on %s, %s ago)", owner.Host, Age(age))
	default:
		where += fmt.Sprintf(" (%s ago)", Age(age))
	}
	return fmt.Sprintf(
		"the lock at %s names %s; it is taken over once it is %s old, or delete %s by hand if you know the writer is dead",
		path, where, Age(GoneGrace), path)
}

// Refusal is the message when a live lock blocks a run. It names who is writing,
// how long ago, and the file a human can delete by hand once they are sure
// nothing is running: odachi itself never deletes a live lock.
func Refusal(path string, owner Owner, age time.Duration) string {
	if owner.Verb == "" || owner.PID == "" {
		return fmt.Sprintf(
			"another odachi run is writing to this project (could not read %s, %s ago); wait and try again; if you know nothing is running, delete %s by hand",
			path, Age(age), path)
	}
	return fmt.Sprintf(
		"another odachi run is writing to this project (%s, pid %s, %s ago); wait and try again; if you know nothing is running, delete %s by hand",
		owner.Verb, owner.PID, Age(age), path)
}

// Held is the lock as one verb sees it: taken, announced, or refused.
type Held struct {
	// Notice is the announcement to show before the verb's own answer, when an
	// abandoned lock was taken over. Empty when the lock was free or the run was
	// refused.
	Notice string
	// Refusal is the one line that stops the run before it reads anything.
	// Empty when the lock is ours, or when there is no port to take it with.
	Refusal string

	port Lock
	held bool
}

// Take acquires the lock under root, the clone's store. The caller writes
// `defer held.Release()` right away: a run that fails while holding the lock
// would block the project until the lock grew old.
//
// A nil port takes nothing. That is for a test that is not about the lock; the
// binary always wires one, so every real run of a multi-file verb takes it.
func Take(port Lock, root, verb string) Held {
	if port == nil {
		return Held{}
	}

	path := filepath.Join(root, File)
	held, line, err := port.Acquire(path, verb)

	switch {
	case err != nil:
		// No lock means no exclusive write, and a verb that writes anyway is the
		// incoherent project this whole file exists to prevent.
		return Held{Refusal: oneLine(fmt.Sprintf(
			"could not take %s: %s; check the permissions and try again",
			path, err.Error()))}
	case !held:
		if strings.TrimSpace(line) == "" {
			// An adapter that refuses without saying why still has to name the
			// file: a refusal that cannot be acted on is a dead end.
			line = Refusal(path, Owner{}, UnknownAge)
		}
		return Held{Refusal: oneLine(line)}
	}

	return Held{Notice: oneLine(line), port: port, held: true}
}

// Release frees the lock. It is safe to call twice and safe to call on a
// refusal or a missing port, so every verb can defer it without a condition.
func (h *Held) Release() error {
	if h == nil || !h.held || h.port == nil {
		return nil
	}
	h.held = false
	return h.port.Release()
}

// oneLine keeps every message to a single line, whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}
