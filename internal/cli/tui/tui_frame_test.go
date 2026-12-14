package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestTUIChromePinsTheFooterAndCollapsesByHeight: every hub screen draws
// inside one shared chrome -a header row naming the screen and a footer row
// carrying its keys, pinned to the last row of the reported height- and the
// chrome yields rows as the terminal shrinks: full header and footer blanks
// at 24 rows and up, no blanks at 20 -title and folder, body, keys- and a
// frame that still fits at a degenerate 40x10 (0490).
func TestTUIChromePinsTheFooterAndCollapsesByHeight(t *testing.T) {
	plainTUI(t)

	screens := []struct {
		name   string
		downs  int
		title  string
		footer string
		state  func() tuiState
	}{
		{"hub", 0, "instalación y configuración", "↑↓ elegir · enter abrir · q salir · ? ayuda", wizard},
		{"profile", 1, "perfil novato", "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda", wizard},
		{"models", 2, "modelos", "enter cambiar · esc volver · al aplicar · ? ayuda", wizard},
		{"limits", 3, "límites", "enter cambiar · esc volver · al aplicar · ? ayuda", limitedState},
		{"checks", 4, "checks", "enter editar · esc volver · al aplicar · ? ayuda", checkedState},
	}
	sizes := []struct{ cols, rows int }{{180, 50}, {120, 30}, {80, 24}, {60, 20}}

	for _, screen := range screens {
		for _, size := range sizes {
			t.Run(screen.name, func(t *testing.T) {
				m := hubScreenAt(t, screen.state(), screen.downs, size.cols, size.rows)
				got := frameText(m.View())
				assertSizedFrame(t, got, size.cols, size.rows, screen.footer)
				lines := strings.Split(got, "\n")
				if want := "odachi 9.9.9 · " + screen.title; lines[0] != want {
					t.Errorf("the chrome header is %q, want the screen named %q:\n%s", lines[0], want, got)
				}
				if last := lines[len(lines)-1]; last != "  "+screen.footer {
					t.Errorf("the chrome footer is %q, want it pinned last as %q:\n%s", last, screen.footer, got)
				}
				if len(lines) != size.rows {
					t.Errorf("the frame fills %d of %d rows, want the footer pinned to the last row:\n%s", len(lines), size.rows, got)
				}
				if size.rows >= 24 && lines[1] != "" {
					t.Errorf("full chrome keeps the blank under the header at %d rows:\n%s", size.rows, got)
				}
				if size.rows < 24 && lines[1] == "" {
					t.Errorf("compact chrome yields the blank under the header at %d rows:\n%s", size.rows, got)
				}
			})
		}
	}

	t.Run("degenerate 40x10 keeps header footer and cursor", func(t *testing.T) {
		m := hubScreenAt(t, wizard(), 0, 40, 10)
		got := frameText(m.View())
		// At forty columns the key line itself is cut by the width backstop,
		// as it was before the frame: what the tiny tier owes is the rows -
		// header first, keys last, cursor row standing - inside ten lines.
		lines := strings.Split(got, "\n")
		if len(lines) > 10 {
			t.Errorf("the tiny frame draws %d lines, past 10 rows:\n%s", len(lines), got)
		}
		for i, line := range lines {
			if n := frameLineWidth(line); n > 40 {
				t.Errorf("tiny line %d is %d cells, wider than 40: %q", i+1, n, line)
			}
		}
		if !strings.HasPrefix(lines[0], "odachi 9.9.9 · ") {
			t.Errorf("the tiny frame lost its header:\n%s", got)
		}
		if last := lines[len(lines)-1]; !strings.HasPrefix(last, "  ↑↓ elegir · enter abrir · q salir") {
			t.Errorf("the tiny frame lost its pinned footer, last line is %q:\n%s", last, got)
		}
		if n := strings.Count(got, cursorGlyph); n != 1 {
			t.Errorf("the tiny frame draws the cursor %d times, want the kept row:\n%s", n, got)
		}
	})
}

// TestTUIHelpOverlayReplacesOnlyTheBodyChromePersists: ? replaces the body
// between the screen's own header and footer -both stay standing, naming the
// screen underneath and its keys- and esc brings the exact frame back (0490).
func TestTUIHelpOverlayReplacesOnlyTheBodyChromePersists(t *testing.T) {
	plainTUI(t)
	question := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")}

	for _, size := range []struct{ cols, rows int }{{80, 24}, {60, 20}} {
		m := hubScreenAt(t, wizard(), 0, size.cols, size.rows)
		before := frameText(m.View())
		m, _ = press(t, m, question)
		view := frameText(m.View())
		lines := strings.Split(view, "\n")
		if want := "odachi 9.9.9 · instalación y configuración"; lines[0] != want {
			t.Errorf("at %dx%d the help replaced the chrome header %q, want %q:\n%s", size.cols, size.rows, lines[0], want, view)
		}
		if last := lines[len(lines)-1]; last != "  ↑↓ elegir · enter abrir · q salir · ? ayuda" {
			t.Errorf("at %dx%d the help replaced the chrome footer %q, want the hub footer pinned:\n%s", size.cols, size.rows, last, view)
		}
		for _, want := range []string{"· teclas", "ctrl+c salir siempre", "escribir filtra"} {
			if !strings.Contains(view, want) {
				t.Errorf("at %dx%d the help body lost %q:\n%s", size.cols, size.rows, want, view)
			}
		}
		// The help body has no row cursor of its own, so the cursor rule the
		// sized frames pin does not apply here: only its bounds are checked.
		for i, line := range lines {
			if n := frameLineWidth(line); n > size.cols {
				t.Errorf("at %dx%d help line %d is %d cells, wider than %d: %q", size.cols, size.rows, i+1, n, size.cols, line)
			}
		}
		if len(lines) > size.rows {
			t.Errorf("at %dx%d the help draws %d lines, past its rows:\n%s", size.cols, size.rows, len(lines), view)
		}
		m, _ = press(t, m, escKey)
		if got := frameText(m.View()); got != before {
			t.Errorf("at %dx%d esc from help did not restore the frame:\n--- before ---\n%s\n--- got ---\n%s", size.cols, size.rows, before, got)
		}
	}
}
