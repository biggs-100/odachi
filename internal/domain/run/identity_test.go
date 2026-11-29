package run_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

func TestNewAttemptIDIsPresentCanonicalAndFresh(t *testing.T) {
	t.Parallel()

	first, err := run.NewAttemptID()
	if err != nil {
		t.Fatalf("NewAttemptID() error = %v", err)
	}
	second, err := run.NewAttemptID()
	if err != nil {
		t.Fatalf("NewAttemptID() error = %v", err)
	}
	if first == second {
		t.Fatal("two attempts received the same identity")
	}
	for _, id := range []run.AttemptID{first, second} {
		if err := id.Validate(); err != nil {
			t.Fatalf("generated identity is invalid: %v", err)
		}
		parsed, err := run.ParseAttemptID(id.String())
		if err != nil || parsed != id {
			t.Fatalf("ParseAttemptID(%q) = %v, %v; want %v", id.String(), parsed, err, id)
		}
	}
}
