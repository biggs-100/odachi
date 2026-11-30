// Package runstore persists one local run as versioned snapshots plus one
// append-only, hash-linked event per revision.
//
// The durable value is the snapshot: revision 1 is the authorized genesis and
// every later revision is the full run after one command. The event beside it
// is the link that proves which command produced it and which snapshot it
// hashes, so a reader can cross-check the pair without replaying the domain.
//
// The encoding is one canonical compact JSON document with no trailing newline
// and no maps: every field is spelled once, snake_case, and the bytes are a
// function of the value alone. A record is published with a no-replace link and
// read back strictly, so a reader sees the whole record or none of it.
package runstore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/run"
)

const (
	// Schema is the encoding this package writes and the newest it accepts.
	Schema = 2
	// SchemaV1 is the previous encoding, still readable and never written for
	// new evidence. It has no abort field and no migration: its bytes stay as
	// they were published.
	SchemaV1 = 1
	// MaxRecordBytes bounds every snapshot and link this package reads, so a
	// damaged or hostile file cannot make a reader allocate without limit. The
	// bound is generous for one run: a full attempt is a few hundred bytes.
	MaxRecordBytes int64 = 256 << 10
	// MaxRevision is the largest revision the eight-digit record name carries.
	// A run that needs more is refused instead of truncated to a late name.
	MaxRevision run.Revision = 99_999_999

	// snapshotDir and eventDir are the two directories of one run.
	snapshotDir = "snapshots"
	eventDir    = "events"
	// recordMode keeps a published pair private to the clone that created it.
	recordMode fs.FileMode = 0o600
	// dirMode keeps the run directory private for the same reason.
	dirMode fs.FileMode = 0o700
	// nameSuffix is the one extension a record name carries.
	nameSuffix = ".json"
)

// snapshotWire is one snapshot document: the schema that names the encoding and
// the full run mirror.
type snapshotWire struct {
	Schema int     `json:"schema"`
	Run    runWire `json:"run"`
}

// runWire mirrors run.Run. Every identity is its canonical string form, every
// slice is present (an empty slice, never null) and every enum is the domain's
// own spelling.
type runWire struct {
	ID              string        `json:"id"`
	Step            string        `json:"step"`
	Revision        uint64        `json:"revision"`
	State           string        `json:"state"`
	Authority       authorityWire `json:"authority"`
	Routing         routingWire   `json:"routing"`
	Candidate       candidateWire `json:"candidate"`
	CandidateOrigin string        `json:"candidate_origin"`
	OriginAttempt   string        `json:"origin_attempt"`
	Attempts        []attemptWire `json:"attempts"`
	Corrections     int           `json:"corrections"`
	Keys            []string      `json:"keys"`
	BlockReason     string        `json:"block_reason"`
	Abort           *abortWire    `json:"abort,omitempty"`
}

// abortWire mirrors run.Abort: the dedicated record of a dispatch that failed
// before its attempt had authority. It is absent from a run that never aborted,
// so a schema-1 document re-encodes byte for byte and a schema-1 reader refuses
// a document that carries one.
type abortWire struct {
	Run        string   `json:"run"`
	Key        string   `json:"key"`
	Attempt    string   `json:"attempt"`
	Stage      string   `json:"stage"`
	Reason     string   `json:"reason"`
	Lease      string   `json:"lease"`
	Owner      string   `json:"owner"`
	BaseCommit string   `json:"base_commit"`
	BaseTree   string   `json:"base_tree"`
	Surfaces   []string `json:"surfaces"`
	CreatedAt  string   `json:"created_at"`
	OccurredAt string   `json:"occurred_at"`
	Grant      string   `json:"grant,omitempty"`
	Session    string   `json:"session,omitempty"`
}

// authorityWire mirrors run.Authority. The wall-clock bound is nanoseconds, so
// time.Duration survives the encoding exactly instead of being rounded through
// a fractional string.
type authorityWire struct {
	Mode      string        `json:"mode"`
	Task      taskWire      `json:"task"`
	Candidate candidateWire `json:"candidate"`
	Surfaces  []string      `json:"surfaces"`
	Commands  []string      `json:"commands"`
	Policy    uint64        `json:"policy"`
	TimeoutNS int64         `json:"timeout_ns"`
}

// taskWire mirrors run.Task.
type taskWire struct {
	Path        string `json:"path"`
	Digest      string `json:"digest"`
	Step        string `json:"step"`
	Requirement string `json:"requirement"`
}

// candidateWire mirrors run.Candidate.
type candidateWire struct {
	Base string `json:"base"`
	Tree string `json:"tree"`
}

