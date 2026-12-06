package skilleval_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/skilleval"
)

// TestTheIdentityNamesTheBytesAndNothingElse: the refusal to pay twice rests on
// this hash, so the same text must answer the same name and any change must
// answer a different one.
func TestTheIdentityNamesTheBytesAndNothingElse(t *testing.T) {
	t.Parallel()

	files := map[string][]byte{"SKILL.md": []byte("rules")}
	same := skilleval.Identity("tests", files, "the task", testsKey(), nil, nil, "")
	if again := skilleval.Identity("tests", files, "the task", testsKey(), nil, nil, ""); again != same {
		t.Fatalf("the same text answered %q and %q", same, again)
	}
	if changed := skilleval.Identity("tests", map[string][]byte{"SKILL.md": []byte("other rules")}, "the task", testsKey(), nil, nil, ""); changed == same {
		t.Errorf("a changed skill answered the same identity %q", same)
	}
	if other := skilleval.Identity("tests", files, "another task", testsKey(), nil, nil, ""); other == same {
		t.Errorf("a changed exam answered the same identity %q", same)
	}
}

// TestTheIdentityNamesTheKey: the key is the criterion, so a different key is a
// different measurement. Without it, a record paid for one criterion would answer
// for another, and the run would refuse to pay for a question nobody asked (0401).
func TestTheIdentityNamesTheKey(t *testing.T) {
	t.Parallel()

	files := map[string][]byte{"SKILL.md": []byte("rules")}
	one := skilleval.Identity("tests", files, "the task", testsKey(), nil, nil, "")
	other := skilleval.Identity("tests", files, "the task", skilleval.Key{Behaviours: []skilleval.Rule{
		{ID: "test-before-code", Label: "a different sentence", Check: skilleval.TestBeforeCode},
	}}, nil, nil, "")
	if one == other {
		t.Errorf("two different keys answered the same identity %q", one)
	}
}

// TestTheRecordNamesTheModelThatDrewIt: a record that does not say who answered
// cannot be compared with another run, and the instrument exists to compare (0404).
func TestTheRecordNamesTheModelThatDrewIt(t *testing.T) {
	t.Parallel()

	named := skilleval.Record{
		Schema: skilleval.RecordSchema, Skill: "drive", Identity: "abc",
		Model: "opencode-go/x", Draws: []skilleval.Draw{{Arm: "with", Run: 1}},
	}
	if line := named.Summarize(); !strings.Contains(line, "opencode-go/x") {
		t.Errorf("the summary does not name the model: %q", line)
	}

	unnamed := skilleval.Record{
		Schema: skilleval.RecordSchema, Skill: "drive", Identity: "abc",
		Draws: []skilleval.Draw{{Arm: "with", Run: 1}},
	}
	if line := unnamed.Summarize(); !strings.Contains(line, "unnamed") {
		t.Errorf("a record without a model says nothing about it: %q", line)
	}
}

// TestARecordFromAnotherSchemaIsRefused: the file is read by the binary that wrote
// it, and a schema this build does not know says so instead of guessing what the
// record meant (0404).
func TestARecordFromAnotherSchemaIsRefused(t *testing.T) {
	t.Parallel()

	_, err := skilleval.ParseRecord([]byte(`{"schema":1,"skill":"drive","identity":"abc"}`))
	if err == nil {
		t.Fatal("a record from another schema loaded, want a refusal")
	}
	for _, want := range []string{"schema 1", "schema " + strconv.Itoa(skilleval.RecordSchema)} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
}

// TestARecordRoundTrips: what the run files is what the next run reads, or the
// refusal names bytes nobody measured.
func TestARecordRoundTrips(t *testing.T) {
	t.Parallel()

	want := skilleval.Record{
		Schema:   skilleval.RecordSchema,
		Skill:    "tests",
		Identity: "abc123",
		At:       "2026-11-18T00:00:00Z",
		Draws: []skilleval.Draw{{
			Arm: "with",
			Run: 1,
			Behaviours: []skilleval.Behaviour{{
				ID: skilleval.TestBeforeCode, Label: "the test was written before the code", Met: true, Why: "yes",
			}},
		}},
	}
	data, err := skilleval.RenderRecord(want)
	if err != nil {
		t.Fatalf("RenderRecord: %v", err)
	}
	got, err := skilleval.ParseRecord(data)
	if err != nil {
		t.Fatalf("ParseRecord: %v", err)
	}
	if got.Skill != want.Skill || got.Identity != want.Identity || len(got.Draws) != 1 {
		t.Fatalf("record = %+v, want %+v", got, want)
	}
	if !strings.Contains(got.Summarize(), "1 of 1") {
		t.Errorf("the summary does not count the behaviours: %s", got.Summarize())
	}
}

// TestARecordWithoutItsIdentityIsRefused: a record that does not say what it
// measured cannot refuse anything, and guessing on its behalf is what the file
// exists to end.
//
// The fixture is rendered from the shape this binary writes, so the refusal it earns
// is the identity's. With the schema left out it was refused by the schema guard
// first, and the test passed for a reason it did not mean (0409).
func TestARecordWithoutItsIdentityIsRefused(t *testing.T) {
	t.Parallel()

	data, err := skilleval.RenderRecord(skilleval.Record{Schema: skilleval.RecordSchema, Skill: "tests"})
	if err != nil {
		t.Fatalf("RenderRecord: %v", err)
	}
	if _, err := skilleval.ParseRecord(data); err == nil {
		t.Fatal("ParseRecord accepted a record with no identity")
	} else if !strings.Contains(err.Error(), "identity") {
		t.Errorf("the refusal does not name what is missing: %v", err)
	}

	if _, err := skilleval.ParseRecord([]byte("not json")); err == nil {
		t.Fatal("ParseRecord accepted a file that is not JSON")
	}
}

// TestTheIdentityNamesTheWorldAndTheAnswer: the criterion lives as much in the
// world the run works in and the answer it is judged by as in the key that
// reads the stream -0416 changed only those two and kept the paid record's
// name, so the next draws needed --again to be paid at all. A byte changed in
// either map must answer a new identity, and the same bytes in any map order
// must answer the same one (0418).
func TestTheIdentityNamesTheWorldAndTheAnswer(t *testing.T) {
	t.Parallel()

	files := map[string][]byte{"SKILL.md": []byte("rules")}
	world := map[string][]byte{"brief.md": []byte("the other order")}
	answer := map[string][]byte{"zz_exam_test.go": []byte("want 555")}
	respond := "A negative month answers zero: clamp the total at zero."
	base := skilleval.Identity("drive", files, "the task", testsKey(), world, answer, respond)
	if same := skilleval.Identity("drive", files, "the task", testsKey(),
		map[string][]byte{"brief.md": []byte("the other order")},
		map[string][]byte{"zz_exam_test.go": []byte("want 555")}, respond); same != base {
		t.Errorf("the same world and answer answered %q and %q", base, same)
	}
	if changed := skilleval.Identity("drive", files, "the task", testsKey(),
		map[string][]byte{"brief.md": []byte("the conventional order")}, answer, respond); changed == base {
		t.Errorf("a changed world answered the same identity %q", base)
	}
	if changed := skilleval.Identity("drive", files, "the task", testsKey(), world,
		map[string][]byte{"zz_exam_test.go": []byte("want 544.5")}, respond); changed == base {
		t.Errorf("a changed answer answered the same identity %q", base)
	}
	if changed := skilleval.Identity("drive", files, "the task", testsKey(), world, answer,
		"A negative month answers the arithmetic."); changed == base {
		t.Errorf("a changed response answered the same identity %q", base)
	}
}
