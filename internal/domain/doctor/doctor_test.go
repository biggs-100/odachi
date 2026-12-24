package doctor

import (
	"strings"
	"testing"
)

// TestEveryCheckHasATitle pins the numbering Contract XV fixes. The number is
// how a report and a test name the same check, so it cannot drift; a new check is
// appended after the ones already numbered, because inserting one in the middle
// would silently rename every check after it.
func TestEveryCheckHasATitle(t *testing.T) {
	last := CheckShellPath
	for number := CheckVersion; number <= last; number++ {
		if title(number) == "" {
			t.Errorf("check %d has no title", number)
		}
	}
	if last != CheckVersion+CheckCount-1 {
		t.Fatalf("the %d checks are numbered %d..%d, got %d", CheckCount, CheckVersion, last, CheckVersion+CheckCount-1)
	}
	if CheckCount != 23 {
		t.Fatalf("ten from Contract XV plus the voice, the task docs, the leftovers one, the session file, the environment, the rules table, the quorum, the store, the exams, the review mode file, the run status check, the git leftovers check and the shell PATH check, got %d", CheckCount)
	}
}

// A file that names an older feature is a session that ended two releases ago:
// the check says which number is missing, because that is the only thing the
// human has to write. A file that names the newest feature and quotes the totals
// is a handover whose numbers came from the tool.
//
// The two questions live in one check because they are one file: a note that
// names the right feature and claims a count nobody measured is exactly the file
// that passed twice while a human caught it (0298).
func TestTheNextSessionLineSaysTheFeatureThatIsMissing(t *testing.T) {
	const totals = "total: 146 features · 180 steps done of 200 · 0 open questions"
	const stale = "total: 143 features · 170 steps done of 190 · 0 open questions"

	cases := []struct {
		name    string
		check   Check
		status  Status
		details []string
	}{
		{
			name:    "the file names the newest feature and quotes the totals",
			check:   NextSession(146, "written at the close of 0146\n\n"+totals+"\n", true, totals),
			status:  StatusOK,
			details: []string{"0146", "quotes the totals"},
		},
		{
			name:    "the file names an older one",
			check:   NextSession(146, "written at the close of 0143\n"+totals, true, totals),
			status:  StatusWarning,
			details: []string{"0146"},
		},
		{
			name:    "a bare year is not a feature",
			check:   NextSession(146, "written in 2026, at the close of 0146\n"+totals, true, totals),
			status:  StatusOK,
			details: []string{"0146"},
		},
		{
			name:    "the note points at the next feature",
			check:   NextSession(146, "close of 0143, next up: 0147\n"+totals, true, totals),
			status:  StatusWarning,
			details: []string{"0146"},
		},
		{
			name:    "the project keeps no file",
			check:   NextSession(146, "", false, totals),
			status:  StatusOK,
			details: []string{"docs/next-session.md"},
		},
		{
			name:    "the file has no feature in it",
			check:   NextSession(146, "nothing happened\n"+totals, true, totals),
			status:  StatusWarning,
			details: []string{"0146"},
		},
		{
			name:    "there is no feature yet",
			check:   NextSession(0, "", false, totals),
			status:  StatusOK,
			details: []string{"docs/next-session.md"},
		},
		{
			name:    "the file names the feature and claims no totals",
			check:   NextSession(146, "written at the close of 0146", true, totals),
			status:  StatusWarning,
			details: []string{"0146", "quotes no totals", totals},
		},
		{
			name:    "the file quotes a total the tool does not count",
			check:   NextSession(146, "written at the close of 0146\n"+stale, true, totals),
			status:  StatusWarning,
			details: []string{stale, totals},
		},
		{
			name:    "one of the quoted totals is the counted one",
			check:   NextSession(146, "written at the close of 0146\n"+stale+"\n\n"+totals, true, totals),
			status:  StatusOK,
			details: []string{"0146"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.check.Status != c.status {
				t.Fatalf("status %v, want %v: %s", c.check.Status, c.status, Line(c.check))
			}
			for _, want := range c.details {
				if !strings.Contains(c.check.Detail, want) {
					t.Errorf("the line does not say %q: %s", want, Line(c.check))
				}
			}
			if c.check.Fix != "" {
				t.Errorf("a session line never names a command, it names the number: %+v", c.check)
			}
		})
	}
}

