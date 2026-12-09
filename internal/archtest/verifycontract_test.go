package archtest_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/verify"
)

// TestTheVerificationContractMatchesTheCode: the verification record is the
// second file a review leaves in the clone store, and until 0459 it was the
// unpublished one - a shape only its own package knew. contracts/verify/v2
// publishes it at the newest schema the binary writes, and the same ratchet
// as the review contract holds the three together: schema properties equal
// the struct json tags, required equals the non-omitempty tags, the runtime
// receipt's wire keys equal its definition, and the fixtures decode and
// validate through the real parser - both schemas, 1 and 2.
//
// What this does not prove: that a managed record's receipt semantically
// matches the run that produced it. Validate checks shape and internal
// agreement; provenance is the grant store's question, not the schema's.
func TestTheVerificationContractMatchesTheCode(t *testing.T) {
	dir := filepath.Join("..", "..", "contracts", "verify", fmt.Sprintf("v%d", verify.SchemaRuntime))

	doc := readSchema(t, filepath.Join(dir, "verification.schema.json"))
	assertShape(t, "verification record", doc, reflect.TypeOf(verify.Record{}))
	assertReceiptShape(t, doc.Defs["receipt"])

	fixtures := filepath.Join(dir, "fixtures")
	for _, name := range []string{"verification-valid-schema1.json", "verification-valid-runtime.json"} {
		record, err := verify.Parse(readFixture(t, filepath.Join(fixtures, name)))
		if err != nil {
			t.Errorf("%s does not decode: %v", name, err)
			continue
		}
		if err := record.Validate(); err != nil {
			t.Errorf("%s does not validate: %v", name, err)
		}
	}

	future := readFixture(t, filepath.Join(fixtures, "verification-future-schema.json"))
	if _, err := verify.Parse(future); err == nil || !strings.Contains(err.Error(), "upgrade odachi") {
		t.Errorf("a future-schema record must be refused as an upgrade, got: %v", err)
	}
	unknown := readFixture(t, filepath.Join(fixtures, "verification-unknown-field.json"))
	if _, err := verify.Parse(unknown); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("a record with an unknown field must be refused by the strict decoder, got: %v", err)
	}
}

// assertReceiptShape compares the receipt definition with the keys the
// canonical encoder emits. The Receipt struct carries no json tags - its
// wire spelling lives in an unexported twin - so the marshaled keys are the
// measurable truth, and every one of them is required: a receipt missing a
// fact attests nothing.
func assertReceiptShape(t *testing.T, doc schemaDoc) {
	t.Helper()
	encoded, err := json.Marshal(verify.Receipt{})
	if err != nil {
		t.Fatalf("marshal a zero receipt: %v", err)
	}
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatalf("the receipt encoding is not an object: %v", err)
	}

	want := map[string]bool{}
	for key := range wire {
		want[key] = true
	}
	got := map[string]bool{}
	for key := range doc.Properties {
		got[key] = true
	}
	if diff := symmetricDiff(want, got); len(diff) > 0 {
		t.Errorf("receipt schema properties differ from the canonical wire keys: %s", strings.Join(diff, ", "))
	}
	required := map[string]bool{}
	for _, key := range doc.Required {
		required[key] = true
	}
	if diff := symmetricDiff(want, required); len(diff) > 0 {
		t.Errorf("receipt schema required differs from the wire keys (every fact is required): %s", strings.Join(diff, ", "))
	}
}
