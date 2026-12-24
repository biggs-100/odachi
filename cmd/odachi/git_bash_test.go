package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func testLookPath(found ...string) func(string) (string, error) {
	set := map[string]bool{}
	for _, name := range found {
		set[name] = true
	}
	return func(name string) (string, error) {
		if set[name] {
			return name, nil
		}
		return "", exec.ErrNotFound
	}
}

func indexOfPath(candidates []string, want string) int {
	for i, candidate := range candidates {
		if strings.EqualFold(filepath.Clean(candidate), filepath.Clean(want)) {
			return i
		}
	}
	return -1
}

func TestGitBashCandidatesFollowsGitExecPath(t *testing.T) {
	gitRoot := filepath.Join(t.TempDir(), "Git")
	execPath := filepath.Join(gitRoot, "mingw64", "libexec", "git-core")
	candidates := gitBashCandidates([]string{execPath}, testLookPath(), func(string) string { return "" })

	bin := indexOfPath(candidates, filepath.Join(gitRoot, "bin", "bash.exe"))
	usr := indexOfPath(candidates, filepath.Join(gitRoot, "usr", "bin", "bash.exe"))
	if bin < 0 || usr < 0 {
		t.Fatalf("candidates = %v, want both Git bash paths", candidates)
	}
	if bin > usr {
		t.Fatalf("bin/bash.exe at %d, usr/bin/bash.exe at %d: want bin first", bin, usr)
	}
	for _, candidate := range candidates {
		if strings.ToLower(filepath.Base(candidate)) != "bash.exe" {
			t.Fatalf("candidate %q is not bash.exe", candidate)
		}
	}
}

func TestGitBashCandidatesFollowsTheGitFoundOnPath(t *testing.T) {
	gitRoot := filepath.Join(t.TempDir(), "Git")
	gitExe := filepath.Join(gitRoot, "cmd", "git.exe")
	lookPath := func(name string) (string, error) {
		if name == "git" {
			return gitExe, nil
		}
		return "", exec.ErrNotFound
	}

	candidates := gitBashCandidates(nil, lookPath, func(string) string { return "" })
	if indexOfPath(candidates, filepath.Join(gitRoot, "bin", "bash.exe")) < 0 {
		t.Fatalf("candidates = %v, want the Git root derived from %s", candidates, gitExe)
	}
}

func TestGitBashCandidatesFindsStandardGitFolders(t *testing.T) {
	root := t.TempDir()
	programFiles := filepath.Join(root, "Program Files")
	localAppData := filepath.Join(root, "Local")
	env := map[string]string{"ProgramFiles": programFiles, "LocalAppData": localAppData}
	candidates := gitBashCandidates(nil, testLookPath(), func(key string) string { return env[key] })

	for _, want := range []string{
		filepath.Join(programFiles, "Git", "bin", "bash.exe"),
		filepath.Join(programFiles, "Git", "usr", "bin", "bash.exe"),
		filepath.Join(localAppData, "Programs", "Git", "bin", "bash.exe"),
		filepath.Join(localAppData, "Programs", "Git", "usr", "bin", "bash.exe"),
	} {
		if indexOfPath(candidates, want) < 0 {
			t.Fatalf("candidates = %v, want %s", candidates, want)
		}
	}
}

func TestGitBashCandidatesDeduplicatesTheSameGitRoot(t *testing.T) {
	programFiles := t.TempDir()
	gitRoot := filepath.Join(programFiles, "Git")
	execPath := filepath.Join(gitRoot, "mingw64", "libexec", "git-core")
	env := map[string]string{"ProgramFiles": programFiles}
	candidates := gitBashCandidates([]string{execPath}, testLookPath(), func(key string) string { return env[key] })

	want := filepath.Join(gitRoot, "bin", "bash.exe")
	count := 0
	for _, candidate := range candidates {
		if strings.EqualFold(filepath.Clean(candidate), filepath.Clean(want)) {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("%s appears %d times in %v, want once", want, count, candidates)
	}
}

func TestClassifyBashOutputDistinguishesWSLUsableAndUnusable(t *testing.T) {
	cases := []struct {
		name string
		out  string
		err  error
		want bashKind
	}{
		{"git bash", "MINGW64_NT-10.0-22631\n", nil, bashUsable},
		{"wsl bash", "Linux\n", nil, bashWSL},
		{"cannot run", "", exec.ErrNotFound, bashUnusable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := classifyBashOutput(tc.out, tc.err); got != tc.want {
				t.Fatalf("classifyBashOutput(%q, %v) = %v, want %v", tc.out, tc.err, got, tc.want)
			}
		})
	}
}

func TestChooseGitBashSkipsWSLAndUnusableCandidates(t *testing.T) {
	root := t.TempDir()
	wsl := filepath.Join(root, "System32", "bash.exe")
	broken := filepath.Join(root, "broken", "bash.exe")
	git := filepath.Join(root, "Git", "bin", "bash.exe")
	kinds := map[string]bashKind{wsl: bashWSL, broken: bashUnusable, git: bashUsable}

	chosen, tried := chooseGitBash(
		[]string{wsl, broken, git},
		func(string) bool { return true },
		func(path string) bashKind { return kinds[path] },
	)
	if chosen != git {
		t.Fatalf("chooseGitBash = %q, want %q", chosen, git)
	}
	if !slices.Equal(tried, []string{wsl, broken, git}) {
		t.Fatalf("tried = %v, want every candidate in order", tried)
	}
}

func TestChooseGitBashSkipsAMissingCandidate(t *testing.T) {
	first := filepath.Join(t.TempDir(), "missing", "bash.exe")
	second := filepath.Join(t.TempDir(), "Git", "bin", "bash.exe")

	chosen, tried := chooseGitBash(
		[]string{first, second},
		func(path string) bool { return path == second },
		func(string) bashKind { return bashUsable },
	)
	if chosen != second {
		t.Fatalf("chooseGitBash = %q, want %q", chosen, second)
	}
	if !slices.Equal(tried, []string{first, second}) {
		t.Fatalf("tried = %v, want both candidates", tried)
	}
}

func TestFindGitBashOnWindowsFindsAGitBash(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Git Bash resolution is Windows-only; the candidate order runs everywhere")
	}
	path, tried := findGitBash()
	if path == "" {
		t.Skipf("no Git Bash installed on this Windows machine (tried %s)", strings.Join(tried, ", "))
	}
	if classifyBash(path) != bashUsable {
		t.Fatalf("findGitBash returned %s, which is not a usable Git Bash", path)
	}
	if strings.ToLower(filepath.Base(path)) != "bash.exe" {
		t.Fatalf("findGitBash = %q, want a bash.exe", path)
	}
}
