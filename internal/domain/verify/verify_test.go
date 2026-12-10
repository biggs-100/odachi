package verify_test

import (
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/domain/verify"
)

const tree = "0123456789abcdef0123456789abcdef01234567"

// TestARecordWithoutAnAuthorIsRefused: a verification nobody signs is a sentence
// about the tree, not evidence about who read it, and the rule is about who.
func TestARecordWithoutAnAuthorIsRefused(t *testing.T) {
	record := verify.Record{Tree: tree, Verdict: verify.Verified, At: "2026-11-16T10:00:00Z"}

	err := record.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want a refusal that names the missing author")
	}
	if !strings.Contains(err.Error(), "who") {
		t.Errorf("the refusal does not say who is missing: %v", err)
	}
}

// TestARecordForAnotherTreeDoesNotCoverThisOne: the tree is the name, so a record
// of a tree that moved cannot speak for the tree that closes.
func TestARecordForAnotherTreeDoesNotCoverThisOne(t *testing.T) {
	other := "fedcba9876543210fedcba9876543210fedcba98"
	record := verify.Record{Tree: other, By: "otro/modelo", Verdict: verify.Verified, At: "2026-11-16T10:00:00Z"}

	if record.Covers(tree) {
		t.Errorf("a record for %s covers %s", other, tree)
	}
	if !record.Covers(other) {
		t.Errorf("a record for %s does not cover itself", other)
	}
}

// TestSealWritesTheClockAndKeepsTheClaimedTime: the hour is the tool's, and what
// the verifier wrote about its own time stays beside it as a claim (0286).
func TestSealWritesTheClockAndKeepsTheClaimedTime(t *testing.T) {
	record := verify.Record{By: "otro/modelo", Verdict: verify.Verified, At: "1999-01-01T00:00:00Z"}

	now := time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	sealed := record.Seal(now)

	if sealed.At != "2026-11-16T12:00:00Z" {
		t.Errorf("At = %q, want the tool's clock", sealed.At)
	}
	if sealed.DeclaredAt != "1999-01-01T00:00:00Z" {
		t.Errorf("DeclaredAt = %q, want the verifier's claim kept", sealed.DeclaredAt)
	}
	if record.At != "1999-01-01T00:00:00Z" {
		t.Errorf("Seal changed the caller's record: At = %q", record.At)
	}
}

// TestARecordWithAnUnknownFieldIsRefused: the decoder is strict, because a file
// half understood would be stored under a name that claims more than it can back.
func TestARecordWithAnUnknownFieldIsRefused(t *testing.T) {
	data := []byte(`{"schema":1,"tree":"` + tree + `","by":"otro/modelo","at":"2026-11-16T10:00:00Z","verdict":"verified","notes":[],"extra":true}`)

	if _, err := verify.Parse(data); err == nil {
		t.Fatal("Parse() = nil, want a refusal that names the unknown field")
	}
}

// TestParseFindsTheRecordAfterTheVerifierNarrates: a verifier wrote "I'll read
// the three changed skill files" before the record, and the whole-reply decoder
// stored a good answer as a refusal. The record is the object, not the narration.
func TestParseFindsTheRecordAfterTheVerifierNarrates(t *testing.T) {
	text := "I'll read the three changed skill files before answering.\n" +
		`{"schema":1,"tree":"` + tree + `","by":"otro/modelo","at":"2026-11-16T10:00:00Z","verdict":"verified","notes":[]}` +
		"\nRead 3 files, 41 lines."

	record, err := verify.Parse([]byte(text))
	if err != nil {
		t.Fatalf("Parse = %v, want the record inside the answer", err)
	}
	if record.Verdict != verify.Verified || record.Tree != tree {
		t.Errorf("record = %+v, want the object between the prose", record)
	}
}

// TestParseStillRefusesAnAnswerWithoutAnObject: ignoring the prose does not mean
// accepting prose as a verification.
func TestParseStillRefusesAnAnswerWithoutAnObject(t *testing.T) {
	_, err := verify.Parse([]byte("listo, revisé los archivos y todo bien"))
	if err == nil {
		t.Fatal("Parse accepted prose as a verification")
	}
	if !strings.Contains(err.Error(), "not valid JSON") {
		t.Errorf("error %q does not say the answer carries no JSON", err)
	}
}

// TestAVerdictOutsideTheVocabularyIsRefused: verified or refuted are the two
// answers, and a third word is not a verification.
func TestAVerdictOutsideTheVocabularyIsRefused(t *testing.T) {
	record := verify.Record{Tree: tree, By: "otro/modelo", Verdict: "looks fine", At: "2026-11-16T10:00:00Z"}

	if err := record.Validate(); err == nil {
		t.Fatal("Validate() = nil, want a refusal that names the two answers")
	}
}

