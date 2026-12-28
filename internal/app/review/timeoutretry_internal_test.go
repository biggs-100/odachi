package review

import (
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// TestRetryBudgetDoublesAndStopsAtTheCap: the default doubles under the cap
// (600 -> 1200), and a budget already past half the ceiling retries at the
// ceiling instead of past it. No public lane hands the retry a budget over
// 1800 today -only the default retries, and it is 600- so the cap is pinned
// here, at the seam that computes it, rather than by a run nobody can name.
func TestRetryBudgetDoublesAndStopsAtTheCap(t *testing.T) {
	cases := []struct {
		effective int
		want      int
	}{
		{effective: ExecTimeoutSeconds, want: 1200},
		{effective: 900, want: 1800},
		{effective: 1800, want: domain.MaxLensTimeout},
		{effective: 2000, want: domain.MaxLensTimeout},
		{effective: domain.MaxLensTimeout, want: domain.MaxLensTimeout},
	}

	for _, tc := range cases {
		if got := retryBudget(tc.effective); got != tc.want {
			t.Errorf("retryBudget(%d) = %d, want %d", tc.effective, got, tc.want)
		}
	}
}

// TestDefaultExecTimeoutScalesWithLargePrompts: small prompts keep the shipped
// 600s; every KB past 32 adds ten seconds, and the lens ceiling caps it. A
// named budget never scales.
func TestDefaultExecTimeoutScalesWithLargePrompts(t *testing.T) {
	cases := []struct {
		name   string
		prompt string
		want   int
	}{
		{name: "small prompt", prompt: "short", want: ExecTimeoutSeconds},
		{name: "at the base", prompt: string(make([]byte, 32*1024)), want: ExecTimeoutSeconds},
		{name: "seventy kilobytes", prompt: string(make([]byte, 70*1024)), want: ExecTimeoutSeconds + 38*execTimeoutPerKB},
		{name: "capped at the lens ceiling", prompt: string(make([]byte, 512*1024)), want: domain.MaxLensTimeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := defaultExecTimeout(tc.prompt); got != tc.want {
				t.Errorf("defaultExecTimeout(%d bytes) = %d, want %d", len(tc.prompt), got, tc.want)
			}
		})
	}
	if got := (&runner{opts: Options{Timeout: 90}}).execTimeoutFor(string(make([]byte, 70*1024))); got != 90 {
		t.Errorf("explicit timeout scaled to %d, want 90 untouched", got)
	}
}

// TestDefaultTimeoutAtTheCeilingIsNotRetriedAtTheSameBudget: a scaled default
// that reaches the lens ceiling has no larger budget to retry with, so a
// timeout is faced once instead of waiting twice.
func TestDefaultTimeoutAtTheCeilingIsNotRetriedAtTheSameBudget(t *testing.T) {
	cases := []struct {
		effective  int
		wantRetry  int
		wantSecond bool
	}{
		{effective: ExecTimeoutSeconds, wantRetry: 1200, wantSecond: true},
		{effective: 3000, wantRetry: domain.MaxLensTimeout, wantSecond: true},
		{effective: domain.MaxLensTimeout, wantRetry: domain.MaxLensTimeout, wantSecond: false},
	}
	for _, tc := range cases {
		retried, ok := retryAfterDefault(tc.effective)
		if retried != tc.wantRetry || ok != tc.wantSecond {
			t.Errorf("retryAfterDefault(%d) = (%d, %v), want (%d, %v)", tc.effective, retried, ok, tc.wantRetry, tc.wantSecond)
		}
	}
}

// TestTimeoutIsDefaultOnlyWhenNobodyNamedIt: the flag and the file name the
// budget through the bit the CLI sets, and a direct caller names it with the
// number itself. Only the run that named nothing -no bit, no number- earns
// the retry; a bit alone at the default's value is still a choice.
func TestTimeoutIsDefaultOnlyWhenNobodyNamedIt(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		want bool
	}{
		{name: "nothing named", opts: Options{}, want: true},
		{name: "explicit bit, no number", opts: Options{TimeoutExplicit: true}, want: false},
		{name: "number alone", opts: Options{Timeout: 1800}, want: false},
		{name: "number and bit", opts: Options{Timeout: 1200, TimeoutExplicit: true}, want: false},
		{name: "default value named", opts: Options{Timeout: ExecTimeoutSeconds}, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &runner{opts: tc.opts}
			if got := r.timeoutIsDefault(); got != tc.want {
				t.Errorf("timeoutIsDefault(%+v) = %v, want %v", tc.opts, got, tc.want)
			}
		})
	}
}
