package tui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/review"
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

// frameLineWidth is a frame line's width in cells. The frames are captured
// with the Ascii colour profile, so the text carries no escape codes and one
// rune is one cell for every glyph these screens draw (0479).
func frameLineWidth(line string) int {
	return utf8.RuneCountInString(line)
}

// assertSizedFrame pins the size invariants a frame owes its terminal: no line
// wider than the columns asked for, no more lines than the rows asked for, the
// footer still on the screen, and the one cursor the screen draws today still
// drawn exactly once (0479).
func assertSizedFrame(t *testing.T, got string, cols, rows int, footer string) {
	t.Helper()
	lines := strings.Split(got, "\n")
	for i, line := range lines {
		if n := frameLineWidth(line); n > cols {
			t.Errorf("line %d is %d cells, wider than %d: %q", i+1, n, cols, line)
		}
	}
	if len(lines) > rows {
		t.Errorf("the frame draws %d lines at %d rows, so the footer scrolls away:\n%s", len(lines), rows, got)
	}
	if !strings.Contains(got, footer) {
		t.Errorf("the frame lost its footer %q:\n%s", footer, got)
	}
	if got := strings.Count(got, cursorGlyph); got != 1 {
		t.Errorf("the frame draws the cursor %d times, want the one its screen draws today", got)
	}
}

// TestTUIMiddleTruncateKeepsBothEndsAroundOneEllipsis: the cut a long path,
// id or command earns keeps the head and the tail a person recognises, costs
// exactly one cell for the ellipsis, and leaves a value that already fits -
// and every smaller budget- untouched or answered (0479).
func TestTUIMiddleTruncateKeepsBothEndsAroundOneEllipsis(t *testing.T) {
	cases := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"fits", "abc", 5, "abc"},
		{"exactly fits", "abcde", 5, "abcde"},
		{"empty", "", 5, ""},
		{"no budget", "abc", 0, ""},
		{"one cell is the ellipsis", "abcdefghij", 1, "…"},
		{"two cells keep the head", "abcdefghij", 2, "a…"},
		{"odd budget", "abcdefghij", 5, "ab…ij"},
		{"even budget", "abcdefghij", 6, "abc…ij"},
		{"runes not bytes", "áéíóú", 3, "á…ú"},
		{"a path keeps its tail", `C:\muy\largo\proyecto\subcarpeta`, 11, `C:\mu…rpeta`},
		{"wide runes count two cells", `C:\项目\子目录\目的地长路径`, 12, `C:\项…路径`},
		{"a wide rune at the budget edge is left out whole", "ab项目cd", 6, "ab…cd"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := middleTruncate(c.in, c.max); got != c.want {
				t.Errorf("middleTruncate(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
			}
		})
	}
}

// TestTUIFitLineCutsProseAtTheEndAndLeavesFittingLinesAlone: the final width
// pass is for sentences -hub facts, notices-, so it cuts at the end with one
// ellipsis, never in the middle, and a styled line keeps its escapes and gets
// a reset for the style the cut abandons (0479).
func TestTUIFitLineCutsProseAtTheEndAndLeavesFittingLinesAlone(t *testing.T) {
	const prose = "  ! una frase muy larga que no cabe en la terminal"
	if got := fitLine(prose, len(prose)); got != prose {
		t.Errorf("a fitting line changed: %q", got)
	}
	cut := fitLine(prose, 10)
	if n := visibleWidth(cut); n != 10 {
		t.Errorf("the cut line is %d cells, want 10: %q", n, cut)
	}
	if !strings.HasSuffix(cut, "…") || !strings.HasPrefix(cut, "  ! una f") {
		t.Errorf("the cut is not an end cut with one ellipsis: %q", cut)
	}
	styled := fitLine("\x1b[31mabcdef\x1b[0m", 4)
	if n := visibleWidth(styled); n != 4 {
		t.Errorf("the styled cut line is %d cells, want 4: %q", n, styled)
	}
	if !strings.Contains(styled, "\x1b[31m") || !strings.HasSuffix(styled, "…\x1b[0m") {
		t.Errorf("the styled cut lost its escape or its reset: %q", styled)
	}
}

