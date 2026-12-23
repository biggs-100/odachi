package start_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// lightOutcome is the one line a light feature carries.
const lightOutcome = "el saludo dice la versión"

// TestStartLightWritesOneLineAndTouchesNothingElse: a light feature is one
// requirement and one step with the same words, no brief, and the project's fence
// and voice stay exactly as they were.
func TestStartLightWritesOneLineAndTouchesNothingElse(t *testing.T) {
	const fence = "# the project's fence\n"
	const profile = "name = \"novato\"\n"
	files := newFakeFiles(map[string]string{
		"odd/fence.toml":   fence,
		"odd/profile.toml": profile,
	}, nil)

	got := start.Run(start.Options{
		Light:   true,
		Outcome: lightOutcome,
		Base:    "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319",
	}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	if exists, err := files.Exists("brief.md"); err != nil || exists {
		t.Errorf("a light run wrote a brief (exists=%v err=%v)", exists, err)
	}
	if got := files.content(t, "odd/fence.toml"); got != fence {
		t.Errorf("the fence was rewritten:\n%s", got)
	}
	if got := files.content(t, "odd/profile.toml"); got != profile {
		t.Errorf("the profile was rewritten:\n%s", got)
	}

	doc := taskdoc.Parse(files.content(t, got.Task))
	if !doc.Light {
		t.Error("the document does not carry the lane")
	}
	if len(doc.Requirements) != 1 || doc.Requirements[0].Text != lightOutcome {
		t.Errorf("Requirements = %+v, want the one line verbatim", doc.Requirements)
	}
	if len(doc.Steps) != 1 {
		t.Fatalf("Steps = %+v, want one: a feature with no step never closes", doc.Steps)
	}
	if step := doc.Steps[0]; step.Text != lightOutcome || step.Requirement != "R1" || step.Done {
		t.Errorf("T1 = %+v, want the same words, linked to R1 and open", step)
	}
	if doc.Base != "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319" {
		t.Errorf("Base = %q, want the commit the run read", doc.Base)
	}
}

// TestStartLightSuccessMessageNamesTheSlug: the success line names the
// feature's slug —the title the task document carries— so the person opening
// a light feature can refer to it without opening the file it just wrote.
func TestStartLightSuccessMessageNamesTheSlug(t *testing.T) {
	files := newFakeFiles(nil, nil)

	got := start.Run(start.Options{
		Light:   true,
		Outcome: lightOutcome,
		Base:    "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319",
	}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if !strings.Contains(got.Message, "slug: el-saludo-dice") {
		t.Errorf("message %q does not name the slug", got.Message)
	}
}

// TestStartLightRefusesABrief: a light feature has no brief, because the line is
// the vision. A run that brings both is refused before it writes anything, and the
// answer names the flag to drop.
func TestStartLightRefusesABrief(t *testing.T) {
	files := newFakeFiles(nil, nil)

	got := start.Run(start.Options{
		Light:     true,
		Outcome:   lightOutcome,
		BriefPath: "brief.md",
	}, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	assertOneLine(t, got.Message)
	if !strings.Contains(got.Message, "--brief") {
		t.Errorf("message %q does not name the flag to drop", got.Message)
	}
	if paths := files.paths(); len(paths) != 0 {
		t.Errorf("a refused run wrote %v, want nothing", paths)
	}
}

// TestStartLightRefusesInterviewFlags: the interview answers belong to a normal
// feature. Next to --light they would be silently ignored -an exclusion the
// human believed the fence carried, while the light lane never writes one- so
// the run refuses them by name and writes nothing.
func TestStartLightRefusesInterviewFlags(t *testing.T) {
	cases := []struct {
		name   string
		flag   string
		mutate func(*start.Options)
	}{
		{name: "audience", flag: "--audience", mutate: func(o *start.Options) { o.Audience = "phone" }},
		{name: "done", flag: "--done", mutate: func(o *start.Options) { o.Done = []string{"listed"} }},
		{name: "exclude", flag: "--exclude", mutate: func(o *start.Options) { o.Exclude = []string{"payments"} }},
		{name: "sensitive", flag: "--sensitive", mutate: func(o *start.Options) { o.Sensitive = "none" }},
		{name: "deadline", flag: "--deadline", mutate: func(o *start.Options) { o.Deadline = "today" }},
		{name: "learn", flag: "--learn", mutate: func(o *start.Options) { o.Learn = []string{"fundamentals"} }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := newFakeFiles(nil, nil)
			opts := start.Options{Light: true, Outcome: lightOutcome}
			c.mutate(&opts)

			got := start.Run(opts, nil, files, nil)

			if got.Code != start.CodeBlocked {
				t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
			}
			assertOneLine(t, got.Message)
			if !strings.Contains(got.Message, "--light") || !strings.Contains(got.Message, c.flag) {
				t.Errorf("message %q does not name --light and %s", got.Message, c.flag)
			}
			if paths := files.paths(); len(paths) != 0 {
				t.Errorf("a refused run wrote %v, want nothing", paths)
			}
		})
	}
}

// TestStartLightRefusesANameThatIsAlreadyOpen: repeating the same line is the
// realistic way to arrive here, and it must not write a second document beside the
// one that still carries the change. The answer names the document on disk.
func TestStartLightRefusesANameThatIsAlreadyOpen(t *testing.T) {
	files := newFakeFiles(map[string]string{
		"odd/tasks/0001-el-saludo-dice.md": "# el-saludo-dice\n",
	}, nil)

	got := start.Run(start.Options{Light: true, Outcome: lightOutcome}, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	assertOneLine(t, got.Message)
	if !strings.Contains(got.Message, "already open") {
		t.Errorf("message %q does not say the feature is still open", got.Message)
	}
	if !strings.Contains(got.Message, "0001-el-saludo-dice.md") {
		t.Errorf("message %q does not name the document that holds it", got.Message)
	}
	if paths := files.paths(); len(paths) != 1 {
		t.Errorf("a refused run wrote %v, want only the document that was already there", paths)
	}
}

// TestStartLightNeedsItsLine: the lane is the requirement; a run with no words to
// write says so instead of opening an empty feature.
func TestStartLightNeedsItsLine(t *testing.T) {
	files := newFakeFiles(nil, nil)

	got := start.Run(start.Options{Light: true}, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	if !strings.Contains(got.Message, "--light") {
		t.Errorf("message %q does not name the call that works", got.Message)
	}
}

// TestStartLightNamesItsOwnMirror: a closed feature that opens with the same
// three words is another feature's memory. The new document names the mirror
// with its own identity, so saving it cannot replace the other feature's plan
// in the memory server (0543).
func TestStartLightNamesItsOwnMirror(t *testing.T) {
	files := newFakeFiles(map[string]string{
		"odd/tasks/0001-el-saludo-dice.md": "# el-saludo-dice\nMirror: odd/el-saludo-dice/tasks\n\n## Steps\n- [x] T1 · el saludo dice la versión   R1\n",
	}, nil)

	got := start.Run(start.Options{Light: true, Outcome: lightOutcome}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	doc := taskdoc.Parse(files.content(t, "odd/tasks/0002-el-saludo-dice.md"))
	if topic := doc.MirrorTopic(); topic != "odd/0002-el-saludo-dice/tasks" {
		t.Errorf("MirrorTopic = %q, want the document's own name: two features must never share one topic", topic)
	}
	if strings.Contains(got.Message, "odd/el-saludo-dice/tasks") {
		t.Errorf("message %q names the other feature's topic", got.Message)
	}
}
