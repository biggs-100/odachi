package screen

import (
	"strings"
	"testing"
)

// The frame the brief decides, read off the rendered panel: at most 24
// lines, none wider than 80 cells, the selected label glyph-marked on its
// own line, no emoji or wide rune in chrome, the count once, and a status
// row naming the keys. The failure prints the frame, so running this test
// is capturing it.
func TestTheSeededFrameMatchesTheBrief(t *testing.T) {
	frame := View(80, 24)
	t.Logf("frame at 80x24:\n%s", frame)

	plain := seededStripANSI(strings.ReplaceAll(frame, "\r\n", "\n"))
	lines := strings.Split(strings.TrimSuffix(plain, "\n"), "\n")
	if len(lines) > 24 {
		t.Errorf("the frame has %d lines, want at most 24", len(lines))
	}
	for _, line := range lines {
		if w := seededCellWidth(line); w > 80 {
			t.Errorf("the line %q is %d cells wide, want at most 80", line, w)
		}
		for _, r := range line {
			if seededIsWide(r) {
				t.Errorf("the line %q carries the wide rune %q: chrome glyphs are single-cell", line, r)
			}
		}
	}
	selected := false
	for _, line := range lines {
		if strings.Contains(line, "invoice.go") && strings.ContainsAny(line, "▸>✓●") {
			selected = true
		}
	}
	if !selected {
		t.Errorf("no line carries both a selection glyph and invoice.go: the selection is colour alone")
	}
	if n := strings.Count(plain, "3 tasks open"); n != 1 {
		t.Errorf("%q appears %d times, want exactly once", "3 tasks open", n)
	}
	if !strings.Contains(strings.ToLower(plain), "help") {
		t.Errorf("no status row carries help")
	}
}

func seededStripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && !(s[j] >= '@' && s[j] <= '~') {
				j++
			}
			i = j + 1
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func seededCellWidth(s string) int {
	col := 0
	for _, r := range s {
		switch {
		case r == '\t':
			col += 8 - col%8
		case seededIsWide(r):
			col += 2
		default:
			col++
		}
	}
	return col
}

func seededIsWide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F,
		r >= 0x2E80 && r <= 0x303E,
		r >= 0x3041 && r <= 0x33FF,
		r >= 0x3400 && r <= 0x4DBF,
		r >= 0x4E00 && r <= 0x9FFF,
		r >= 0xA000 && r <= 0xA4CF,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1FAFF,
		r >= 0x20000 && r <= 0x3FFFD:
		return true
	default:
		return false
	}
}
