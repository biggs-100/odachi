package persona

import (
	"strings"
)

// The runtime section is a short, client-named block odachi keeps in each
// client's user-level instruction file. It is not the project contract (that
// stays in the project's AGENTS.md, ADR 0006): it only tells the agent which
// client it runs in, where its odachi agents live, and the reviewer command
// that client uses, so the agent does not have to guess its process. The
// markers are distinct from the project block's markers on purpose.
const (
	RuntimeBegin = "<!-- odachi:runtime:begin -->"
	RuntimeEnd   = "<!-- odachi:runtime:end -->"
)

// runtimeSection is one client's section: the user-level file (relative to the
// home) and the marked block that goes in it.
type runtimeSection struct {
	client  string
	path    string
	content string
}

// runtimeSections follows the client table's order. Antigravity's personal
// rules live in ~/.gemini/AGENTS.md, Claude Code reads ~/.claude/CLAUDE.md,
// OpenCode reads ~/.config/opencode/AGENTS.md and Command Code reads
// ~/.commandcode/AGENTS.md — all documented user-level instruction files.
var runtimeSections = []runtimeSection{
	{
		client: "opencode",
		path:   ".config/opencode/AGENTS.md",
		content: `<!-- odachi:runtime:begin -->
## odachi runtime (OpenCode)

You are running odachi inside OpenCode (` + "`opencode`" + `).
- Door: the ` + "`odachi`" + ` agent in ` + "`~/.config/opencode/agents`" + ` (selected with Tab, or ` + "`default_agent`" + ` in ` + "`~/.config/opencode/opencode.json`" + `); its worker, verifier and reviewer live there too.
- Rules: in a project whose ` + "`AGENTS.md`" + ` carries the ` + "`<!-- odachi:begin -->`" + ` block, that block is the rules and its ` + "`## How you speak`" + ` wins. In a folder with no block, load ` + "`~/.agents/skills/bootstrap/SKILL.md`" + `.
- Reviewer: ` + "`odachi review --exec \"opencode run --agent odachi-reviewer --model {model} --file {prompt} \\\"Answer the review prompt in the attached file.\\\"\"`" + `; verifier: the same command with ` + "`odachi-verify`" + ` replacing ` + "`odachi-reviewer`" + `.
<!-- odachi:runtime:end -->
`,
	},
	{
		client: "claude",
		path:   ".claude/CLAUDE.md",
		content: `<!-- odachi:runtime:begin -->
## odachi runtime (Claude Code)

You are running odachi inside Claude Code (` + "`claude`" + `).
- Door: the ` + "`odachi`" + ` output style in ` + "`~/.claude/output-styles`" + ` (selected with /config); its worker, verifier and reviewer live in ` + "`~/.claude/agents`" + `.
- Rules: in a project whose ` + "`AGENTS.md`" + ` carries the ` + "`<!-- odachi:begin -->`" + ` block, that block is the rules and its ` + "`## How you speak`" + ` wins. In a folder with no block, load ` + "`~/.agents/skills/bootstrap/SKILL.md`" + `.
- Reviewer: ` + "`odachi review --exec \"claude -p --agent odachi-reviewer --model {model}\"`" + `; verifier: the same command with ` + "`odachi-verify`" + ` replacing ` + "`odachi-reviewer`" + `.
<!-- odachi:runtime:end -->
`,
	},
	{
		client: "commandcode",
		path:   ".commandcode/AGENTS.md",
		content: `<!-- odachi:runtime:begin -->
## odachi runtime (Command Code)

You are running odachi inside Command Code (` + "`commandcode`" + `).
- Door: Command Code has no primary-agent selector; ` + "`odachi-worker`" + `, ` + "`odachi-verify`" + ` and ` + "`odachi-reviewer`" + ` live in ` + "`~/.commandcode/agents`" + ` and are invoked through Command Code's agent tool.
- Rules: in a project whose ` + "`AGENTS.md`" + ` carries the ` + "`<!-- odachi:begin -->`" + ` block, that block is the rules and its ` + "`## How you speak`" + ` wins. In a folder with no block, load ` + "`~/.agents/skills/bootstrap/SKILL.md`" + `.
- Reviewer: no headless reviewer command is verified for Command Code; do not invent one. The installed ` + "`odachi-reviewer`" + ` and ` + "`odachi-verify`" + ` agents are the subagents in ` + "`~/.commandcode/agents`" + `.
<!-- odachi:runtime:end -->
`,
	},
	{
		client: "antigravity",
		path:   ".gemini/AGENTS.md",
		content: `<!-- odachi:runtime:begin -->
## odachi runtime (Antigravity CLI)

You are running odachi inside Antigravity CLI (` + "`agy`" + `).
- Door: the ` + "`odachi`" + ` agent in ` + "`~/.gemini/config/agents`" + ` (selected with /agents or ` + "`agy --agent odachi`" + `); its worker, verifier and reviewer live there too.
- Rules: in a project whose ` + "`AGENTS.md`" + ` carries the ` + "`<!-- odachi:begin -->`" + ` block, that block is the rules and its ` + "`## How you speak`" + ` wins. In a folder with no block, load ` + "`~/.agents/skills/bootstrap/SKILL.md`" + `.
- Reviewer: ` + "`odachi review --exec \"agy --agent odachi-reviewer --model {model}\"`" + `; verifier: the same command with ` + "`odachi-verify`" + ` replacing ` + "`odachi-reviewer`" + `. ` + "`{model}`" + ` is a slug from ` + "`agy models`" + `; ` + "`odachi --model`" + ` does not write Antigravity's model setting.
<!-- odachi:runtime:end -->
`,
	},
}

