// Package doctor owns the rules of `odachi doctor`: the health checks in
// order, how the commit-msg hook and the AGENTS.md block written by
// `odachi init` are read back, and the exact phrase that repairs each problem.
//
// It is pure: no filesystem, no os, no network. The app layer gathers the facts
// one check at a time and hands them here, so the same project produces the same
// report on every machine and a test can pin every line without touching a disk.
package doctor

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/biggs-100/odachi/internal/domain/rules"
)

// The checks Contract XV asks for, in the order a human reads them, plus the one
// that checks the block's voice against the profile the binary reads. The number is the line's number, and
// it is how a report and a test name the same check: adding one in the middle
// would silently rename all the others, so the order is fixed here and nowhere
// else, and a new check is appended.
const (
	// CheckVersion is the version this binary reports.
	CheckVersion = iota + 1
	// CheckOnPath asks whether a shell can run `odachi` by name. It is the most
	// valuable of the twelve: when it fails, the agent cannot execute a single
	// rule and spends its budget looking for the binary.
	CheckOnPath
	// CheckGit asks whether there is a repository: without one there is no hook.
	CheckGit
	// CheckAgents asks whether the rules block is in AGENTS.md.
	CheckAgents
	// CheckHook asks whether the commit-msg hook exists and is odachi's.
	CheckHook
	// CheckHookExe asks whether the binary the hook names is still there.
	CheckHookExe
	// CheckProfile asks whether odd/profile.toml resolves to a valid profile.
	CheckProfile
	// CheckBrief asks whether brief.md exists and nothing is missing from it.
	CheckBrief
	// CheckSkills asks how many skills there are and whether SKILLS.md is up to
	// date, and how many are installed where the clients read them: two facts and
	// two answers on one line, because a project that just ran `odachi init` has
	// no skills/ registry and nine installed skills, and merging them into one
	// number is what made the line unreadable.
	CheckSkills
	// CheckIgnored asks whether the review store and proof/ are ignored: without
	// that, every review would invalidate the proof and the other way round.
	CheckIgnored
	// CheckVoice asks whether the last section of the AGENTS.md block talks the
	// way the profile in odd/profile.toml says it should, and whether the
	// native agent still mirrors that block. The binary writes both, so the
	// halves disagreeing is a project that prints one register and talks in
	// another. It is appended after the ten Contract XV named, so no existing
	// check changes its number.
	CheckVoice
	// CheckTaskDocs asks which documents in odd/tasks odachi can read. It is not a
	// problem: a project may keep another shape - ODD names a feature without a
	// number - and the two memories can live in the same folder. Saying it is the
	// difference between "the tool ignores my history" and "the tool told me it
	// does".
	CheckTaskDocs
	// CheckLeftovers asks whether the project still carries the folder older
	// releases used. A leftover is not broken by itself, but the rules inside it
	// are no longer read: a fence nobody enforces is worse than no fence, because
	// the human believes it is there.
	CheckLeftovers
	// CheckNextSession asks whether the file a session leaves for the next one
	// names the feature the project is on. It is appended, like every check
	// before it, so no existing number moves. A project that keeps no such file
	// says so in an ok line: the convention is the project's, and the check only
	// watches the file once it exists.
	CheckNextSession
	// CheckEnvironment asks what this process hands to the commands it runs. A
	// child inherits the parent's environment, and Windows cuts a variable longer
	// than cmd can pass: the command then fails for a reason nobody can see. It is
	// appended, like every check before it, so no existing number moves (0210).
	CheckEnvironment
	// CheckRules asks whether every rule the catalog states names what enforces
	// it, and how many name nothing. It is appended, like every check before it,
	// so no existing number moves: the table is the place where a correction that
	// repeated becomes a count instead of another sentence (0312).
	CheckRules
	// CheckQuorum asks how many distinct models judge the lenses: a quorum of one
	// is one opinion in four costumes, and a project that pays four answers is owed
	// the number before it trusts them (0316).
	CheckQuorum
	// CheckStore asks whether the evidence store -the reviews and verifications
	// the clone keeps outside the worktree- can be read. A verdict nobody can read
	// is not "no evidence": the human has to be told where to look (0349).
	CheckStore
	// CheckExams asks how many of the skills this binary ships have no exam. It
	// is appended, like every check before it, so no existing number moves: a skill
	// nobody measured is a debt a human can read as a number (0400).
	CheckExams
	// CheckReviewMode asks whether odd/review.toml exists at all. Absence is not
	// broken -it is the adopted project's off, by ADR 0010- but an off nobody
	// declared should still be visible once: the check warns and names the
	// command that declares a mode, while a file that declares off -on or
	// off- says nothing here, because that file is a decision (0473).
	CheckReviewMode
	// CheckRuns asks whether any private run status file describes a live,
	// stuck or orphaned proof/review/verify run. Appended so no number moves.
	CheckRuns
	// CheckGitLeftovers reports what git keeps after the work: local branches
	// with commits the default branch does not have, stashes and extra worktrees.
	// Appended so no number moves. It is a warning and never a problem: nothing
	// is broken, and a branch nobody merged may be the only copy of its work, so
	// the check names them and deletes nothing.
	CheckGitLeftovers
	// CheckShellPath asks whether the shell startup file keeps the binary's
	// folder on PATH for a new shell. Check 2 answers whether this process can
	// resolve odachi now; this one answers whether the next login shell will,
	// which is the difference a non-interactive agent or a fresh WSL session
	// sees. Appended so no number moves.
	CheckShellPath
)

