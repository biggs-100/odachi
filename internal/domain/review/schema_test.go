package review_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/schema"
)

// TestAVerdictWrittenTodayCarriesItsSchema: the tool stamps the version, never
// the reviewer, the same way it stamps the tree. Without it the next field this
// file gains is an unknown key for every binary older than the change.
func TestAVerdictWrittenTodayCarriesItsSchema(t *testing.T) {
	sealed, err := review.Seal(review.Verdict{Reviewer: "humano"}, tree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal = %v", err)
	}

	rendered := string(review.Render(sealed))
	if !strings.Contains(rendered, `"schema": `+strconv.Itoa(schema.Current)) {
		t.Fatalf("the stored verdict does not carry schema %d:\n%s", schema.Current, rendered)
	}

	back, err := review.Parse(review.Render(sealed))
	if err != nil {
		t.Fatalf("Parse = %v", err)
	}
	if back.Schema != schema.Current {
		t.Errorf("Schema = %d, want %d", back.Schema, schema.Current)
	}
}

// TestAVerdictFromANewerOdachiAsksForAnUpgrade: the strict decoder meets two
// pieces of a newer verdict -the version and a field it does not know- and must
// name the version first. Naming the field sends the human to fix a file that is
// not broken; naming the upgrade sends them to the right place.
func TestAVerdictFromANewerOdachiAsksForAnUpgrade(t *testing.T) {
	future := schema.Current + 1
	answer := `{"schema":` + strconv.Itoa(future) + `,"tree":"` + tree + `","base":"HEAD","reviewer":"humano","at":"` +
		now.Format("2006-01-02T15:04:05Z07:00") + `","findings":[],"verdict":"approved","future_key":true}`

	_, err := review.Parse([]byte(answer))
	if err == nil {
		t.Fatal("Parse = no error, want a refusal")
	}
	message := err.Error()
	if !strings.Contains(message, "upgrade") {
		t.Errorf("the refusal %q does not name the upgrade", message)
	}
	if strings.Contains(message, "unknown field") {
		t.Errorf("the refusal %q names an unknown field: a newer verdict is refused by its version", message)
	}
}

// snapshotDigest is a real-shaped SHA-256 hex digest: the form the tool
// measures over a frozen candidate and seals into the verdict.
var snapshotDigest = strings.Repeat("a", 64)

// TestAVerdictWrittenTodaySealsTheSnapshotAndSchema17: the sealed verdict
// carries the digest the tool measured over the frozen candidate and the access
// canary the reviewer answered, and the schema that names the new field moved to
// 17 in the same write. Without the bump an older binary would call the field an
// unknown key in a file that is not broken.
func TestAVerdictWrittenTodaySealsTheSnapshotAndSchema17(t *testing.T) {
	if schema.Current != 17 {
		t.Fatalf("schema.Current = %d, want 17: the verdict gained the access canary", schema.Current)
	}

	canary := []string{"canary: package probe", "canary: odd/.canary-absent is absent"}
	sealed, err := review.Seal(review.Verdict{Reviewer: "humano", Snapshot: snapshotDigest, Canary: canary}, tree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal = %v", err)
	}
	if sealed.Snapshot != snapshotDigest {
		t.Errorf("Snapshot = %q, want the sealed digest %q", sealed.Snapshot, snapshotDigest)
	}

	rendered := string(review.Render(sealed))
	if !strings.Contains(rendered, `"snapshot": "`+snapshotDigest+`"`) {
		t.Fatalf("the stored verdict does not carry the snapshot digest:\n%s", rendered)
	}
	if !strings.Contains(rendered, `"canary":`) {
		t.Fatalf("the stored verdict does not carry the canary:\n%s", rendered)
	}

	back, err := review.Parse(review.Render(sealed))
	if err != nil {
		t.Fatalf("Parse = %v", err)
	}
	if back.Snapshot != snapshotDigest {
		t.Errorf("the parsed snapshot = %q, want %q", back.Snapshot, snapshotDigest)
	}
	if len(back.Canary) != len(canary) || back.Canary[0] != canary[0] {
		t.Errorf("the parsed canary = %q, want %q", back.Canary, canary)
	}
}

// TestAVerdictWithoutASnapshotStillParses: every verdict stored before the
// field existed carries no digest, and absence is its value: it reads as an
// empty snapshot, never as a measurement nobody took.
func TestAVerdictWithoutASnapshotStillParses(t *testing.T) {
	old := `{"schema":13,"tree":"` + tree + `","base":"HEAD","reviewer":"humano","at":"` +
		now.Format("2006-01-02T15:04:05Z07:00") + `","findings":[],"verdict":"approved"}`

	back, err := review.Parse([]byte(old))
	if err != nil {
		t.Fatalf("Parse of a verdict written before the snapshot field: %v", err)
	}
	if back.Snapshot != "" {
		t.Errorf("Snapshot = %q, want empty for a verdict stored before the field", back.Snapshot)
	}
	if back.Schema != 13 {
		t.Errorf("Schema = %d, want the 13 the file declares", back.Schema)
	}
}

// TestASealRefusesASnapshotThatIsNotADigest: a snapshot that is not a hex
// digest names no bytes, and sealing it would store a proof of nothing in the
// field readers trust as a measurement.
func TestASealRefusesASnapshotThatIsNotADigest(t *testing.T) {
	_, err := review.Seal(review.Verdict{Reviewer: "humano", Snapshot: "not-a-digest"}, tree, "HEAD", now)
	if err == nil {
		t.Fatal("Seal = no error, want a refusal for a snapshot that is not a digest")
	}
	if !strings.Contains(err.Error(), "snapshot") {
		t.Errorf("the refusal %q does not name the snapshot", err)
	}
}

// TestAVerdictWithoutASchemaIsTheFirst: every verdict stored before the field
// existed carries no version and must keep parsing, and the answer a reviewer
// writes today carries none either: the tool stamps it.
func TestAVerdictWithoutASchemaIsTheFirst(t *testing.T) {
	old := `{"tree":"` + tree + `","base":"HEAD","reviewer":"humano","at":"` +
		now.Format("2006-01-02T15:04:05Z07:00") + `","findings":[],"verdict":"approved"}`

	back, err := review.Parse([]byte(old))
	if err != nil {
		t.Fatalf("Parse of a verdict without a schema: %v", err)
	}
	if back.Schema != schema.First {
		t.Errorf("Schema = %d, want %d for a verdict written before the field", back.Schema, schema.First)
	}
}
