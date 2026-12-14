package review_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// attemptShell answers by lens and by attempt number for that lens, and records
// every timeout it was handed. A round pays its units at the same time, so
// attempt order across lenses is not a fact a test may use: per-lens attempts
// are. A timeout is simulated instantly the way the real shell reports one -
// timedOut true, no error - so no test waits out a real budget.
type attemptShell struct {
	answer func(lens string, attempt int) (output string, exitCode int, timedOut bool, err error)

	mu       sync.Mutex
	timeouts map[string][]int
	calls    map[string]int
}

func newAttemptShell(answer func(lens string, attempt int) (string, int, bool, error)) *attemptShell {
	return &attemptShell{answer: answer, timeouts: map[string][]int{}, calls: map[string]int{}}
}

func (s *attemptShell) Run(dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	return s.timed("", timeoutSeconds)
}

func (s *attemptShell) RunInput(dir, command, input string, timeoutSeconds int) (string, string, int, bool, error) {
	return s.timed(lensAsked(input), timeoutSeconds)
}

func (s *attemptShell) timed(lens string, timeoutSeconds int) (string, string, int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls[lens]++
	s.timeouts[lens] = append(s.timeouts[lens], timeoutSeconds)
	output, exitCode, timedOut, err := s.answer(lens, s.calls[lens])
	return output, "", exitCode, timedOut, err
}

func (s *attemptShell) Quote(path string) string { return path }

// lensTimeouts is every budget handed to one lens, in the order its attempts ran.
func (s *attemptShell) lensTimeouts(lens string) []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int(nil), s.timeouts[lens]...)
}

// lensCalls is how many times one lens was asked.
func (s *attemptShell) lensCalls(lens string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[lens]
}

const cleanTimeoutAnswer = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

// TestADefaultTimeoutIsRetriedOnceAtDoubleAndLandsOneDraw: nobody named the
// budget, so a first attempt that times out at the default is paid again once
// at double inside the same unit, and the answer that lands counts as one
// draw -the timed-out attempt bought nothing and must not inflate the count.
func TestADefaultTimeoutIsRetriedOnceAtDoubleAndLandsOneDraw(t *testing.T) {
	p := newProject()
	shell := newAttemptShell(func(lens string, attempt int) (string, int, bool, error) {
		if attempt == 1 {
			return "starting…", 0, true, nil
		}
		return cleanTimeoutAnswer, 0, false, nil
	})

	result := p.runWithPorts(review.Options{
		Exec:    "revisor",
		Lens:    "risk",
		Because: "the test times out at the default budget",
	}, shell)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 after the retry answered (%s)", result.Code, result.Message)
	}
	if got := shell.lensTimeouts("risk"); !slices.Equal(got, []int{review.ExecTimeoutSeconds, 2 * review.ExecTimeoutSeconds}) {
		t.Errorf("risk budgets = %v, want the default then its double", got)
	}
	joined := strings.Join(result.Lines, "\n")
	for _, want := range []string{"risk did not finish in 600s; retried once at 1200s"} {
		if !strings.Contains(joined, want) {
			t.Errorf("lines do not name the retry %q:\n%s", want, joined)
		}
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Draws["risk"] != 1 {
		t.Errorf("draws for risk = %d, want one: the timed-out attempt is not a draw", stored.Draws["risk"])
	}
	if !slices.Contains(stored.Lenses, "risk") {
		t.Errorf("lenses = %v, want risk landed by the retry", stored.Lenses)
	}
}

// TestASecondDefaultTimeoutLandsPartialWithTheRetryNamed: the retry is once,
// not a loop. When it also times out the verdict lands partial exactly as a
// single timeout left it -saved lenses kept, next naming the missing lens-
// and the final attempt's budget is the one the refusal reports.
func TestASecondDefaultTimeoutLandsPartialWithTheRetryNamed(t *testing.T) {
	p := newProject()
	shell := newAttemptShell(func(lens string, attempt int) (string, int, bool, error) {
		if lens == "risk" {
			return "starting…", 0, true, nil
		}
		return cleanTimeoutAnswer, 0, false, nil
	})

	result := p.runWithPorts(review.Options{
		Exec:    "revisor",
		Lens:    "risk,reliability",
		Because: "the test times out twice at the default budget",
	}, shell)

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1: risk never answered", result.Code)
	}
	if got := shell.lensTimeouts("risk"); !slices.Equal(got, []int{600, 1200}) {
		t.Errorf("risk budgets = %v, want exactly the default and one retry at double", got)
	}
	if got := shell.lensCalls("reliability"); got != 1 {
		t.Errorf("reliability calls = %d, want one: its answer was never in doubt", got)
	}
	for _, want := range []string{"did not finish in 1200s", "retried once at 1200s after 600s", "saved 1 of 2"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message does not contain %q:\n%s", want, result.Message)
		}
	}
	joined := strings.Join(result.Lines, "\n")
	if !strings.Contains(joined, "next: odachi review --lens risk,reliability") {
		t.Errorf("lines do not hand over the missing lens as today:\n%s", joined)
	}
	if !strings.Contains(result.Output, "starting…") {
		t.Errorf("output = %q, want the last attempt's own words", result.Output)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the partial verdict does not parse: %v", err)
	}
	if !slices.Contains(stored.Lenses, "reliability") || slices.Contains(stored.Lenses, "risk") {
		t.Errorf("lenses = %v, want reliability saved and risk missing", stored.Lenses)
	}
}

