package cli

import "strings"

// verb is one command the binary dispatches. Usage holds the exact lines the
// command occupies in the usage block, with their leading two spaces; Example
// is the short form the unknown-command error prints. Both are kept beside the
// name so the help and the error are two renderings of one list (0360).
type verb struct {
	Name    string
	Usage   []string
	example string
}

// VerbCatalog is the one list of commands. Its order is the order of the usage
// block, and both the help and the unknown-command error read from it. The line
// `odachi   the same as odachi start` describes the bare invocation, not a
// command, and stays in usage() outside this table (0360).
var VerbCatalog = []verb{
	{
		Name: "start",
		Usage: []string{
			`  odachi start [flags]`,
			`  odachi start --light "<requirement>"`,
		},
		example: "odachi start",
	},
	{
		Name: "ask",
		Usage: []string{
			`  odachi ask "<question>"`,
			`  odachi ask --answer "<answer>" [--for P1]`,
			`  odachi ask --craft "<decision>" --because "<reason>"`,
			`  odachi ask --change "<words>" --req R1`,
			`  odachi ask --change "<words>" --spec S2`,
		},
		example: `odachi ask "<question>"`,
	},
	{
		Name: "plan",
		Usage: []string{
			`  odachi plan "<text>" [--req R1] [--spec S1,S2] [--route inline | delegated --agent <name> --skill <name>]`,
			`  odachi plan --done T2 [--commit abc1234]`,
		},
		example: `odachi plan "<text>" | odachi plan --done T2`,
	},
	{
		Name: "delegate",
		Usage: []string{
			`  odachi delegate <taskdoc> --step T1 --reason <reason> --trigger "<evidence>" --return-bound <tokens> --surface <path> --command "<command>"`,
		},
		example: "odachi delegate <taskdoc> --step T1 --reason independent-parallelism --trigger \"two independent units\" --return-bound 2000 --surface internal/app/run --command \"go test ./...\"",
	},
	{
		Name: "run",
		Usage: []string{
			`  odachi run <status|next|events|dispatch> --run <id> [--json]`,
		},
		example: "odachi run status --run <id>",
	},
	{
		Name: "level",
		Usage: []string{
			`  odachi level [--to <profile>]`,
		},
		example: "odachi level",
	},
	{
		Name: "summary",
		Usage: []string{
			`  odachi summary [--all | --feature N | --limit N] [--json]`,
		},
		example: "odachi summary",
	},
	{
		Name: "resume",
		Usage: []string{
			`  odachi resume [--write] [--json]`,
		},
		example: "odachi resume --write",
	},
	{
		Name: "design",
		Usage: []string{
			`  odachi design <list|comments|open|stop|handoff|sync>`,
		},
		example: "odachi design list | odachi design comments <slug>",
	},
	{
		Name: "progress",
		Usage: []string{
			`  odachi progress [--feature N] [--brief] [--json]`,
		},
		example: "odachi progress",
	},
	{
		Name: "changelog",
		Usage: []string{
			`  odachi changelog [--unreleased | --version X | --limit N] [--json]`,
		},
		example: "odachi changelog",
	},
	{
		Name: "recall",
		Usage: []string{
			`  odachi recall [<query>] [--limit N] [--at path:line] [--json]`,
		},
		example: "odachi recall",
	},
	{
		Name: "undo",
		Usage: []string{
			`  odachi undo [--list | --collect] [--file brief] [--artifact <path>] [--remove]`,
		},
		example: "odachi undo",
	},
	{
		Name: "clean",
		Usage: []string{
			`  odachi clean [--apply] [--legacy] [--json]`,
		},
		example: "odachi clean",
	},
	{
		Name: "store",
		Usage: []string{
			`  odachi store move [--dry-run]`,
		},
		example: "odachi store move",
	},
	{
		Name: "evidence",
		Usage: []string{
			`  odachi evidence export <tree> --out <path>`,
			`  odachi evidence import <bundle>`,
		},
		example: "odachi evidence export",
	},
	{
		Name: "check",
		Usage: []string{
			`  odachi check [flags]`,
		},
		example: "odachi check",
	},
	{
		Name: "review",
		Usage: []string{
			`  odachi review [--exec "<command>" | --attach <file> | --show | --refute <verdict> | --ack <token>]`,
			`  odachi review [--lens <lens>]`,
			`  odachi review mode [status|on|off]`,
			`  odachi review checks [status|approve]`,
			`  odachi review waive --because "<why>" [--row <fingerprint>]`,
			`  odachi review probe [--runs N] [--blind] [--exec "<command>"]`,
		},
		example: "odachi review",
	},
	{
		Name: "verify",
		Usage: []string{
			`  odachi verify [--exec "<command>"] [--model <id>] [--pass-env <names>]`,
		},
		example: `odachi verify [--exec "<command>"] [--model <id>] [--pass-env <names>]`,
	},
	{
		Name: "doctor",
		Usage: []string{
			`  odachi doctor [--json]`,
		},
		example: "odachi doctor",
	},
	{
		Name: "bench",
		Usage: []string{
			`  odachi bench [--journeys <names>] [--binary <path>] [--json]`,
		},
		example: "odachi bench",
	},
	{
		Name: "init",
		Usage: []string{
			`  odachi init [--skills home|project] [--agents opencode|claude|commandcode|antigravity|both] [--model <client>=<model>] [--json]`,
		},
		example: "odachi init",
	},
	{
		Name: "setup",
		Usage: []string{
			`  odachi setup [--agents opencode|claude|commandcode|antigravity|both] [--model <client>=<model>] [--dry-run] [--json]`,
		},
		example: "odachi setup",
	},
	{
		Name: "tui",
		Usage: []string{
			`  odachi tui`,
		},
		example: "odachi tui",
	},
	{
		Name: "skills",
		Usage: []string{
			`  odachi skills [--check | --write | --resolve <step>]`,
			`  odachi skills eval <skill> [--exec "<command>"] [--runs N] [--timeout N] [--move-home] [--recover]`,
		},
		example: "odachi skills",
	},
	{
		Name: "role",
		Usage: []string{
			`  odachi role new <slug>`,
			`  odachi role [<slug>]`,
		},
		example: "odachi role new <slug>",
	},
	{
		Name: "skill",
		Usage: []string{
			`  odachi skill new <slug> --scope project|home`,
		},
		example: "odachi skill new <slug> --scope project|home",
	},
	{
		Name: "pack",
		Usage: []string{
			`  odachi pack [--agents claude,codex|standard] [--scope project|home] [--dest <folder>] [--dry-run]`,
		},
		example: "odachi pack",
	},
	{
		Name: "version",
		Usage: []string{
			`  odachi --version`,
			`  odachi version`,
		},
		example: "odachi --version",
	},
}

// AvailableCommands renders the unknown-command error's list from the catalog:
// one "name (example)" entry per dispatched verb, in catalog order (0360).
func AvailableCommands() string {
	entries := make([]string, 0, len(VerbCatalog))
	for _, v := range VerbCatalog {
		entries = append(entries, v.Name+" ("+v.example+")")
	}
	return strings.Join(entries, ", ")
}
