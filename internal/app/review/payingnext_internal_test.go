package review

import "testing"

// TestPayingNextLensBranchCarriesTheInvokedRuns: a top-up that owes a missing
// lens must not silently become a one-draw payment, so the lens branch
// carries --runs when the run asked for more than one draw — beside the
// non-default --base and the named --timeout. No public lane reaches this
// composition today (the runs guard refuses --runs without --exec before
// --attach/--show read anything), so it is pinned where it is composed
// (0486 correction).
func TestPayingNextLensBranchCarriesTheInvokedRuns(t *testing.T) {
	r := &runner{opts: Options{Base: "abc1234", Timeout: 42, Runs: 3}}

	got := r.payingNext([]string{"risk"}, 0)
	want := `odachi review --base abc1234 --runs 3 --lens risk --timeout 42 --exec "<your reviewer command>"`
	if got != want {
		t.Errorf("payingNext = %q, want %q", got, want)
	}
}
