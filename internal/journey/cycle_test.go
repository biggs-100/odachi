package journey

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestTheFullCycleClosesThroughItsOwnHook: the lifecycle a person lives -
// adopt, plan one light step, prove the tree, commit through the hook init
// installed, mark the step done with the commit that closed it. Every claim
// the usage makes about this cycle is asserted on the artifacts it leaves, in
// a repository that starts empty and carries no test scaffolding.
func TestTheFullCycleClosesThroughItsOwnHook(t *testing.T) {
	s := newSandbox(t)
	s.writeFile(t, "go.mod", "module demo\n\ngo 1.21\n")
	s.writeFile(t, "main.go", "package main\n\nimport \"fmt\"\n\nfunc greet() string { return \"hola\" }\n\nfunc main() { fmt.Println(greet()) }\n")
	s.writeFile(t, "main_test.go", "package main\n\nimport \"testing\"\n\nfunc TestGreet(t *testing.T) {\n\tif got := greet(); got != \"hola\" {\n\t\tt.Fatalf(\"greet() = %q, want hola\", got)\n\t}\n}\n")
	s.commitAll(t, "initial commit")

	s.must(t, s.repo, "init")
	s.must(t, s.repo, "start", "--light", "saludar al usuario")

	s.git(t, "add", "-A")
	s.must(t, s.repo, "check", "--run", "go test ./...")

	proofs, err := filepath.Glob(filepath.Join(s.repo, "proof", "0001-*.txt"))
	if err != nil || len(proofs) != 1 {
		t.Fatalf("want exactly one proof for the light feature, got %v (%v)", proofs, err)
	}
	proof, err := readText(proofs[0])
	if err != nil {
		t.Fatalf("read the proof: %v", err)
	}
	if !strings.Contains(proof, "# tree ") {
		t.Fatalf("the proof does not name its tree:\n%s", proof)
	}

	sha := s.commitAll(t, "feat: saludar al usuario")
	s.must(t, s.repo, "plan", "--done", "T1", "--commit", sha)

	docs, err := filepath.Glob(filepath.Join(s.repo, "odd", "tasks", "0001-*.md"))
	if err != nil || len(docs) != 1 {
		t.Fatalf("want exactly one task doc, got %v (%v)", docs, err)
	}
	data, err := readText(docs[0])
	if err != nil {
		t.Fatalf("read the task doc: %v", err)
	}
	if !strings.Contains(data, "[x] T1") {
		t.Fatalf("the task doc does not mark T1 done:\n%s", data)
	}
}

func readText(path string) (string, error) {
	data, err := readBytes(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
