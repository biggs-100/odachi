package recall

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/biggs-100/odachi/internal/domain/layout"
)

// DefaultSearchLimit is the most hits a plain `odachi recall <query>` prints.
const DefaultSearchLimit = 10

const (
	excerptLimit     = 160
	spotLineLimit    = 300
	spotContextLines = 4
)

// Hit is one compact search result: where the match lives and the clipped line.
type Hit struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Excerpt string `json:"excerpt"`
}

// Spot is the bounded drill-down window around one line.
type Spot struct {
	Path  string   `json:"path"`
	Line  int      `json:"line"`
	Start int      `json:"start"`
	End   int      `json:"end"`
	Lines []string `json:"lines"`
}

type source struct {
	kind string
	rel  string
}

func runSearch(opts Options, files Files) Result {
	query := strings.TrimSpace(opts.Query)
	terms := strings.Fields(strings.ToLower(query))
	limit := opts.Limit
	if limit <= 0 {
		limit = DefaultSearchLimit
	}

	sources, err := searchSources(opts.Dir, files)
	if err != nil {
		return blocked(oneLine(err.Error()))
	}
	var hits []Hit
	total := 0
	for _, src := range sources {
		full := filepath.Join(opts.Dir, filepath.FromSlash(src.rel))
		data, err := files.Read(full)
		if err != nil {
			return blocked("could not read " + src.rel + ": " + oneLine(err.Error()))
		}
		for index, line := range splitLines(string(data)) {
			if !matchesAll(line, terms) {
				continue
			}
			total++
			if len(hits) < limit {
				hits = append(hits, Hit{
					Kind:    src.kind,
					Path:    src.rel,
					Line:    index + 1,
					Excerpt: excerpt(line),
				})
			}
		}
	}

	if total == 0 {
		message := fmt.Sprintf("no hits for %q", query)
		return Result{Code: CodeOK, Message: message, Lines: []string{message}, Query: query}
	}

	lines := make([]string, 0, len(hits)+1)
	for _, hit := range hits {
		lines = append(lines, fmt.Sprintf("%s:%d · %s · %s", hit.Path, hit.Line, hit.Kind, hit.Excerpt))
	}
	truncated := total > len(hits)
	message := fmt.Sprintf("%d hits for %q", len(hits), query)
	if truncated {
		lines = append(lines, fmt.Sprintf("showing %d of %d hits; refine the query or raise --limit %d", len(hits), total, limit))
		message = fmt.Sprintf("%d of %d hits for %q", len(hits), total, query)
	}
	return Result{
		Code: CodeOK, Message: message, Lines: lines,
		Query: query, Hits: hits, Truncated: truncated,
	}
}

func searchSources(dir string, files Files) ([]source, error) {
	var sources []source
	for _, named := range []source{{"brief", "brief.md"}, {"changelog", "CHANGELOG.md"}} {
		exists, err := files.Exists(filepath.Join(dir, filepath.FromSlash(named.rel)))
		if err != nil {
			return nil, fmt.Errorf("could not check %s: %s", named.rel, oneLine(err.Error()))
		}
		if exists {
			sources = append(sources, named)
		}
	}
	names, err := files.List(filepath.Join(dir, filepath.FromSlash(layout.Tasks)))
	if err != nil {
		return nil, fmt.Errorf("could not list %s: %s", layout.Tasks, oneLine(err.Error()))
	}
	for _, name := range names {
		if strings.EqualFold(filepath.Ext(name), ".md") {
			sources = append(sources, source{"task", layout.Tasks + "/" + name})
		}
	}
	rels, err := memoryFiles(dir, files)
	if err != nil {
		return nil, err
	}
	for _, rel := range rels {
		sources = append(sources, source{"memory", rel})
	}
	return sources, nil
}

func memoryFiles(dir string, files Files) ([]string, error) {
	root := filepath.Join(dir, filepath.FromSlash(layout.Memory))
	var rels []string
	var walk func(full, rel string, depth int) error
	walk = func(full, rel string, depth int) error {
		if depth > 4 {
			return nil
		}
		names, err := files.List(full)
		if err != nil {
			return fmt.Errorf("could not list %s: %s", rel, oneLine(err.Error()))
		}
		for _, name := range names {
			childFull := filepath.Join(full, name)
			childRel := rel + "/" + name
			isDir, err := files.IsDir(childFull)
			if err != nil {
				return fmt.Errorf("could not check %s: %s", childRel, oneLine(err.Error()))
			}
			if isDir {
				if err := walk(childFull, childRel, depth+1); err != nil {
					return err
				}
				continue
			}
			if strings.EqualFold(filepath.Ext(name), ".md") {
				rels = append(rels, childRel)
			}
		}
		return nil
	}
	if err := walk(root, layout.Memory, 1); err != nil {
		return nil, err
	}
	sort.Strings(rels)
	return rels, nil
}

