package archtest_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/schema"
)

// schemaDoc is the part of a published contract schema this test reads: the
// property names a writer may emit and which of them every file must carry.
type schemaDoc struct {
	Properties map[string]json.RawMessage `json:"properties"`
	Required   []string                   `json:"required"`
	Defs       map[string]schemaDoc       `json:"$defs"`
	Items      *schemaDoc                 `json:"items"`
}

// TestTheReviewContractMatchesTheCode: the verdict and refutation formats are
// published under contracts/review/v<Current>, and a published shape nobody
// checks against the structs is documentation waiting to rot - the same drift
// the size baseline and the prose counts already refuse. The schema must name
// exactly the json tags the domain structs carry, require exactly the fields
// without omitempty, and the fixtures must decode through the real strict
// parsers, future schemas and unknown fields included.
//
// What this does not prove: that the types and enums inside the schema are
// right. Matching key sets catches a field added in code and not published;
// a wrong type for a field both sides agree on would need a JSON Schema
// validator this suite does not otherwise pay for.
func TestTheReviewContractMatchesTheCode(t *testing.T) {
	dir := filepath.Join("..", "..", "contracts", "review", fmt.Sprintf("v%d", schema.Current))

	verdict := readSchema(t, filepath.Join(dir, "verdict.schema.json"))
	refutation := readSchema(t, filepath.Join(dir, "refutation.schema.json"))

	assertShape(t, "verdict", verdict, reflect.TypeOf(review.Verdict{}))
	assertShape(t, "finding", verdict.Defs["finding"], reflect.TypeOf(review.Finding{}))
	assertShape(t, "pass", verdict.Defs["pass"], reflect.TypeOf(review.Pass{}))
	assertShape(t, "inspection", verdict.Defs["inspection"], reflect.TypeOf(review.Inspection{}))
	assertShape(t, "refutation", refutation, reflect.TypeOf(review.Refutation{}))
	assertShape(t, "judgment", refutation.Defs["judgment"], reflect.TypeOf(review.Judgment{}))

	fixtures := filepath.Join(dir, "fixtures")
	validVerdict := readFixture(t, filepath.Join(fixtures, "verdict-valid.json"))
	if _, err := review.Parse(validVerdict); err != nil {
		t.Errorf("the valid verdict fixture does not decode: %v", err)
	}
	validRefutation := readFixture(t, filepath.Join(fixtures, "refutation-valid.json"))
	if _, err := review.ParseRefutation(validRefutation); err != nil {
		t.Errorf("the valid refutation fixture does not decode: %v", err)
	}

	future := readFixture(t, filepath.Join(fixtures, "verdict-future-schema.json"))
	if _, err := review.Parse(future); err == nil || !strings.Contains(err.Error(), "newer odachi") {
		t.Errorf("a future-schema verdict must be refused as newer, got: %v", err)
	}
	unknownVerdict := readFixture(t, filepath.Join(fixtures, "verdict-unknown-field.json"))
	if _, err := review.Parse(unknownVerdict); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("a verdict with an unknown field must be refused by the strict decoder, got: %v", err)
	}
	unknownRefutation := readFixture(t, filepath.Join(fixtures, "refutation-unknown-field.json"))
	if _, err := review.ParseRefutation(unknownRefutation); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("a refutation with an unknown field must be refused by the strict decoder, got: %v", err)
	}
}

// assertShape compares one schema object with the struct behind it: the
// property set is the struct's json tag set, and the required list is the
// tags without omitempty - both derived, never typed a second time.
func assertShape(t *testing.T, name string, doc schemaDoc, typ reflect.Type) {
	t.Helper()
	wantProps, wantRequired := jsonTags(typ)
	gotProps := map[string]bool{}
	for key := range doc.Properties {
		gotProps[key] = true
	}
	if diff := symmetricDiff(wantProps, gotProps); len(diff) > 0 {
		t.Errorf("%s schema properties differ from %s json tags: only in one side: %s", name, typ.Name(), strings.Join(diff, ", "))
	}
	gotRequired := map[string]bool{}
	for _, key := range doc.Required {
		gotRequired[key] = true
	}
	if diff := symmetricDiff(wantRequired, gotRequired); len(diff) > 0 {
		t.Errorf("%s schema required differs from %s non-omitempty tags: %s", name, typ.Name(), strings.Join(diff, ", "))
	}
}

// jsonTags reads one struct's json names and which of them a marshaled file
// always carries.
func jsonTags(typ reflect.Type) (all, required map[string]bool) {
	all = map[string]bool{}
	required = map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		tag := typ.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name, rest, _ := strings.Cut(tag, ",")
		all[name] = true
		if !strings.Contains(rest, "omitempty") {
			required[name] = true
		}
	}
	return all, required
}

func symmetricDiff(a, b map[string]bool) []string {
	var out []string
	for key := range a {
		if !b[key] {
			out = append(out, key)
		}
	}
	for key := range b {
		if !a[key] {
			out = append(out, key)
		}
	}
	return out
}

func readSchema(t *testing.T, path string) schemaDoc {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the published schema %s: %v", path, err)
	}
	var doc schemaDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("the published schema %s is not itself valid JSON: %v", path, err)
	}
	return doc
}

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading fixture %s: %v", path, err)
	}
	return data
}
