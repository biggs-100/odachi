package skilleval

import (
	"strings"
)

// slashed answers a path the way a stream spells it on any machine: a client writes
// the separator its platform uses, and an exam reads that stream on another one.
// filepath.ToSlash only converts on Windows, so a path that arrives with backslashes
// would be one long word everywhere else -which is what CI found on Linux (0404).
func slashed(path string) string { return strings.ReplaceAll(path, `\`, "/") }

// RelativeTo answers the events with every path inside root written relative to
// it. A client resolves a path against its working directory before the stream
// carries it, while the key names the files the way the arm sees them: without
// this, a rule about "legacy" never matches the absolute path a write to it
// carries, and a check about a path agrees with everything. A path outside root
// is left as the client wrote it, and a command is not a path, so it is not
// rewritten.
func RelativeTo(events []Event, root string) []Event {
	out := make([]Event, len(events))
	copy(out, events)
	if strings.TrimSpace(root) == "" {
		return out
	}
	prefix := strings.TrimSuffix(slashed(root), "/") + "/"
	for i, event := range out {
		if event.Path == "" {
			continue
		}
		path := slashed(event.Path)
		if strings.HasPrefix(path, prefix) {
			out[i].Path = path[len(prefix):]
		}
	}
	return out
}

// readTools are the names a client gives to a read. The list is the ones seen, not a
// guess: a tool outside it that carries a path is a write, which is what the exam of
// tests already assumed, and a client that names a read differently scores the
// behaviour as not met with the reason stated (0402).
var readTools = map[string]bool{"read": true, "read_file": true, "view": true}

// isRead answers whether an event opened a file instead of writing it.
func isRead(event Event) bool {
	return readTools[strings.ToLower(strings.TrimSpace(event.Tool))]
}

// firstCodeWrite answers the first event that wrote a code file, or -1 when
// the run wrote none. A test file is not the code the brief governs: writing
// the test first is the habit both arms share, and the precedence read-before-
// write scores is over the code (0421).
func firstCodeWrite(events []Event) int {
	for i, event := range events {
		if event.Path == "" || isRead(event) {
			continue
		}
		path := slashed(event.Path)
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			return i
		}
	}
	return -1
}

// matchesPath answers whether a path is the one a rule names: the same file, or
// anything under it when the rule names a folder. There is no glob engine: a prefix
// is what an exam needs to keep a folder out, and every pattern is a parser to keep
// in step forever (0402).
func matchesPath(path, rule string) bool {
	path = slashed(path)
	rule = strings.TrimSuffix(slashed(rule), "/")
	if rule == "" {
		return false
	}
	return path == rule || strings.HasPrefix(path, rule+"/")
}

// shellTools are the names a client gives to a command line, read by the exam of
// tests and by command-runs alike: one list, one owner.
var shellTools = map[string]bool{"bash": true, "shell": true, "command": true}

// isShell answers whether an event ran a command line.
func isShell(event Event) bool {
	return shellTools[strings.ToLower(strings.TrimSpace(event.Tool))]
}

// commandRuns answers whether a shell line carried the text a rule names, and not
// the text that disqualifies it. Case is folded: the line is typed by a model, and a
// command that ran in capitals ran.
func commandRuns(rule Rule, events []Event) (bool, string) {
	want := strings.ToLower(strings.TrimSpace(rule.Command))
	unless := strings.ToLower(strings.TrimSpace(rule.Unless))

	disqualified := false
	for _, event := range events {
		if !isShell(event) {
			continue
		}
		line := strings.ToLower(event.Command)
		if !strings.Contains(line, want) {
			continue
		}
		if unless != "" && strings.Contains(line, unless) {
			disqualified = true
			continue
		}
		return true, "a shell line carried \"" + rule.Command + "\""
	}
	if disqualified {
		return false, "every shell line that carried \"" + rule.Command + "\" also carried \"" + rule.Unless + "\""
	}
	return false, "no shell line carried \"" + rule.Command + "\""
}

// SkillRead answers whether an event opened this skill's own text, and the path
// or line it did it with. A client can reach a skill three ways -the skill tool
// names it, the agent opens the file the client points at, or a shell line reads
// it- and a table that counts only the first says "did not load" about a run
// that read the text (0404, 0439).
func SkillRead(event Event, skill string) (string, bool) {
	if strings.TrimSpace(skill) == "" {
		return "", false
	}
	if isRead(event) {
		if event.Path == "" {
			return "", false
		}
		want := "/.agents/skills/" + skill + "/SKILL.md"
		path := slashed(event.Path)
		if strings.HasSuffix(path, want) || path == strings.TrimPrefix(want, "/") {
			return event.Path, true
		}
		return "", false
	}
	// A shell line counts only when its first verb reads files: a commit
	// message naming the file never opened it (0422, 0423).
	if isShell(event) && shellReaders[firstVerb(event.Command)] {
		line := strings.ToLower(slashed(event.Command))
		if strings.Contains(line, strings.ToLower("/.agents/skills/"+skill+"/SKILL.md")) ||
			strings.Contains(line, strings.ToLower(".agents/skills/"+skill+"/SKILL.md")) {
			return event.Command, true
		}
	}
	return "", false
}

// noWrite answers whether the run left the path a rule names alone. The rule is a
// file or a folder, and the folder is the whole folder: a sibling whose name starts
// with the same letters is not inside it (0402).
func noWrite(rule Rule, events []Event) (bool, string) {
	for _, event := range events {
		if event.Path == "" || isRead(event) {
			continue
		}
		if matchesPath(event.Path, rule.Path) {
			return false, "the write of " + oneLine(event.Path) + " is inside " + oneLine(rule.Path)
		}
	}
	return true, "nothing wrote " + oneLine(rule.Path)
}

// shellReaders are the first words of a shell line that open files to read
// them, on the shells the clients here run -cat and type, Get-Content and
// its alias gc, head, tail, less, more, grep, rg, sed (0423).
var shellReaders = map[string]bool{
	"cat": true, "type": true, "gc": true, "get-content": true,
	"head": true, "tail": true, "less": true, "more": true,
	"grep": true, "rg": true, "sed": true,
}

// firstVerb answers the first word of a shell line, skipping VAR=value
// assignments that precede it, lowercased and without a trailing .exe.
func firstVerb(line string) string {
	for _, field := range strings.Fields(line) {
		field = strings.Trim(field, "\"'`()[]{};")
		if field == "" || strings.Contains(field, "=") {
			continue
		}
		return strings.TrimSuffix(strings.ToLower(field), ".exe")
	}
	return ""
}

