package runstore

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// TestSnapshotRoundTripPreservesEveryValue: the encoded image decodes into the
// same run, and re-encoding it yields the same bytes.
func TestSnapshotRoundTripPreservesEveryValue(t *testing.T) {
	want := fullChain(t, t.TempDir())
	data, err := encodeSnapshot(want)
	if err != nil {
		t.Fatalf("encodeSnapshot() error = %v", err)
	}
	var wire snapshotWire
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	got, err := decodeRun(wire.Run)
	if err != nil {
		t.Fatalf("decodeRun() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded run = %+v, want %+v", got, want)
	}
	again, err := encodeSnapshot(got)
	if err != nil {
		t.Fatalf("re-encode error = %v", err)
	}
	if !slices.Equal(again, data) {
		t.Fatalf("re-encoded bytes = %s, want %s", again, data)
	}
	if data[len(data)-1] == '\n' {
		t.Fatal("snapshot ends with a newline")
	}
}

// TestSnapshotWritesEmptyArraysForNilSlices: bytes never depend on how a value
// was built, so an absent list is an empty array and never null.
func TestSnapshotWritesEmptyArraysForNilSlices(t *testing.T) {
	r := genesisRun(t)
	r.Routing.Risks = nil
	data, err := encodeSnapshot(r)
	if err != nil {
		t.Fatalf("encodeSnapshot() error = %v", err)
	}
	text := string(data)
	for _, want := range []string{`"risks":[]`, `"attempts":[]`, `"keys":[]`} {
		if !strings.Contains(text, want) {
			t.Fatalf("snapshot %s does not carry %s", text, want)
		}
	}
	if strings.Contains(text, "null") {
		t.Fatalf("snapshot %s carries a null", text)
	}
}

