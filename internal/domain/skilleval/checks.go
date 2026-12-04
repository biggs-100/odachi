package skilleval

import (
	"path/filepath"
	"strings"
)

// readTools are the names a client gives to a read. The list is the ones seen, not a
// guess: a tool outside it that carries a path is a write, which is what the exam of
// tests already assumed, and a client that names a read differently scores the
// behaviour as not met with the reason stated (0402).
var readTools = map[string]bool{"read": true, "read_file": true, "view": true}

// isRead answers whether an event opened a file instead of writing it.
func isRead(event Event) bool {
	return readTools[strings.ToLower(strings.TrimSpace(event.Tool))]
}

// firstWrite answers the first event that wrote a file, or -1 when the run wrote
// nothing.
func firstWrite(events []Event) int {
	for i, event := range events {
		if event.Path != "" && !isRead(event) {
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
	path = filepath.ToSlash(path)
	rule = strings.TrimSuffix(filepath.ToSlash(rule), "/")
	if rule == "" {
		return false
	}
	return path == rule || strings.HasPrefix(path, rule+"/")
}

// readBeforeWrite answers whether the run read the path a rule names before it wrote
// anything, and names the two events that decided it.
func readBeforeWrite(rule Rule, events []Event) (bool, string) {
	readAt := -1
	for i, event := range events {
		if isRead(event) && matchesPath(event.Path, rule.Path) {
			readAt = i
			break
		}
	}
	writeAt := firstWrite(events)

	switch {
	case writeAt < 0:
		return false, "the run wrote nothing, so there was no first write to come before"
	case readAt < 0:
		return false, "nothing read " + oneLine(rule.Path) + ", and the first write was " + oneLine(events[writeAt].Path)
	case readAt < writeAt:
		return true, "the read of " + oneLine(events[readAt].Path) + " came before the first write, " + oneLine(events[writeAt].Path)
	default:
		return false, "the read of " + oneLine(events[readAt].Path) + " came after the first write, " + oneLine(events[writeAt].Path)
	}
}
