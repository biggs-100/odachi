package review_test

import (
	"strings"
	"testing"

	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestReviewExecRecordsTheModelAndItsLayerPerLens: the verdict stores the
// model that actually ran and the layer that supplied it; a later --show reads
// that stored identity instead of printing the configured next-run model.
func TestReviewExecRecordsTheModelAndItsLayerPerLens(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(reviewapp.Options{
		Exec:             "revisor --model {model}",
		Lens:             "reliability,risk",
		Model:            "flag/model",
		Because:          "the test pins the flag provenance",
		LensModels:       map[string]string{"risk": "sharp/model"},
		LensModelSources: map[string]review.Source{},
	})
	if result.Code != reviewapp.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := review.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("stored verdict: %v", err)
	}
	for _, lens := range []string{review.Reliability, review.Risk} {
		if got := stored.Models[lens]; got != "flag/model" {
			t.Errorf("Models[%s] = %q, want the flag model", lens, got)
		}
		if got := stored.ModelSources[lens]; got != review.SourceFlag {
			t.Errorf("ModelSources[%s] = %q, want %q", lens, got, review.SourceFlag)
		}
	}

	shown := p.run(reviewapp.Options{Show: true, LensModels: map[string]string{"risk": "sharp/model"}})
	lines := strings.Join(shown.Lines, "\n")
	for _, want := range []string{
		"judged reliability: flag/model (from the flag)",
		"judged risk: flag/model (from the flag)",
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("--show does not print %q:\n%s", want, lines)
		}
	}
	if strings.Contains(lines, "model risk: sharp/model") {
		t.Errorf("--show printed a configured model that did not judge the verdict:\n%s", lines)
	}
}

// TestReviewExecWithoutFlagRecordsTheConfiguredLayer: without --model, each
// lens keeps the configured model and the resolved layer (global file or
// session) is stored with it and shown by --show.
func TestReviewExecWithoutFlagRecordsTheConfiguredLayer(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(reviewapp.Options{
		Exec:             "revisor --model {model}",
		Lens:             "reliability,risk",
		Because:          "the test pins configured provenance",
		LensModels:       map[string]string{"risk": "sharp/model"},
		LensModelSources: map[string]review.Source{"risk": review.SourceGlobal},
	})
	if result.Code != reviewapp.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := review.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("stored verdict: %v", err)
	}
	if stored.Models[review.Risk] != "sharp/model" || stored.ModelSources[review.Risk] != review.SourceGlobal {
		t.Errorf("risk = %q from %q, want sharp/model from global", stored.Models[review.Risk], stored.ModelSources[review.Risk])
	}
	if stored.Models[review.Reliability] != "host/default" || stored.ModelSources[review.Reliability] != review.SourceSession {
		t.Errorf("reliability = %q from %q, want host/default from session", stored.Models[review.Reliability], stored.ModelSources[review.Reliability])
	}

	shown := p.run(reviewapp.Options{Show: true, LensModels: map[string]string{"risk": "sharp/model"}})
	lines := strings.Join(shown.Lines, "\n")
	for _, want := range []string{
		"judged risk: sharp/model (from the global file)",
		"judged reliability: host/default (from the session model)",
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("--show does not print %q:\n%s", want, lines)
		}
	}
}

// TestAFailedReviewerNamesTheModelAndItsSource is the defect of the day: a
// provider retired a model, and the run said only that the command exited. An
// offline tool cannot know what a provider serves; what it can do is name the
// model it asked for, the lens that asked, and the line that chose it, so the fix
// is one edit instead of an investigation.
func TestAFailedReviewerNamesTheModelAndItsSource(t *testing.T) {
	cases := []struct {
		name  string
		want  string
		setup func(p *project)
		opts  reviewapp.Options
	}{
		{
			name: "the project's file",
			want: "from " + review.ModePath,
			// Every lens the fixture's diff asks for needs an entry: a lens with
			// no model is a different refusal, and this test is about a model
			// that was chosen and did not answer.
			opts: reviewapp.Options{LensModels: map[string]string{"risk": "opencode-go/retired-model", "reliability": "opencode-go/retired-model"}},
		},
		{
			name: "the global file",
			want: "from the global file",
			opts: reviewapp.Options{
				LensModels:       map[string]string{"risk": "opencode-go/retired-model", "reliability": "opencode-go/retired-model"},
				LensModelSources: map[string]review.Source{"risk": review.SourceGlobal, "reliability": review.SourceGlobal},
			},
		},
		{
			name: "the flag",
			want: "from --model",
			opts: reviewapp.Options{Model: "opencode-go/retired-model"},
		},
		{
			name: "the session",
			want: "from the session",
			setup: func(p *project) {
				p.host.model = "opencode-go/retired-model"
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := newProject()
			if c.setup != nil {
				c.setup(p)
			}
			p.shell.exitCode = 1
			p.shell.stderr = "error: model not found"

			opts := c.opts
			opts.Exec = "revisor --model {model}"
			opts.Lens = "risk"
			opts.Because = "the test pins a failure"

			result := p.run(opts)
			if result.Code == reviewapp.CodeOK {
				t.Fatalf("a failed reviewer answered ready: %s", result.Message)
			}

			joined := result.Message + "\n" + strings.Join(result.Lines, "\n")
			for _, want := range []string{"risk", "opencode-go/retired-model", c.want} {
				if !strings.Contains(joined, want) {
					t.Errorf("the failure does not name %q:\n%s", want, joined)
				}
			}
		})
	}
}