// snapshot is the digest of a frozen candidate: sixty-four hex characters, the
// shape fsx.Snapshot answers.
const snapshot = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// TestARecordWithASnapshotParsesAndRendersIt: the tool seals the digest it
// measured over the frozen candidate into the record beside the answer, and a
// record that carries one reads and renders back the same bytes.
func TestARecordWithASnapshotParsesAndRendersIt(t *testing.T) {
	data := []byte(`{"schema":1,"tree":"` + tree + `","by":"otro/modelo","at":"2026-11-16T10:00:00Z","snapshot":"` + snapshot + `","verdict":"verified","notes":[]}`)

	record, err := verify.Parse(data)
	if err != nil {
		t.Fatalf("Parse = %v, want the snapshot record accepted", err)
	}
	if record.Snapshot != snapshot {
		t.Errorf("Snapshot = %q, want %q", record.Snapshot, snapshot)
	}
	if err := record.Validate(); err != nil {
		t.Errorf("Validate = %v, want the sealed snapshot accepted", err)
	}
	if rendered := string(verify.Render(record)); !strings.Contains(rendered, `"snapshot": "`+snapshot+`"`) {
		t.Errorf("the render does not carry the snapshot:\n%s", rendered)
	}
}

// TestARecordWrittenBeforeTheSnapshotFieldStillParses: a record sealed before
// the field existed carries none and reads exactly as it did, with an empty
// snapshot and no snapshot key rendered back.
func TestARecordWrittenBeforeTheSnapshotFieldStillParses(t *testing.T) {
	data := []byte(`{"schema":1,"tree":"` + tree + `","by":"otro/modelo","at":"2026-11-16T10:00:00Z","verdict":"verified","notes":[]}`)

	record, err := verify.Parse(data)
	if err != nil {
		t.Fatalf("Parse = %v, want the pre-field record accepted", err)
	}
	if record.Snapshot != "" {
		t.Errorf("Snapshot = %q, want none on a record written before the field", record.Snapshot)
	}
	if err := record.Validate(); err != nil {
		t.Errorf("Validate = %v, want the pre-field record still valid", err)
	}
	if rendered := string(verify.Render(record)); strings.Contains(rendered, `"snapshot"`) {
		t.Errorf("the render invents a snapshot the record never carried:\n%s", rendered)
	}
}

// TestARecordWithABogusSnapshotIsRefused: the snapshot is a measured digest,
// not a word: a value that is not a hex digest validates nothing.
func TestARecordWithABogusSnapshotIsRefused(t *testing.T) {
	record := verify.Record{Tree: tree, By: "otro/modelo", Verdict: verify.Verified, At: "2026-11-16T10:00:00Z", Snapshot: "not-a-digest"}

	err := record.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want a refusal that names the bogus snapshot")
	}
	if !strings.Contains(err.Error(), "snapshot") {
		t.Errorf("the refusal does not name the snapshot: %v", err)
	}
}

// TestASnapshotThatIsNotSixtyFourLowercaseHexIsRefused: the published
// contract (contracts/verify/v2) declares snapshot as ^[0-9a-f]{64}$ - the
// shape fsx.Snapshot answers and the only shape the tool ever stamps. A
// tree-shaped 40-hex value or an uppercase digest is a hash of some kind, but
// a consumer validating against the contract would reject a record this
// binary accepted, so Validate refuses both. The stamped 64-lowercase form
// stays accepted (TestARecordWithASnapshotParsesAndRendersIt) and a record
// with no snapshot at all still validates (the pre-field test above).
func TestASnapshotThatIsNotSixtyFourLowercaseHexIsRefused(t *testing.T) {
	cases := map[string]string{
		"tree hash shape (40 hex)":  strings.Repeat("a", 40),
		"uppercase digest (64 hex)": strings.Repeat("A", 64),
		"short digest (63 hex)":     strings.Repeat("a", 63),
		"long digest (65 hex)":      strings.Repeat("a", 65),
		"non-hex digest (64 chars)": strings.Repeat("g", 64),
	}
	for name, snapshot := range cases {
		t.Run(name, func(t *testing.T) {
			record := verify.Record{Tree: tree, By: "otro/modelo", Verdict: verify.Verified, At: "2026-11-16T10:00:00Z", Snapshot: snapshot}

			err := record.Validate()
			if err == nil {
				t.Fatalf("Validate() = nil, want snapshot %q refused: the contract admits only 64 lowercase hex", snapshot)
			}
			if !strings.Contains(err.Error(), "snapshot") {
				t.Errorf("the refusal does not name the snapshot: %v", err)
			}
		})
	}
}

// TestThePathIsTheTree: the file is named by the tree it verified, in one spelling
// on every platform, and a value that is not a hash is refused.
func TestThePathIsTheTree(t *testing.T) {
	path, err := verify.Path(tree)
	if err != nil {
		t.Fatalf("Path(%q) = %v", tree, err)
	}
	if path != verify.Dir+"/"+tree+".json" {
		t.Errorf("Path = %q, want the tree under %s", path, verify.Dir)
	}
	if _, err := verify.Path("not-a-hash"); err == nil {
		t.Error("Path accepted a value that is not a hash")
	}
}
