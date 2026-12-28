package shellcmd

import (
	"testing"
	"time"
)

// TestReviewInputCarriesNoSilenceClock: review --exec runs a command that may
// wait on a remote model without printing anything until the end. A silence
// clock there kills a working call at two minutes and the refusal names the
// total budget; the review lane has no silence clock, only the total deadline.
func TestReviewInputCarriesNoSilenceClock(t *testing.T) {
	got := inputWatchdog()
	if got != (Watchdog{}) {
		t.Errorf("inputWatchdog() = %+v, want no silence clock", got)
	}
	// The verifier still has its own silence budgets; this pins that the
	// defaults are real numbers a caller can name.
	if FirstOutputTimeout <= 0 || IdleTimeout <= 0 || time.Duration(FirstOutputTimeout) < time.Second {
		t.Errorf("the verifier's silence defaults were zeroed: %v / %v", FirstOutputTimeout, IdleTimeout)
	}
}
