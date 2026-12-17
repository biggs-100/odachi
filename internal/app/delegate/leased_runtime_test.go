package delegate_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/delegate"
)

// TestLeasedDispatchRefusesUnknownRuntimeBeforeSpending: an unknown runtime is
// refused naming both supported runtimes before a lease, grant or session is
// created.
func TestLeasedDispatchRefusesUnknownRuntimeBeforeSpending(t *testing.T) {
	fixture := newLeasedFixture(t)
	opts := fixture.opts
	opts.Runtime = "inventado"

	result := delegate.Dispatch(t.Context(), opts, fixture.deps)
	if result.Code != delegate.CodeBlocked || !errors.Is(result.Err, delegate.ErrInvalidDispatch) {
		t.Fatalf("code/error = %d/%v, want blocked invalid dispatch", result.Code, result.Err)
	}
	for _, want := range []string{"inventado", "opencode", "commandcode"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message = %q, want it to name %q", result.Message, want)
		}
	}
	assertNoLeasedSpend(t, fixture)
}