// TestAnExplicitTimeoutIsNeverRetried: a budget the caller named is their
// measurement, and doubling it behind their back spends time they refused.
// The refusal stays byte-identical to the single-attempt text. The three
// spellings are the flag's number, the file's number as the CLI copies it
// (0440), and the explicit bit alone at the default's own value: each names
// the budget, so each is faced once.
func TestAnExplicitTimeoutIsNeverRetried(t *testing.T) {
	cases := []struct {
		name string
		opts review.Options
	}{
		{name: "flag budget", opts: review.Options{Timeout: 1800}},
		{name: "file budget", opts: review.Options{Timeout: 1200, TimeoutExplicit: true}},
		{name: "explicit bit at the default value", opts: review.Options{TimeoutExplicit: true}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newProject()
			shell := newAttemptShell(func(lens string, attempt int) (string, int, bool, error) {
				return "starting…", 0, true, nil
			})

			opts := tc.opts
			opts.Exec = "revisor"
			opts.Lens = "risk"
			opts.Because = "the test names its own budget"
			result := p.runWithPorts(opts, shell)

			if result.Code != review.CodeBlocked {
				t.Fatalf("code = %d, want 1", result.Code)
			}
			budget := opts.Timeout
			if budget == 0 {
				budget = review.ExecTimeoutSeconds
			}
			if got := shell.lensTimeouts("risk"); !slices.Equal(got, []int{budget}) {
				t.Errorf("risk budgets = %v, want the named budget exactly once", got)
			}
			wantMessage := "revisor did not give a verdict for risk: the review did not finish in " +
				strconv.Itoa(budget) + "s; switch with --model, odd/review.toml or ODACHI_MODEL - the tool does not switch by itself; I wrote nothing"
			if result.Message != wantMessage {
				t.Errorf("message = %q, want the pre-retry refusal byte-identical %q", result.Message, wantMessage)
			}
		})
	}
}

// TestANonTimeoutFailureAtTheDefaultBudgetIsNotRetried: only a timeout earns
// the second attempt. An exit, an unreadable answer and a command that could
// not run are faced once, as they always were.
func TestANonTimeoutFailureAtTheDefaultBudgetIsNotRetried(t *testing.T) {
	cases := []struct {
		name    string
		answer  func(lens string, attempt int) (string, int, bool, error)
		wantSub string
	}{
		{
			name: "non-zero exit",
			answer: func(lens string, attempt int) (string, int, bool, error) {
				return "boom", 1, false, nil
			},
			wantSub: "exited with code 1",
		},
		{
			name: "invalid json",
			answer: func(lens string, attempt int) (string, int, bool, error) {
				return "not a verdict", 0, false, nil
			},
			wantSub: "did not give a verdict",
		},
		{
			name: "could not run",
			answer: func(lens string, attempt int) (string, int, bool, error) {
				return "", 0, false, errors.New("no known shell")
			},
			wantSub: "could not run the reviewer",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newProject()
			shell := newAttemptShell(tc.answer)

			result := p.runWithPorts(review.Options{
				Exec:    "revisor",
				Lens:    "risk",
				Because: "the test fails without timing out",
			}, shell)

			if result.Code != review.CodeBlocked {
				t.Fatalf("code = %d, want 1", result.Code)
			}
			if got := shell.lensTimeouts("risk"); !slices.Equal(got, []int{review.ExecTimeoutSeconds}) {
				t.Errorf("risk budgets = %v, want exactly one attempt at the default", got)
			}
			if !strings.Contains(result.Message, tc.wantSub) {
				t.Errorf("message = %q, want %q", result.Message, tc.wantSub)
			}
			if strings.Contains(result.Message, "retried") {
				t.Errorf("message names a retry that never happened:\n%s", result.Message)
			}
		})
	}
}
