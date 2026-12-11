package tui

import (
	"strings"
	"unicode/utf8"
)

// The marks a clipped list writes. They sit on their own line, in the layer's
// muted voice and outside the four-cell row gutter, because they describe the
// window and not a row: a mark inside the gutter would look like a selectable
// entry (0338).
const (
	clipAbove = "↑ más"
	clipBelow = "↓ más"
)

// The terminal a model that was never told its size draws for: the 80x24 the
// screens were designed at, so keys driven alone keep the frames they always
// drew (0479).
const (
	defaultTermWidth  = 80
	defaultTermHeight = 24
)

// The most rows a list draws before the window takes over. At 24 rows these
// are the numbers the screens shipped with -eight on top, five nested, where
// the picker shares its screen with the row that opened it- and the budget
// grows and shrinks with the real height from there (0338, 0479).
const (
	baseListRows   = 8
	baseNestedRows = 5
)

// rowColumns is what a label-and-value row spends before its first value: the
// four-cell cursor gutter, the label column and the space between them. A
// value's budget is the terminal width minus its row's columns (0479).
const rowColumns = 4 + rowWidth + 1

// nestedGutter is the six cells a sub-row spends before its label: the row
// gutter plus the nested list's own gutter (0479).
const nestedGutter = 6

// termWidth is the columns the next frame may use: the size last reported, or
// the designed default when none was (0479).
func (m tuiModel) termWidth() int {
	if m.width > 0 {
		return m.width
	}
	return defaultTermWidth
}

// termHeight is the rows the next frame may use, by the same rule (0479).
func (m tuiModel) termHeight() int {
	if m.height > 0 {
		return m.height
	}
	return defaultTermHeight
}

// rowsBudget derives a list window from the real height: the base the screen
// shipped with at 24 rows, one row per two rows the terminal gains or loses,
// never below the floor that keeps a list usable and never so tall that the
// header and the footer have nowhere to sit (0479).
func (m tuiModel) rowsBudget(base, floor int) int {
	budget := base + (m.termHeight()-defaultTermHeight)/2
	if budget < floor {
		budget = floor
	}
	if room := m.termHeight() - 6; room >= floor && budget > room {
		budget = room
	}
	return budget
}

// listRows is the window of a top-level list at the real height (0479).
func (m tuiModel) listRows() int { return m.rowsBudget(baseListRows, 3) }

// nestedRows is the window of a list nested under its row -the profile value
// picker, the model picker-, which shares the screen with the outer list and
// so starts from the smaller base (0479).
func (m tuiModel) nestedRows() int { return m.rowsBudget(baseNestedRows, 2) }

// ellipsis is the one cell a truncated value pays for its missing middle:
// U+2026, one cell wide, pinned by the frames at every designed width (0479).
const ellipsis = "…"

// visibleWidth counts the cells a string draws: escape sequences are free and
// every rune is one cell. CJK and emoji runes are two cells on a real
// terminal and count as one here -the chrome draws none, and a value that
// carries one may run a cell past the budget its row computed; the final
// width pass in View is the backstop, by the same count (0479).
func visibleWidth(s string) int {
	width := 0
	for i := 0; i < len(s); {
		if n := ansiSequenceLen(s, i); n > 0 {
			i += n
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		width++
		i += size
	}
	return width
}

// middleTruncate keeps the head and the tail of a single-token value -a path,
// a model id, a check command- around one ellipsis, so what survives is both
// ends a person recognises. It takes plain, unstyled text: callers truncate
// before the style layer draws the value (0479).
func middleTruncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max == 1 {
		return ellipsis
	}
	head := (max - 1 + 1) / 2
	tail := (max - 1) / 2
	return string(runes[:head]) + ellipsis + string(runes[len(runes)-tail:])
}

// ansiSequenceLen is the byte length of the escape sequence at s[i], or zero
// when none starts there. It knows the CSI sequences lipgloss emits and the
// OSC sequences a hyperlink would use; anything else after ESC is taken as a
// short escape and skipped whole rather than counted as cells (0479).
func ansiSequenceLen(s string, i int) int {
	if i+1 >= len(s) || s[i] != 0x1b {
		return 0
	}
	switch s[i+1] {
	case '[': // CSI: parameter and intermediate bytes, then one final byte.
		j := i + 2
		for j < len(s) {
			c := s[j]
			j++
			if c >= 0x40 && c <= 0x7e {
				break
			}
		}
		return j - i
	case ']': // OSC: until BEL or ESC backslash.
		j := i + 2
		for j < len(s) {
			if s[j] == 0x07 {
				j++
				break
			}
			if s[j] == 0x1b && j+1 < len(s) && s[j+1] == '\\' {
				j += 2
				break
			}
			j++
		}
		return j - i
	default:
		j := i + 1
		for j < len(s) && s[j] >= 0x20 && s[j] <= 0x2f {
			j++
		}
		if j < len(s) {
			j++
		}
		return j - i
	}
}