// TestTUIWidthCountsTerminalCellsNotRunes: a terminal draws CJK and emoji
// in two cells and combining marks in none, so the width every truncation
// promises is counted in cells, not runes (0480).
func TestTUIWidthCountsTerminalCellsNotRunes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"ascii", "abc", 3},
		{"wide path", `a项目\e`, 7},
		{"emoji", "🚀a", 3},
		{"combining mark", "e\u0301x", 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if n := visibleWidth(c.in); n != c.want {
				t.Errorf("visibleWidth(%q) = %d cells, want %d", c.in, n, c.want)
			}
		})
	}
	if got := fitLine("通知abcde", 6); got != "通知a…" {
		t.Errorf("fitLine on CJK prose = %q, want %q", got, "通知a…")
	}
}

// TestTUIFramesSaveEveryHubScreenAtEveryDesignedSize saves, and then compares
// against, the frame each hub screen draws at 180x50, 120x30, 80x24 and 60x20
// (0479). The model consumes tea.WindowSizeMsg, and every saved frame carries
// the size invariants: a line wider than its columns, a footer lost to the
// rows, or a cursor gone fails the test at that size.
func TestTUIFramesSaveEveryHubScreenAtEveryDesignedSize(t *testing.T) {
	plainTUI(t)

	screens := []struct {
		name   string
		downs  int
		state  func() tuiState
		footer string
	}{
		{"hub", 0, wizard, "↑↓ elegir · enter abrir · q salir · ? ayuda"},
		{"profile", 1, wizard, "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda"},
		{"models", 2, wizard, "enter cambiar · esc volver · al aplicar · ? ayuda"},
		{"limits", 3, limitedState, "enter cambiar · esc volver · al aplicar · ? ayuda"},
		{"checks", 4, checkedState, "enter editar · esc volver · al aplicar · ? ayuda"},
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
				assertSizedFrame(t, frameText(m.View()), size.cols, size.rows, screen.footer)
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

// hubScreenAt drives a fresh model into the hub screen `downs` rows down at
// the size asked for, the same walk the saved frames take (0479).
func hubScreenAt(t *testing.T, state tuiState, downs, cols, rows int) tuiModel {
	t.Helper()
	m := newTUIModel(state)
	m.run = &fakeRun{}
	msgs := make([]tea.Msg, 0, downs+3)
	for i := 0; i < downs; i++ {
		msgs = append(msgs, tea.KeyMsg{Type: tea.KeyDown})
	}
	if downs > 0 {
		msgs = append(msgs, tea.KeyMsg{Type: tea.KeyEnter}, catalogMsg{})
	}
	msgs = append(msgs, tea.WindowSizeMsg{Width: cols, Height: rows})
	return frameAfter(t, m, msgs...)
}

// TestTUILongValuesMiddleTruncateAtNarrowWidth: the saved fixtures carry only
// short values -"(ninguno)", a check with no command on its row-, so they
// cannot prove what happens to a real long path, model id or check command at
// 60 columns. This probe carries those long values and asks for the middle
// cut: head and tail survive around one ellipsis, the whole value does not,
// and no line passes the width (0479).
func TestTUILongValuesMiddleTruncateAtNarrowWidth(t *testing.T) {
	plainTUI(t)

	t.Run("models ids and the header path", func(t *testing.T) {
		longModel := "proveedora-muy-larga/modelo-de-prueba-extremadamente-largo-con-variante#variante-muy-larga"
		longPath := `C:\Users\alguien\Desktop\dev\proyecto-con-un-nombre-extremadamente-largo-para-probar-el-truncado\subcarpeta`
		in := wizard()
		in.Verify = longModel
		in.ClientModels = map[string]string{
			persona.SelectionOpenCode: "opencode/modelo-cliente-tambien-extremadamente-largo-1234567890",
			persona.SelectionClaude:   "claude/modelo-cliente-tambien-extremadamente-largo-1234567890",
		}
		m := hubScreenAt(t, in, 2, 60, 20)
		m.dir = longPath

		got := frameText(m.View())
		assertSizedFrame(t, got, 60, 20, "enter cambiar · esc volver · al aplicar · ? ayuda")
		for _, want := range []string{"…", "proveedora-muy-larga", "variante-muy-larga", `C:\Users\alguien`, "subcarpeta"} {
			if !strings.Contains(got, want) {
				t.Errorf("the narrow frame lost %q of a middle-truncated value:\n%s", want, got)
			}
		}
		for _, whole := range []string{longModel, longPath} {
			if strings.Contains(got, whole) {
				t.Errorf("the long value %q was drawn whole past 60 columns:\n%s", whole, got)
			}
		}
	})

	t.Run("a CJK header path is measured in terminal cells", func(t *testing.T) {
		in := wizard()
		m := hubScreenAt(t, in, 2, 60, 20)
		m.dir = strings.Repeat("项目", 30) // 60 runes, 120 terminal cells

		got := frameText(m.View())
		want := strings.Repeat("项目", 7) + "项" + "…" + strings.Repeat("项目", 7) // 15 + 14 wide runes = 59 cells
		if !strings.Contains(got, want) {
			t.Errorf("the CJK path was not cut by terminal cells to %q:\n%s", want, got)
		}
	})

	t.Run("an open check name command and remedy", func(t *testing.T) {
		longName := "revision-extremadamente-larga-de-todos-los-archivos"
		longCommand := "go test ./internal/... -run TestUnaPruebaExtremadamenteLarga -count=1"
		longRemedy := "corrige todos los hallazgos que la herramienta encuentre en el camino"
		in := checkedState()
		in.Checks = []review.Check{{
			Name: longName, Command: longCommand, Severity: review.Critical, Remedy: longRemedy,
		}}
		m := hubScreenAt(t, in, 4, 60, 20)
		m = frameAfter(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // open the check's fields

		got := frameText(m.View())
		assertSizedFrame(t, got, 60, 20, "↑↓ campo · enter editar · esc cerrar")
		for _, want := range []string{"…", "revision-extremadamente", "go test ./internal/", "-count=1"} {
			if !strings.Contains(got, want) {
				t.Errorf("the narrow frame lost %q of a middle-truncated value:\n%s", want, got)
			}
		}
		for _, whole := range []string{longName, longCommand, longRemedy} {
			if strings.Contains(got, whole) {
				t.Errorf("the long value %q was drawn whole past 60 columns:\n%s", whole, got)
			}
		}
	})
}

// TestTUIListsGrowWithHeightAndKeepFooterAt20Rows: a list longer than any
// window proves the height budget moves both ways -more rows drawn at 50 than
// at 24, fewer at 20 but never below a usable floor-, with the footer and the
// cursor alive at every height (0479).
func TestTUIListsGrowWithHeightAndKeepFooterAt20Rows(t *testing.T) {
	plainTUI(t)

	in := wizard()
	in.Axes = axesForTest(30)
	const footer = "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda"
	countAt := func(cols, rows int) (string, int) {
		m := newTUIModel(in)
		m.run = &fakeRun{}
		m.step = stepProfile
		m = frameAfter(t, m, tea.WindowSizeMsg{Width: cols, Height: rows})
		got := frameText(m.View())
		assertSizedFrame(t, got, cols, rows, footer)
		return got, strings.Count(got, "eje-")
	}

	_, at24 := countAt(80, 24)
	got50, at50 := countAt(180, 50)
	_, at20 := countAt(60, 20)

	if at50 <= at24 {
		t.Errorf("at 50 rows the list draws %d rows, no more than the %d at 24:\n%s", at50, at24, got50)
	}
	if at20 >= at24 {
		t.Errorf("at 20 rows the list draws %d rows, no fewer than the %d at 24", at20, at24)
	}
	if at20 < 2 {
		t.Errorf("at 20 rows the list draws %d rows, below a usable floor", at20)
	}
}

// TestTUITerminalResizeKeepsNavigationAndEditing: the terminal reports a new
// size mid-run -180x50 down to 60x20 and back- and the keys keep meaning what
// they meant: j/k move, enter opens, esc closes, and a buffer being edited
// survives the resize whole (0479).
func TestTUITerminalResizeKeepsNavigationAndEditing(t *testing.T) {
	plainTUI(t)

	in := wizard()
	in.Axes = axesForTest(30)
	m := newTUIModel(in)
	m.run = &fakeRun{}
	m.step = stepProfile

	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 180, Height: 50})
	wide := frameText(m.View())
	assertSizedFrame(t, wide, 180, 50, "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda")
	wideRows := strings.Count(wide, "eje-")

	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	narrow := frameText(m.View())
	assertSizedFrame(t, narrow, 60, 20, "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda")
	if got := strings.Count(narrow, "eje-"); got >= wideRows {
		t.Errorf("shrinking to 20 rows drew %d list rows, no fewer than the %d at 50:\n%s", got, wideRows, narrow)
	}

	m, _ = press(t, m, jKey)
	if m.profileCursor != 1 {
		t.Fatalf("j after the resize left profileCursor = %d, want 1", m.profileCursor)
	}
	m, _ = press(t, m, kKey)
	if m.profileCursor != 0 {
		t.Fatalf("k after the resize left profileCursor = %d, want 0", m.profileCursor)
	}
	m, _ = press(t, m, enterKey)
	if !m.picking {
		t.Fatal("enter after the resize did not open the value picker")
	}
	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 180, Height: 50})
	m, _ = press(t, m, escKey)
	if m.picking {
		t.Fatal("esc after the resize back did not close the value picker")
	}
	if got := frameText(m.View()); got != wide {
		t.Errorf("the frame after resizing back differs from the wide frame:\n--- wide ---\n%s\n--- back ---\n%s", wide, got)
	}

	// Editing survives a resize in the middle of the buffer.
	m, _ = press(t, m, escKey) // profile -> hub
	if m.step != stepState {
		t.Fatalf("esc from profile landed on step %d, want the hub", m.step)
	}
	m, _ = press(t, m, jKey)
	m, _ = press(t, m, jKey)
	m, _ = press(t, m, enterKey) // hub -> models
	if m.step != stepModels {
		t.Fatalf("step = %d, want the models section", m.step)
	}
	m, _ = press(t, m, enterKey) // verifier row -> editor, no catalog to pick from
	if !m.editing {
		t.Fatal("enter on the verifier row did not open the editor")
	}
	m = typeModel(t, m, "a/one")
	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	if m.buffer != "a/one" {
		t.Fatalf("the resize changed the buffer to %q, want a/one", m.buffer)
	}
	editing := frameText(m.View())
	assertSizedFrame(t, editing, 60, 20, "escribir · enter cambiar · esc volver")
	if !strings.Contains(editing, "a/one_") {
		t.Errorf("the editor lost its buffer or its cursor at 60 columns:\n%s", editing)
	}
	m, _ = press(t, m, enterKey)
	if m.editing {
		t.Fatal("enter after the resize did not keep the edited value")
	}
	if got := m.modelPending[modelVerifier]; got != "a/one" {
		t.Fatalf("pending verifier = %q, want a/one", got)
	}
	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 180, Height: 50})
	if view := frameText(m.View()); !strings.Contains(view, "a/one") {
		t.Errorf("the kept value is not drawn after resizing back:\n%s", view)
	}
	m, _ = press(t, m, escKey)
	if m.step != stepState {
		t.Fatalf("esc from models landed on step %d, want the hub", m.step)
	}
}

