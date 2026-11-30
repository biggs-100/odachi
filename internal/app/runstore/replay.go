package runstore

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// replayRevision proves one stored pair is the transition the domain would
// produce from the previous reconstructed revision. It recovers the original
// command from the proven event plus the snapshot that resulted from it, applies
// it to the reconstructed run, and requires the produced run and link to encode
// to the stored bytes.
//
// Replay proves domain reachability, not authenticity: a grant, a session or an
// observed model that the domain accepts is not thereby checked against the
// durable grant journal or the runtime. That managed-evidence check is later
// scope.
func replayRevision(previous run.Run, event run.Event, stored run.Run, snapshot []byte, link linkWire, previousHash string) (run.Run, error) {
	cmd, err := commandFrom(event, stored)
	if err != nil {
		return run.Run{}, err
	}
	next, produced, err := previous.Apply(cmd)
	if err != nil {
		return run.Run{}, err
	}
	wantSnapshot, err := encodeSnapshotAt(link.Schema, next)
	if err != nil {
		return run.Run{}, err
	}
	if !bytes.Equal(wantSnapshot, snapshot) {
		return run.Run{}, fmt.Errorf("the domain produces snapshot %q, the record holds %q", digest(wantSnapshot), digest(snapshot))
	}
	wantLink, err := encodeLinkAt(link.Schema, produced, digest(snapshot), previousHash)
	if err != nil {
		return run.Run{}, err
	}
	gotLink, err := marshalLink(link)
	if err != nil {
		return run.Run{}, err
	}
	if !bytes.Equal(gotLink, wantLink) {
		return run.Run{}, fmt.Errorf("the domain produces link %q, the record holds %q", digest(wantLink), digest(gotLink))
	}
	return next, nil
}

// commandFrom rebuilds the command one proven event recorded. The event names
// the transition; the payload comes from the revision it produced, because that
// is the only durable copy of the attempt body, the resulting candidate or the
// routing. Expected, Key, Kind and RunID are preserved exactly, so Apply judges
// the recorded transition and not a reconstructed guess.
func commandFrom(event run.Event, stored run.Run) (run.Command, error) {
	cmd := run.Command{
		RunID:    event.RunID,
		Expected: event.Expected,
		Key:      event.Key,
		Kind:     event.Kind,
	}
	switch event.Kind {
	case run.CommandDispatch, run.CommandSettle:
		if event.Attempt == nil {
			return run.Command{}, fmt.Errorf("a %s event names no attempt", event.Kind)
		}
		attempt, ok := attemptByID(stored.Attempts, *event.Attempt)
		if !ok {
			return run.Command{}, fmt.Errorf("a %s event names attempt %v the snapshot does not hold", event.Kind, *event.Attempt)
		}
		cmd.Attempt = &attempt
	case run.CommandCorrect, run.CommandFinishInline:
		candidate := stored.Candidate
		cmd.Candidate = &candidate
	case run.CommandReclassify:
		if event.Routing == nil {
			return run.Command{}, fmt.Errorf("a reclassify event names no routing")
		}
		routing := *event.Routing
		cmd.Routing = &routing
	case run.CommandBlock:
		if event.Reason == "" {
			return run.Command{}, fmt.Errorf("a block event names no reason")
		}
		cmd.Reason = event.Reason
	case run.CommandAbort:
		if event.Abort == nil {
			return run.Command{}, fmt.Errorf("an abort event names no abort")
		}
		if stored.Abort == nil {
			return run.Command{}, fmt.Errorf("an abort event names a snapshot with no abort")
		}
		abort := *stored.Abort
		abort.Surfaces = slices.Clone(abort.Surfaces)
		if abort.Attempt != event.Abort.Attempt || abort.Stage != event.Abort.Stage {
			return run.Command{}, fmt.Errorf("the abort event and the snapshot name different aborts")
		}
		cmd.Abort = &abort
	}
	return cmd, nil
}

// attemptByID finds the body one event names in the revision that resulted from
// it. The body is copied; the mission slices stay owned by the stored run.
func attemptByID(attempts []run.Attempt, id run.AttemptID) (run.Attempt, bool) {
	index := slices.IndexFunc(attempts, func(attempt run.Attempt) bool { return attempt.ID == id })
	if index < 0 {
		return run.Attempt{}, false
	}
	return attempts[index], true
}