// The number has to be the feature, not a substring of something else: 0146
// inside 01460 is a different document, and a date is not a feature.
func TestAFeatureIsNamedByItsOwnNumber(t *testing.T) {
	cases := []struct {
		text   string
		number int
		want   bool
	}{
		{"close of 0146, on v0.11.85", 146, true},
		{"**0146 (v0.11.86)**: the block closes", 146, true},
		{"01460", 146, false},
		{"010146", 146, false},
		{"close of 0143", 146, false},
		{"measured on 2026-10-31", 146, false},
		{"", 146, false},
	}

	for _, c := range cases {
		if got := NamesFeature(c.text, c.number); got != c.want {
			t.Errorf("NamesFeature(%.20q, %d) = %v, want %v", c.text, c.number, got, c.want)
		}
	}
}

// TestTitleOutOfRange: a number no check owns has no name, and inventing one
// would let a report name a check that does not exist.
func TestTitleOutOfRange(t *testing.T) {
	if title(0) != "" || title(99) != "" {
		t.Fatalf("unknown check numbers must have no title")
	}
}

// TestLineIsOneEnglishLine: the whole report is these lines, one per check, so
// the shape is the contract a human reads.
func TestLineIsOneEnglishLine(t *testing.T) {
	cases := []struct {
		name  string
		check Check
		want  string
	}{
		{
			name:  "ok",
			check: OK(CheckVersion, "odachi 0.5.0"),
			want:  "ok 1 · the binary version: odachi 0.5.0",
		},
		{
			name:  "problem names the command that fixes it",
			check: Broken(CheckHook, "there is no commit-msg hook: there is no local gate", "run odachi init"),
			want:  "bad 5 · the commit-msg hook is odachi's: there is no commit-msg hook: there is no local gate; run odachi init",
		},
		{
			name:  "warning is said and never carries a fix",
			check: Warning(CheckIgnored, "proof/ is empty"),
			want:  "warning 10 · the review store and proof/ are ignored: proof/ is empty",
		},
		{
			name:  "ok without detail",
			check: OK(CheckGit, ""),
			want:  "ok 3 · there is .git",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Line(c.check); got != c.want {
				t.Fatalf("Line() = %q, want %q", got, c.want)
			}
			if strings.Count(Line(c.check), "\n") != 0 {
				t.Fatalf("a check is one line: %q", Line(c.check))
			}
		})
	}
}

// TestNotAProjectNamesBothCommandsInOrder pins the one situation a folder that is
// not a project yet gets. It is not one of the checks and has no number:
// numbering it would rename every check after it. The two commands appear in the
// order a person runs them, and each says what it leaves behind.
func TestNotAProjectNamesBothCommandsInOrder(t *testing.T) {
	message, lines := NotAProject()

	if message != NotAProjectMessage {
		t.Fatalf("message = %q, want %q", message, NotAProjectMessage)
	}
	if len(lines) != 2 || lines[0] != message || lines[1] != NotAProjectFix {
		t.Fatalf("lines = %q, want the situation and the one step", lines)
	}
	for _, line := range lines {
		if strings.Count(line, "\n") != 0 {
			t.Fatalf("a line is one line: %q", line)
		}
	}

	init := strings.Index(NotAProjectFix, "odachi init")
	start := strings.Index(NotAProjectFix, "odachi start")
	if init < 0 || start < 0 || init > start {
		t.Fatalf("the fix must name odachi init before odachi start: %q", NotAProjectFix)
	}
	for _, want := range []string{"rules", "interview", "drive", "odachi check --run", "first proof"} {
		if !strings.Contains(NotAProjectFix, want) {
			t.Errorf("the fix must say what each command leaves behind and how the setup closes, missing %q: %q", want, NotAProjectFix)
		}
	}
}

// TestTallyAndCode: only a problem fails the run. A warning is said and does
// not change the exit code.
func TestTallyAndCode(t *testing.T) {
	cases := []struct {
		name     string
		checks   []Check
		problems int
		warnings int
		code     int
	}{
		{"all ok", []Check{OK(CheckVersion, "x"), OK(CheckGit, "yes")}, 0, 0, 0},
		{"warning only", []Check{OK(CheckVersion, "x"), Warning(CheckIgnored, "nothing yet")}, 0, 1, 0},
		{"one problem", []Check{OK(CheckVersion, "x"), Broken(CheckGit, "there is no .git", "run git init")}, 1, 0, 1},
		{"problem and warning", []Check{Broken(CheckGit, "there is no .git", "run git init"), Warning(CheckIgnored, "nothing")}, 1, 1, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			problems, warnings := Tally(c.checks)
			if problems != c.problems || warnings != c.warnings {
				t.Fatalf("Tally() = %d problems, %d warnings; want %d, %d", problems, warnings, c.problems, c.warnings)
			}
			if got := Code(c.checks); got != c.code {
				t.Fatalf("Code() = %d, want %d", got, c.code)
			}
		})
	}
}

