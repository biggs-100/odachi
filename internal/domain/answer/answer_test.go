package answer_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/answer"
)

// TestTheObjectSurvivesTheProseAroundIt: a verifier narrates before answering
// and, in another run, pastes the transcript after it. The answer is the object,
// so finding it inside the reply is what keeps a real answer from being stored
// as a refusal.
func TestTheObjectSurvivesTheProseAroundIt(t *testing.T) {
	text := "I'll read the three changed skill files before answering.\n" +
		`{"schema":1,"verdict":"verified"}` + "\n" +
		"Read 3 files, 41 lines."

	got, ok := answer.LastObject(text)
	if !ok {
		t.Fatal("LastObject found no object in a reply that carries one")
	}
	if got != `{"schema":1,"verdict":"verified"}` {
		t.Errorf("LastObject = %q, want the object without its prose", got)
	}
}

// TestTheLastObjectWins: a reply may quote one shape and then answer with
// another; the answer is the last one it wrote, not the first brace a reader
// stumbles on.
func TestTheLastObjectWins(t *testing.T) {
	text := `{"schema":1,"verdict":"refuted"} then ` + `{"schema":1,"verdict":"verified"}`

	got, ok := answer.LastObject(text)
	if !ok {
		t.Fatal("LastObject found no object in a reply with two")
	}
	if got != `{"schema":1,"verdict":"verified"}` {
		t.Errorf("LastObject = %q, want the last object", got)
	}
}

// TestAReplyWithoutAnObjectIsNotAnAnswer: prose alone is not a record, and the
// caller has to be able to say so instead of decoding nothing.
func TestAReplyWithoutAnObjectIsNotAnAnswer(t *testing.T) {
	got, ok := answer.LastObject("listo, revisé los archivos y todo bien")
	if ok {
		t.Fatalf("LastObject = %q, true, want no object", got)
	}
	if got != "" {
		t.Errorf("LastObject = %q with no object, want empty", got)
	}
}

// TestBracesInsideAStringDoNotCutTheObject: a note may quote a brace, and an
// object that stops at the first closing brace would store half an answer.
func TestBracesInsideAStringDoNotCutTheObject(t *testing.T) {
	text := `{"note":"a { b } c","verdict":"verified"}`

	got, ok := answer.LastObject(text)
	if !ok {
		t.Fatal("LastObject found no object")
	}
	if got != text {
		t.Errorf("LastObject = %q, want the whole object %q", got, text)
	}
}
