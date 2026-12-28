package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	appchangelog "github.com/biggs-100/odachi/internal/app/changelog"
	"github.com/biggs-100/odachi/internal/app/start"
	domainchangelog "github.com/biggs-100/odachi/internal/domain/changelog"
)

// RunChangelog prints one requested section of CHANGELOG.md. The whole file is
// never the answer: an agent asks for the newest section, the worklog, or one
// version, and the rest of the release history stays on disk.
func RunChangelog(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi changelog", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		unreleased bool
		version    string
		limit      int
		asJSON     bool
	)
	flags.BoolVar(&unreleased, "unreleased", false, "print the ## Unreleased worklog section")
	flags.StringVar(&version, "version", "", "print one released version section (v0.88.4 or 0.88.4)")
	flags.IntVar(&limit, "limit", 1, "how many newest sections to print")
	flags.BoolVar(&asJSON, "json", false, "machine output: the same sections as one object")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("changelog", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi changelog -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi changelog takes flags only (run odachi changelog -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	versionSet, limitSet := false, false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "version":
			versionSet = true
		case "limit":
			limitSet = true
		}
	})
	if versionSet && strings.TrimSpace(version) == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: --version needs a version name such as v0.88.4; run odachi changelog -h to see the flags")
		return start.CodeBlocked
	}
	if limitSet && limit <= 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit must be positive; run odachi changelog -h to see the flags")
		return start.CodeBlocked
	}
	if unreleased && versionSet {
		_, _ = fmt.Fprintln(stderr, "odachi: --unreleased and --version cannot be combined; choose one section; run odachi changelog -h to see the flags")
		return start.CodeBlocked
	}
	if limitSet && (unreleased || versionSet) {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit cannot be combined with --unreleased or --version; those named sections are already one; run odachi changelog -h to see the flags")
		return start.CodeBlocked
	}

	result := appchangelog.Run(appchangelog.Options{
		Dir:        dir,
		Unreleased: unreleased,
		Version:    version,
		Limit:      limit,
	}, Files{})

	if asJSON {
		payload := struct {
			Code     int                       `json:"code"`
			Message  string                    `json:"message"`
			Sections []domainchangelog.Section `json:"sections,omitempty"`
		}{Code: result.Code, Message: result.Message, Sections: result.Sections}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not print the changelog as JSON: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}

	return ReportOutcome(Outcome{Code: result.Code, Message: result.Message, Lines: result.Lines}, false, stdout, stderr)
}
