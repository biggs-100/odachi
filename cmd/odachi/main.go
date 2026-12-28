// Command odachi is the whole product: one static binary, no daemon, no
// network. `odachi` with no arguments is `odachi start`.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	skillsapp "github.com/biggs-100/odachi/internal/app/skills"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/cli"
	"github.com/biggs-100/odachi/internal/cli/tui"
)

// version is the release identifier this binary reports. A plain `go build`
// leaves it as "dev"; goreleaser injects it with -ldflags -X main.version=<tag>,
// so the number a human reads always comes from the release, never from a hand
// edit of a source file.
var version = "dev"

// The CLI package reports this version; it lives in main because goreleaser
// injects it here with -ldflags -X main.version=<tag>.
func init() { cli.Version = version }

// versionLine is the only shape the two surfaces print. It takes the identifier
// as a parameter instead of reading the global, so a test can pin what ldflags
// injects without writing state another parallel test reads.
func versionLine(v string) string { return "odachi " + v + "\n" }

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run runs the CLI in the current directory. It returns the exit code instead
// of calling os.Exit so the behaviour is testable.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	// The version ask comes before anything that can fail: a deleted working
	// directory must not stop a human from asking what they installed.
	if isVersionAsk(args) {
		_, _ = fmt.Fprint(stdout, versionLine(version))
		return start.CodeOK
	}

	dir, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: could not read the current directory: "+cli.OneLine(err.Error()))
		return start.CodeBlocked
	}
	return runIn(dir, args, stdin, stdout, stderr)
}

// runIn dispatches one command. `odachi` and `odachi --flag ...` are both
// `odachi start`; an unknown command lists what exists.
func runIn(dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	// The version ask comes before the dispatch: a leading dash is otherwise a
	// `odachi start` flag, and `--version` is the one a human types first.
	if isVersionAsk(args) {
		_, _ = fmt.Fprint(stdout, versionLine(version))
		return start.CodeOK
	}

	// `odachi -h` is the full manual; `odachi <verb> -h` is that verb's short
	// help. Intercepting the top-level ask here keeps the two from collapsing
	// into one another through the default start dispatch.
	if len(args) == 1 && (args[0] == "-h" || args[0] == "-help" || args[0] == "--help") {
		cli.Usage(stdout)
		return start.CodeOK
	}

	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return cli.RunStart(dir, args, stdin, stdout, stderr)
	}

	switch args[0] {
	case "start":
		return cli.RunStart(dir, args[1:], stdin, stdout, stderr)
	case "ask":
		return cli.RunAsk(dir, args[1:], stdout, stderr)
	case "plan":
		return cli.RunPlan(dir, args[1:], stdout, stderr)
	case "delegate":
		return cli.RunDelegate(dir, args[1:], stdout, stderr)
	case "run":
		return cli.RunRun(dir, args[1:], stdout, stderr)
	case "level":
		return cli.RunLevel(dir, args[1:], stdin, stdout, stderr)
	case "summary":
		return cli.RunSummary(dir, args[1:], stdout, stderr)
	case "resume":
		return cli.RunResume(dir, args[1:], stdout, stderr)
	case "design":
		return cli.RunDesign(dir, args[1:], stdout, stderr)
	case "progress":
		return cli.RunProgress(dir, args[1:], stdout, stderr)
	case "changelog":
		return cli.RunChangelog(dir, args[1:], stdout, stderr)
	case "recall":
		return cli.RunRecall(dir, args[1:], stdout, stderr)
	case "undo":
		return cli.RunUndo(dir, args[1:], stdout, stderr)
	case "store":
		return cli.RunStore(dir, args[1:], stdout, stderr)
	case "evidence":
		return cli.RunEvidence(dir, args[1:], stdout, stderr)
	case "clean":
		return cli.RunClean(dir, args[1:], stdout, stderr)
	case "check":
		return cli.RunCheck(dir, args[1:], stdout, stderr)
	case "init":
		return cli.RunInit(dir, args[1:], stdout, stderr)
	case "setup":
		return cli.RunSetup(args[1:], stdout, stderr)
	case "tui":
		return tui.Run(dir, args[1:], stdin, stdout, stderr)
	case "skills":
		if isSkillsDigest(args[1:]) {
			return cli.ReportSkills(skillsapp.Run(skillsapp.Options{Digest: true}, cli.Disk(dir)), false, stdout, stderr)
		}
		return cli.RunSkills(dir, args[1:], stdout, stderr)
	case "skill":
		return cli.RunSkill(dir, args[1:], stdout, stderr)
	case "role":
		return cli.RunRole(dir, args[1:], stdout, stderr)
	case "pack":
		return cli.RunPack(dir, args[1:], stdout, stderr)
	case "review":
		return cli.RunReview(dir, args[1:], stdout, stderr)
	case "verify":
		return cli.RunVerify(dir, args[1:], stdout, stderr)
	case "doctor":
		return cli.RunDoctor(dir, args[1:], stdout, stderr)
	case "bench":
		return cli.RunBench(dir, args[1:], stdout, stderr)
	case "version":
		if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
			cli.UsageFor("version", stdout)
			return start.CodeOK
		}
		// Reached only with arguments: `odachi version` alone was answered above.
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi version takes no arguments\n", args[1])
		return start.CodeBlocked
	default:
		// The list comes from the catalog the help is built from, so a verb the
		// switch answers can never be absent from the error (0360).
		_, _ = fmt.Fprintf(stderr, "odachi: unknown command: %s; available commands: %s\n", args[0], cli.AvailableCommands())
		return start.CodeBlocked
	}
}

// isVersionAsk reports whether this is exactly the version request. `--version`
// and `version` are the only two surfaces; anything longer is a mistake the
// normal error path explains.
func isVersionAsk(args []string) bool {
	if len(args) != 1 {
		return false
	}
	return args[0] == "--version" || args[0] == "version"
}

// isSkillsDigest catches the one skills ask that must not reach cli.RunSkills:
// listing reads skills/ from the current directory, so a binary installed where
// there is no checkout would fail instead of reporting its own payload. Only
// the exact form is caught; every other flag stays with the skills command.
func isSkillsDigest(args []string) bool {
	return len(args) == 1 && args[0] == "--digest"
}

// runStart parses the flags, wires the two adapters and reports the result.