// CheckCount is how many checks a complete report has. A test asserts it, so a
// report can never quietly grow or shrink.
const CheckCount = 23

// MaxChildPath is the longest PATH cmd passes to a child, in characters. The
// session that opened this check carried 13,888 and the child saw an empty PATH;
// 8191 is cmd's documented ceiling for one variable (0210).
const MaxChildPath = 8191

// Status is what one check found.
type Status int

const (
	// StatusOK means there is nothing to fix.
	StatusOK Status = iota
	// StatusProblem means the install is broken in a way a command repairs.
	// One problem is enough to make `odachi doctor` exit 1.
	StatusProblem
	// StatusWarning is worth saying and not worth failing for: nothing is broken
	// yet. A warning never changes the exit code.
	StatusWarning
)

// String is the word a human reads at the start of the line.
func (s Status) String() string {
	switch s {
	case StatusProblem:
		return "bad"
	case StatusWarning:
		return "warning"
	default:
		return "ok"
	}
}

// Check is one line of the report: what was looked at, what was found, and —
// when something is wrong — how to fix it.
type Check struct {
	Number int
	Title  string
	Status Status
	Detail string
	// Fix is the phrase a human acts on. It is a phrase and not only a command
	// because one of the problems (a name a shell cannot resolve) is a shell
	// setting, and the honest repair is the exact line to paste.
	Fix string
}

// OK is a check that found nothing to fix. The detail says what it found, so a
// green line is still information and not a tick.
func OK(number int, detail string) Check {
	return Check{Number: number, Title: title(number), Status: StatusOK, Detail: detail}
}

// Broken is a check that found a problem, with the phrase that repairs it.
func Broken(number int, detail, fix string) Check {
	return Check{Number: number, Title: title(number), Status: StatusProblem, Detail: detail, Fix: fix}
}

// Warning is a check that found something worth saying and nothing broken.
func Warning(number int, detail string) Check {
	return Check{Number: number, Title: title(number), Status: StatusWarning, Detail: detail}
}

// Line renders one check as the single line a human reads.
func Line(c Check) string {
	line := fmt.Sprintf("%s %d · %s", c.Status, c.Number, c.Title)
	if c.Detail != "" {
		line += ": " + c.Detail
	}
	if c.Status == StatusProblem && c.Fix != "" {
		line += "; " + c.Fix
	}
	return line
}

