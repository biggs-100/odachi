package lease

import "strconv"

// Recovery classifies one lease entry from evidence that is authoritative, never
// from age, owner text or a timeout. The run journal is the only proof of a
// settled attempt: a pending, missing or unreadable attempt preserves the lease,
// because deleting work on suspicion is the failure this rule exists to prevent.
//
// The domain is pure. It reads no disk: the caller inspects the record and the
// worktree and hands the observations here, so the classification is one table a
// test can prove without a filesystem.
//
// The two mutations are ordered. A stale lease removes its worktree first and
// its record second, because the record is the claim: a record without a worktree
// is an orphan a later run can still finish, while a worktree without a record is
// a checkout no attempt can ever find again.

// Settlement is the authoritative evidence about the attempt that holds a lease.
type Settlement uint8

const (
	// SettlementUnknown means no authoritative evidence was read. It preserves
	// the lease: absence of proof is not proof of death.
	SettlementUnknown Settlement = iota
	// SettlementRunning means the attempt was dispatched and has no recorded
	// result, so its work may be live.
	SettlementRunning
	// SettlementSettled means the attempt recorded a terminal outcome.
	SettlementSettled
)

// Valid reports whether the settlement is in the closed vocabulary.
func (settlement Settlement) Valid() bool {
	switch settlement {
	case SettlementUnknown, SettlementRunning, SettlementSettled:
		return true
	default:
		return false
	}
}

// String returns the word a report prints.
func (settlement Settlement) String() string {
	switch settlement {
	case SettlementUnknown:
		return "unknown"
	case SettlementRunning:
		return "running"
	case SettlementSettled:
		return "settled"
	default:
		return "invalid(" + strconv.Itoa(int(settlement)) + ")"
	}
}

// Presence is what an inspection observed at one lease path. It is inspected
// without following a link: a link where a lease belongs is an entry this build
// did not publish.
type Presence uint8

const (
	// PresenceUnknown means the path could not be classified, so nothing may be
	// deleted from it.
	PresenceUnknown Presence = iota
	// PresencePresent means the expected entry exists.
	PresencePresent
	// PresenceAbsent means there is nothing under the path.
	PresenceAbsent
)

// Valid reports whether the presence is in the closed vocabulary.
func (presence Presence) Valid() bool {
	switch presence {
	case PresenceUnknown, PresencePresent, PresenceAbsent:
		return true
	default:
		return false
	}
}

// String returns the word a report prints.
func (presence Presence) String() string {
	switch presence {
	case PresenceUnknown:
		return "unknown"
	case PresencePresent:
		return "present"
	case PresenceAbsent:
		return "absent"
	default:
		return "invalid(" + strconv.Itoa(int(presence)) + ")"
	}
}

// Evidence is what one lease entry proves: the settlement of the attempt that
// holds it and whether its record and its worktree are on disk.
type Evidence struct {
	Settlement Settlement
	Record     Presence
	Worktree   Presence
}

// Kind is the classification recovery acts on. Only KindStale and KindOrphan
// authorize a deletion, and each names exactly which entry may go.
type Kind uint8

const (
	// KindNone is an identity with neither a record nor a worktree: nothing to
	// recover.
	KindNone Kind = iota
	// KindLiveOrUnknown is a lease that may be live. It is reported and left
	// untouched.
	KindLiveOrUnknown
	// KindStale is a settled lease whose worktree still exists: remove the
	// worktree, then the record.
	KindStale
	// KindOrphan is a settled record whose worktree is already gone: remove the
	// record.
	KindOrphan
	// KindUnclassifiable is an entry no lease proves: an unrecorded worktree, a
	// malformed or foreign record, or a path this build cannot inspect. It is
	// reported and preserved.
	KindUnclassifiable
)

// String returns the word a report prints.
func (kind Kind) String() string {
	switch kind {
	case KindNone:
		return "none"
	case KindLiveOrUnknown:
		return "live-or-unknown"
	case KindStale:
		return "stale"
	case KindOrphan:
		return "orphan"
	case KindUnclassifiable:
		return "unclassifiable"
	default:
		return "invalid(" + strconv.Itoa(int(kind)) + ")"
	}
}

// Classify answers what one lease entry proves. The order of the rules is the
// policy: a value outside the vocabulary or a presence no inspection produced is
// unclassifiable first; an unrecorded worktree never becomes stale; only then
// does settlement decide between a live lease, a stale one and an orphan.
func Classify(evidence Evidence) Kind {
	if !evidence.Settlement.Valid() {
		return KindUnclassifiable
	}
	if !evidence.Record.Valid() || !evidence.Worktree.Valid() {
		return KindUnclassifiable
	}

	switch {
	case evidence.Record == PresenceAbsent && evidence.Worktree == PresenceAbsent:
		return KindNone
	case evidence.Record == PresenceAbsent:
		// The worktree channel already refused the presences above; only a
		// present worktree reaches here, and no record binds it to an attempt.
		return KindUnclassifiable
	case evidence.Record == PresenceUnknown || evidence.Worktree == PresenceUnknown:
		return KindUnclassifiable
	}

	if evidence.Settlement != SettlementSettled {
		return KindLiveOrUnknown
	}
	if evidence.Worktree == PresencePresent {
		return KindStale
	}
	return KindOrphan
}