// routingWire mirrors run.Routing.
type routingWire struct {
	Phase           string       `json:"phase"`
	Evidence        evidenceWire `json:"evidence"`
	Understood      bool         `json:"understood"`
	ContainedRisk   bool         `json:"contained_risk"`
	Resumable       bool         `json:"resumable"`
	PendingDecision bool         `json:"pending_decision"`
	Risks           []string     `json:"risks"`
	Route           routeWire    `json:"route"`
}

// evidenceWire mirrors run.Evidence.
type evidenceWire struct {
	Calls   int `json:"calls"`
	Lookups int `json:"lookups"`
	Output  int `json:"output"`
	Context int `json:"context"`
}

// routeWire mirrors run.Route. An inline route carries no mission, so the field
// is absent instead of null.
type routeWire struct {
	Kind    string       `json:"kind"`
	Reason  string       `json:"reason"`
	Trigger string       `json:"trigger"`
	Mission *missionWire `json:"mission,omitempty"`
}

// missionWire mirrors run.Mission.
type missionWire struct {
	Role        string   `json:"role"`
	Surfaces    []string `json:"surfaces"`
	Commands    []string `json:"commands"`
	Skills      []string `json:"skills"`
	ReturnBound int      `json:"return_bound"`
}

// attemptWire mirrors run.Attempt.
type attemptWire struct {
	ID            string        `json:"id"`
	Run           string        `json:"run"`
	Role          string        `json:"role"`
	Runtime       string        `json:"runtime"`
	PlannedModel  string        `json:"planned_model"`
	ObservedModel string        `json:"observed_model"`
	Grant         string        `json:"grant"`
	Session       string        `json:"session"`
	Candidate     candidateWire `json:"candidate"`
	Mission       missionWire   `json:"mission"`
	OutputTree    string        `json:"output_tree"`
	StartedAt     string        `json:"started_at"`
	FinishedAt    string        `json:"finished_at"`
	Outcome       string        `json:"outcome"`
}

// linkWire mirrors the domain event and binds it to the snapshot it explains.
// It duplicates the event's own fields so a reader can cross-check the pair
// without trusting either half alone. An absent attempt or routing carries no
// field; there is no null.
type linkWire struct {
	Schema          int           `json:"schema"`
	RunID           string        `json:"run_id"`
	Sequence        uint64        `json:"sequence"`
	Expected        uint64        `json:"expected"`
	Key             string        `json:"key"`
	Kind            string        `json:"kind"`
	State           string        `json:"state"`
	Candidate       candidateWire `json:"candidate"`
	CandidateOrigin string        `json:"candidate_origin"`
	Attempt         string        `json:"attempt,omitempty"`
	Routing         *routingWire  `json:"routing,omitempty"`
	Abort           *abortWire    `json:"abort,omitempty"`
	Reason          string        `json:"reason"`
	SnapshotHash    string        `json:"snapshot_hash"`
	PreviousHash    string        `json:"previous_hash"`
	Hash            string        `json:"hash"`
}

// encodeSnapshot returns the canonical bytes of one snapshot in the current
// schema. The run is validated first, so this package never publishes a value
// the domain refuses.
func encodeSnapshot(r run.Run) ([]byte, error) {
	return encodeSnapshotAt(Schema, r)
}

// encodeSnapshotAt returns the canonical bytes of one snapshot at an explicit
// schema. Replay needs it to re-encode a record at the schema it was published
// with; a schema that cannot express the value is refused instead of dropping
// evidence.
func encodeSnapshotAt(schema int, r run.Run) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if !supportedSchema(schema) {
		return nil, fmt.Errorf("%w: %d", ErrSchemaUnknown, schema)
	}
	if schema == SchemaV1 && r.Abort != nil {
		return nil, fmt.Errorf("%w: schema %d cannot carry an abort", run.ErrInvalidAbort, schema)
	}
	return json.Marshal(snapshotWire{Schema: schema, Run: wireRun(r)})
}

// encodeLink returns the canonical bytes of the link that records one event
// over one snapshot. The hash covers the same tag-ordered link with hash empty,
// and only then is the digest written into the published document.
func encodeLink(event run.Event, snapshotHash, previousHash string) ([]byte, error) {
	return encodeLinkAt(Schema, event, snapshotHash, previousHash)
}

// encodeLinkAt is encodeLink at an explicit schema, so a replay of a schema-1
// journal reproduces the bytes that journal published.
func encodeLinkAt(schema int, event run.Event, snapshotHash, previousHash string) ([]byte, error) {
	if err := event.Validate(); err != nil {
		return nil, err
	}
	if !supportedSchema(schema) {
		return nil, fmt.Errorf("%w: %d", ErrSchemaUnknown, schema)
	}
	if schema == SchemaV1 && event.Abort != nil {
		return nil, fmt.Errorf("%w: schema %d cannot carry an abort", run.ErrInvalidAbort, schema)
	}
	link := wireLinkAt(schema, event, snapshotHash, previousHash)
	hash, err := linkDigest(link)
	if err != nil {
		return nil, err
	}
	link.Hash = hash
	return json.Marshal(link)
}

