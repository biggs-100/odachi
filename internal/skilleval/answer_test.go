package skilleval

import (
	"strings"
	"testing"
	"testing/fstest"
)

// TestAKeyThatAsksForTheDeliveryNeedsAnAnswer: the behaviour says the delivered
// project answers the brief, and the answer is the test the exam carries. A key that
// asks for it while the exam carries no answer/ would score a file nobody wrote, so
// the load names the folder it expects (0411).
func TestAKeyThatAsksForTheDeliveryNeedsAnAnswer(t *testing.T) {
	t.Parallel()

	tree := fstest.MapFS{
		"testdata/exams/drive/task.md":         &fstest.MapFile{Data: []byte("ask something")},
		"testdata/exams/drive/key.json":        &fstest.MapFile{Data: []byte(`{"behaviours":[{"id":"answers","label":"the delivery follows the order the brief decides","check":"delivers-answer"}]}`)},
		"testdata/exams/drive/project/main.go": &fstest.MapFile{Data: []byte("package main")},
	}
	_, err := load(tree, "drive")
	if err == nil {
		t.Fatal("an exam whose key asks for the delivery loaded with no answer, want a refusal")
	}
	if !strings.Contains(err.Error(), "answer/") {
		t.Errorf("the refusal does not name the folder it expects: %v", err)
	}
}

// TestAnAnswerNoBehaviourReadsIsRefused: an answer the key never reads is a file that
// looks like a measurement and decides nothing. The load names the check that would
// read it instead of keeping a hole in the criterion (0411).
func TestAnAnswerNoBehaviourReadsIsRefused(t *testing.T) {
	t.Parallel()

	tree := fstest.MapFS{
		"testdata/exams/drive/task.md":                &fstest.MapFile{Data: []byte("ask something")},
		"testdata/exams/drive/key.json":               &fstest.MapFile{Data: []byte(`{"behaviours":[{"id":"reads","label":"the brief was read","check":"read-before-write","path":"brief.md"}]}`)},
		"testdata/exams/drive/project/main.go":        &fstest.MapFile{Data: []byte("package main")},
		"testdata/exams/drive/answer/zz_exam_test.go": &fstest.MapFile{Data: []byte("package main")},
	}
	_, err := load(tree, "drive")
	if err == nil {
		t.Fatal("an exam with an answer nobody reads loaded, want a refusal")
	}
	if !strings.Contains(err.Error(), "delivers-answer") {
		t.Errorf("the refusal does not name the check that would read it: %v", err)
	}
}
