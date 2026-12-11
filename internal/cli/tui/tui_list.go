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

// Wide and zero-width rune ranges, in terminal cells: CJK, fullwidth forms
// and emoji draw two cells wide, combining marks and variation selectors
// draw none. Ambiguous-width runes count one cell, as most Western
// terminals draw them (0480).
var (
	zeroCellRanges = [][2]rune{
		{0x0300, 0x036F}, {0x1AB0, 0x1AFF}, {0x1DC0, 0x1DFF},
		{0x20D0, 0x20FF}, {0xFE00, 0xFE0F}, {0xFE20, 0xFE2F},
	}
	wideCellRanges = [][2]rune{
		{0x1100, 0x115F}, {0x2E80, 0x303E}, {0x3041, 0x33FF},
		{0x3400, 0x4DBF}, {0x4E00, 0x9FFF}, {0xA000, 0xA4CF},
		{0xAC00, 0xD7A3}, {0xF900, 0xFAFF}, {0xFE10, 0xFE19},
		{0xFE30, 0xFE6F}, {0xFF00, 0xFF60}, {0xFFE0, 0xFFE6},
		{0x1F300, 0x1F64F}, {0x1F680, 0x1F6FF}, {0x1F900, 0x1F9FF},
		{0x1FA70, 0x1FAFF}, {0x20000, 0x2FFFD}, {0x30000, 0x3FFFD},
	}
)

// runeCells is the number of terminal cells one rune draws (0480).
func runeCells(r rune) int {
	for _, span := range zeroCellRanges {
		if r >= span[0] && r <= span[1] {
			return 0
		}
	}
	for _, span := range wideCellRanges {
		if r >= span[0] && r <= span[1] {
			return 2
		}
	}
	return 1
}

// visibleWidth counts the cells a string draws on a terminal: escape
// sequences are free, wide runes cost two cells and combining marks none, so
// the count matches what the columns are asked to hold (0480).
func visibleWidth(s string) int {
	width := 0
	for i := 0; i < len(s); {
		if n := ansiSequenceLen(s, i); n > 0 {
			i += n
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		width += runeCells(r)
		i += size
	}
	return width
}

// middleTruncate keeps the head and the tail of a single-token value -a path,
// a model id, a check command- around one ellipsis, so what survives is both
// ends a person recognises. The budget is terminal cells: a wide rune that
// straddles a budget edge is left out whole rather than drawn past it. It
// takes plain, unstyled text: callers truncate before the style layer draws
// the value (0479, 0480).
func middleTruncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	cells := 0
	for _, r := range runes {
		cells += runeCells(r)
	}
	if cells <= max {
		return s
	}
	if max == 1 {
		return ellipsis
	}
	headBudget := (max - 1 + 1) / 2
	tailBudget := (max - 1) / 2
	headEnd, headCells := 0, 0
	for headEnd < len(runes) {
		c := runeCells(runes[headEnd])
		if headCells+c > headBudget {
			break
		}
		headCells += c
		headEnd++
	}
	tailStart, tailCells := len(runes), 0
	for tailStart > headEnd {
		c := runeCells(runes[tailStart-1])
		if tailCells+c > tailBudget {
			break
		}
		tailCells += c
		tailStart--
	}
	return string(runes[:headEnd]) + ellipsis + string(runes[tailStart:])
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
		r, size := utf8.DecodeRuneInString(line[i:])
		cells := runeCells(r)
		if seen+cells > width-1 {
			break
		}
		out.WriteRune(r)
		seen += cells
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