// TestSnapshotEncodesTimeoutAsNanoseconds: a duration is an integer count, so
// no spelling can round it.
func TestSnapshotEncodesTimeoutAsNanoseconds(t *testing.T) {
	authority := fixtureAuthority(t)
	authority.Timeout = 1500 * time.Millisecond
	r, err := run.Authorize(fixtureRunID(t, 1), fixtureStepID(t, 2), authority, writerRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	data, err := encodeSnapshot(r)
	if err != nil {
		t.Fatalf("encodeSnapshot() error = %v", err)
	}
	if !strings.Contains(string(data), `"timeout_ns":1500000000`) {
		t.Fatalf("snapshot %s does not carry the timeout in nanoseconds", data)
	}
	var wire snapshotWire
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	decoded, err := decodeRun(wire.Run)
	if err != nil {
		t.Fatalf("decodeRun() error = %v", err)
	}
	if decoded.Authority.Timeout != 1500*time.Millisecond {
		t.Fatalf("decoded timeout = %s, want 1.5s", decoded.Authority.Timeout)
	}
}

// TestSnapshotBytesAreCanonicalForAnAuthorizedRun pins the exact document: one
// compact object, snake_case fields in declaration order, every list present.
func TestSnapshotBytesAreCanonicalForAnAuthorizedRun(t *testing.T) {
	id := fixtureRunID(t, 1)
	step := fixtureStepID(t, 2)
	routing := run.Routing{
		Phase:         run.PhaseImplement,
		Evidence:      run.Evidence{Calls: 1, Lookups: 2, Output: 3000, Context: 9000},
		Understood:    true,
		ContainedRisk: true,
		Resumable:     true,
		Risks:         []run.Risk{run.RiskContract},
		Route:         run.Route{Kind: run.RouteInline, Trigger: "one file, understood"},
	}
	r, err := run.Authorize(id, step, fixtureAuthority(t), routing)
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	data, err := encodeSnapshot(r)
	if err != nil {
		t.Fatalf("encodeSnapshot() error = %v", err)
	}
	candidate := `{"base":"` + baseHash + `","tree":"` + treeHash + `"}`
	want := `{"schema":2,"run":{"id":"` + id.String() + `","step":"` + step.String() +
		`","revision":1,"state":"authorized","authority":{"mode":"change","task":{"path":"` + taskPath +
		`","digest":"` + strings.Repeat("a", 64) + `","step":"T5","requirement":"R1"},"candidate":` + candidate +
		`,"surfaces":["` + surface + `"],"commands":["` + command + `"],"policy":3,"timeout_ns":1800000000000},"routing":{"phase":"implement","evidence":{"calls":1,"lookups":2,"output":3000,"context":9000},"understood":true,"contained_risk":true,"resumable":true,"pending_decision":false,"risks":["contract"],"route":{"kind":"inline","reason":"","trigger":"one file, understood"}},"candidate":` +
		candidate + `,"candidate_origin":"authority","origin_attempt":"","attempts":[],"corrections":0,"keys":[],"block_reason":""}}`
	if string(data) != want {
		t.Fatalf("snapshot =\n%s\nwant\n%s", data, want)
	}
}

// TestLinkRoundTripRecordsTheEvent: the link hashes the same tag-ordered struct
// with its hash empty, and the hash covers every other field it publishes.
func TestLinkRoundTripRecordsTheEvent(t *testing.T) {
	planned := fullChain(t, t.TempDir())
	_, event, err := planned.Apply(run.Command{
		RunID:    planned.ID,
		Expected: planned.Revision,
		Key:      fixtureKey(t, "block-1"),
		Kind:     run.CommandBlock,
		Reason:   "the correction budget is exhausted",
	})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	data, err := encodeLink(event, strings.Repeat("b", 64), strings.Repeat("c", 64))
	if err != nil {
		t.Fatalf("encodeLink() error = %v", err)
	}
	var link linkWire
	if err := json.Unmarshal(data, &link); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	hash, err := linkDigest(link)
	if err != nil {
		t.Fatalf("linkDigest() error = %v", err)
	}
	if link.Hash == "" || link.Hash != hash {
		t.Fatalf("link hash = %q, want %q", link.Hash, hash)
	}
	changed := link
	changed.Reason = "another reason"
	other, err := linkDigest(changed)
	if err != nil {
		t.Fatalf("linkDigest(changed) error = %v", err)
	}
	if other == hash {
		t.Fatal("the link digest ignores the reason it publishes")
	}
}

// TestRevisionNamesAreExactAndBounded: a record name is one spelling, and a
// revision beyond the name's capacity is refused.
func TestRevisionNamesAreExactAndBounded(t *testing.T) {
	name, err := revisionName(1)
	if err != nil || name != "00000001.json" {
		t.Fatalf("revisionName(1) = %q (err %v)", name, err)
	}
	parsed, err := parseRevisionName(name)
	if err != nil || parsed != 1 {
		t.Fatalf("parseRevisionName(%q) = %d (err %v)", name, parsed, err)
	}
	for _, refused := range []string{"1.json", "00000000.json", "00000001.json.tmp", "0000000a.json"} {
		if _, err := parseRevisionName(refused); err == nil {
			t.Fatalf("parseRevisionName accepted %q", refused)
		}
	}
	if _, err := revisionName(0); err == nil {
		t.Fatal("revisionName accepted revision zero")
	}
	if _, err := revisionName(MaxRevision + 1); !errors.Is(err, run.ErrInvalidRevision) {
		t.Fatalf("revisionName above the bound error = %v", err)
	}
}

// TestSnapshotOfAnAbortedRunRoundTripsUnderSchemaTwo: the abort is part of the
// snapshot, decodes into the same value and re-encodes to the same bytes.
func TestSnapshotOfAnAbortedRunRoundTripsUnderSchemaTwo(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	want, _, err := planned.Apply(abortCommandFor(t, planned, "abort-1"))
	if err != nil {
		t.Fatalf("Apply(abort) error = %v", err)
	}
	data, err := encodeSnapshot(want)
	if err != nil {
		t.Fatalf("encodeSnapshot() error = %v", err)
	}
	if !strings.HasPrefix(string(data), `{"schema":2,`) {
		t.Fatalf("snapshot does not record schema 2: %s", data)
	}
	if !strings.Contains(string(data), `"abort":{"run":`) {
		t.Fatalf("snapshot does not carry the abort payload: %s", data)
	}
	var wire snapshotWire
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	got, err := decodeRun(wire.Run)
	if err != nil {
		t.Fatalf("decodeRun() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded run = %+v, want %+v", got, want)
	}
	again, err := encodeSnapshot(got)
	if err != nil {
		t.Fatalf("re-encode error = %v", err)
	}
	if !slices.Equal(again, data) {
		t.Fatal("re-encoding the aborted run changed its bytes")
	}
}

// TestSchemaOneCannotEncodeAnAbort: the old encoding has no abort field, so a
// writer asked for schema 1 over an aborted run refuses instead of dropping the
// evidence.
func TestSchemaOneCannotEncodeAnAbort(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	aborted, _, err := planned.Apply(abortCommandFor(t, planned, "abort-1"))
	if err != nil {
		t.Fatalf("Apply(abort) error = %v", err)
	}
	if _, err := encodeSnapshotAt(SchemaV1, aborted); !errors.Is(err, run.ErrInvalidAbort) {
		t.Fatalf("encodeSnapshotAt(schema 1) error = %v, want an abort refusal", err)
	}
	plannedData, err := encodeSnapshotAt(SchemaV1, planned)
	if err != nil {
		t.Fatalf("encodeSnapshotAt(schema 1) error = %v", err)
	}
	if strings.Contains(string(plannedData), `"abort"`) {
		t.Fatalf("a schema-1 snapshot carries an abort field: %s", plannedData)
	}
}

// TestLinkCarriesTheAbortPayload: the link duplicates the abort, so a reader can
// cross-check the pair without trusting either half.
func TestLinkCarriesTheAbortPayload(t *testing.T) {
	planned := plannedRun(t, t.TempDir())
	_, event, err := planned.Apply(run.Command{
		RunID:    planned.ID,
		Expected: planned.Revision,
		Key:      fixtureKey(t, "abort-1"),
		Kind:     run.CommandAbort,
		Abort:    new(fixtureAbort(t, planned, fixtureKey(t, "abort-1"))),
	})
	if err != nil {
		t.Fatalf("Apply(abort) error = %v", err)
	}
	data, err := encodeLink(event, strings.Repeat("b", 64), strings.Repeat("c", 64))
	if err != nil {
		t.Fatalf("encodeLink() error = %v", err)
	}
	var link linkWire
	if err := json.Unmarshal(data, &link); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if link.Abort == nil || link.Abort.Stage != string(run.AbortGrantIssue) || link.Abort.Attempt != event.Abort.Attempt.String() {
		t.Fatalf("link abort = %+v, want the applied payload", link.Abort)
	}
	hash, err := linkDigest(link)
	if err != nil {
		t.Fatalf("linkDigest() error = %v", err)
	}
	changed := link
	changedAbort := *link.Abort
	changedAbort.Stage = string(run.AbortDispatchAppend)
	changed.Abort = &changedAbort
	other, err := linkDigest(changed)
	if err != nil {
		t.Fatalf("linkDigest(changed) error = %v", err)
	}
	if other == hash {
		t.Fatal("the link digest ignores the abort it publishes")
	}
}
