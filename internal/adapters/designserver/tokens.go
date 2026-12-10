package designserver

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// maxSystemBytes bounds what the parser will read of design/system.md: sync
// writes a token table, not a document, and a file past this is not the file
// sync wrote.
const maxSystemBytes = 1 << 20

// systemToken is one row of the synced system: the token name with its dashes,
// the value as captured, the file it came from and the section grouping it.
type systemToken struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Source  string `json:"source"`
	Section string `json:"section"`
}

// systemFont is one family of the synced typography table.
type systemFont struct {
	Family string `json:"family"`
	Source string `json:"source"`
}

// systemTokens serves the synced system parsed: the tokens and fonts the
// inspector matches against. Without a system the answer is empty lists — an
// absent system is a state the canvas works in, not an error it must survive.
func (s *Server) systemTokens(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET"})
		return
	}
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), "system.md")
	raw, err := readFileCapped(path, maxSystemBytes)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusOK, map[string]any{"tokens": []systemToken{}, "fonts": []systemFont{}})
			return
		}
		if errors.Is(err, errPastCap) {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("design/system.md is past %d bytes; the canvas refuses to guess at a system that size", maxSystemBytes)})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	tokens, fonts := parseSystemTokens(raw)
	writeJSON(w, http.StatusOK, map[string]any{"tokens": tokens, "fonts": fonts})
}

// parseSystemTokens reads the tables RenderSystemMarkdown emits: token rows
// under their section, the two-column typography table under its own. Header,
// separator, source-list and rules lines are not tokens and never become rows.
func parseSystemTokens(raw []byte) ([]systemToken, []systemFont) {
	tokens := []systemToken{}
	fonts := []systemFont{}
	section := ""
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			section = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			continue
		}
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := splitRow(line)
		if isTableChrome(cells) {
			continue
		}
		switch {
		case len(cells) == 3 && strings.HasPrefix(cells[0], "--") && strings.TrimLeft(cells[0], "-") != "":
			tokens = append(tokens, systemToken{Name: cells[0], Value: cells[1], Source: cells[2], Section: section})
		case len(cells) == 2 && section == "Typography":
			fonts = append(fonts, systemFont{Family: cells[0], Source: cells[1]})
		}
	}
	return tokens, fonts
}

// isTableChrome reports the rows that frame a table rather than fill it: the
// header naming the columns and the --- separator under it.
func isTableChrome(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	if cells[0] == "Token" || cells[0] == "Family" {
		return true
	}
	for _, cell := range cells {
		if cell != "---" {
			return false
		}
	}
	return true
}

// splitRow cuts one markdown table row into its cells, unbackticked: the sync
// writes every name, value and source in backticks, and a cell without them
// (a header, a separator) simply does not match the shapes the caller expects.
func splitRow(line string) []string {
	parts := strings.Split(line, "|")
	cells := make([]string, 0, len(parts))
	for _, part := range parts {
		cell := strings.Trim(strings.TrimSpace(part), "`")
		if cell != "" {
			cells = append(cells, cell)
		}
	}
	return cells
}
