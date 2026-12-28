// Package changelog implements `odachi changelog`: read one section of
// CHANGELOG.md instead of carrying the whole release history into context.
package changelog

import (
	"fmt"
	"path/filepath"
	"strings"

	domainchangelog "github.com/biggs-100/odachi/internal/domain/changelog"
	"github.com/biggs-100/odachi/internal/domain/oneline"
)

// File is the artifact this verb reads.
const File = "CHANGELOG.md"

// Exit codes.
const (
	CodeOK      = 0
	CodeBlocked = 1
)

// Options is one `odachi changelog` invocation.
type Options struct {
	Dir        string
	Unreleased bool
	Version    string
	Limit      int
}

// Files is the read-only disk port.
type Files interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
}

// Result is what the CLI prints.
type Result struct {
	Code     int
	Message  string
	Lines    []string
	Sections []domainchangelog.Section
}

// Run reads CHANGELOG.md and returns the requested section or sections.
func Run(opts Options, files Files) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	path := filepath.Join(opts.Dir, File)
	exists, err := files.Exists(path)
	if err != nil {
		return blocked("could not check " + File + ": " + oneLine(err.Error()))
	}
	if !exists {
		return blocked("no " + File + ": there are no release notes to read")
	}
	data, err := files.Read(path)
	if err != nil {
		return blocked("could not read " + File + ": " + oneLine(err.Error()))
	}

	sections := domainchangelog.Parse(string(data))
	if len(sections) == 0 {
		return blocked(File + " has no sections: nothing to read")
	}

	var selected []domainchangelog.Section
	message := ""
	switch {
	case strings.TrimSpace(opts.Version) != "":
		section, ok := domainchangelog.ByVersion(sections, opts.Version)
		if !ok {
			return blocked(File + " has no section for " + domainchangelog.NormalizeVersion(opts.Version))
		}
		selected = []domainchangelog.Section{section}
		message = "section " + section.Version
	case opts.Unreleased:
		section, ok := domainchangelog.Unreleased(sections)
		if !ok {
			return blocked(File + " has no Unreleased section")
		}
		selected = []domainchangelog.Section{section}
		message = "section Unreleased"
	default:
		limit := opts.Limit
		if limit <= 0 {
			limit = 1
		}
		if limit > len(sections) {
			limit = len(sections)
		}
		selected = sections[:limit]
		if limit == 1 {
			message = "section " + selected[0].Title
		} else {
			message = fmt.Sprintf("%d sections", limit)
		}
	}

	lines := render(selected)
	return Result{Code: CodeOK, Message: message, Lines: lines, Sections: selected}
}

func render(sections []domainchangelog.Section) []string {
	var lines []string
	for i, section := range sections {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, strings.Split(section.Text, "\n")...)
	}
	return lines
}

func blocked(message string) Result {
	return Result{Code: CodeBlocked, Message: message}
}

func oneLine(message string) string { return oneline.Line(message) }
