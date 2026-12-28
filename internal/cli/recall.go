package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/biggs-100/odachi/internal/app/recall"
	"github.com/biggs-100/odachi/internal/app/start"
)

// RunRecall prints the bounded memory card derived from the repository's
// artifacts instead of reading brief.md, CHANGELOG.md or next-session whole.
func RunRecall(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi recall", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var asJSON bool
	flags.BoolVar(&asJSON, "json", false, "machine output: the card as one object")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("recall", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi recall -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi recall takes flags only (run odachi recall -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	result := recall.Run(recall.Options{Dir: dir, Store: StoreRoot(dir), Version: Version}, Files{})
	if asJSON {
		payload := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Card    string `json:"card,omitempty"`
		}{Code: result.Code, Message: result.Message, Card: result.Card}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not print the recall card as JSON: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}
	return ReportOutcome(Outcome{Code: result.Code, Message: result.Message, Lines: result.Lines}, false, stdout, stderr)
}