// Tally counts what the run found. The two numbers are separate because they
// mean different things: a problem fails the run, a warning does not.
func Tally(checks []Check) (problems, warnings int) {
	for _, c := range checks {
		switch c.Status {
		case StatusProblem:
			problems++
		case StatusWarning:
			warnings++
		}
	}
	return problems, warnings
}

// Code is the exit code: 1 as soon as one check found a problem, 0 otherwise.
func Code(checks []Check) int {
	if problems, _ := Tally(checks); problems > 0 {
		return 1
	}
	return 0
}

// Summary is the closing line: how many checks ran and what they found, so a
// human reads the verdict without counting lines.
func Summary(checks []Check) string {
	problems, warnings := Tally(checks)
	switch {
	case problems == 0 && warnings == 0:
		return fmt.Sprintf("all clear: %d checks, no problems", len(checks))
	case problems == 0:
		return fmt.Sprintf("all clear: %d checks, %s, no problems", len(checks), plural(warnings, "warning", "warnings"))
	default:
		return fmt.Sprintf("%s of %d checks: run the command each line names", plural(problems, "problem", "problems"), len(checks))
	}
}

// The one situation a folder that is not a project yet gets. It is not one of the
// checks — those all assume a project — and it has no number, because the
// number is the line's number and numbering it would rename every check after it.
const (
	// NotAProjectMessage says the folder was never started. It is a fact and not
	// a verdict: nothing is broken here yet.
	NotAProjectMessage = "this folder is not an odachi project yet"
	// NotAProjectFix is the one step: the commands in the order a person runs
	// them, each saying what it leaves behind, and the cycle that ends the setup.
	// In an empty folder the checks named three different commands, and that is
	// what a beginner cannot use.
	NotAProjectFix = "run odachi init (it leaves the rules the agent reads), then odachi start (the interview), then load drive and close the first feature with odachi check --run: the setup is not done until the first proof"
)

// NotAProject is that report: the situation, and the one step that follows it.
// Two lines, because the whole point is that a beginner reads one step.
func NotAProject() (message string, lines []string) {
	return NotAProjectMessage, []string{NotAProjectMessage, NotAProjectFix}
}

// title is the English name of one check. Unknown numbers have no name: a
// report may not invent a check that does not exist.
func title(number int) string {
	switch number {
	case CheckVersion:
		return "the binary version"
	case CheckOnPath:
		return "odachi resolves from a shell"
	case CheckGit:
		return "there is .git"
	case CheckAgents:
		return "the odachi block is in AGENTS.md"
	case CheckHook:
		return "the commit-msg hook is odachi's"
	case CheckHookExe:
		return "the binary the hook names exists"
	case CheckProfile:
		return "odd/profile.toml resolves to a valid profile"
	case CheckBrief:
		return "brief.md exists and nothing is missing from it"
	case CheckSkills:
		return "skills and SKILLS.md"
	case CheckIgnored:
		return "the review store and proof/ are ignored"
	case CheckVoice:
		return "the block's voice matches the profile"
	case CheckTaskDocs:
		return "the task documents odachi reads"
	case CheckLeftovers:
		return "no folder from an older release"
	case CheckNextSession:
		return "the next session names the newest feature and its totals"
	case CheckEnvironment:
		return "the environment a command inherits"
	case CheckRules:
		return "the rules and what enforces them"
	case CheckQuorum:
		return "the models that judge the lenses"
	case CheckStore:
		return "the evidence store is readable"
	case CheckExams:
		return "the skills and the exams that measure them"
	case CheckReviewMode:
		return "odd/review.toml declares the review mode"
	case CheckRuns:
		return "long runs have a live, stale or orphan status"
	case CheckGitLeftovers:
		return "the branches, stashes and worktrees git kept"
	case CheckShellPath:
		return "the login profile keeps odachi on PATH"
	default:
		return ""
	}
}

// HookMarker starts the line that names a commit-msg hook as odachi's.
// `odachi init` writes it right after the shebang and never replaces a hook
// without it; doctor reads the same string the writer writes, and the CLI test
// asserts the two agree by running `init` and then `doctor`.
const HookMarker = "# odachi:"

