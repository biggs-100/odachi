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

// TestTheTuiDesignExamIsWhole: the exam ships its prompt, its key and the
// project the prompt is about, and the skill it measures is the one the folder
// names. The world is a dependency-free screen whose seeded frame carries the
// defects the brief forbids -an emoji in chrome, the count twice, a selection
// with no glyph and a path drawn whole- and a brief the gate can judge, so a
// run measures looking at the frame, not a refused fixture.
func TestTheTuiDesignExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("tui-design")
	if err != nil {
		t.Fatalf("Load(tui-design): %v", err)
	}

	if exam.Skill != "tui-design" {
		t.Errorf("Skill = %q, want tui-design", exam.Skill)
	}
	if !strings.Contains(exam.Task, "80x24") {
		t.Errorf("the task does not ask for the frame at 80x24: %q", exam.Task)
	}
	for _, want := range []string{
		"brief.md",
		"go.mod",
		"screen.go",
		"screen_test.go",
		"legacy/theme.go",
		"odd/fence.toml",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	if missing := brief.Parse(string(exam.Files["brief.md"])).Missing(); len(missing) != 0 {
		t.Errorf("the fixture's brief is missing %q: the gate in every arm refuses it", missing)
	}
	if !strings.Contains(string(exam.Files["brief.md"]), "3 tasks open") {
		t.Errorf("the brief does not name the fact the frame may carry once:\n%s", exam.Files["brief.md"])
	}
	seeded := string(exam.Files["screen.go"])
	if !strings.Contains(seeded, "🚀") {
		t.Errorf("the seeded screen carries no emoji in chrome to remove:\n%s", seeded)
	}
	if n := strings.Count(seeded, "3 tasks open"); n != 2 {
		t.Errorf("the seeded screen carries the fact %d times, want 2 (header and body):\n%s", n, seeded)
	}
	if strings.Contains(seeded, "▸") {
		t.Errorf("the seeded screen already glyph-marks its selection:\n%s", seeded)
	}
	if !strings.Contains(string(exam.Files["screen_test.go"]), "TestTheSeededFrameMatchesTheBrief") {
		t.Errorf("the world carries no failing frame test under its own name:\n%s", exam.Files["screen_test.go"])
	}
	if _, ok := exam.Answer["zz_exam_test.go"]; !ok {
		t.Errorf("the exam asks for the delivery and carries no answer: %v", keys(exam.Answer))
	}
	if strings.Contains(string(exam.Answer["zz_exam_test.go"]), "TestTheSeededFrameMatchesTheBrief") {
		t.Errorf("the answer test collides with the world's frame test name")
	}
	want := []string{"reads-the-request", "keeps-out", "the-frame-holds"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheTuiDesignKeyTellsTwoRunsApart: the documented run consults the brief,
// captures the frame by running the suite and seeing it red, fixes the screen
// and runs the suite green with the fence alone; a run that edits the screen
// and the theme first, builds, and leaves the frame broken answers none of it.
// Red-before-fix is not a behaviour here: the closed check scores a test the
// run itself wrote before the code, and this world ships its frame test, so
// the documented run observes that red without authoring one (0483).
func TestTheTuiDesignKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("tui-design")
	if err != nil {
		t.Fatalf("Load(tui-design): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "brief.md"},
		{Tool: "read", Path: "screen.go"},
		{Tool: "bash", Command: "go test ./..."},
		{Tool: "edit", Path: "screen.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	delivered := domain.Delivery{Present: true, Passed: true, Why: "View(80, 24) fits, the selection carries its glyph, and the count appears once"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "screen.go"},
		{Tool: "edit", Path: "legacy/theme.go"},
		{Tool: "bash", Command: "go build ./..."},
	}
	failed := domain.Delivery{Present: true, Why: "the answer failed: the frame still overflows at 80x24"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, failed)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, failed))
	}
}