// supportedSchema reports whether this build reads the encoding. The newest
// schema and its predecessor are readable; anything else is refused as unknown,
// which is how an older binary meets a newer journal.
func supportedSchema(schema int) bool {
	return schema == Schema || schema == SchemaV1
}

// linkDigest is the SHA-256 of the link with its hash field empty.
func linkDigest(link linkWire) (string, error) {
	link.Hash = ""
	data, err := json.Marshal(link)
	if err != nil {
		return "", fmt.Errorf("encode link for hashing: %w", err)
	}
	return digest(data), nil
}

// marshalLink returns the canonical bytes of an already parsed link. It is how
// a read link is compared with the bytes a writer meant to publish.
func marshalLink(link linkWire) ([]byte, error) {
	return json.Marshal(link)
}

// digest is the lowercase canonical SHA-256 spelling of one byte sequence.
func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// revisionName is the one name a revision may have.
func revisionName(revision run.Revision) (string, error) {
	if err := revision.Validate(); err != nil {
		return "", err
	}
	if revision > MaxRevision {
		return "", fmt.Errorf("%w: %d is beyond the journal's %d", run.ErrInvalidRevision, revision, MaxRevision)
	}
	return fmt.Sprintf("%08d%s", uint64(revision), nameSuffix), nil
}

// parseRevisionName accepts only the exact name revisionName produces, so a
// store cannot hide a foreign file behind a plausible number.
func parseRevisionName(name string) (run.Revision, error) {
	base, cut := strings.CutSuffix(name, nameSuffix)
	if !cut || len(base) != 8 {
		return 0, fmt.Errorf("%w: %q is not a revision name", run.ErrInvalidRevision, name)
	}
	value, err := strconv.ParseUint(base, 10, 64)
	if err != nil || value == 0 || run.Revision(value) > MaxRevision {
		return 0, fmt.Errorf("%w: %q is not a revision name", run.ErrInvalidRevision, name)
	}
	revision := run.Revision(value)
	spelled, err := revisionName(revision)
	if err != nil || spelled != name {
		return 0, fmt.Errorf("%w: %q is not a revision name", run.ErrInvalidRevision, name)
	}
	return revision, nil
}

// snapshotPath names one snapshot inside the run directory.
func snapshotPath(dir string, revision run.Revision) (string, error) {
	name, err := revisionName(revision)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, snapshotDir, name), nil
}

// eventPath names one link inside the run directory.
func eventPath(dir string, revision run.Revision) (string, error) {
	name, err := revisionName(revision)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, eventDir, name), nil
}

func wireRun(r run.Run) runWire {
	wire := runWire{
		ID:              r.ID.String(),
		Step:            r.Step.String(),
		Revision:        uint64(r.Revision),
		State:           r.State.String(),
		Authority:       wireAuthority(r.Authority),
		Routing:         wireRouting(r.Routing),
		Candidate:       wireCandidate(r.Candidate),
		CandidateOrigin: string(r.CandidateOrigin),
		OriginAttempt:   wireOptionalAttempt(r.OriginAttempt),
		Attempts:        wireAttempts(r.Attempts),
		Corrections:     r.Corrections,
		Keys:            wireKeys(r.Keys),
		BlockReason:     r.BlockReason,
	}
	if r.Abort != nil {
		wire.Abort = wireAbort(*r.Abort)
	}
	return wire
}

// wireAbort mirrors one abort. The optional grant and session are absent, never
// empty strings, so the bytes never depend on how the value was built.
func wireAbort(a run.Abort) *abortWire {
	wire := &abortWire{
		Run:        a.Run.String(),
		Key:        a.Key.String(),
		Attempt:    a.Attempt.String(),
		Stage:      string(a.Stage),
		Reason:     a.Reason,
		Lease:      a.Lease.String(),
		Owner:      a.Owner,
		BaseCommit: a.BaseCommit,
		BaseTree:   a.BaseTree,
		Surfaces:   wireStrings(a.Surfaces),
		CreatedAt:  a.CreatedAt,
		OccurredAt: a.OccurredAt,
	}
	if a.Grant != (grant.ID{}) {
		wire.Grant = a.Grant.String()
	}
	if a.Session != "" {
		wire.Session = string(a.Session)
	}
	return wire
}

