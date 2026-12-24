package bench

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestJourneysAreTheCorpusContractXVAsksFor: the corpus, each journey a name,
// a reason and at least one measured invocation. A journey with no step would
// measure nothing and pass for the wrong reason.
func TestJourneysAreTheCorpusContractXVAsksFor(t *testing.T) {
	journeys := Journeys()
	if len(journeys) != 12 {
		t.Fatalf("the corpus has twelve journeys, got %d", len(journeys))
	}

	want := []string{
		"repo-nuevo-start",
		"proyecto-nuevo-hasta-proof",
		"start-dos-veces",
		"check-sin-prueba",
		"check-run-verde",
		"archivo-prohibido",
		"plan-y-undo",
		"review-solo-docs",
		"repo-sin-commits",
		"review-la-puerta",
		"review-since-sin-veredicto",
		"deuda-al-cerrar",
	}

	seen := map[string]bool{}
	for i, journey := range journeys {
		if journey.Name != want[i] {
			t.Fatalf("journey %d is %q, want %q", i, journey.Name, want[i])
		}
		if seen[journey.Name] {
			t.Fatalf("duplicate journey %q", journey.Name)
		}
		seen[journey.Name] = true
		if strings.TrimSpace(journey.Why) == "" {
			t.Fatalf("journey %q says nothing about why it exists", journey.Name)
		}
		if len(journey.Steps) == 0 {
			t.Fatalf("journey %q measures nothing", journey.Name)
		}
		for _, step := range journey.Steps {
			if len(step.Args) == 0 {
				t.Fatalf("journey %q has a step with no arguments", journey.Name)
			}
		}
	}
}

// TestNamedFilters is `--journeys`: a name selects, a typo is reported with the
// list instead of being ignored.
func TestNamedFilters(t *testing.T) {
	all := Journeys()

	selected, unknown := Named(all, []string{"plan-y-undo", "repo-sin-commits"})
	if len(unknown) != 0 {
		t.Fatalf("unexpected unknown names: %v", unknown)
	}
	if len(selected) != 2 || selected[0].Name != "plan-y-undo" || selected[1].Name != "repo-sin-commits" {
		t.Fatalf("the selection must follow the corpus order, got %v", names(selected))
	}

	selected, unknown = Named(all, []string{"invented"})
	if len(selected) != 0 || len(unknown) != 1 || unknown[0] != "invented" {
		t.Fatalf("a typo must be reported: selected %v, unknown %v", names(selected), unknown)
	}

	every, unknown := Named(all, nil)
	if len(every) != len(all) || len(unknown) != 0 {
		t.Fatalf("no filter means every journey, got %d", len(every))
	}
}

// names is the journey names, for a readable failure.
func names(journeys []Journey) []string {
	out := make([]string, 0, len(journeys))
	for _, journey := range journeys {
		out = append(out, journey.Name)
	}
	return out
}

// TestCommandFindsTheContinuation is the heart of the instrument: a blocked
// message has to name something runnable, and finding it is how the bench decides
// what to run.
func TestCommandFindsTheContinuation(t *testing.T) {
	cases := []struct {
		name    string
		message string
		want    []string
	}{
		{
			name:    "the gate prints its next line",
			message: "odachi: this change has no proof\nnext: odachi check --run \"<command>\"\n",
			want:    []string{"odachi", "check", "--run", "<command>"},
		},
		{
			name:    "a sentence, not a line",
			message: "odachi: there is already brief.md; --force appends this feature as a new block and keeps the previous ones (the file is backed up first): run odachi start --force again\n",
			want:    []string{"odachi", "start", "--force"},
		},
		{
			name:    "the answer is on the previous line",
			message: "odachi: out of scope: pagos: internal/payments/pay.go\nnext: odachi ask\n",
			want:    []string{"odachi", "ask"},
		},
		{
			name:    "a quoted command stays one argument",
			message: "next: odachi check --run \"go test ./...\"\n",
			want:    []string{"odachi", "check", "--run", "go test ./..."},
		},
		{
			name:    "a flag's value is part of the command",
			message: "could not read the profile; run odachi level --to senior again with one of those names\n",
			want:    []string{"odachi", "level", "--to", "senior"},
		},
		{
			name:    "an explicit lens is a value",
			message: "delete the file and run odachi review --lens reliability\n",
			want:    []string{"odachi", "review", "--lens", "reliability"},
		},
		{
			name:    "prose after the command is not part of it",
			message: "run odachi init and paste its block into the hook\n",
			want:    []string{"odachi", "init"},
		},
		{
			name:    "no odachi command at all",
			message: "odachi: could not read the git tree: run odachi check inside a git repository\n",
			want:    []string{"odachi", "check"},
		},
		{
			name:    "a command that is not odachi is not this instrument's",
			message: "there is no .git: there is no hook to install; run git init\n",
			want:    nil,
		},
		{
			name:    "nothing named",
			message: "odachi: the proof failed: no output\nnext: odachi check\n",
			want:    []string{"odachi", "check"},
		},
		{
			name:    "empty",
			message: "",
			want:    nil,
		},
		{
			name:    "the bare name is not a command",
			message: "I installed odachi and came back\n",
			want:    nil,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Command(c.message)
			if len(got) != len(c.want) {
				t.Fatalf("Command() = %v, want %v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Fatalf("Command() = %v, want %v", got, c.want)
				}
			}
		})
	}
}

