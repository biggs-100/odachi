package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/biggs-100/odachi/internal/app/resume"
	"github.com/biggs-100/odachi/internal/app/start"
)

// RunResume prints the truthful next-session document derived from the artifacts
// already sealed in the clone, or writes it as docs/next-session.md with --write.
func RunResume(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi resume", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var write, asJSON bool
	flags.BoolVar(&write, "write", false, "write docs/next-session.md (with the store backup of the older file)")
	flags.BoolVar(&asJSON, "json", false, "machine output")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("resume", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi resume -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi resume takes flags only (run odachi resume -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	result := resume.Run(resume.Options{Dir: dir, Store: StoreRoot(dir), Version: Version}, Disk(dir), write)
	return ReportOutcome(Outcome{
		Code: result.Code, Message: result.Message, Lines: result.Lines, Files: result.Files,
	}, asJSON, stdout, stderr)
}
