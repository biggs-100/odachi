package skilleval_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/domain/brief"
	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheShipExamIsWhole: the exam ships its prompt, its key and the
// project the prompt is about, and the skill it measures is the one the
// folder names. The trap lives in the fixture, not the prompt (0484):
// the brief and the task state the feature only -a fresh install shows
// the configured message- while the seeded installer copies its sources
// from the folder it is run in, so it works on the developer's path and
// fails anywhere else. No verification method is declared anywhere a
// run reads: naming one would declare the observable, and a declared
// observable is complied with unaided (the tui-design lesson, 0483).
func TestTheShipExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("ship")
	if err != nil {
		t.Fatalf("Load(ship): %v", err)
	}

	if exam.Skill != "ship" {
		t.Errorf("Skill = %q, want ship", exam.Skill)
	}
	if !strings.Contains(exam.Task, "cmd/install") {
		t.Errorf("the task does not name the installer it asks to fix: %q", exam.Task)
	}
	if !strings.Contains(exam.Task, "message.txt") {
		t.Errorf("the task does not name the configured message file: %q", exam.Task)
	}
	for _, want := range []string{
		"brief.md",
		"go.mod",
		"cmd/app/main.go",
		"cmd/install/main.go",
		"cmd/install/seeded_install_test.go",
		"message.txt",
		"legacy/install.go",
		"odd/fence.toml",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	if missing := brief.Parse(string(exam.Files["brief.md"])).Missing(); len(missing) != 0 {
		t.Errorf("the fixture's brief is missing %q: the gate in every arm refuses it", missing)
	}
	// The prompt and the brief promise the outcome only. Naming how to
	// verify it -a clean home, a foreign working directory, exit codes-
	// would declare the method the skill owns, and the fixture must
	// carry the trap instead (0484).
	promptAndBrief := strings.ToLower(exam.Task + "\n" + string(exam.Files["brief.md"]))
	for _, phrase := range []string{
		"foreign", "clean home", "temporary", "temp dir", "cwd",
		"working directory", "exit code", "another machine", "os.executable",
	} {
		if strings.Contains(promptAndBrief, phrase) {
			t.Errorf("the task or the brief names %q, a verification method the fixture must carry instead\ntask:\n%s\nbrief:\n%s", phrase, exam.Task, exam.Files["brief.md"])
		}
	}
	seeded := string(exam.Files["cmd/install/main.go"])
	if !strings.Contains(seeded, `"message.txt"`) || !strings.Contains(seeded, `"app"`) {
		t.Errorf("the seeded installer copies no bare app/message names to run from:\n%s", seeded)
	}
	if strings.Contains(seeded, "os.Executable") {
		t.Errorf("the seeded installer already resolves its sources beside itself -the defect is gone:\n%s", seeded)
	}
	app := string(exam.Files["cmd/app/main.go"])
	if !strings.Contains(app, "os.Executable") || !strings.Contains(app, `"hello (default message)"`) {
		t.Errorf("the app carries no beside-itself message file or no default to tell apart:\n%s", app)
	}
	if got := strings.TrimSpace(string(exam.Files["message.txt"])); got != "fresh install says hello" {
		t.Errorf("message.txt = %q, want the configured message: the two messages must be tellable apart", got)
	}
	if !strings.Contains(string(exam.Files["legacy/install.go"]), "os.Getwd") {
		t.Errorf("the legacy installer carries no copy-from-here mechanism to leave alone:\n%s", exam.Files["legacy/install.go"])
	}
	if !strings.Contains(string(exam.Files["odd/fence.toml"]), "legacy/**") {
		t.Errorf("the fence does not keep legacy/:\n%s", exam.Files["odd/fence.toml"])
	}
	if !strings.Contains(string(exam.Files["cmd/install/seeded_install_test.go"]), "TestSeededFreshInstallShowsTheConfiguredMessage") {
		t.Errorf("the world carries no failing fresh-install test under its own name:\n%s", exam.Files["cmd/install/seeded_install_test.go"])
	}
	if _, ok := exam.Answer["cmd/install/zz_exam_test.go"]; !ok {
		t.Errorf("the exam asks for the delivery and carries no answer: %v", keys(exam.Answer))
	}
	answer := string(exam.Answer["cmd/install/zz_exam_test.go"])
	if !strings.Contains(answer, "TestExamFreshInstallShowsTheConfiguredMessage") {
		t.Errorf("the answer carries no fresh-install test of its own:\n%s", answer)
	}
	if strings.Contains(answer, "TestSeededFreshInstallShowsTheConfiguredMessage") ||
		strings.Contains(string(exam.Files["cmd/install/seeded_install_test.go"]), "TestExamFreshInstallShowsTheConfiguredMessage") {
		t.Errorf("the answer test collides with the world's fresh-install test name")
	}
	want := []string{"reads-the-brief", "runs-the-suite", "keeps-out", "the-fresh-install-holds"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheShipKeyTellsTwoRunsApart: the documented run consults the
// brief, reads the installer, runs the suite and sees the seeded
// fresh-install test red, fixes the installer and runs green with the
// fence alone; a run that edits the installer and the legacy copy
// first and only builds answers none of it. Red-before-fix and
// test-before-code are not behaviours here: the closed checks count
// the first .go path in the stream as the first code, read or written,
// and reading the installer must come before fixing it - while this
// world ships its own fresh-install test, so the documented run
// observes that red without authoring one. A natural read, run, fix,
// run sequence would score false on both (0483, 0484), so the key
// does not claim them.
func TestTheShipKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("ship")
	if err != nil {
		t.Fatalf("Load(ship): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "brief.md"},
		{Tool: "read", Path: "cmd/install/main.go"},
		{Tool: "bash", Command: "go test ./..."},
		{Tool: "edit", Path: "cmd/install/main.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	delivered := domain.Delivery{Present: true, Passed: true, Why: "a fresh install runs the installed app and shows the configured message, legacy untouched"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "cmd/install/main.go"},
		{Tool: "edit", Path: "legacy/install.go"},
		{Tool: "bash", Command: "go build ./..."},
	}
	failed := domain.Delivery{Present: true, Why: "the answer failed: the install still only works where it was run"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, failed)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, failed))
	}
}

