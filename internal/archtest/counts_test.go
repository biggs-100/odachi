package archtest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/doctor"
)

// TestProseDoesNotCountWhatTheTreeAnswers: a number in prose is a claim nobody
// repeats (0273), and the tree kept answering different ones than the prose
// said - nineteen skills over a payload of 27, fourteen and eleven checks over
// a doctor that runs CheckCount. The counts are measured where they live
// (SKILL.md files on disk, the doctor domain's own constant); the surfaces a
// person reads - the README, the usage lines and the doctor packages' doc
// comments - may not state a number the tree would have to keep true.
//
// What this does not prove: that the surviving words are accurate. Removing the
// number leaves the sentence to be read, and a wrong sentence without a number
// is still wrong - it is just no longer a claim with a value to check.
func TestProseDoesNotCountWhatTheTreeAnswers(t *testing.T) {
	root := filepath.Join("..", "..")

	skills, err := bundledSkills(root)
	if err != nil {
		t.Fatalf("counting the bundled skills: %v", err)
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("reading the README: %v", err)
	}
	for _, issue := range skillClaims(string(readme), skills) {
		t.Error(issue)
	}
	for _, issue := range skillTable(string(readme), skills) {
		t.Error(issue)
	}

	usage, err := os.ReadFile(filepath.Join(root, "internal", "cli", "usage.go"))
	if err != nil {
		t.Fatalf("reading usage.go: %v", err)
	}
	for _, issue := range checkClaims("internal/cli/usage.go", string(usage), doctor.CheckCount, false) {
		t.Error(issue)
	}
	for _, dir := range []string{
		filepath.Join(root, "internal", "domain", "doctor"),
		filepath.Join(root, "internal", "app", "doctor"),
	} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("reading %s: %v", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
			if err != nil {
				t.Fatalf("reading %s: %v", entry.Name(), err)
			}
			relDir := strings.TrimPrefix(dir, root+string(filepath.Separator))
			rel := filepath.ToSlash(filepath.Join(relDir, entry.Name()))
			for _, issue := range checkClaims(rel, string(data), doctor.CheckCount, true) {
				t.Error(issue)
			}
		}
	}
}

// numberWords spells the small counts prose reaches for. A claim in digits is
// caught by the same patterns through the \d alternative.
const numberWords = `one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty|\d+`

var (
	// skillsNear is a number stated next to the word skills, in either order
	// and with up to two words between: "nineteen skills", "skills: 27".
	skillsNear = regexp.MustCompile(`(?i)\b(` + numberWords + `)(?:\s+[\w-]+){0,2}\s+skills?\b|\bskills?\b\s*[:]\s*(` + numberWords + `)\b`)
	// distribution is a share of the payload stated as a count: "leaves
	// eighteen in the project and one in your home", "the other eighteen".
	distribution = regexp.MustCompile(`(?i)\b(?:the other\s+(` + numberWords + `)|(` + numberWords + `)\s+in the project\b|(` + numberWords + `)\s+in your home\b)`)
	// checksNear is a number stated next to the word checks, in either order.
	checksNear = regexp.MustCompile(`(?i)\b(` + numberWords + `)(?:\s+[\w-]+){0,2}\s+(?:health\s+)?checks?\b|\bchecks?\b\s*[:]\s*(` + numberWords + `)\b`)
)

// skillClaims refuses every sentence in the README that states how many skills
// there are or how they split, naming the measured payload beside the claim.
func skillClaims(readme string, measured map[string]bool) []string {
	var issues []string
	for number, line := range strings.Split(readme, "\n") {
		for _, match := range skillsNear.FindAllStringSubmatch(line, -1) {
			issues = append(issues, fmt.Sprintf("README.md:%d claims %s skills but skills/ holds %d SKILL.md files: drop the number or update it in the same commit - %s", number+1, claimText(firstGroup(match)), len(measured), strings.TrimSpace(line)))
		}
		for _, match := range distribution.FindAllStringSubmatch(line, -1) {
			issues = append(issues, fmt.Sprintf("README.md:%d states a split of %s across project and home but skills/ holds %d SKILL.md files: drop the numbers - %s", number+1, claimText(firstGroup(match)), len(measured), strings.TrimSpace(line)))
		}
	}
	return issues
}

var skillRow = regexp.MustCompile("(?m)^\\|\\s*`([a-z0-9-]+)`\\s*\\|")

// skillTable compares the README's skill table with the payload on disk: a
// table that enumerates the skills is a count by rows, and 19 rows over 27
// files is the same drift with better formatting.
func skillTable(readme string, measured map[string]bool) []string {
	listed := map[string]bool{}
	for _, match := range skillRow.FindAllStringSubmatch(readme, -1) {
		listed[match[1]] = true
	}
	var issues []string
	for name := range measured {
		if !listed[name] {
			issues = append(issues, fmt.Sprintf("README.md's skill table does not list %s, which skills/ holds: complete the table or stop enumerating", name))
		}
	}
	for name := range listed {
		if !measured[name] {
			issues = append(issues, fmt.Sprintf("README.md's skill table lists %s, which skills/ no longer holds: remove the row", name))
		}
	}
	sort.Strings(issues)
	return issues
}

// checkClaims refuses a stated check count in one surface. commentsOnly
// restricts the scan to comment lines, which is where a package states its
// contract; the usage text is a string a person reads, so it is scanned whole.
func checkClaims(where, text string, measured int, commentsOnly bool) []string {
	var issues []string
	for number, line := range strings.Split(text, "\n") {
		if commentsOnly && !strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		for _, match := range checksNear.FindAllStringSubmatch(line, -1) {
			claimed := firstGroup(match)
			// "one check found..." is how a comment talks about any check; a
			// claim about the total is plural or numeric, never the word one.
			if strings.EqualFold(claimed, "one") {
				continue
			}
			issues = append(issues, fmt.Sprintf("%s:%d claims %s checks but doctor runs %d: drop the number or update it in the same commit - %s", where, number+1, claimText(claimed), measured, strings.TrimSpace(line)))
		}
	}
	return issues
}

func firstGroup(match []string) string {
	for _, group := range match[1:] {
		if group != "" {
			return group
		}
	}
	return ""
}

// bundledSkills measures the payload the way the embed sees it: one entry per
// directory under skills/ that holds a SKILL.md.
func bundledSkills(root string) (map[string]bool, error) {
	entries, err := os.ReadDir(filepath.Join(root, "skills"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "skills", entry.Name(), "SKILL.md")); err == nil {
			out[entry.Name()] = true
		}
	}
	return out, nil
}

// claimText renders a claimed count as digits when it parses, so the message
// compares like with like: "claims 19 checks but doctor runs 19" reads at once.
func claimText(token string) string {
	if value, ok := claimedValue(token); ok {
		return strconv.Itoa(value)
	}
	return token
}

// claimedValue reads a number a claim stated, in digits or in words. It only
// serves the failure message; the refusal itself needs no value.
func claimedValue(token string) (int, bool) {
	if value, err := strconv.Atoi(token); err == nil {
		return value, true
	}
	words := map[string]int{
		"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6,
		"seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11,
		"twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
		"sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19,
		"twenty": 20, "thirty": 30,
	}
	value, ok := words[strings.ToLower(token)]
	return value, ok
}
