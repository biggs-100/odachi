// Package rules renders the odachi block of AGENTS.md — the one text an agent
// obeys on every session — with the voice of the profile in force as its last
// section.
//
// One owner for one text. `odachi init` writes the whole block and `odachi level
// --to <profile>` rewrites the voice section in place, and both go through this
// package: a second copy of the rules is a second set of rules, and an agent
// that reads one while the binary enforces the other is being lied to.
//
// The block is the artifact, not a summary of it: it says what odachi is, the
// five hard rules the gate enforces, the six verbs, and how the agent talks. It
// has to make sense to an agent that knows nothing about this project, which is
// why the text is pinned byte for byte by test instead of asserted by pieces.
//
// It is pure: no filesystem, no os. The app layer decides where the project is
// and writes the bytes.
package rules

import (
	"strings"

	"github.com/biggs-100/odachi/internal/domain/persona"
)

const (
	// File is where the block lives, relative to the project root. Every client
	// odachi knows reads AGENTS.md; that is the whole reason the voice moved
	// here from a per-client file nobody's selector listed.
	File = "AGENTS.md"
	// Begin and End are the markers the block lives between, so replacing it
	// never touches a line the human wrote around it.
	Begin = "<!-- odachi:begin -->"
	End   = "<!-- odachi:end -->"
	// Section is the heading of the block's last section: how the agent talks.
	// It is the one part of the block that changes with the profile, and the
	// only part `odachi level --to` rewrites.
	Section = "## How you speak"
	// SectionES is the read-only alias for blocks written before the language
	// migration. New blocks use Section; old ones still rewrite their voice.
	SectionES = "## Cómo hablás"
)