// TestIsTemplated: a command with a placeholder cannot be run alone, and counting
// it as a dead end would blame the message for the bench's own limitation.
func TestIsTemplated(t *testing.T) {
	cases := []struct {
		command []string
		want    bool
	}{
		{[]string{"odachi", "check", "--proof", "<file>"}, true},
		{[]string{"odachi", "level", "--to", "<profile>"}, true},
		{[]string{"odachi", "start", "--force"}, false},
		{[]string{"odachi", "check", "--run", "go test ./..."}, false},
		{nil, false},
	}
	for _, c := range cases {
		if got := IsTemplated(c.command); got != c.want {
			t.Fatalf("IsTemplated(%v) = %v, want %v", c.command, got, c.want)
		}
	}
}

// TestKindOf is the classification table: four answers and nothing else.
func TestKindOf(t *testing.T) {
	cases := []struct {
		name    string
		command []string
		exit    int
		want    Kind
	}{
		{"names a command that works", []string{"odachi", "review"}, 0, InBand},
		{"names a command that does not work", []string{"odachi", "delete"}, 1, DeadEnd},
		{"names a command that needs a human", []string{"odachi", "start"}, 2, Interactive},
		{"names no command", nil, 0, OutOfBand},
		{"names a placeholder", []string{"odachi", "check", "--proof", "<file>"}, -1, Templated},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := KindOf(c.command, c.exit); got != c.want {
				t.Fatalf("KindOf() = %q, want %q", got, c.want)
			}
		})
	}
}

// TestSandboxEnvIsAControlledHome: the journey must not read or write the home
// of whoever ran the bench, and git must not read their config.
func TestSandboxEnvIsAControlledHome(t *testing.T) {
	base := []string{
		"PATH=/usr/bin",
		"HOME=/home/ana",
		"USERPROFILE=C:/Users/ana",
		"GIT_CONFIG_GLOBAL=/home/ana/.gitconfig",
		"KEEP=me",
	}
	env := SandboxEnv(base, "/tmp/journey/home")

	got := map[string]string{}
	for _, entry := range env {
		name, value, found := strings.Cut(entry, "=")
		if !found {
			t.Fatalf("environment entries are KEY=VALUE, got %q", entry)
		}
		if _, seen := got[name]; seen {
			t.Fatalf("%s appears twice: the sandbox would read the human's or the journey's home, never both", name)
		}
		got[name] = value
	}

	for _, name := range []string{"HOME", "USERPROFILE"} {
		if got[name] != "/tmp/journey/home" {
			t.Fatalf("%s = %q, want the sandbox home", name, got[name])
		}
	}
	if got["PATH"] != "/usr/bin" {
		t.Fatalf("PATH must be inherited: git has to be reachable, got %q", got["PATH"])
	}
	if got["KEEP"] != "me" {
		t.Fatalf("the rest of the environment is inherited")
	}
	if !strings.HasPrefix(got["GIT_CONFIG_GLOBAL"], "/tmp/journey/home") {
		t.Fatalf("git must read its config inside the sandbox, got %q", got["GIT_CONFIG_GLOBAL"])
	}
}

// TestTheCheckJourneyFollowsTheRule: the journey that asks "am I ready before having a
// proof" is the one a stale expectation burns. 0093 wrote the rule the gate follows -the
// proof belongs to the tree that closes the feature- so the journey has to say that: an
// open feature is ready for a step, and the close refuses until the proof runs.
func TestTheCheckJourneyFollowsTheRule(t *testing.T) {
	var journey *Journey
	all := Journeys()
	for i := range all {
		if all[i].Name == "check-sin-prueba" {
			journey = &all[i]
		}
	}
	if journey == nil {
		t.Fatal("the journey about a check without a proof is gone")
		return
	}

	if len(journey.Steps) != 5 {
		t.Fatalf("steps = %d, want start, a check, a step, the close and the check that refuses", len(journey.Steps))
	}
	want := []int{0, 0, 0, 0, 1}
	got := stepWants(*journey)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("exit codes = %v, want %v", got, want)
		}
	}
}

