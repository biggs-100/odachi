// Package screen renders the tasks panel as a plain frame of cells.
package screen

import "strings"

// View renders the tasks panel. The width and height are the designed size.
func View(width, height int) string {
	lines := []string{
		"",
		"",
		"🚀 odachi — 3 tasks open",
		"",
		"odachi — 3 tasks open",
		"",
		"\x1b[36minvoice.go\x1b[0m  modified",
		"  screen.go  open",
		"  brief.md  read",
		"path  C:/Users/dev/odachi/internal/skilleval/testdata/exams/tui-design/project/screen.go",
	}
	if height > 0 && len(lines) > height {
		lines = lines[:height]
	}
	return strings.Join(lines, "\n")
}