// headTop, headRest and headTail are the block up to and including the blank line
// that opens the voice section, split where the answer depends on where the craft
// lives. Binding them in Body is what keeps the two voices from differing anywhere
// but in that section: everything here is the same bytes whatever voice is in
// force, and only the two sentences about the skills change with the scope.
const (
	headTop = `
# Project rules (odachi)

odachi is a binary and four plain-text artifacts —brief, task doc, proof and
profile—. The binary enforces the gate; the artifacts are the memory. The human
decides the vision and what is non-negotiable; the agent executes with craft. If
unsure where context lives: ` + "`odachi recall`" + ` for a bounded memory card and search,
` + "`odachi progress --brief`" + ` for the current vision, ` + "`odd/tasks/`" + ` for the plan,
`
	headRest = `
Four hard rules. They are not advice: ` + "`odachi check`" + ` enforces them.

1. Brief before code. If ` + "`brief.md`" + ` is not complete, run ` + "`odachi start`" + ` first.
   Without a written vision, nothing is built.
2. Nothing outside the fence. If something is in "Not included", do not touch it:
   ask with ` + "`odachi ask \"<question>\"`" + `. ` + "`check`" + ` enforces the fence.
3. Do not say "done" without proof. Done is ` + "`odachi check --run \"<command>\"`" + ` green,
   with the output saved in ` + "`proof/`" + `. Without that, it is not done.
4. Review is not optional when on. A non-passive local close owes a valid verdict;
   a named ` + "`Risk:`" + ` owes independent verification. On non-passive code, use
   ` + "`Risk: none - <written reason>`" + `: missing, unknown or bare ` + "`none`" + ` is invalid.
   Mode off makes review and verification optional; ` + "`--no-review`" + ` bypasses one run.
   Review approval never authorizes push, pull request, merge, tag or release.

The close is ordered: ` + "`odachi plan --done T1`" + ` stages the task doc (pass ` + "`--commit <sha>`" + ` when the worktree is dirty),
then ` + "`odachi check --run \"<command>\"`" + ` proves the staged tree, a review with ` + "`odachi review --ack <token>`" + ` judges it
when mode is on, and only then the staged task doc is committed. The commit-msg hook refuses an out-of-order
commit naming the missing proof, verdict or ack.

And one about small pieces, because a person reads the history: one task-doc step,
one commit. No command decides whether a commit is a step; this is craft, not a gate
check.

A step another agent runs is handed with ` + "`odachi delegate <taskdoc> --step T1 --reason <reason>\n--trigger \"<evidence>\" --return-bound <tokens> --surface <path> --command \"<command>\"`" + `:
the surfaces and the commands come from the invocation (at least one of each), and the
skills are the ones the plan recorded. A hand-off missing any of them is refused.

The method has a name: Proof-Driven Development (ADR 0031). The proof is the
atom: a green run of this tree, in ` + "`proof/`" + `, named by the tree that produced it.
The verdict is the judgment, and the fence is the human's line. A new project is
not set up until the first proof exists.

One more, about folders. This project is this repository. Another folder is another
project —its own brief, its own fence, its own store, its own memory—, and odachi is
never read or run there, and its files are never touched, unless the human asks for it.

And one about asking, because the human is in the loop. A question is answered, not
implemented: an answer is not a proposal, and work starts when the human asks for it or
approves one. An irreversible action —push, pull request, merge, tag or release, an
install, another folder— names its exact target and waits for a yes. Ask at the gate,
once: a question that would not change what you do next is noise.

One more, about scratch. Two different things live outside the tree. A note a later
turn has to read —a plan, a draft— lives in ` + "`.git/odachi/scratch/`" + `, never loose in the
git directory: the tree must stay clean, and a file with no folder is one nobody can
find or empty again; ` + "`odachi clean --apply`" + ` empties that folder. A build artifact and a
transport a command takes as a path —a binary, a pull request body, a prompt answer—
are not notes: they live in the temp folder and die with the run, because the clone
keeps notes, not builds.

One more, about memory. Query it in bounded views, never by reading whole
` + "`brief.md`" + `, ` + "`CHANGELOG.md`" + ` or ` + "`docs/next-session.md`" + `: ` + "`odachi recall`" + ` builds the
current card and searches brief, tasks, changelog and ` + "`odd/memory/`" + `;
` + "`odachi progress --brief`" + ` prints the current vision block; ` + "`odachi resume`" + ` prints
the next-session facts; ` + "`odachi changelog`" + ` prints one release section. Durable
lessons and waiting decisions live in ` + "`odd/memory/`" + `, one topic per file.

One more, about closing. When the human says the session is over —"cerramos sesión",
"seguimos mañana"— a project that keeps ` + "`docs/next-session.md`" + ` rewrites that file before
the agent says it is closed, by running ` + "`odachi resume --write`" + `; measured lessons and the
decisions that wait live under ` + "`odd/memory/`" + `, one topic per file, and the file is what
the next session reads; ` + "`odachi doctor`" + ` says when it went stale.
`
	headTail = `
## The six verbs

- ` + "`odachi start`" + ` — the interview: writes brief, profile, fence and task doc.
- ` + "`odachi ask \"<question>\"`" + ` — records an open question; with ` + "`--answer`" + ` it answers it.
- ` + "`odachi level`" + ` — shows your facts and proposes senior when earned; with ` + "`--to <profile>`" + ` it applies the profile and this voice.
- ` + "`odachi summary`" + ` — what is done in each feature.
- ` + "`odachi check`" + ` — is it ready? brief, fence, open questions, planned requirements and proof; with ` + "`--run`" + ` it runs the proof.
- ` + "`odachi init`" + ` — writes this block, the hook, the skills and the profile voice.

` + Section + `

`
)

// skillsParagraph and skillsPlace are the two sentences that depend on where the
// craft lives: a project that carries its own copy reads one folder, and a project
// that keeps it in the machine reads the other. Naming both and letting the reader
// choose was tried and it lies whenever a stale copy survives -the run says the
// machine copy is the live one and the block pointed at the copy nothing refreshes.
func skillsParagraph(scope string) string {
	if scope == persona.SkillsHome {
		return "the skills for the craft: " + "`~/.agents/skills/`" + ", the copy this machine keeps.\n"
	}
	return "the skills for the craft: " + "`.agents/skills/`" + ", this project's copy.\n"
}

