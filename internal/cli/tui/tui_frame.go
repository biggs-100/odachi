package tui

import "strings"

// The shared chrome every screen draws inside (0490). A screen renders its
// header -title, and the folder under it when the wizard knows one-, its
// body and its curved key line; frame turns that one rendered string into
// chrome around body, so the tiers below are written once instead of once
// per screen:
//
//   - full, 24 rows and up -the height the screens were designed at-:
//     title, folder when there is one and a blank, the body, a blank and
//     the key line, exactly the bytes a screen drew before the frame existed.
//   - compact, below 24 rows: both blanks yield their rows to the body -
//     title and folder, the body, one key row- because at 20 rows a list is
//     worth more than the air around its frame. The folder stays: naming
//     the project, middle-truncated to the width, is what a narrow screen
//     is for (0479).
//   - tiny, at the smallest heights: the same two chrome rows stay, and the body is
//     clamped to what the terminal has left, keeping the cursor's row when
//     the cut would take it, so a degenerate size still draws its header
//     and its keys instead of scrolling them away.
//
// When the terminal reported its height the key line is pinned to the last
// row, with the surplus between body and keys left blank: in the alternate
// screen that is what a persistent status row means. A model no runtime
// told its size keeps the designed 80x24 tiers and draws no padding, so the
// key-driven frames keep their bytes (0479).
const fullChromeMinHeight = 24

// frame renders the screen it stands on inside the chrome. The help overlay
// replaces only the body: it is rendered by the same screen() the sections
// use, its own heading leads the body it brings, and the header and key line
// that stay standing are the underlying screen's -rendered from a copy with
// the overlay closed, so no second title or footer is written anywhere
// (0490).
func (m tuiModel) frame() string {
	header, body, footer := parseChrome(m.screen())
	if m.helpOpen {
		// body is what the help drew under its own heading; that heading
		// leads the body it replaces, under the chrome that stays standing.
		helpBody := append([]string{header[0], ""}, body...)
		under := m
		under.helpOpen = false
		header, _, footer = parseChrome(under.screen())
		body = helpBody
	}
	return m.composeChrome(header, body, footer)
}

// parseChrome splits one rendered screen into its header lines -title and
// folder, before the blank the header ends with-, the body between that
// blank and the blank above the keys, and the key line itself. Every screen
// ends with the layer's help line, so the split is total: a screen with no
// header blank keeps its first line as the title (0490).
func parseChrome(rendered string) (header, body []string, footer string) {
	lines := strings.Split(strings.TrimSuffix(rendered, "\n"), "\n")
	if len(lines) == 0 {
		return nil, nil, ""
	}
	footer = lines[len(lines)-1]
	lines = lines[:len(lines)-1]
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for at, line := range lines {
		if line == "" {
			return lines[:at], lines[at+1:], footer
		}
	}
	return lines[:1], lines[1:], footer
}

// composeChrome draws header, body and key line at the tier the reported
// height asks for, pinning the key line to the last row when the height is
// known and clamping the body when even the compact chrome plus the body
// the screen drew does not fit what is left (0490).
func (m tuiModel) composeChrome(header, body []string, footer string) string {
	title := ""
	if len(header) > 0 {
		title = header[0]
	}
	// One row and two rows are below every tier: the keys are the one row a
	// person must never lose, and the title is the next. A reported height
	// draws no trailing newline: height lines plus it would split into one
	// line more than the terminal has, and the renderer drops the title to
	// fit (0490).
	if m.height == 1 {
		return footer
	}
	if m.height == 2 {
		return title + "\n" + footer
	}

	full := m.termHeight() >= fullChromeMinHeight
	head := header
	chromeRows := len(head) + 1 // the key line
	if full {
		chromeRows += 2 // the blank under the header and the blank above the keys
	}
	if m.height > 0 {
		budget := m.height - chromeRows
		if budget < 0 {
			budget = 0
		}
		body = clampBody(body, budget)
	}

	lines := make([]string, 0, len(head)+len(body)+2)
	lines = append(lines, head...)
	if full {
		lines = append(lines, "")
	}
	lines = append(lines, body...)
	if full {
		lines = append(lines, "")
	}
	lines = append(lines, footer)

	if pad := m.height - len(lines); m.height > 0 && pad > 0 {
		// The surplus stands between the body and the keys: insert it just
		// above the key line, past the blank that separates them when the
		// tier draws one.
		at := len(lines) - 1
		if full {
			at--
		}
		blanks := make([]string, pad)
		lines = append(lines[:at], append(blanks, lines[at:]...)...)
	}
	if m.height > 0 {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines, "\n") + "\n"
}

// clampBody keeps the first budget body lines, and when the cut would take
// the row the cursor glyph stands on, that row takes the last kept place:
// at a degenerate size the facts above a list are worth less than the row
// the keys move (0490).
func clampBody(body []string, budget int) []string {
	if budget < 0 {
		budget = 0
	}
	if len(body) <= budget {
		return body
	}
	kept := append([]string(nil), body[:budget]...)
	if budget == 0 {
		return kept
	}
	for i, line := range body {
		if strings.Contains(line, cursorGlyph) {
			if i >= budget {
				kept[budget-1] = line
			}
			break
		}
	}
	return kept
}
