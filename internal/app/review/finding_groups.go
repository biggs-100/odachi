package review

import (
	"strconv"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// findingGroups turns the active findings into one entry per location: the four
// lenses can report the same defect at the same path and line, and a human reads
// the root cause once with every lens that cited it. Rows are not merged in the
// verdict: coverage is measured per lens and the stored file keeps every row.
func activeFindingGroups(findings []domain.Finding) [][]domain.Finding {
	groups := make([][]domain.Finding, 0, len(findings))
	index := make(map[string]int, len(findings))
	for _, finding := range findings {
		key := findingGroupKey(finding)
		if at, ok := index[key]; ok {
			groups[at] = append(groups[at], finding)
			continue
		}
		index[key] = len(groups)
		groups = append(groups, []domain.Finding{finding})
	}
	return groups
}

func findingGroupKey(finding domain.Finding) string {
	if check := strings.TrimSpace(finding.Check); check != "" {
		return "check:" + strings.ToLower(check)
	}
	return canonicalRowPath(finding.Path) + ":" + strconv.Itoa(finding.Line)
}

// activeFindingLines renders the active findings, keeping the single-row line
// byte for byte and grouping duplicate locations into one line.
func activeFindingLines(findings []domain.Finding) []string {
	groups := activeFindingGroups(findings)
	lines := make([]string, 0, len(groups))
	for _, group := range groups {
		if len(group) == 1 {
			lines = append(lines, findingLine(group[0]))
			continue
		}
		lines = append(lines, groupedFindingLine(group))
	}
	return lines
}

// groupedFindingLine prints the location once, the highest severity in the
// group, every lens that cited it and the row fingerprints that can still block.
func groupedFindingLine(group []domain.Finding) string {
	primary := group[0]
	for _, finding := range group[1:] {
		if severityRank(finding.Severity) > severityRank(primary.Severity) {
			primary = finding
		}
	}

	line := findingLocation(primary) + " · " + string(primary.Severity) + " · causal"
	var lenses []string
	seen := make(map[string]bool, len(group))
	for _, finding := range group {
		lens := strings.ToLower(strings.TrimSpace(finding.Lens))
		if lens == "" || seen[lens] {
			continue
		}
		seen[lens] = true
		lenses = append(lenses, lens)
	}
	if len(lenses) > 0 {
		line += " · lenses: " + strings.Join(lenses, ", ")
	}
	line += " · " + primary.Why

	var rows []string
	for _, finding := range group {
		if finding.Blocks() {
			rows = append(rows, domain.Fingerprint(finding))
		}
	}
	switch len(rows) {
	case 0:
	case 1:
		line += " · row " + rows[0]
	default:
		line += " · rows " + strings.Join(rows, ", ")
	}
	return line
}

func findingLocation(finding domain.Finding) string {
	if check := strings.TrimSpace(finding.Check); check != "" {
		return "check:" + check
	}
	if finding.Line > 0 {
		return finding.Path + ":" + strconv.Itoa(finding.Line)
	}
	return finding.Path
}

func severityRank(severity domain.Severity) int {
	switch severity {
	case domain.Blocker:
		return 4
	case domain.Critical:
		return 3
	case domain.Warning:
		return 2
	case domain.Suggestion:
		return 1
	default:
		return 0
	}
}
