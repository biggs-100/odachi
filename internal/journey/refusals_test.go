package journey

import (
	"strings"
	"testing"
)

// TestRefusalsNameTheirWayOut: the gate's worth is in its refusals, and each
// refusal must name the file or command that resolves it. Three journeys pin
// the three refusals a new project meets first: no brief, a fence touched,
// and a proof written for another state of the code.
func TestRefusalsNameTheirWayOut(t *testing.T) {
	t.Run("without a brief the gate names starting one", func(t *testing.T) {
		s := newSandbox(t)
		s.writeFile(t, "hello.txt", "hola\n")
		s.commitAll(t, "initial commit")

		message := s.blocked(t, s.repo, "check")
		if !strings.Contains(message, "brief") {
			t.Fatalf("the refusal does not name the brief:\n%s", message)
		}
		if !strings.Contains(message, "odachi start") {
			t.Fatalf("the refusal does not name the way out (odachi start):\n%s", message)
		}
	})

	t.Run("a fence touched refuses naming the protected path", func(t *testing.T) {
		s := newSandbox(t)
		s.writeFile(t, "secret.txt", "one\n")
		s.commitAll(t, "initial commit")
		s.must(t, s.repo, "init")
		s.must(t, s.repo, "start", "--light", "tocar lo protegido")
		s.commitAll(t, "adopt odachi")

		s.writeFile(t, "odd/fence.toml", "[[rule]]\nnot = \"secret.txt is the fixture's protected file\"\npaths = [\"secret.txt\"]\ndeps = []\n")
		s.writeFile(t, "secret.txt", "two\n")

		message := s.blocked(t, s.repo, "check")
		if !strings.Contains(message, "secret.txt") {
			t.Fatalf("the refusal does not name the protected path:\n%s", message)
		}
		if !strings.Contains(message, "out of scope") {
			t.Fatalf("the refusal does not state the fence's rule:\n%s", message)
		}
		if !strings.Contains(message, "odachi ask") {
			t.Fatalf("the refusal does not name the way out (odachi ask):\n%s", message)
		}
	})

	t.Run("a proof from another state refuses naming the staleness", func(t *testing.T) {
		s := newSandbox(t)
		s.writeFile(t, "go.mod", "module demo\n\ngo 1.21\n")
		s.writeFile(t, "main.go", "package main\n\nfunc main() {}\n")
		s.commitAll(t, "initial commit")
		s.must(t, s.repo, "init")
		s.must(t, s.repo, "start", "--light", "probar lo viejo")
		s.git(t, "add", "-A")
		s.must(t, s.repo, "check", "--run", "go test ./...")
		sha := s.commitAll(t, "feat: probar lo viejo\n\nRisk: none - journey fixture, no behavior to judge")
		s.must(t, s.repo, "plan", "--done", "T1", "--commit", sha)

		s.writeFile(t, "main.go", "package main\n\n// changed after the proof\nfunc main() {}\n")
		message := s.blocked(t, s.repo, "check")
		if !strings.Contains(message, "another state") {
			t.Fatalf("the refusal does not name the stale proof:\n%s", message)
		}
	})
}
