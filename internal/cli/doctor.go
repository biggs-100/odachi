package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	doctorapp "github.com/biggs-100/odachi/internal/app/doctor"
	initapp "github.com/biggs-100/odachi/internal/app/init"
	"github.com/biggs-100/odachi/internal/app/start"
	assetsdesign "github.com/biggs-100/odachi/internal/assets/design"
	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
)

// runDoctor parses the flags and wires the three adapters. The command takes no
// positional arguments and writes nothing, so there is nothing else to check.
func RunDoctor(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi doctor", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var asJSON bool
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("doctor", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi doctor -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi doctor takes no arguments (run odachi doctor -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	home, _ := HomeDir()
	result := doctorapp.Run(doctorapp.Options{
		Dir:     dir,
		Version: Version,
		Exe:     selfExe(),
		Home:    home,
		// What a command this run starts would inherit, and whether the platform
		// cuts it: the check that explains a proof failing for an invisible
		// reason (0210).
		Path:          os.Getenv("PATH"),
		GOOS:          runtime.GOOS,
		Shell:         os.Getenv("SHELL"),
		ZDotDir:       os.Getenv("ZDOTDIR"),
		XDGConfigHome: os.Getenv("XDG_CONFIG_HOME"),
		Agents:        AgentSelection{},
		// The adoption's one repository fact: doctor reads it and writes nothing.
		Git: Git{},
		// The third home copy the binary installs: the doctor compares it with the
		// same bytes init writes, through the owner of the path.
		Plugin: &doctorapp.Plugin{RelPath: initapp.DesignPluginRel, Content: assetsdesign.Plugin()},
		// What git kept after the work: branches, stashes and worktrees. Read
		// best effort - a folder that is not a repository is check 3's business -
		// and reported, never deleted: an unmerged branch may be the only copy.
		Leftovers: doctorLeftovers(dir),
	}, Disk(dir), osLookup{}, osProfiles{})

	return reportDoctor(result, asJSON, stdout, stderr)
}

// doctorLeftovers reads what git kept after the work and converts it to the
// shape doctor reports, so the app never imports the git adapter.
func doctorLeftovers(dir string) *doctorapp.Leftovers {
	read, err := gitx.ReadLeftovers(dir)
	if err != nil {
		return nil
	}
	return &doctorapp.Leftovers{Base: read.Base, Branches: read.Branches, Stashes: read.Stashes, Worktrees: read.Worktrees}
}

// reportDoctor prints the eleven lines and the summary. The report is the whole
// deliverable, so a broken install prints it on stderr and a clean one on
// stdout, the same way the other verbs separate "ready" from "blocked".
func reportDoctor(result doctorapp.Result, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		// Lines is the block verbatim, so --json never says less than the human
		// report: a folder that is not a project yet has one situation and one
		// step and no checks, and a machine reads exactly that.
		payload := struct {
			Code     int         `json:"code"`
			Message  string      `json:"message"`
			Problems int         `json:"problems"`
			Warnings int         `json:"warnings"`
			Lines    []string    `json:"lines"`
			Checks   []jsonCheck `json:"checks"`
		}{
			Code:     result.Code,
			Message:  redactDiagnostic(result.Message),
			Problems: result.Problems,
			Warnings: result.Warnings,
			Lines:    redactDiagnostics(result.Lines),
			Checks:   jsonChecks(result.Checks),
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}

	out := stdout
	if result.Code != start.CodeOK {
		out = stderr
	}
	for _, line := range redactDiagnostics(result.Lines) {
		_, _ = fmt.Fprintln(out, line)
	}
	return result.Code
}

// jsonCheck is one check as a machine reads it. The fields are the same ones the
// human line carries, so --json never says less than the block.
type jsonCheck struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	Fix    string `json:"fix,omitempty"`
}

func jsonChecks(checks []domaindoctor.Check) []jsonCheck {
	out := make([]jsonCheck, 0, len(checks))
	for _, check := range checks {
		out = append(out, jsonCheck{
			Number: check.Number,
			Title:  check.Title,
			Status: check.Status.String(),
			Detail: check.Detail,
			Fix:    check.Fix,
		})
	}
	return out
}

// osLookup is the PATH adapter for `odachi doctor`: the one place the command
// asks a shell whether a name resolves. It is a port so a test can take `odachi`
// off the PATH without touching the machine it runs on.
type osLookup struct{}

func (osLookup) LookPath(name string) (string, error) {
	return exec.LookPath(name)
}

// osProfiles answers, for `odachi doctor`, the same question the CLI answers
// before every verb that reads a profile: which profile is in force, and does it
// resolve? A missing file is not an error — the profile is inferred from what the
// tool can see, which is exactly what `start` and `level` do.
type osProfiles struct{}

func (osProfiles) Resolve(dir string) (string, bool, error) {
	// One owner for the decision. Answering this twice is how the two answers
	// drift apart, and doctor exists to report what the verbs would do (0357).
	loaded, _, err := ResolveProfile(dir, "odachi doctor", false)
	if err != nil {
		return "", false, err
	}
	// The name comes from the one resolver; this only answers the question
	// check 11 asks: does odd/profile.toml exist to compare the block against?
	project, code, _ := LoadProfile(dir, "odachi doctor")
	return loaded.Name, code == start.CodeOK && project == nil, nil
}

// selfExe is the path of the binary that is running. `odachi doctor` uses it to
// name the exact folder to add to the PATH: the advice that leaves a beginner
// where they were is not advice.
func selfExe() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	return self
}
