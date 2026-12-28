package shellcmd

import (
	"testing"
)

// TestTheTwoInputSilencePoliciesStayApart: review --exec runs a command that may
// wait on a remote model without printing until the end, so its lane has no
// silence clock; skills eval keeps the model defaults and still cuts a silently
// stalled client early.
func TestTheTwoInputSilencePoliciesStayApart(t *testing.T) {
	if got := noSilenceWatchdog(); got != (Watchdog{}) {
		t.Errorf("noSilenceWatchdog() = %+v, want no silence clock", got)
	}
	got := defaultInputWatchdog()
	want := Watchdog{FirstOutput: FirstOutputTimeout, Idle: IdleTimeout}
	if got != want {
		t.Errorf("defaultInputWatchdog() = %+v, want %+v", got, want)
	}
	if FirstOutputTimeout <= 0 || IdleTimeout <= 0 {
		t.Errorf("the model silence defaults were zeroed: %v / %v", FirstOutputTimeout, IdleTimeout)
	}
}
