// Package changelog parses CHANGELOG.md into its `## ` sections so a reader can
// ask for one release section instead of paying for the whole release history.
package changelog

import "strings"

// The kinds of section a CHANGELOG heading can open.
const (
	// KindVersion is a released version heading: "## v0.88.4 - 2026-12-27".
	KindVersion = "version"
	// KindUnreleased is the worklog heading: "## Unreleased".
	KindUnreleased = "unreleased"
	// KindOther is any other `## ` heading the parser keeps verbatim.
	KindOther = "other"
)

// Section is one `## ` heading and the body under it.
type Section struct {
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Version string `json:"version,omitempty"`
	Date    string `json:"date,omitempty"`
	Text    string `json:"text"`
}

// Parse returns every `## ` section of a changelog in file order. The preamble
// before the first heading is not a section, CRLF is normalized to LF, and
// trailing blank lines are trimmed so printing a section does not drag the
// next heading's spacing into the answer.
func Parse(markdown string) []Section {
	markdown = strings.ReplaceAll(markdown, "\r\n", "\n")
	markdown = strings.ReplaceAll(markdown, "\r", "\n")

	var sections []Section
	var current []string
	flush := func() {
		if len(current) == 0 {
			return
		}
		raw := strings.TrimRight(strings.Join(current, "\n"), " \t\n")
		title := strings.TrimSpace(strings.TrimPrefix(current[0], "## "))
		section := Section{Title: title, Text: raw, Kind: KindOther}
		classify(&section)
		sections = append(sections, section)
		current = nil
	}

	for _, line := range strings.Split(markdown, "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			current = []string{line}
			continue
		}
		if current != nil {
			current = append(current, line)
		}
	}
	flush()
	return sections
}

// classify recognizes the two headings the tool selects by name.
func classify(section *Section) {
	if section.Title == "Unreleased" {
		section.Kind = KindUnreleased
		return
	}
	version, date, hasDate := strings.Cut(section.Title, " - ")
	if len(version) < 2 || version[0] != 'v' || version[1] < '0' || version[1] > '9' {
		return
	}
	section.Kind = KindVersion
	section.Version = version
	if hasDate {
		section.Date = strings.TrimSpace(date)
	}
}

// Newest returns the first section in file order: the worklog when the
// changelog carries one, otherwise the newest release.
func Newest(sections []Section) (Section, bool) {
	if len(sections) == 0 {
		return Section{}, false
	}
	return sections[0], true
}

// Unreleased returns the `## Unreleased` section when the file has one.
func Unreleased(sections []Section) (Section, bool) {
	for _, section := range sections {
		if section.Kind == KindUnreleased {
			return section, true
		}
	}
	return Section{}, false
}

// ByVersion returns the release named by the caller. The leading `v` is
// optional because people type `0.88.4` as often as `v0.88.4`.
func ByVersion(sections []Section, version string) (Section, bool) {
	wanted := NormalizeVersion(version)
	if wanted == "" {
		return Section{}, false
	}
	for _, section := range sections {
		if section.Kind == KindVersion && section.Version == wanted {
			return section, true
		}
	}
	return Section{}, false
}

// NormalizeVersion trims a version spelling and gives it the `v` prefix the
// changelog headings use, without doubling one that is already there.
func NormalizeVersion(version string) string {
	trimmed := strings.TrimSpace(version)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "v") {
		return trimmed
	}
	return "v" + trimmed
}