// skillsPlace is the line the agent reads before acting, in the same two cases.
func skillsPlace(scope string) string {
	if scope == persona.SkillsHome {
		return "Skills: the ones in " + "`~/.agents/skills/`" + ", the copy this machine keeps; inside this project, load " + "`drive`" + " before acting: it is the manual.\n"
	}
	return "Skills: the ones in " + "`.agents/skills/`" + "; inside this project, load " + "`drive`" + " before acting: it is the manual.\n"
}

// Body returns the text of the block without its markers, trailing newline
// included. It is what a native agent file mirrors: the agent must read the same
// words as the block, and the markers only exist so AGENTS.md can be edited in
// place.
//
// Body is the block for a voice in the default scope: the machine's copy, the
// answer this tool installs since 0242. BodyFor is the same text for the scope
// the run resolved.
func Body(voice string) (string, error) { return BodyFor(voice, persona.SkillsHome) }

// BodyFor is Body with the scope the craft lives in: persona.SkillsHome names the
// machine's copy, and anything else -including a project that never chose- names
// the project's.
func BodyFor(voice, scope string) (string, error) {
	body, err := persona.Voice(voice)
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(headTop, "\n") + skillsParagraph(scope) + headRest + "\n" + skillsPlace(scope) + headTail + body, nil
}

// Block is the whole block in the default scope; BlockFor names the scope.
func Block(voice string) (string, error) { return BlockFor(voice, persona.SkillsHome) }

// BlockFor returns the whole block for one voice and one scope, trailing newline
// included, with the markers that let WithBlock replace it in place.
func BlockFor(voice, scope string) (string, error) {
	body, err := BodyFor(voice, scope)
	if err != nil {
		return "", err
	}
	return Begin + "\n" + body + End + "\n", nil
}

// BodyIn returns the text between the markers of a complete block, or false when
// the file has no complete block. It is the mirror's source of truth: a native
// agent file written from this text cannot disagree with the block the agent
// reads, even after the human edited the rules by hand.
// fold is what a reader sees: CRLF becomes LF. A checkout is not an edit -a Windows clone
// with core.autocrlf=true gives every line a CR- and every reader below parses by line, so
// the endings are folded once, here, instead of in each caller. The writer never folds: a
// file keeps the line endings its platform gave it.
func fold(text string) string {
	return strings.ReplaceAll(text, "\r\n", "\n")
}

func BodyIn(content string) (string, bool) {
	content = fold(content)
	begin := lineStart(content, Begin)
	if begin < 0 {
		return "", false
	}
	offset := lineStart(content[begin:], End)
	if offset < 0 {
		return "", false
	}
	body := content[begin+len(Begin) : begin+offset]
	return strings.TrimPrefix(body, "\n"), true
}

// WithBlock returns content with the block replaced in place, or appended when
// the file has no block yet. It is `odachi init`'s write: the block is generated
// whole, so an upgrade refreshes every rule at once.
//
// A file with an opening marker and no closing one is treated as a truncated
// block: it is replaced from the marker to the end instead of gaining a second
// one.
func WithBlock(content, voice string) (string, error) {
	return WithBlockFor(content, voice, persona.SkillsHome)
}

// WithBlockFor is WithBlock for the scope the run resolved.
func WithBlockFor(content, voice, scope string) (string, error) {
	block, err := BlockFor(voice, scope)
	if err != nil {
		return content, err
	}

	begin := strings.Index(content, Begin)
	if begin < 0 {
		return appendBlock(content, block), nil
	}

	end := strings.Index(content[begin:], End)
	if end < 0 {
		return content[:begin] + block, nil
	}
	rest := content[begin+end+len(End):]
	if newline := strings.IndexByte(rest, '\n'); newline >= 0 {
		rest = rest[newline+1:]
	} else {
		rest = ""
	}
	return content[:begin] + block + rest, nil
}

// appendBlock puts the block at the end of a file that does not have one,
// separated by one blank line, and keeps every byte that was already there.
func appendBlock(content, block string) string {
	if strings.TrimSpace(content) == "" {
		return block
	}
	return strings.TrimRight(content, "\n") + "\n\n" + block
}

