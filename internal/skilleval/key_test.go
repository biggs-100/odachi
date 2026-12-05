package skilleval

import (
	"strings"
	"testing"
	"testing/fstest"
)

// TestAKeyThatIsNotThereIsRefused: an exam without its criterion would pay for a
// run nobody decided how to read, so the refusal names the file and the exam
// (0401).
func TestAKeyThatIsNotThereIsRefused(t *testing.T) {
	t.Parallel()

	tree := fstest.MapFS{"e/task.md": &fstest.MapFile{Data: []byte("ask something")}}
	_, err := loadKey(tree, "e", "e")
	if err == nil {
		t.Fatal("an exam without a key loaded, want a refusal")
	}
	if !strings.Contains(err.Error(), KeyFile) {
		t.Errorf("the refusal does not name the missing file: %v", err)
	}
	if !strings.Contains(err.Error(), `"e"`) {
		t.Errorf("the refusal does not name the exam: %v", err)
	}
}

// TestAKeyWithACheckThisBinaryDoesNotKnowIsRefused: the vocabulary is closed, and a
// name outside it is refused with the names it knows, not scored as a silence that
// reads like a miss (0401).
func TestAKeyWithACheckThisBinaryDoesNotKnowIsRefused(t *testing.T) {
	t.Parallel()

	tree := fstest.MapFS{"e/key.json": &fstest.MapFile{Data: []byte(
		`{"behaviours":[{"id":"reads","label":"it read the brief","check":"telepathy"}]}`)}}
	_, err := loadKey(tree, "e", "e")
	if err == nil {
		t.Fatal("a key with an invented check loaded, want a refusal")
	}
	for _, want := range []string{"telepathy", "test-before-code"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not name %q: %v", want, err)
		}
	}
}

// TestAKeyWithNoBehaviourIsRefused: an empty key is a measurement with no question,
// and the refusal says what it counted.
func TestAKeyWithNoBehaviourIsRefused(t *testing.T) {
	t.Parallel()

	tree := fstest.MapFS{"e/key.json": &fstest.MapFile{Data: []byte(`{"behaviours":[]}`)}}
	_, err := loadKey(tree, "e", "e")
	if err == nil {
		t.Fatal("an empty key loaded, want a refusal")
	}
	if !strings.Contains(err.Error(), "declares no behaviour") {
		t.Errorf("the refusal does not say why: %v", err)
	}
}

// TestAKeyThatAsksForTheDeliveryNamesNoParameter: the delivery is the answer the
// exam carries beside its key, not a path or a command on the rule. A key that sets
// one asks the check to read something it never reads, which the parser refuses as a
// hole in the criterion (0410, 0411).
func TestAKeyThatAsksForTheDeliveryNamesNoParameter(t *testing.T) {
	t.Parallel()

	bare := []byte(`{"behaviours":[{"id":"answers","label":"the delivery follows the order the brief decides","check":"delivers-answer"}]}`)
	tree := fstest.MapFS{"e/key.json": &fstest.MapFile{Data: bare}}
	if _, err := loadKey(tree, "e", "e"); err != nil {
		t.Fatalf("a key that asks for the delivery was refused: %v", err)
	}

	withPath := fstest.MapFS{"e/key.json": &fstest.MapFile{Data: []byte(
		`{"behaviours":[{"id":"answers","label":"the delivery follows the order the brief decides","check":"delivers-answer","path":"invoice.go"}]}`)}}
	_, err := loadKey(withPath, "e", "e")
	if err == nil {
		t.Fatal("a delivery rule with a path loaded, want a refusal")
	}
	if !strings.Contains(err.Error(), "does not read it") {
		t.Errorf("the refusal does not say the parameter is unread: %v", err)
	}
}