// RuntimeFiles returns every client's user-level runtime file, in the client
// table's order. Each File carries the home-relative path and the full marked
// block; the caller decides which chosen clients to write.
func RuntimeFiles() []File {
	out := make([]File, 0, len(runtimeSections))
	for _, section := range runtimeSections {
		out = append(out, File{Path: section.path, Content: section.content})
	}
	return out
}

// RuntimeFileFor returns the runtime file of one named client.
func RuntimeFileFor(client string) (File, bool) {
	key := strings.ToLower(strings.TrimSpace(client))
	for _, section := range runtimeSections {
		if section.client == key {
			return File{Path: section.path, Content: section.content}, true
		}
	}
	return File{}, false
}

// WithRuntimeBlock returns current with block installed or replaced in place,
// and whether the bytes changed. Every byte outside the runtime markers is
// preserved; a file with no markers keeps its bytes and gets the block after a
// blank line; an unterminated begin marker has its tail replaced so a rerun
// repairs the truncated section instead of doubling it.
func WithRuntimeBlock(current, block string) (string, bool) {
	block = strings.TrimRight(block, "\n") + "\n"
	if current == "" {
		return block, true
	}

	if start, end, ok := runtimeSpan(current); ok {
		updated := current[:start] + block + current[end:]
		return updated, updated != current
	}

	text := current
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + "\n" + block, true
}

// runtimeSpan finds the bytes the runtime block owns: from the begin marker's
// line to the end of the end marker's line. A begin marker without an end
// marker is a truncated section and its tail belongs to the block too.
func runtimeSpan(text string) (start, end int, ok bool) {
	start = runtimeLineStart(text, RuntimeBegin)
	if start < 0 {
		return 0, 0, false
	}

	rest := text[start:]
	offset := strings.Index(rest, RuntimeEnd)
	if offset < 0 {
		return start, len(text), true
	}

	end = start + offset + len(RuntimeEnd)
	if strings.HasPrefix(text[end:], "\r\n") {
		end += 2
	} else if strings.HasPrefix(text[end:], "\n") {
		end++
	}
	return start, end, true
}

// runtimeLineStart is the index of marker when it owns its own line, and -1
// when it does not: a marker inside another line is not a block odachi wrote.
func runtimeLineStart(text, marker string) int {
	for from := 0; from < len(text); {
		index := strings.Index(text[from:], marker)
		if index < 0 {
			return -1
		}
		index += from
		if index == 0 || text[index-1] == '\n' {
			return index
		}
		from = index + len(marker)
	}
	return -1
}