func memoryNoteLines(dir string, files Files, limit int) ([]string, error) {
	rels, err := memoryFiles(dir, files)
	if err != nil {
		return nil, err
	}
	var lines []string
	total := 0
	for _, rel := range rels {
		if rel == layout.Memory+"/README.md" {
			continue
		}
		total++
		if len(lines) >= limit {
			continue
		}
		full := filepath.Join(dir, filepath.FromSlash(rel))
		data, err := files.Read(full)
		if err != nil {
			lines = append(lines, "- "+rel+" · unreadable")
			continue
		}
		title := noteTitle(string(data))
		if title == "" {
			lines = append(lines, "- "+rel)
			continue
		}
		lines = append(lines, "- "+rel+" · "+clipLine(title, 90))
	}
	if total > len(lines) {
		lines = append(lines, fmt.Sprintf("- +%d more; odachi recall <query>", total-len(lines)))
	}
	return lines, nil
}

func noteTitle(text string) string {
	for _, line := range splitLines(text) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		return strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
	}
	return ""
}

func runAt(opts Options, files Files) Result {
	rel, line, problem := parseAt(opts.At)
	if problem != "" {
		return blocked(problem)
	}
	full := filepath.Join(opts.Dir, filepath.FromSlash(rel))
	exists, err := files.Exists(full)
	if err != nil {
		return blocked("could not check " + rel + ": " + oneLine(err.Error()))
	}
	if !exists {
		return blocked("could not read " + rel + ": file not found")
	}
	data, err := files.Read(full)
	if err != nil {
		return blocked("could not read " + rel + ": " + oneLine(err.Error()))
	}
	sourceLines := splitLines(string(data))
	if line < 1 || line > len(sourceLines) {
		return blocked(fmt.Sprintf("%s has %d lines; line %d is out of range", rel, len(sourceLines), line))
	}
	start := line - spotContextLines
	if start < 1 {
		start = 1
	}
	end := line + spotContextLines
	if end > len(sourceLines) {
		end = len(sourceLines)
	}
	window := make([]string, 0, end-start+1)
	lines := []string{fmt.Sprintf("%s:%d", rel, line)}
	for n := start; n <= end; n++ {
		window = append(window, clipLine(sourceLines[n-1], spotLineLimit))
		lines = append(lines, fmt.Sprintf("%d: %s", n, window[len(window)-1]))
	}
	spot := &Spot{Path: rel, Line: line, Start: start, End: end, Lines: window}
	return Result{Code: CodeOK, Message: fmt.Sprintf("%s:%d", rel, line), Lines: lines, Spot: spot}
}

func parseAt(raw string) (string, int, string) {
	i := strings.LastIndex(raw, ":")
	if i <= 0 {
		return "", 0, "--at wants <path>:<line>, for example brief.md:12"
	}
	rel := strings.TrimSpace(raw[:i])
	lineText := strings.TrimSpace(raw[i+1:])
	line, err := strconv.Atoi(lineText)
	if err != nil || line < 1 {
		return "", 0, "--at wants a positive line number after the colon, for example brief.md:12"
	}
	rel = strings.ReplaceAll(rel, "\\", "/")
	clean := path.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || strings.Contains(clean, ":") {
		return "", 0, "--at wants a path inside the project's memory surfaces"
	}
	if !allowedSearchPath(clean) {
		return "", 0, "--at only reads brief.md, CHANGELOG.md, odd/tasks/*.md and odd/memory/*.md"
	}
	return clean, line, ""
}

func allowedSearchPath(rel string) bool {
	if rel == "brief.md" || rel == "CHANGELOG.md" {
		return true
	}
	if strings.HasPrefix(rel, layout.Memory+"/") && strings.EqualFold(path.Ext(rel), ".md") {
		return true
	}
	return strings.HasPrefix(rel, layout.Tasks+"/") && strings.EqualFold(path.Ext(rel), ".md")
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func matchesAll(line string, terms []string) bool {
	lower := strings.ToLower(line)
	for _, term := range terms {
		if !strings.Contains(lower, term) {
			return false
		}
	}
	return len(terms) > 0
}

func excerpt(line string) string { return clipLine(strings.TrimSpace(line), excerptLimit) }

func clipLine(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	const suffix = "..."
	cut := limit - len(suffix)
	if cut < 0 {
		cut = 0
	}
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + suffix
}
