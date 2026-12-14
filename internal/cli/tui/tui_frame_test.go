package tui

import (
	"fmt"
	"slices"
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
			t.Run(fmt.Sprintf("%s/%dx%d", screen.name, size.cols, size.rows), func(t *testing.T) {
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

// TestParseChromeAnswersEveryDegenerateRenderWithoutPanicking: the split is
// total -an empty render, a footer alone, a title with no header blank and a
// render that opens with its blank line all answer instead of slicing past the
// lines that exist, and the header is never empty so the caller that reads
// header[0] is always safe (0490).
func TestParseChromeAnswersEveryDegenerateRenderWithoutPanicking(t *testing.T) {
	cases := []struct {
		name   string
		in     string
		header []string
		body   []string
		footer string
	}{
		{"empty render", "", []string{""}, nil, ""},
		{"one blank line", "\n", []string{""}, nil, ""},
		{"footer only", "keys\n", []string{""}, nil, "keys"},
		{"footer only without newline", "keys", []string{""}, nil, "keys"},
		{"title and keys, no blanks", "title\nkeys\n", []string{"title"}, nil, "keys"},
		{"trailing blank becomes the footer", "title\n\n", []string{"title"}, nil, ""},
		{"a blank opens the render", "\nbody\n\nkeys\n", []string{""}, []string{"body"}, "keys"},
		{"two blanks then keys", "\n\nkeys\n", []string{""}, nil, "keys"},
		{"body with no title then keys", "\nbody\nkeys\n", []string{""}, []string{"body"}, "keys"},
		{"a screen", "title\n\nbody one\nbody two\n\nkeys\n", []string{"title"}, []string{"body one", "body two"}, "keys"},
		{"title folder and body", "title\nfolder\n\nbody\n\nkeys\n", []string{"title", "folder"}, []string{"body"}, "keys"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			header, body, footer := parseChrome(c.in)
			if len(header) == 0 {
				t.Fatalf("parseChrome(%q) answered an empty header; the caller reads header[0]", c.in)
			}
			if !slices.Equal(header, c.header) {
				t.Errorf("header = %q, want %q", header, c.header)
			}
			if len(body) != len(c.body) || (len(c.body) > 0 && !slices.Equal(body, c.body)) {
				t.Errorf("body = %q, want %q", body, c.body)
			}
			if footer != c.footer {
				t.Errorf("footer = %q, want %q", footer, c.footer)
			}
		})
	}
}

// FuzzParseChromeNeverPanics: the split is total for any render, not only the
// screens this tree happens to draw. The seeds carry the degenerate shapes and
// the invariant is the one frame() relies on: the header is never empty, so
// header[0] is always safe (0490).
func FuzzParseChromeNeverPanics(f *testing.F) {
	for _, seed := range []string{"", "\n", "keys", "keys\n", "title\nkeys\n", "\n\nkeys\n", "\nbody\n\nkeys\n", "title\n\nbody\n\nkeys\n"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, rendered string) {
		header, _, _ := parseChrome(rendered)
		if len(header) == 0 {
			t.Fatalf("parseChrome(%q) answered an empty header", rendered)
		}
	})
}

// TestClampBodyAnswersEveryBudget: no budget, a negative one and a budget
// that already fits all answer without indexing the body they were given
// (0490).
func TestClampBodyAnswersEveryBudget(t *testing.T) {
	body := []string{"fact", "  " + cursorGlyph + " row", "tail"}
	cases := []struct {
		name   string
		budget int
		want   []string
	}{
		{"negative budget keeps nothing", -2, nil},
		{"zero budget keeps nothing", 0, nil},
		{"one row keeps the cursor row", 1, []string{body[1]}},
		{"fits untouched", 3, body},
		{"room to spare untouched", 9, body},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := clampBody(body, c.budget); !slices.Equal(got, c.want) && (len(got) != 0 || len(c.want) != 0) {
				t.Errorf("clampBody(_, %d) = %q, want %q", c.budget, got, c.want)
			}
		})
	}
}

// TestTUIChromeAtOneTwoAndThreeRows: below every tier the frame still answers
// in exactly the rows the terminal has -at one row the keys alone, at two the
// title over them, at three the one body row the cursor stands on, or the
// folder when the header itself takes the rows. It runs on the hub and on the
// dense models screen, where the body is longer than the rows left and the
// clamp is what keeps the cursor's row (0490).
func TestTUIChromeAtOneTwoAndThreeRows(t *testing.T) {
	plainTUI(t)

	screens := []struct {
		name   string
		downs  int
		footer string
	}{
		{"hub", 0, "  ↑↓ elegir"},
		{"models", 2, "  enter cambiar"},
	}
	for _, screen := range screens {
		for _, cols := range []int{80, 40} {
			for _, rows := range []int{1, 2, 3} {
				t.Run(fmt.Sprintf("%s/%dx%d", screen.name, cols, rows), func(t *testing.T) {
					m := hubScreenAt(t, wizard(), screen.downs, cols, rows)
					got := frameText(m.View())
					lines := strings.Split(got, "\n")
					if len(lines) != rows {
						t.Fatalf("the frame draws %d lines at %d rows, want exactly the rows it has:\n%s", len(lines), rows, got)
					}
					for i, line := range lines {
						if n := frameLineWidth(line); n > cols {
							t.Errorf("line %d is %d cells, wider than %d: %q", i+1, n, cols, line)
						}
					}
					if last := lines[len(lines)-1]; !strings.HasPrefix(last, screen.footer) {
						t.Errorf("the footer is not the last row, last line is %q:\n%s", last, got)
					}
					switch rows {
					case 1:
						if n := strings.Count(got, cursorGlyph); n != 0 {
							t.Errorf("at one row the keys alone stand, cursor drawn %d times:\n%s", n, got)
						}
					case 2:
						if !strings.HasPrefix(lines[0], "odachi 9.9.9 · ") {
							t.Errorf("at two rows the title is lost:\n%s", got)
						}
					case 3:
						if !strings.HasPrefix(lines[0], "odachi 9.9.9 · ") {
							t.Errorf("at three rows the title is lost:\n%s", got)
						}
						if n := strings.Count(got, cursorGlyph); n != 1 {
							t.Errorf("at three rows the cursor row is not the one body row kept:\n%s", got)
						}
					}
				})
			}
		}
	}

	// With a folder named, title and folder take two of three rows and the
	// body yields entirely: budget zero, no panic, chrome standing.
	t.Run("80x3 with a folder keeps title folder and keys", func(t *testing.T) {
		m := hubScreenAt(t, wizard(), 0, 80, 3)
		m.dir = "proyecto"
		got := frameText(m.View())
		lines := strings.Split(got, "\n")
		if len(lines) != 3 {
			t.Fatalf("the frame draws %d lines at 3 rows:\n%s", len(lines), got)
		}
		if lines[1] != "proyecto" {
			t.Errorf("the folder row is %q, want it standing at three rows:\n%s", lines[1], got)
		}
		if n := strings.Count(got, cursorGlyph); n != 0 {
			t.Errorf("with the folder standing no body row fits, cursor drawn %d times:\n%s", n, got)
		}
	})
}