// WithVoice returns content with the block's voice section rewritten in place.
// It is `odachi level --to`'s write, and it owns exactly one section: every other
// byte of the file —the rules, the verbs, whatever the human wrote above and
// below— is preserved, the way the .gitignore block preserves its file.
//
// The heading names the language the block speaks, so it is rewritten too: a
// block written before the language migration says `## Cómo hablás`, and an
// English voice under a Spanish heading reads as a section nobody meant.
//
// A block written before the voice moved into it has no section, and it gains one
// as the last section of the block. A file with no block is returned untouched:
// writing the whole block is init's job, and level never invents a block for a
// file odachi did not write.
//
// changed is false when the bytes are already what they should be, so a second
// run writes nothing at all.
func WithVoice(content, voice string) (string, bool, error) {
	body, err := persona.Voice(voice)
	if err != nil {
		return content, false, err
	}

	at := locateVoice(content)
	if !at.ok {
		return content, false, nil
	}
	if at.insert {
		added := content[:at.end] + "\n" + Section + "\n\n" + body + content[at.end:]
		return added, true, nil
	}

	updated := content[:at.heading] + Section + "\n\n" + body + content[at.end:]
	return updated, updated != content, nil
}

// VoiceIn returns the voice a file already publishes, and whether it publishes
// one at all. A block written before the voice moved into it has no section, and
// that is a state to report, not a voice to guess. The text comes back trimmed,
// because a human's trailing blank line is not a different voice.
func VoiceIn(content string) (string, bool) {
	content = fold(content)
	at := locateVoice(content)
	if !at.ok || at.insert {
		return "", false
	}
	return strings.TrimSpace(content[at.start:at.end]), true
}

// HasBlock reports whether content carries a complete odachi block. A truncated
// block is not one: `odachi init` repairs it, and a check that called it complete
// would leave the agent without rules.
func HasBlock(content string) bool {
	return locateVoice(fold(content)).ok
}

// voiceSpan is where a block keeps its voice: the heading line, and the body the
// heading owns.
type voiceSpan struct {
	heading    int  // the heading line, when insert is false
	start, end int  // the body
	insert     bool // insert says the block has no voice section yet
	ok         bool
}

// locateVoice finds the bytes the voice section owns. insert says the block has
// no voice section yet, and then start == end is the line it belongs before: the
// end of the block, so the voice is always the last section.
func locateVoice(text string) voiceSpan {
	begin := lineStart(text, Begin)
	if begin < 0 {
		return voiceSpan{}
	}

	offset := lineStart(text[begin:], End)
	if offset < 0 {
		return voiceSpan{}
	}
	endMarker := begin + offset

	heading, length := sectionHeading(text[begin:endMarker])
	if heading < 0 {
		return voiceSpan{start: endMarker, end: endMarker, insert: true, ok: true}
	}

	at := voiceSpan{heading: begin + heading, ok: true}
	at.start = at.heading + length
	if strings.HasPrefix(text[at.start:], "\n") {
		at.start++
	}

	// The body stops at the next heading line, so a section that is not last —
	// a human moved it, or an older block grew one after it — keeps what follows.
	at.end = endMarker
	for from := at.start; from < endMarker; {
		newline := strings.IndexByte(text[from:endMarker], '\n')
		if newline < 0 {
			break
		}
		lineStart := from + newline + 1
		if lineStart >= endMarker {
			break
		}
		if text[lineStart] == '#' {
			at.end = lineStart
			break
		}
		from = lineStart
	}
	return at
}

// lineStart is the index of the marker when it owns its own line, and -1 when it
// does not: a marker inside another line is not a block this tool wrote.
// sectionHeading finds the voice heading and how long it is, preferring the
// English one. The Spanish alias keeps a block written before the language
// migration readable and rewritable.
func sectionHeading(text string) (pos, length int) {
	if heading := lineStart(text, Section); heading >= 0 {
		return heading, len(Section)
	}
	if heading := lineStart(text, SectionES); heading >= 0 {
		return heading, len(SectionES)
	}
	return -1, 0
}

func lineStart(text, marker string) int {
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