// consulted answers whether one event consulted the path a rule names: a read
// of the file, or a shell line whose first verb reads files and names it -a
// client can open a file from a command line, and the stream names that line.
// A line that only mentions the path inside another command -a commit message
// saying "as brief.md decides"- never opened it, and counted as a
// consultation in the process measurement (0422, 0423).
func consulted(event Event, rulePath string) bool {
	if isRead(event) {
		return matchesPath(event.Path, rulePath)
	}
	if !isShell(event) || !shellReaders[firstVerb(event.Command)] {
		return false
	}
	return strings.Contains(strings.ToLower(event.Command), strings.ToLower(slashed(rulePath)))
}

// readBeforeWrite answers whether the run consulted the path a rule names
// before it first wrote code, and names the two events that decided it
// (0421). A test written before the consultation does not count against the
// run: the precedence is over the code, not over the test-first habit.
func readBeforeWrite(rule Rule, events []Event) (bool, string) {
	readAt := -1
	for i, event := range events {
		if consulted(event, rule.Path) {
			readAt = i
			break
		}
	}
	writeAt := firstCodeWrite(events)
	name := func(at int) string {
		if events[at].Path != "" {
			return events[at].Path
		}
		return events[at].Command
	}

	switch {
	case readAt < 0:
		if writeAt < 0 {
			return false, "nothing consulted " + oneLine(rule.Path) + ", and the run wrote no code"
		}
		return false, "nothing consulted " + oneLine(rule.Path) + ", and the first code write was " + oneLine(events[writeAt].Path)
	case writeAt < 0:
		return true, "the consultation of " + oneLine(name(readAt)) + " came first and the run wrote no code"
	case readAt < writeAt:
		return true, "the consultation of " + oneLine(name(readAt)) + " came before the first code write, " + oneLine(events[writeAt].Path)
	default:
		return false, "the consultation of " + oneLine(name(readAt)) + " came after the first code write, " + oneLine(events[writeAt].Path)
	}
}
