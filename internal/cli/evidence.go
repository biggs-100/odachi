package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/biggs-100/odachi/internal/app/evidence"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// runEvidence parses the two words of `odachi evidence` and dispatches the
// actions that exist: export gathers a tree's evidence into a bundle, import
// deposits a bundle another clone exported. Flags may follow the tree, as a
// human types them.
func RunEvidence(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi evidence export <tree> --out <path>"
	const allUsageLine = usageLine + "; odachi evidence import <bundle>"

	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: evidence needs an action: "+allUsageLine)
		return start.CodeBlocked
	}
	if args[0] == "-h" || args[0] == "--help" {
		UsageFor("evidence", stdout)
		return start.CodeOK
	}
	if args[0] == "import" {
		return runEvidenceImport(dir, args[1:], stdout, stderr)
	}
	if args[0] != "export" {
		_, _ = fmt.Fprintf(stderr, "odachi: evidence %s is not an action; %s\n", args[0], allUsageLine)
		return start.CodeBlocked
	}

	tree := ""
	out := ""
	for i := 1; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h", arg == "--help":
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		case arg == "--out":
			if i+1 >= len(args) {
				_, _ = fmt.Fprintln(stderr, "odachi: --out needs a path: "+usageLine)
				return start.CodeBlocked
			}
			i++
			out = args[i]
		case strings.HasPrefix(arg, "--out="):
			out = strings.TrimPrefix(arg, "--out=")
		case strings.HasPrefix(arg, "-"):
			_, _ = fmt.Fprintf(stderr, "odachi: %s is not a flag of evidence export; %s\n", arg, usageLine)
			return start.CodeBlocked
		case tree == "":
			tree = arg
		default:
			_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", arg, usageLine)
			return start.CodeBlocked
		}
	}
	if tree == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: evidence export needs a tree: "+usageLine)
		return start.CodeBlocked
	}
	if strings.TrimSpace(out) == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: evidence export needs --out <path>: the bundle must have a place to go")
		return start.CodeBlocked
	}
	if sensitive.Path(out) {
		_, _ = fmt.Fprintln(stderr, "odachi: the evidence output "+OneLine(out)+" is sensitive; choose a path that is not a credential or secret file")
		return start.CodeBlocked
	}

	root, err := store.Root(dir, Git{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error())+"; odachi evidence export needs the clone's store, so run it inside a git repository")
		return start.CodeBlocked
	}

	result := evidence.Run(evidence.Options{Dir: dir, Store: root, Tree: tree, Out: out}, evidenceDisk{Disk(dir)}, Git{})
	for _, line := range redactDiagnostics(result.Lines) {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if result.Code != evidence.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(redactDiagnostic(result.Message)))
	}
	return result.Code
}

// runEvidenceImport parses `odachi evidence import <bundle>`: one positional
// bundle path and no flags, the same shape export's parsing takes. The bundle
// is only read and validated here; nothing it carries runs, and the deposit
// the app performs is the whole of what the command writes.
func runEvidenceImport(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi evidence import <bundle>"

	bundle := ""
	for _, arg := range args {
		switch {
		case arg == "-h", arg == "--help":
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		case strings.HasPrefix(arg, "-"):
			_, _ = fmt.Fprintf(stderr, "odachi: %s is not a flag of evidence import; %s\n", arg, usageLine)
			return start.CodeBlocked
		case bundle == "":
			bundle = arg
		default:
			_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", arg, usageLine)
			return start.CodeBlocked
		}
	}
	if bundle == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: evidence import needs a bundle path: "+usageLine)
		return start.CodeBlocked
	}
	if sensitive.Path(bundle) {
		_, _ = fmt.Fprintln(stderr, "odachi: the evidence bundle "+OneLine(bundle)+" is sensitive; choose a path that is not a credential or secret file")
		return start.CodeBlocked
	}

	root, err := store.Root(dir, Git{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error())+"; odachi evidence import needs the clone's store, so run it inside a git repository")
		return start.CodeBlocked
	}

	result := evidence.RunImport(evidence.ImportOptions{Dir: dir, Store: root, Bundle: bundle}, evidenceDisk{Disk(dir)}, Git{}, &Lock{})
	for _, line := range redactDiagnostics(result.Lines) {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if result.Code != evidence.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(redactDiagnostic(result.Message)))
	}
	return result.Code
}

// evidenceDisk adds the one method Files keeps private: MkdirAll. The app
// calls it only for a parent it has already named -the export output's, or a
// deposit target's inside the store and proof/- so a bundle cannot plant a
// directory anywhere the human did not name.
type evidenceDisk struct{ Files }

func (evidenceDisk) MkdirAll(dir string) error {
	return os.MkdirAll(dir, 0o755)
}