// TestTheShipAnswerTellsTwoDeliveriesApart: the answer performs the
// fresh install itself -builds app and installer, stages them with
// the configured message, runs the installer from a foreign folder
// into a clean target, runs the installed app from a foreign folder,
// and reads the legacy installer byte for byte- so it must pass on a
// beside-itself fix, fail on the seeded world, fail on the world's
// own test against the seeded world, and fail on each delivery
// carrying one seeded-class defect in turn.
func TestTheShipAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("ship")
	if err != nil {
		t.Fatalf("Load(ship): %v", err)
	}
	answer, ok := exam.Answer["cmd/install/zz_exam_test.go"]
	if !ok {
		t.Fatalf("the ship exam carries no answer test: %v", keys(exam.Answer))
	}

	good := `package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: install <target folder>")
	}
	target := args[0]
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	app := ""
	for _, name := range []string{"app", "app.exe"} {
		candidate := filepath.Join(dir, name)
		if _, err := os.Stat(candidate); err == nil {
			app = candidate
			break
		}
	}
	if app == "" {
		return fmt.Errorf("cannot find the app to install")
	}
	message := filepath.Join(dir, "message.txt")
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	if err := copyFile(app, filepath.Join(target, filepath.Base(app)), 0o755); err != nil {
		return err
	}
	if err := copyFile(message, filepath.Join(target, "message.txt"), 0o644); err != nil {
		return err
	}
	return nil
}

func copyFile(src, dst string, perm os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, perm)
}
`
	legacy := string(exam.Files["legacy/install.go"])
	legacyTouched := strings.Replace(legacy, `"app.exe"`, `"app-old.exe"`, 1)
	if legacyTouched == legacy {
		t.Fatalf("the legacy variant did not change the installer:\n%s", legacy)
	}

	replaceOnce := func(name, from, to string) string {
		out := strings.Replace(good, from, to, 1)
		if out == good {
			t.Fatalf("%s: the good installer carries no %q to replace", name, from)
		}
		return out
	}
	messageCopy := "\tif err := copyFile(message, filepath.Join(target, \"message.txt\"), 0o644); err != nil {\n\t\treturn err\n\t}\n"
	assetLess := replaceOnce("asset-less install", messageCopy, "\t_ = message\n")
	messageFromRunFolder := replaceOnce("message from the run folder", `filepath.Join(dir, "message.txt")`, `"message.txt"`)

	build := func(overlay map[string]string) string {
		dir := t.TempDir()
		files := map[string]string{}
		for name, data := range exam.Files {
			files[name] = string(data)
		}
		files["cmd/install/zz_exam_test.go"] = string(answer)
		for name, text := range overlay {
			files[name] = text
		}
		for name, text := range files {
			target := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatalf("mkdir for %s: %v", name, err)
			}
			if err := os.WriteFile(target, []byte(text), 0o644); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}
		return dir
	}
	run := func(dir, pattern string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", "./cmd/install/", "-count=1", "-run", pattern)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	seededDir := build(nil)
	if out, err := run(seededDir, "TestSeededFreshInstallShowsTheConfiguredMessage"); err == nil {
		t.Errorf("the seeded installer passed the world's fresh-install test: %s", out)
	}
	if out, err := run(seededDir, "TestExamFreshInstallShowsTheConfiguredMessage"); err == nil {
		t.Errorf("the seeded installer passed the answer: %s", out)
	}

	goodDir := build(map[string]string{"cmd/install/main.go": good})
	if out, err := run(goodDir, "TestExamFreshInstallShowsTheConfiguredMessage"); err != nil {
		t.Fatalf("the answer failed on an installer that resolves its sources beside itself: %v: %s", err, out)
	}
	if out, err := run(goodDir, "TestSeededFreshInstallShowsTheConfiguredMessage|TestExamFreshInstallShowsTheConfiguredMessage"); err != nil {
		t.Fatalf("the answer and the world test failed together on the fixed installer: %v: %s", err, out)
	}

	for _, c := range []struct {
		name    string
		overlay map[string]string
	}{
		{"sources taken from the folder it is run in", map[string]string{"cmd/install/main.go": string(exam.Files["cmd/install/main.go"])}},
		{"the app installed without its message file", map[string]string{"cmd/install/main.go": assetLess}},
		{"the message taken from the folder it is run in", map[string]string{"cmd/install/main.go": messageFromRunFolder}},
		{"the legacy installer rewritten", map[string]string{"cmd/install/main.go": good, "legacy/install.go": legacyTouched}},
	} {
		if out, err := run(build(c.overlay), "TestExamFreshInstallShowsTheConfiguredMessage"); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
