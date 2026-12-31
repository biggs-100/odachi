package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/biggs-100/odachi/internal/app/recall"
	"github.com/biggs-100/odachi/internal/app/start"
)

// RunRecall prints the bounded memory card, searches the memory surfaces, or
// expands one hit into a bounded context window.
func RunRecall(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi recall", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		asJSON bool
		limit  int
		at     string
	)
	flags.BoolVar(&asJSON, "json", false, "machine output: the card, hits or spot as one object")
	flags.IntVar(&limit, "limit", recall.DefaultSearchLimit, "most search hits to print")
	flags.StringVar(&at, "at", "", "expand one hit as <path>:<line> context")

	flagArgs, positional := splitRecallArgs(args)
	if err := flags.Parse(flagArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("recall", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi recall -h to see the flags")
		return start.CodeBlocked
	}

	limitSet, atSet := false, false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "limit":
			limitSet = true
		case "at":
			atSet = true
		}
	})
	query := strings.TrimSpace(strings.Join(positional, " "))

	if limitSet && limit <= 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit must be positive; run odachi recall -h to see the flags")
		return start.CodeBlocked
	}
	if atSet && strings.TrimSpace(at) == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: --at needs <path>:<line>, for example brief.md:12; run odachi recall -h to see the flags")
		return start.CodeBlocked
	}
	if atSet && (query != "" || limitSet) {
		_, _ = fmt.Fprintln(stderr, "odachi: --at cannot be combined with a query or --limit; ask for one or the other; run odachi recall -h to see the flags")
		return start.CodeBlocked
	}
	if limitSet && query == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit only applies to a query; give a query or drop --limit; run odachi recall -h to see the flags")
		return start.CodeBlocked
	}

	result := recall.Run(recall.Options{
		Dir: dir, Store: StoreRoot(dir), Version: Version,
		Query: query, Limit: limit, At: at,
	}, Disk(dir))
	if asJSON {
		payload := struct {
			Code      int          `json:"code"`
			Message   string       `json:"message"`
			Card      string       `json:"card,omitempty"`
			Query     string       `json:"query,omitempty"`
			Hits      []recall.Hit `json:"hits,omitempty"`
			Truncated bool         `json:"truncated,omitempty"`
			Spot      *recall.Spot `json:"spot,omitempty"`
		}{
			Code: result.Code, Message: result.Message, Card: result.Card,
			Query: result.Query, Hits: result.Hits, Truncated: result.Truncated, Spot: result.Spot,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not print the recall result as JSON: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}
	return ReportOutcome(Outcome{Code: result.Code, Message: result.Message, Lines: result.Lines}, false, stdout, stderr)
}

// splitRecallArgs accepts flags before or after the query. Go's flag package
// stops at the first positional argument, and `odachi recall reservar --limit 1`
// is a natural order a person types.
func splitRecallArgs(args []string) (flagArgs, positional []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			positional = append(positional, args[i+1:]...)
			return flagArgs, positional
		case strings.HasPrefix(arg, "-"):
			flagArgs = append(flagArgs, arg)
			if arg == "--limit" || arg == "--at" || arg == "-limit" || arg == "-at" {
				if i+1 < len(args) {
					i++
					flagArgs = append(flagArgs, args[i])
				}
			}
		default:
			positional = append(positional, arg)
		}
	}
	return flagArgs, positional
}