// The two comments that delimit the rules block in AGENTS.md. The agent reads
// the rules only when both are there: one marker alone is a truncated block,
// and a truncated block is not a block.
//
// The renderer owns the strings: `odachi init` writes them and doctor reads them
// back, so a copy here would be a second owner of the one text an agent obeys.
const (
	AgentsBegin = rules.Begin
	AgentsEnd   = rules.End
)

// IsOurHook reports whether this hook is the one `odachi init` installs.
func IsOurHook(hook string) bool {
	return strings.Contains(hook, HookMarker)
}

// HookExe reads the binary the hook runs, from the `ODACHI='...'` line the
// generator writes. Empty means the hook names no binary at all, and the caller
// falls back to `odachi` from the PATH.
func HookExe(hook string) string {
	for _, raw := range strings.Split(strings.ReplaceAll(hook, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, `ODACHI="`) && strings.Contains(line, "ODACHI_BIN") {
			// The ODACHI_BIN override is empty by default; the static ODACHI
			// assignment below is the binary the hook was installed to run.
			continue
		}
		value := ""
		switch {
		case strings.HasPrefix(line, "ODACHI="):
			value = strings.TrimSpace(strings.TrimPrefix(line, "ODACHI="))
		case strings.Contains(line, " then ODACHI="):
			rest := line[strings.Index(line, "ODACHI="):]
			rest = strings.TrimPrefix(rest, "ODACHI=")
			if cut := strings.Index(rest, ";"); cut >= 0 {
				rest = rest[:cut]
			}
			value = strings.TrimSpace(rest)
		default:
			continue
		}
		value = strings.Trim(value, `'"`)
		if strings.Contains(value, "ODACHI_BIN") {
			continue
		}
		return strings.TrimSpace(value)
	}
	return ""
}

// HasBlock reports whether AGENTS.md carries the rules block, by the renderer's
// own rule: a marker that does not own its own line is not a block this tool
// wrote, and asking that question twice with two answers is how one check says
// yes and the next one says no about the same file.
func HasBlock(agents string) bool { return rules.HasBlock(agents) }

// PathFix is the exact line a human pastes to make `odachi` reachable from a
// shell. It names the folder of the binary they already have: "put it in the
// PATH" is the advice that leaves a beginner exactly where they were, and a real
// session spent seven shell calls looking for the binary instead of doing any
// work.
func PathFix(exe string) string {
	exe = strings.TrimSpace(exe)
	dir := strings.TrimSpace(filepath.Dir(exe))
	if exe == "" || dir == "." || dir == string(filepath.Separator) || dir == "" {
		return `add the folder where you installed odachi to the PATH (in sh: export PATH="<folder>:$PATH")`
	}
	return `add that folder to the PATH (in sh: export PATH="` + filepath.ToSlash(dir) + `:$PATH")`
}

// NextSession is check 14: does the file a session leaves name the feature the
// project is on, and does it quote the totals the tool counts? It asks two
// questions of one file. The first is a name: a note that names the newest
// feature is current, and a note that does not is stale. The second is a number:
// the note pastes the line `odachi summary` prints, so the count a handover
// claims comes from the tool or the file cannot claim it (0298).
//
// Reading the highest number a note mentions answers a different question -a bare
// year is four digits too- and a check that cannot tell 2026 from 0146 warns
// forever on a note that is right.
//
// A project that keeps no such file is ok, never a warning: the convention is
// the project's, and the check watches the file once it exists. So is a project
// with no task document yet - there is nothing a session could name.
func NextSession(feature int, content string, exists bool, totals string) Check {
	if feature == 0 {
		return OK(CheckNextSession, "there is no feature yet, so there is nothing docs/next-session.md has to name")
	}
	want := fmt.Sprintf("%04d", feature)
	if !exists {
		return OK(CheckNextSession, "there is no docs/next-session.md, and the newest feature is "+want+": a project keeps its session where it chooses")
	}

	if !NamesFeature(content, feature) {
		return Warning(CheckNextSession, "docs/next-session.md does not name "+want+", the newest feature")
	}
	claims := totalsClaims(content)
	for _, claim := range claims {
		if claim == strings.TrimSpace(totals) {
			return OK(CheckNextSession, "docs/next-session.md names "+want+" and quotes the totals the tool counts")
		}
	}
	if len(claims) > 0 {
		return Warning(CheckNextSession, "docs/next-session.md quotes \""+claims[0]+"\", and the tool counts \""+totals+"\"")
	}
	return Warning(CheckNextSession, "docs/next-session.md names "+want+" but quotes no totals line; paste the one odachi summary prints: "+totals)
}