// TestTUIEditorAtSixtyColumnsFitsWithTheCursorHomeAndInTheMiddle: with the
// editor open on a long value at 60 columns, Home draws the cursor at the
// start -a rune typed there lands there- and the cursor back in the middle
// still leaves every frame line inside the width (0481).
func TestTUIEditorAtSixtyColumnsFitsWithTheCursorHomeAndInTheMiddle(t *testing.T) {
	plainTUI(t)

	long := "provider/" + strings.Repeat("modelo-largo-", 6)
	in := wizard()
	in.Verify = long
	m := toModels(t, newTUIModel(in))
	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	m, _ = press(t, m, enterKey) // verifier row -> editor on the long value
	if !m.editing {
		t.Fatal("editing = false, want the line editor open")
	}

	m, _ = press(t, m, homeKey)
	if view := frameText(m.View()); !strings.Contains(view, "_provider/") {
		t.Errorf("home did not draw the cursor at the start of the long value:\n%s", view)
	}
	m = typeModel(t, m, "z")
	if m.buffer != "z"+long {
		t.Fatalf("buffer = %q, want the rune inserted at the home cursor", m.buffer)
	}
	assertSizedFrame(t, frameText(m.View()), 60, 20, "escribir · enter cambiar · esc volver")

	m, _ = press(t, m, endKey)
	for i := 0; i < 5; i++ {
		m, _ = press(t, m, leftKey)
	}
	if m.buffer != "z"+long {
		t.Fatalf("buffer = %q, want cursor moves at the end to leave the text alone", m.buffer)
	}
	assertSizedFrame(t, frameText(m.View()), 60, 20, "escribir · enter cambiar · esc volver")
}
