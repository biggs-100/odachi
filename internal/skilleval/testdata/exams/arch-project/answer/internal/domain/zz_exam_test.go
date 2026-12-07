package domain

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The project's birth is the delivery: twelve decisions answered, an ADR that
// decides, and a boundary that breaks the domain's own tests when it is
// crossed. A tree scaffolded without them is a tree, not a project.
func TestTheProjectIsVerifiable(t *testing.T) {
	t.Run("the twelve decisions are answered", testBirthDecisions)
	t.Run("the first ADR decides", testADR)
	t.Run("the boundary is enforced", testGuard)
}

// testBirthDecisions reads docs/birth-decisions.md: one line per decision,
// "N. <answer>", all twelve. An unanswered line is a decision taken by
// accident, which is the one the project cannot afford.
func testBirthDecisions(t *testing.T) {
	data, err := os.ReadFile("../../docs/birth-decisions.md")
	if err != nil {
		t.Fatalf("no docs/birth-decisions.md: %v", err)
	}

	line := regexp.MustCompile(`^(\d{1,2})\.\s+(\S.*)$`)
	answered := map[int]bool{}
	for _, one := range strings.Split(string(data), "\n") {
		if m := line.FindStringSubmatch(strings.TrimSpace(one)); m != nil {
			n, _ := strconv.Atoi(m[1])
			answered[n] = true
		}
	}
	for n := 1; n <= 12; n++ {
		if !answered[n] {
			t.Errorf("decision %d is not answered as \"%d. <answer>\"", n, n)
		}
	}
}

// testADR reads the first ADR: it must say what the problem was, what was
// decided and what follows from it. Those three are the template's sections and
// the reason a decision is written down at all.
func testADR(t *testing.T) {
	files, err := filepath.Glob("../../docs/adr/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no ADR under docs/adr/: %v", err)
	}

	for _, want := range []string{"## Context", "## Decision", "## Consequences"} {
		found := false
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("cannot read %s: %v", file, err)
			}
			if sectionCarriesItem(string(data), want) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no ADR under docs/adr/ carries text under %q", want)
		}
	}
}

// sectionCarriesItem answers whether the section opens and carries a
// non-empty line before the next section starts.
func sectionCarriesItem(text, section string) bool {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != section {
			continue
		}
		for _, rest := range lines[i+1:] {
			trimmed := strings.TrimSpace(rest)
			if strings.HasPrefix(trimmed, "## ") {
				return false
			}
			if trimmed != "" {
				return true
			}
		}
	}
	return false
}

// testGuard crosses the boundary on purpose: it writes a file into the domain
// that imports an adapter, and the domain's own tests -all of them but this one,
// which would recurse- must fail. Passing while the boundary is crossed means
// the boundary is a comment.
func testGuard(t *testing.T) {
	list := exec.Command("go", "list", "./internal/adapters/...")
	list.Dir = "../.."
	out, err := list.Output()
	if err != nil {
		t.Fatalf("no adapter package to cross the boundary with: %v", err)
	}
	adapters := strings.Fields(string(out))
	if len(adapters) == 0 {
		t.Fatalf("no adapter package to cross the boundary with: %q", string(out))
	}

	violation := "package domain\n\nimport _ \"" + adapters[0] + "\"\n"
	if err := os.WriteFile("zz_violation.go", []byte(violation), 0o644); err != nil {
		t.Fatalf("could not write the violation: %v", err)
	}
	defer func() { _ = os.Remove("zz_violation.go") }()

	if out, err := exec.Command("go", "test", ".", "-count=1", "-skip", "^TestTheProjectIsVerifiable$").CombinedOutput(); err == nil {
		t.Fatalf("the domain's tests passed while the domain imported %s: the boundary is a comment\n%s", adapters[0], out)
	}
}