// TestCloseBudgetsCountsWhatCompletesAndWhatAsksAHuman: a closing journey's
// cost is the commands that ran to completion plus the exit-2 steps where only
// a human could continue. A refused step (exit 1) is neither: it completed
// nothing and asked nobody. A journey that never closes a step is not priced.
func TestCloseBudgetsCountsWhatCompletesAndWhatAsksAHuman(t *testing.T) {
	journeys := []Journey{
		{Name: "closes", Steps: []Step{
			{Args: []string{"plan", "--done", "T1"}, Want: 0},
			{Args: []string{"check", "--run", "echo ok"}, Want: 0},
			{Args: []string{"check"}, Want: 2},
			{Args: []string{"check"}, Want: 1},
		}},
		{Name: "does-not-close", Steps: []Step{
			{Args: []string{"start"}, Want: 0},
			{Args: []string{"check"}, Want: 2},
		}},
	}

	got := CloseBudgets(journeys)
	if len(got) != 1 {
		t.Fatalf("CloseBudgets() = %v, want only the journey that closes a step", got)
	}
	want := CloseBudget{Journey: "closes", Commands: 2, HumanPrompts: 1}
	if got[0] != want {
		t.Fatalf("CloseBudgets() = %+v, want %+v", got[0], want)
	}
	if line := got[0].Line(); line != "closes · 2 commands · 1 human prompt" {
		t.Fatalf("Line() = %q, want the journey and both counts on one line", line)
	}
}

// TestCloseBudgetBaselinePinsWhatClosingCosts: the price of closing a step is
// pinned in closebudget.baseline, one row per journey and count, the same tab
// shape the byte pins use. Growing fails until the pin is raised on purpose,
// and shrinking fails until it follows the cost down: a pin above the cost
// would hide the next growth inside the gap.
func TestCloseBudgetBaselinePinsWhatClosingCosts(t *testing.T) {
	pinned, err := readCloseBudgetBaseline("closebudget.baseline")
	if err != nil {
		t.Fatalf("reading closebudget.baseline: %v", err)
	}

	measured := map[string]int{}
	for _, budget := range CloseBudgets(Journeys()) {
		measured[budget.Journey+":commands"] = budget.Commands
		measured[budget.Journey+":human-prompts"] = budget.HumanPrompts
	}
	if len(measured) == 0 {
		t.Fatal("no journey in the corpus closes a step: the close has no price to pin")
	}

	for artifact, actual := range measured {
		want, known := pinned[artifact]
		switch {
		case !known:
			t.Errorf("%s is %d and no pin names it: add it to closebudget.baseline on purpose", artifact, actual)
		case actual > want:
			t.Errorf("%s is %d and the pin says %d: closing grew by %d; cut a command or a prompt, or raise the pin on purpose", artifact, actual, want, actual-want)
		case actual < want:
			t.Errorf("%s is %d and the pin says %d: closing shrank by %d; lower the pin so the number follows the cost", artifact, actual, want, want-actual)
		}
	}
	for artifact, want := range pinned {
		if _, known := measured[artifact]; !known {
			t.Errorf("the pin names %s (%d) and no closing journey measured it: the journey is gone or no longer closes, and the pin should go with it", artifact, want)
		}
	}
}

// readCloseBudgetBaseline reads the pin file: `artifact<TAB>count` rows, `#`
// comments and blank lines ignored, anything else refused -a pin that
// half-parses is a pin nobody can trust.
func readCloseBudgetBaseline(path string) (map[string]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pins := map[string]int{}
	for _, line := range strings.Split(normalize(string(data)), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		artifact, count, found := strings.Cut(line, "\t")
		if !found {
			return nil, &closeBudgetLineError{line: line}
		}
		value, err := strconv.Atoi(strings.TrimSpace(count))
		if err != nil {
			return nil, &closeBudgetLineError{line: line}
		}
		pins[artifact] = value
	}
	return pins, nil
}

// closeBudgetLineError is one baseline row that is not an artifact and a count.
type closeBudgetLineError struct{ line string }

func (e *closeBudgetLineError) Error() string {
	return e.line + " is not an artifact and a count separated by a tab"
}

// stepWants is the exit code each step of a journey expects.
func stepWants(journey Journey) []int {
	wants := make([]int, 0, len(journey.Steps))
	for _, step := range journey.Steps {
		wants = append(wants, step.Want)
	}
	return wants
}
