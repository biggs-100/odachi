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
