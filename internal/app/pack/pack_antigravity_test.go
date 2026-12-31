package pack_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/pack"
)

// TestDetectsAntigravityInTheHome: Antigravity is detected when its personal
// config folder exists, and its skills land in ~/.gemini/config/skills.
func TestDetectsAntigravityInTheHome(t *testing.T) {
	homeRoot := home()
	files := newFakeFiles(map[string]string{
		filepath.Join(homeRoot, ".gemini", "config", "config.json"): "{}",
	})

	result := run(files, fakeHome{dir: homeRoot}, pack.Options{})

	if result.Code != pack.CodeOK {
		t.Fatalf("code = %d, want 0 (message %q)", result.Code, result.Message)
	}
	// The shared .gemini folder that carries Antigravity's config also matches
	// the Gemini CLI row, so detection serves both; Antigravity lands in its own
	// personal skills folder.
	names := []string{}
	for _, d := range result.Dests {
		names = append(names, d.Names...)
	}
	if !slices.Equal(names, []string{"gemini", "antigravity"}) {
		t.Fatalf("dests = %+v, want gemini and antigravity", result.Dests)
	}
	foundSummary := false
	for _, line := range result.Lines {
		if strings.Contains(line, "antigravity") && strings.Contains(line, "5 installed") && strings.Contains(line, "~/.gemini/config/skills") {
			foundSummary = true
		}
	}
	if !foundSummary {
		t.Errorf("the detected agent has no summary, lines: %v", result.Lines)
	}
	written := 0
	for _, path := range files.writes {
		if strings.HasPrefix(path, dest(homeRoot, "antigravity")) {
			written++
			continue
		}
		if !strings.HasPrefix(path, dest(homeRoot, "gemini")) {
			t.Errorf("wrote outside the detected skills folders: %s", path)
		}
	}
	if written == 0 {
		t.Error("wrote nothing into the Antigravity skills folder")
	}
}