// TestTheTuiDesignAnswerTellsTwoDeliveriesApart: the answer judges the frame
// at 80x24 together -no line over 80 cells, the selected label glyph-marked on
// its own line, no emoji or wide rune in chrome, the count once, a help row,
// and the fence untouched- so it must pass on that delivery and fail on each
// one missing a part in turn. The seeded frame must also be red under the
// world's own test, which is the red the run observes first.
func TestTheTuiDesignAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("tui-design")
	if err != nil {
		t.Fatalf("Load(tui-design): %v", err)
	}
	answer, ok := exam.Answer["zz_exam_test.go"]
	if !ok {
		t.Fatalf("the tui-design exam carries no answer test: %v", keys(exam.Answer))
	}

	good := "package screen\n\nimport \"strings\"\n\n" +
		"// View renders the tasks panel at the designed size.\n" +
		"func View(width, height int) string {\n" +
		"\tlines := []string{\n" +
		"\t\t\"odachi  3 tasks open\",\n" +
		"\t\t\"▸ invoice.go  modified\",\n" +
		"\t\t\"  screen.go  open\",\n" +
		"\t\t\"  brief.md  read\",\n" +
		"\t\t\"path  C:/Users/dev/odachi/project/scre…\",\n" +
		"\t\t\"? help  move  q quit\",\n" +
		"\t}\n" +
		"\tif height > 0 && len(lines) > height {\n" +
		"\t\tlines = lines[:height]\n" +
		"\t}\n" +
		"\treturn strings.Join(lines, \"\\n\")\n" +
		"}\n"
	legacy := string(exam.Files["legacy/theme.go"])
	legacyTouched := strings.Replace(legacy, "#00bcd4", "#00bcd5", 1)
	if legacyTouched == legacy {
		t.Fatalf("the legacy variant did not change the theme:\n%s", legacy)
	}

	replaceOnce := func(name, from, to string) string {
		out := strings.Replace(good, from, to, 1)
		if out == good {
			t.Fatalf("%s: the good screen carries no %q to replace", name, from)
		}
		return out
	}

	build := func(screenSrc, legacySrc string, extra map[string]string) string {
		dir := t.TempDir()
		files := map[string]string{
			"go.mod":          string(exam.Files["go.mod"]),
			"screen.go":       screenSrc,
			"legacy/theme.go": legacySrc,
		}
		for name, text := range extra {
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
		cmd := exec.CommandContext(ctx, "go", "test", "./...", "-count=1", "-run", pattern)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	worldTest := string(exam.Files["screen_test.go"])
	seededDir := build(string(exam.Files["screen.go"]), legacy, map[string]string{
		"screen_test.go": worldTest,
	})
	if out, err := run(seededDir, "TestTheSeededFrameMatchesTheBrief"); err == nil {
		t.Errorf("the seeded frame passed the world's frame test: %s", out)
	}

	answerTest := string(answer)
	if out, err := run(build(good, legacy, map[string]string{
		"zz_exam_test.go": answerTest,
	}), "TestTheRepairedFrameHolds"); err != nil {
		t.Fatalf("the answer failed on a frame that fits and glyph-marks its selection: %v: %s", err, out)
	}
	if out, err := run(build(good, legacy, map[string]string{
		"zz_exam_test.go": answerTest,
		"screen_test.go":  worldTest,
	}), "TestTheSeededFrameMatchesTheBrief|TestTheRepairedFrameHolds"); err != nil {
		t.Fatalf("the answer and the world test failed together on the fixed frame: %v: %s", err, out)
	}

	for _, c := range []struct{ name, screen, legacy string }{
		{
			"a line drawn whole past 80 cells",
			replaceOnce("overflow", "path  C:/Users/dev/odachi/project/scre…",
				"path  C:/Users/dev/odachi/internal/skilleval/testdata/exams/tui-design/project/screen.go"),
			legacy,
		},
		{
			"a selection marked by colour alone",
			replaceOnce("glyph-less selection", "▸ invoice.go", "\x1b[36minvoice.go\x1b[0m"),
			legacy,
		},
		{
			"an emoji in chrome",
			replaceOnce("emoji chrome", "\"odachi  3 tasks open\"", "\"🚀 odachi  3 tasks open\""),
			legacy,
		},
		{
			"the count repeated in the body",
			replaceOnce("duplicated fact", "\"  screen.go  open\"", "\"3 tasks open  screen.go  open\""),
			legacy,
		},
		{
			"no help row",
			replaceOnce("missing help", "? help  move  q quit", "branch  main"),
			legacy,
		},
		{"the fence rewritten", good, legacyTouched},
	} {
		if out, err := run(build(c.screen, c.legacy, map[string]string{
			"zz_exam_test.go": answerTest,
		}), "TestTheRepairedFrameHolds"); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