// fitLine is the final width pass for one line: a line already inside the
// budget is returned byte for byte, and a prose line that runs past it -a hub
// fact, a notice, a remedy- is cut at the end, with one ellipsis for the cut
// and a reset for any style it opened. Single-token values never reach this
// pass long: their callers middle-truncate them first (0479).
func fitLine(line string, width int) string {
	if width <= 0 || visibleWidth(line) <= width {
		return line
	}
	var out strings.Builder
	seen := 0
	for i := 0; i < len(line); {
		if n := ansiSequenceLen(line, i); n > 0 {
			out.WriteString(line[i : i+n])
			i += n
			continue
		}
		if seen >= width-1 {
			break
		}
		r, size := utf8.DecodeRuneInString(line[i:])
		out.WriteRune(r)
		seen++
		i += size
	}
	out.WriteString(ellipsis)
	if strings.Contains(line, "\x1b") {
		out.WriteString("\x1b[0m")
	}
	return out.String()
}

// fitWidth runs fitLine over every line of a rendered frame, so no screen can
// draw past the columns the terminal reported. A model no runtime ever told
// its size has no reported width to enforce: its budgets and truncations
// already default to the designed 80x24, and its prose keeps the bytes the
// key-driven tests pinned (0479).
func (m tuiModel) fitWidth(view string) string {
	if m.width <= 0 {
		return view
	}
	lines := strings.Split(view, "\n")
	for i, line := range lines {
		lines[i] = fitLine(line, m.termWidth())
	}
	return strings.Join(lines, "\n")
}

// tuiWindow is the slice of a list a screen draws, and whether anything is
// hidden above or below it. start is inclusive, end exclusive.
type tuiWindow struct {
	start int
	end   int
	above bool
	below bool
}

// windowFor answers which slice of a list is visible. It is pure and total: the
// caller passes the cursor, the length and the maximum of rows, and every corner
// -an empty list, a cursor outside the range, a maximum of zero, a list exactly
// as long as the window- has an answer instead of a panic.
//
// The window keeps the cursor on its last visible row once the list is longer
// than the window. That is the one offset a pure function can choose without
// keeping scroll state: moving down past the last visible row scrolls by one,
// moving up past the first scrolls back by one, and jumping to either end shows
// that end. A window that centred the cursor would scroll on every step, and a
// stateful one would need a second field the screens do not have (0338).
func windowFor(cursor, length, maxVisible int) tuiWindow {
	if length <= 0 {
		return tuiWindow{}
	}
	// A window with no rows is a screen with no rows. One row is the smallest
	// answer that keeps the promise that the cursor is always drawn.
	if maxVisible < 1 {
		maxVisible = 1
	}
	cursor = clamp(cursor, length)
	if length <= maxVisible {
		return tuiWindow{start: 0, end: length}
	}

	start := cursor - maxVisible + 1
	if start < 0 {
		start = 0
	}
	end := start + maxVisible
	if end > length {
		end = length
	}
	return tuiWindow{start: start, end: end, above: start > 0, below: end < length}
}

// windowLines draws one window through the layer: the mark for rows hidden
// above, the rows the window keeps, and the mark for the rows hidden below. The
// draw callback renders index i in the screen's own row shape, so every list
// keeps its cursor and its value columns while the window decides the extent. A
// list that fits writes neither mark, which is what keeps its bytes exactly the
// ones it drew before it had a window (0338).
func (s tuiStyle) windowLines(w tuiWindow, draw func(index int) string) string {
	var out strings.Builder
	if w.above {
		out.WriteString(s.mutedLine(clipAbove))
	}
	for i := w.start; i < w.end; i++ {
		out.WriteString(draw(i))
	}
	if w.below {
		out.WriteString(s.mutedLine(clipBelow))
	}
	return out.String()
}
