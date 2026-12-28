package recall_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/recall"
)

func searchFiles() *fakeFiles {
	return newFakeFiles(map[string]string{
		projectPath("odd/tasks/0007-reserva.md"):       featureDoc(0, 1),
		projectPath("odd/tasks/0008-cancelar.md"):      "# cancelar\n\n## Requirements (verbatim, from the user)\nR1 · \"cancelar turnos\"\n\n## Steps\n- [ ] T1 · cancelar un turno   R1\n",
		projectPath("brief.md"):                        "## 0007 · reserva\n\n## What must exist\n- reservar turnos\n\n## 0008 · cancelar\n\n## What must exist\n- cancelar turnos\n",
		projectPath("CHANGELOG.md"):                    "## v0.0.9 - 2026-01-02\n\n- reservar turnos release note\n",
		projectPath("odd/memory/decision/reserva.md"):  "# reserva\n\nReservar turnos is a durable decision about capacity.\n",
		projectPath("odd/memory/lesson/cancelar.md"):   "# cancelar\n\nCancelar turnos must release the slot promptly.\n",
		projectPath("odd/memory/next/what-is-left.md"): "# what is left\n\nRefine the reservation wording.\n",
		projectPath("odd/memory/README.md"):            "# memory\n\nNotes for agents; reservar is mentioned here too.\n",
	})
}

func TestRecallSearchReturnsCompactHitsAcrossSources(t *testing.T) {
	t.Parallel()
	res := recall.Run(recall.Options{Dir: dir, Query: "reservar"}, searchFiles())

	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if len(res.Hits) == 0 {
		t.Fatal("search returned no hits")
	}
	wantPaths := map[string]bool{
		"brief.md":                       false,
		"odd/tasks/0007-reserva.md":      false,
		"CHANGELOG.md":                   false,
		"odd/memory/decision/reserva.md": false,
		"odd/memory/README.md":           false,
	}
	for _, hit := range res.Hits {
		if _, ok := wantPaths[hit.Path]; ok {
			wantPaths[hit.Path] = true
		}
		if hit.Kind == "" || hit.Path == "" || hit.Line < 1 || strings.TrimSpace(hit.Excerpt) == "" {
			t.Errorf("incomplete hit: %+v", hit)
		}
		if len(hit.Excerpt) > 200 {
			t.Errorf("excerpt is %d bytes, want <= 200: %q", len(hit.Excerpt), hit.Excerpt)
		}
	}
	for path, found := range wantPaths {
		if !found {
			t.Errorf("search missed %s; hits = %+v", path, res.Hits)
		}
	}
	for _, hit := range res.Hits {
		if hit.Path == "odd/tasks/0008-cancelar.md" {
			t.Errorf("search returned an unrelated task: %+v", hit)
		}
	}
}

func TestRecallSearchDefaultsToTenHitsAndReportsTruncation(t *testing.T) {
	t.Parallel()
	files := newFakeFiles(map[string]string{
		projectPath("brief.md"): "## 0007 · reserva\n\n" + strings.Repeat("- reservar turnos\n", 20),
	})
	res := recall.Run(recall.Options{Dir: dir, Query: "reservar"}, files)

	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if len(res.Hits) != recall.DefaultSearchLimit {
		t.Fatalf("hits = %d, want %d", len(res.Hits), recall.DefaultSearchLimit)
	}
	if !res.Truncated {
		t.Error("Truncated = false, want true for a query with more hits than the limit")
	}
	if !strings.Contains(strings.Join(res.Lines, "\n"), "showing 10 of 20") {
		t.Errorf("lines lack the truncation note:\n%s", strings.Join(res.Lines, "\n"))
	}

	limited := recall.Run(recall.Options{Dir: dir, Query: "reservar", Limit: 3}, files)
	if len(limited.Hits) != 3 || !limited.Truncated {
		t.Errorf("Limit 3: %d hits, truncated=%v", len(limited.Hits), limited.Truncated)
	}
}

func TestRecallSearchRefusesUnreadableSurfaces(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		setup func(*fakeFiles)
	}{
		{name: "exists fails", setup: func(f *fakeFiles) { f.existsErr = errors.New("permission denied") }},
		{name: "list fails", setup: func(f *fakeFiles) { f.listErr = errors.New("permission denied") }},
		{name: "isDir fails", setup: func(f *fakeFiles) { f.isDirErr = errors.New("permission denied") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := searchFiles()
			tc.setup(files)
			res := recall.Run(recall.Options{Dir: dir, Query: "reservar"}, files)
			if res.Code != recall.CodeBlocked {
				t.Fatalf("Code = %d, want blocked; message = %q", res.Code, res.Message)
			}
			if !strings.Contains(res.Message, "permission denied") {
				t.Errorf("message %q hides the read error", res.Message)
			}
		})
	}
}

func TestRecallSearchSaysWhenThereAreNoHits(t *testing.T) {
	t.Parallel()
	res := recall.Run(recall.Options{Dir: dir, Query: "inexistente"}, searchFiles())
	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if len(res.Hits) != 0 || !strings.Contains(res.Message, "no hits") {
		t.Errorf("result = %+v", res)
	}
}

func TestRecallSearchMatchesAllTermsIgnoringCase(t *testing.T) {
	t.Parallel()
	res := recall.Run(recall.Options{Dir: dir, Query: "DURABLE capacity"}, searchFiles())
	if res.Code != recall.CodeOK || len(res.Hits) != 1 || res.Hits[0].Path != "odd/memory/decision/reserva.md" {
		t.Fatalf("result = %+v", res)
	}
}

func TestRecallDrillDownShowsBoundedContextAroundALine(t *testing.T) {
	t.Parallel()
	res := recall.Run(recall.Options{Dir: dir, At: "brief.md:4"}, searchFiles())
	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if res.Spot == nil {
		t.Fatal("Spot is nil")
	}
	if res.Spot.Path != "brief.md" || res.Spot.Line != 4 || res.Spot.Start < 1 || res.Spot.End < res.Spot.Line {
		t.Errorf("spot = %+v", res.Spot)
	}
	if len(res.Spot.Lines) != res.Spot.End-res.Spot.Start+1 {
		t.Errorf("spot lines = %d, want %d", len(res.Spot.Lines), res.Spot.End-res.Spot.Start+1)
	}
	if !strings.Contains(strings.Join(res.Spot.Lines, "\n"), "reservar turnos") {
		t.Errorf("spot lacks the matched line: %+v", res.Spot)
	}
	if len(strings.Join(res.Lines, "\n")) > recall.MaxCardBytes {
		t.Errorf("drill-down output is %d bytes, want <= %d", len(strings.Join(res.Lines, "\n")), recall.MaxCardBytes)
	}
}

func TestRecallDrillDownRefusesPathsOutsideTheSearchSurfaces(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"README.md:1", "../secret.md:1", "brief.md:0", "brief.md:9999", "brief.md", "odd/memory/decision/reserva.md:not-a-line"} {
		res := recall.Run(recall.Options{Dir: dir, At: at}, searchFiles())
		if res.Code != recall.CodeBlocked {
			t.Errorf("At %q: code = %d, want blocked; message = %q", at, res.Code, res.Message)
		}
	}
}
