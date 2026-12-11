package tui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// framesUpdate collects the standard -update flag, which the teatest harness
// already registers through its golden helper: registering it again panics, so
// this file only registers it when nothing else did. Regenerate with
// go test ./internal/cli/tui -run TestTUIFrames -count=1 -update.
var framesUpdate bool

func init() {
	if flag.Lookup("update") == nil {
		flag.BoolVar(&framesUpdate, "update", false, "regenerate the TUI frames in testdata/frames")
	}
}

func framesUpdateEnabled() bool {
	if f := flag.Lookup("update"); f != nil {
		return f.Value.String() == "true"
	}
	return framesUpdate
}

// TestTUIFramesSaveEveryHubScreenAtEveryDesignedSize saves, and then compares
// against, the frame each hub screen draws at 180x50, 120x30, 80x24 and 60x20
// (0479). This step only records current behaviour as evidence: the model does
// not consume tea.WindowSizeMsg yet, so which lines already run past the width
// is itself part of what the saved frames show. Width, footer and cursor
// invariants belong to the step that teaches the model the size.
func TestTUIFramesSaveEveryHubScreenAtEveryDesignedSize(t *testing.T) {
	plainTUI(t)

	screens := []struct {
		name  string
		downs int
		state func() tuiState
	}{
		{"hub", 0, wizard},
		{"profile", 1, wizard},
		{"models", 2, wizard},
		{"limits", 3, limitedState},
		{"checks", 4, checkedState},
	}
	sizes := []struct{ cols, rows int }{
		{180, 50},
		{120, 30},
		{80, 24},
		{60, 20},
	}

	for _, screen := range screens {
		for _, size := range sizes {
			name := fmt.Sprintf("%s-%dx%d", screen.name, size.cols, size.rows)
			t.Run(name, func(t *testing.T) {
				m := newTUIModel(screen.state())
				m.run = &fakeRun{}
				msgs := make([]tea.Msg, 0, screen.downs+3)
				for i := 0; i < screen.downs; i++ {
					msgs = append(msgs, tea.KeyMsg{Type: tea.KeyDown})
				}
				if screen.downs > 0 {
					msgs = append(msgs, tea.KeyMsg{Type: tea.KeyEnter})
					// The host's answer arrives as a message, the way the
					// runtime delivers it: no frame waits for a process in
					// a golden, the same pattern the nested-state frames use.
					msgs = append(msgs, catalogMsg{})
				}
				// The size the terminal reports is driven into the model
				// before the frame is captured, so a model that learns to
				// consume it changes these frames and only these frames.
				msgs = append(msgs, tea.WindowSizeMsg{Width: size.cols, Height: size.rows})
				m = frameAfter(t, m, msgs...)

				got := frameText(m.View()) + "\n"
				path := filepath.Join("testdata", "frames", name+".txt")

				if framesUpdateEnabled() {
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatalf("create frame folder for %s: %v", path, err)
					}
					if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
						t.Fatalf("save frame %s: %v", path, err)
					}
					return
				}

				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read saved frame %s: %v (regenerate with go test ./internal/cli/tui -run TestTUIFrames -count=1 -update)", path, err)
				}
				if string(want) != got {
					t.Errorf("frame in %s differs from the saved frame (regenerate with go test ./internal/cli/tui -run TestTUIFrames -count=1 -update):\n--- saved ---\n%s\n--- got ---\n%s", path, want, got)
				}
			})
		}
	}
}