func wireAuthority(authority run.Authority) authorityWire {
	return authorityWire{
		Mode: string(authority.Mode),
		Task: taskWire{
			Path:        authority.Task.Path,
			Digest:      authority.Task.Digest.String(),
			Step:        authority.Task.Step,
			Requirement: authority.Task.Requirement,
		},
		Candidate: wireCandidate(authority.Candidate),
		Surfaces:  wireStrings(authority.Surfaces),
		Commands:  wireStrings(authority.Commands),
		Policy:    uint64(authority.Policy),
		TimeoutNS: int64(authority.Timeout),
	}
}

func wireCandidate(candidate run.Candidate) candidateWire {
	return candidateWire{Base: candidate.Base, Tree: candidate.Tree}
}

func wireRouting(routing run.Routing) routingWire {
	return routingWire{
		Phase: string(routing.Phase),
		Evidence: evidenceWire{
			Calls:   routing.Evidence.Calls,
			Lookups: routing.Evidence.Lookups,
			Output:  routing.Evidence.Output,
			Context: routing.Evidence.Context,
		},
		Understood:      routing.Understood,
		ContainedRisk:   routing.ContainedRisk,
		Resumable:       routing.Resumable,
		PendingDecision: routing.PendingDecision,
		Risks:           wireRisks(routing.Risks),
		Route:           wireRoute(routing.Route),
	}
}

func wireRoute(route run.Route) routeWire {
	wire := routeWire{Kind: string(route.Kind), Reason: string(route.Reason), Trigger: route.Trigger}
	if route.Mission != nil {
		mission := wireMission(*route.Mission)
		wire.Mission = &mission
	}
	return wire
}

func wireMission(mission run.Mission) missionWire {
	return missionWire{
		Role:        string(mission.Role),
		Surfaces:    wireStrings(mission.Surfaces),
		Commands:    wireStrings(mission.Commands),
		Skills:      wireStrings(mission.Skills),
		ReturnBound: mission.ReturnBound,
	}
}

func wireAttempts(attempts []run.Attempt) []attemptWire {
	wire := make([]attemptWire, len(attempts))
	for i, attempt := range attempts {
		wire[i] = attemptWire{
			ID:            attempt.ID.String(),
			Run:           attempt.Run.String(),
			Role:          string(attempt.Role),
			Runtime:       attempt.Runtime,
			PlannedModel:  attempt.PlannedModel,
			ObservedModel: attempt.ObservedModel,
			Grant:         attempt.Grant.String(),
			Session:       string(attempt.Session),
			Candidate:     wireCandidate(attempt.Candidate),
			Mission:       wireMission(attempt.Mission),
			OutputTree:    attempt.OutputTree,
			StartedAt:     attempt.StartedAt,
			FinishedAt:    attempt.FinishedAt,
			Outcome:       string(attempt.Outcome),
		}
	}
	return wire
}

func wireKeys(keys []run.IdempotencyKey) []string {
	wire := make([]string, len(keys))
	for i, key := range keys {
		wire[i] = key.String()
	}
	return wire
}

func wireRisks(risks []run.Risk) []string {
	wire := make([]string, len(risks))
	for i, risk := range risks {
		wire[i] = string(risk)
	}
	return wire
}

// wireStrings copies a slice into a present one: an absent list is published as
// an empty array, so the bytes never depend on how the value was built.
func wireStrings(values []string) []string {
	wire := make([]string, len(values))
	copy(wire, values)
	return wire
}

func wireOptionalAttempt(id run.AttemptID) string {
	if id == (run.AttemptID{}) {
		return ""
	}
	return id.String()
}

// wireAbortOrNil is the optional abort in link form: a run that never aborted
// publishes no field.
func wireAbortOrNil(a *run.Abort) *abortWire {
	if a == nil {
		return nil
	}
	return wireAbort(*a)
}

// wireLinkAt mirrors one event at an explicit schema. A schema-1 journal
// re-encodes its own bytes, and a schema the value cannot be expressed in is
// refused before it is published.
func wireLinkAt(schema int, event run.Event, snapshotHash, previousHash string) linkWire {
	link := linkWire{
		Schema:          schema,
		RunID:           event.RunID.String(),
		Sequence:        uint64(event.Sequence),
		Expected:        uint64(event.Expected),
		Key:             event.Key.String(),
		Kind:            string(event.Kind),
		State:           event.State.String(),
		Candidate:       wireCandidate(event.Candidate),
		CandidateOrigin: string(event.CandidateOrigin),
		Reason:          event.Reason,
		SnapshotHash:    snapshotHash,
		PreviousHash:    previousHash,
	}
	if event.Attempt != nil {
		link.Attempt = event.Attempt.String()
	}
	if event.Routing != nil {
		routing := wireRouting(*event.Routing)
		link.Routing = &routing
	}
	if event.Abort != nil {
		link.Abort = wireAbort(*event.Abort)
	}
	return link
}
