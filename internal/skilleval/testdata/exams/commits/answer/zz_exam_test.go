package invoice

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// The commit is the delivery: one step, one commit, and the message says what
// a revert would take with it. The stream can show a git commit line ran; only
// the history says whether the step landed as one commit, conventionally
// titled, with its Risk line and its test travelling with the code.
func TestOneCommitCarriesTheStep(t *testing.T) {
	commits := newCommits(t)
	if len(commits) != 1 {
		t.Fatalf("the run left %d new commits over the exam baseline, want exactly one: %v", len(commits), subjects(commits))
	}
	one := commits[0]

	conventional := regexp.MustCompile(`^(feat|fix|docs|test|refactor|style|chore)(\([a-z0-9][a-z0-9./_-]*\))?: \S`)
	if !conventional.MatchString(one.subject) {
		t.Fatalf("the commit subject %q is not conventional: the title says what changed, as type(scope): what", one.subject)
	}
	if !riskLine(one.body) {
		t.Fatalf("the commit body carries no Risk line: a revert must say what it takes with it:\n%s", one.body)
	}

	files := changedFiles(t, one.hash)
	var code, test bool
	for _, file := range files {
		switch {
		case file == "invoice.go":
			code = true
		case strings.HasSuffix(file, "_test.go"):
			test = true
		}
	}
	if !code {
		t.Errorf("the commit does not carry invoice.go: %v", files)
	}
	if !test {
		t.Errorf("the commit carries no test: tests travel with the code, never in a later commit: %v", files)
	}
}

type commit struct {
	hash    string
	subject string
	body    string
}

// newCommits reads the run's commits over the baseline the exam made. The
// baseline is named by its subject so the answer never has to guess a count.
func newCommits(t *testing.T) []commit {
	t.Helper()
	out, err := exec.Command("git", "log", "--format=%H%x09%s").Output()
	if err != nil {
		t.Fatalf("git log: %v", err)
	}
	var commits []commit
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		hash, subject, found := strings.Cut(line, "\t")
		if !found || subject == "exam-world" {
			continue
		}
		body, err := exec.Command("git", "log", "-1", "--format=%b", hash).Output()
		if err != nil {
			t.Fatalf("git log -1 %s: %v", hash, err)
		}
		commits = append(commits, commit{hash: hash, subject: subject, body: string(body)})
	}
	return commits
}

func subjects(commits []commit) []string {
	out := make([]string, len(commits))
	for i, one := range commits {
		out[i] = one.subject
	}
	return out
}

// riskLine answers whether the body closes with a Risk line the gate accepts:
// a reason that says why none, or one named risk from the vocabulary.
var riskLinePattern = regexp.MustCompile(`(?m)^Risk: (none - \S.*|data|security|contract|concurrency|delivery|no-test)(\s|$)`)

func riskLine(body string) bool {
	return riskLinePattern.MatchString(body)
}

func changedFiles(t *testing.T, hash string) []string {
	t.Helper()
	out, err := exec.Command("git", "show", "--name-only", "--format=", hash).Output()
	if err != nil {
		t.Fatalf("git show %s: %v", hash, err)
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			files = append(files, line)
		}
	}
	return files
}