// TestSummary: the closing line says how many checks ran and what they found,
// so a human can read the verdict without counting lines.
func TestSummary(t *testing.T) {
	cases := []struct {
		name   string
		checks []Check
		want   string
	}{
		{"clean", []Check{OK(CheckVersion, "x"), OK(CheckGit, "yes")}, "all clear: 2 checks, no problems"},
		{"warning", []Check{OK(CheckVersion, "x"), Warning(CheckGit, "nothing")}, "all clear: 2 checks, 1 warning, no problems"},
		{"problem", []Check{OK(CheckVersion, "x"), Broken(CheckGit, "there is no .git", "run git init")}, "1 problem of 2 checks: run the command each line names"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Summary(c.checks); got != c.want {
				t.Fatalf("Summary() = %q, want %q", got, c.want)
			}
		})
	}
}

// TestIsOurHook: a hook is odachi's when it carries the marker `odachi init`
// writes. Any other hook is somebody else's work, and `init` refuses to
// replace it.
func TestIsOurHook(t *testing.T) {
	ours := "#!/bin/sh\n" + HookMarker + " no se commitea sin prueba de este árbol\n" +
		"ODACHI='odachi'\n[ -x \"$ODACHI\" ] || ODACHI=odachi\n\"$ODACHI\" check --quiet || exit 1\n"
	if !IsOurHook(ours) {
		t.Fatalf("the hook init writes must be recognised: %q", ours)
	}
	if IsOurHook("#!/bin/sh\nnpm test\n") {
		t.Fatalf("a foreign hook is not ours")
	}
	if IsOurHook("") {
		t.Fatalf("an empty hook is not ours")
	}
}

// TestHookExe: the hook reaches the binary through the ODACHI= line, which is
// the only record of what it runs.
func TestHookExe(t *testing.T) {
	cases := []struct {
		name string
		hook string
		want string
	}{
		{"absolute", "ODACHI='/usr/local/bin/odachi'\n", "/usr/local/bin/odachi"},
		{"windows", "ODACHI='C:/Users/ana/bin/odachi.exe'\n", "C:/Users/ana/bin/odachi.exe"},
		{"bare name", "ODACHI='odachi'\n", "odachi"},
		{"not quoted", "ODACHI=/opt/odachi\n", "/opt/odachi"},
		{"missing", "#!/bin/sh\nexit 0\n", ""},
		{"empty value", "ODACHI=''\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HookExe(c.hook); got != c.want {
				t.Fatalf("HookExe() = %q, want %q", got, c.want)
			}
		})
	}
}

// TestHasBlock: the agent reads the rules only if both markers are there. One
// marker alone is a truncated block, and a truncated block is not a block.
func TestHasBlock(t *testing.T) {
	cases := []struct {
		name   string
		agents string
		want   bool
	}{
		{"both", "# proyecto\n\n" + AgentsBegin + "\nreglas\n" + AgentsEnd + "\n", true},
		{"only begin", AgentsBegin + "\nreglas\n", false},
		{"only end", "reglas\n" + AgentsEnd + "\n", false},
		{"none", "# proyecto\n", false},
		{"empty", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HasBlock(c.agents); got != c.want {
				t.Fatalf("HasBlock() = %v, want %v", got, c.want)
			}
		})
	}
}

// TestPathFix names the folder of the binary the human already has: the advice
// that leaves a beginner where they were is the advice that costs nothing to
// give, and this tool does not give it.
func TestPathFix(t *testing.T) {
	fix := PathFix("/home/ana/.local/bin/odachi")
	if !strings.Contains(fix, "/home/ana/.local/bin") {
		t.Fatalf("PathFix must name the folder of the running binary, got %q", fix)
	}
	if !strings.Contains(fix, "PATH") {
		t.Fatalf("PathFix must name the PATH, got %q", fix)
	}

	// Without a path there is no folder to name, and inventing one would be
	// worse than asking.
	generic := PathFix("")
	if strings.Contains(generic, "  ") || !strings.Contains(generic, "PATH") {
		t.Fatalf("PathFix(\"\") must stay a sentence about the PATH, got %q", generic)
	}
}