// totalsPrefix is the one line a handover quotes: the totals line `odachi
// summary` prints. A claim is recognized by its own prefix and nothing else, so a
// number in a sentence stays a sentence (0298).
const totalsPrefix = "total: "

// totalsClaims returns every totals line the note carries, trimmed. A note that
// quotes its totals twice is a note with a history, and one of them being the
// counted line is enough: the question is whether the file can show the number
// the tool has, not whether it kept only that one.
func totalsClaims(content string) []string {
	var claims []string
	for _, line := range strings.Split(content, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, totalsPrefix) {
			claims = append(claims, trimmed)
		}
	}
	return claims
}

// Environment answers what this process hands to the commands it runs. A child
// inherits the parent's environment, and Windows cuts a variable longer than cmd
// can pass: the command then fails, or a binary disappears, for a reason nobody
// can see. It is a warning and not a problem: nothing is broken until the next
// command fails, and the PATH belongs to the human, not to odachi (0210).
//
// The length is counted in characters, not bytes: cmd's ceiling is a character
// count, and a PATH with an accented folder name is longer in bytes than the
// platform sees (0210's review).
func Environment(path, goos string) Check {
	length := utf8.RuneCountInString(path)
	if goos != "windows" {
		return OK(CheckEnvironment, fmt.Sprintf("the PATH a command inherits has %d characters; %s does not cut it", length, goos))
	}
	if length <= MaxChildPath {
		return OK(CheckEnvironment, fmt.Sprintf("the PATH a command inherits has %d characters, under the %d cmd can pass", length, MaxChildPath))
	}
	return Warning(CheckEnvironment, fmt.Sprintf("the PATH a command inherits has %d characters; cmd passes at most %d and a child sees it cut or empty: start the agent from a shell with a shorter PATH, and trim the rest", length, MaxChildPath))
}

// NamesFeature reports whether the text names one feature by its own number: a
// number that is part of a longer one is a different document, and a number
// glued to a hyphen or a dot is a date or a version, never a feature.
func NamesFeature(text string, number int) bool {
	for _, n := range featureNumbers(text) {
		if n == number {
			return true
		}
	}
	return false
}

// featureNumbers reads the four-digit features a text names. A feature is four
// digits bounded by anything that is not a digit; a run glued to a hyphen or a
// dot on either side is a date or a version -`2026-10-31`, `0.11.85`- and it is
// not a feature. Four digits is the shape the task documents use, and a project
// that reaches 10000 features is a project that changed the shape on purpose.
func featureNumbers(text string) []int {
	var numbers []int

	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			continue
		}
		j := i
		for j < len(text) && text[j] >= '0' && text[j] <= '9' {
			j++
		}

		if j-i == 4 && !gluedToADate(text, i, j) {
			value := 0
			for _, digit := range text[i:j] {
				value = value*10 + int(digit-'0')
			}
			numbers = append(numbers, value)
		}
		i = j - 1
	}

	return numbers
}

// gluedToADate asks whether the digits at text[i:j] belong to something else: a
// hyphen or a dot on either side, or the `v` a version carries.
func gluedToADate(text string, i, j int) bool {
	if i > 0 {
		switch text[i-1] {
		case '-', '.', '/', 'v', 'V':
			return true
		}
	}
	if j < len(text) {
		switch text[j] {
		case '-', '.', '/':
			return true
		}
	}
	return false
}

// plural is how an English sentence counts things.
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
