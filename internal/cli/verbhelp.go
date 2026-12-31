package cli

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// UsageFor prints the short help of one verb: its synopsis, the section of the
// manual it owns and a pointer to the full reference. Every verb used to dump
// the whole 31 KB manual on `-h`; a person or an agent asking one flag paid for
// every other verb's prose. `odachi -h` still prints the full manual.
func UsageFor(verb string, out io.Writer) {
	var full bytes.Buffer
	Usage(&full)
	text := full.String()

	var synopsis []string
	for _, entry := range VerbCatalog {
		if entry.Name == verb {
			synopsis = entry.Usage
			break
		}
	}
	if len(synopsis) == 0 {
		Usage(out)
		return
	}

	var b strings.Builder
	for _, line := range synopsis {
		b.WriteString(line + "\n")
	}
	if lead := verbHelpLead[verb]; lead != "" {
		b.WriteString(lead + "\n")
	}
	body := verbHelpBody[verb]
	if sections, ok := verbHelpSections[verb]; ok {
		var parts []string
		for _, section := range sections {
			parts = append(parts, usageSection(text, section[0], section[1]))
		}
		body = strings.Join(parts, "\n")
	}
	if strings.TrimSpace(body) != "" {
		b.WriteString("\n" + strings.TrimRight(body, "\n") + "\n")
	}
	b.WriteString("\nfull manual: odachi -h\n")
	_, _ = fmt.Fprint(out, b.String())
}

// usageSection returns one headed block of the complete manual, from its
// heading line up to the heading that opens the next block.
func usageSection(full, from, to string) string {
	i := strings.Index(full, "\n"+from+"\n")
	if i < 0 {
		return ""
	}
	rest := full[i+1:]
	if to != "" {
		if j := strings.Index(rest, "\n"+to+"\n"); j >= 0 {
			rest = rest[:j]
		}
	}
	return strings.TrimRight(rest, "\n") + "\n"
}

var verbHelpSections = map[string][][2]string{
	"start":    {{"flags:", "delegate:"}},
	"check":    {{"check flags:", "review flags:"}},
	"review":   {{"review flags:", "verify flags:"}},
	"verify":   {{"verify flags:", "plan flags:"}},
	"plan":     {{"plan flags:", "undo flags:"}},
	"undo":     {{"undo flags:", "clean flags:"}},
	"clean":    {{"clean flags:", "skills flags:"}},
	"skills":   {{"skills flags:", "pack flags:"}},
	"pack":     {{"pack flags:", "bench flags:"}},
	"bench":    {{"bench flags:", "init flags:"}},
	"init":     {{"init flags:", "setup flags:"}},
	"delegate": {{"delegate:", "run:"}},
	"run":      {{"run:", "after start:"}},
}

var verbHelpLead = map[string]string{
	"summary":   "print the newest five features plus any open or unfinished one (or the window --limit names); --all restores every feature",
	"progress":  "--brief prints only the current feature's block from brief.md instead of the progress report",
	"changelog": "prints one section of CHANGELOG.md (the newest, --unreleased, or one --version) instead of the whole release history",
	"recall":    "with no query prints a bounded memory card of the current feature; a query searches brief, tasks, changelog and odd/memory; --at expands one hit",
	"doctor":    "health checks, read-only; writes nothing",
	"init":      "writes AGENTS.md, the commit-msg hook, .gitignore/.gitattributes, the home door, and the craft in .agents/skills or ~/.agents/skills",
	"setup":     "writes the home half only: the door, the subagents, the craft in ~/.agents/skills and, on POSIX, the PATH block; writes nothing in this folder",
	"design":    "actions: list [slug] [--json] | comments <slug> [--resolve ids] [--json] | open [slug] [--port n] [--no-browser] | stop | handoff <slug>/<artboard> [--status sent|in_progress|implemented] [--note text] [--preview url] [--json] | sync",
}

var verbHelpBody = map[string]string{
	"ask": `
flags:
  --answer s      answer an open question in the human's words
  --for P<n>      question being answered (required when two or more are open)
  --craft s       decision the agent took without asking
  --because s     why the agent took that decision (required with --craft)
  --change s      a requirement the human changed, in their words
  --req R<n>      requirement the change names (required with --change unless --spec names the spec)
  --spec S<n>     brief spec the change is about (required with --change when --req is not given)
  --option s      allowed answer for a question (repeatable)
  --feature N     feature number to write to (default: the highest)
  --json          machine output`,
	"level": `flags:
  --to profile    apply a profile and its voice (odd/profile.toml is backed up first)
  --json          machine output`,
	"summary": `flags:
  --all           print every feature instead of the default newest-five window
  --feature N     print only feature N
  --limit N       how many newest features the default report prints (default 5)
  --json          machine output`,
	"resume": `flags:
  --write         write docs/next-session.md (with a store backup of the older file)
  --json          machine output`,
	"progress": `flags:
  --feature N     feature number to report on, padded or not (default: the highest)
  --brief         print only the current feature's brief.md block
  --json          machine output`,
	"changelog": `flags:
  --unreleased    print the ## Unreleased worklog section
  --version s     print one version section (v0.88.4 or 0.88.4)
  --limit n       how many newest sections to print (default 1)
  --json          machine output`,
	"recall": `flags:
  --limit n       most search hits to print (default 10)
  --at s          drill into one hit as <path>:<line> (brief.md, CHANGELOG.md, odd/tasks/*.md, odd/memory/*.md)
  --json          machine output: the card, hits or spot as one object`,
	"doctor": `flags:
  --json          machine output`,
	"store": `odachi store move [--dry-run] [--json] moves an older .odachi/ store into the clone's store; --dry-run reports without writing.`,
	"evidence": `odachi evidence export <tree> --out <path> writes the verdict, verification and proof of that tree as one portable bundle.
odachi evidence import <bundle> deposits an exported bundle's parts where the clone's gate reads them; nothing in it runs.`,
	"setup": `flags:
  --agents s                 opencode | claude | commandcode | antigravity | both (default: the clients installed in the home)
  --model s                  <client>=<model>, repeatable: the model opencode, claude or commandcode reads
  --subagent-model s         <name>=<model>, repeatable: the model a generated subagent runs with (worker, verify, reviewer)
  --dry-run                  report every file this run would write, and write none
  --json                     machine output`,
	"tui": "the wizard: detects the state, chooses clients, skills, voice and review, and applies each with the verbs above.",
	"skill": `odachi skill new <slug> --scope project|home creates .agents/skills/<slug>/SKILL.md and its SKILLS.md (or the home copy).
flags:
  --scope s       project (./.agents/skills) | home (~/.agents/skills)
  --json          machine output`,
	"role": `flags:
  --json          machine output
A new role writes its skill to the craft folder in the resolved scope; odachi role <slug> renders its agent and skill.`,
	"version": "prints \"odachi <version>\" and exits 0; a build without ldflags says dev.",
}
