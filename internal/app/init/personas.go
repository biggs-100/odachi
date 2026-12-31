package init

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/rules"
)

// PersonaDest is one client's native agent directory and what this run did
// there. It mirrors SkillDest: one row a human reads in a line and a machine
// reads in --json.
type PersonaDest struct {
	// Client is the name the skills table uses for the same program.
	Client string
	// Scope is "project" or "home": the same client has a mirror inside an
	// initialized project and a door in the home for every other folder.
	Scope string
	// Dir is the directory the client reads agents from, as the human reads it
	// (`./.opencode/agents` or `~/.config/opencode/agents`).
	Dir string
	// Written counts the files this run wrote; Kept counts the ones already
	// right.
	Written int
	Kept    int
	// Files is every agent path this run owns in that directory: the primary
	// mirror and the two subagents.
	Files []string
}

// The scope a native agent has.
const ScopeHome = "home"

// installGlobalPersonas writes the door in the human's home: the agent that
// appears in every folder, not only in the project that ran init. A home that
// cannot be written is `pending:` and exit 0, because the project half is done;
// a failure inside the project is the caller's blocked result.
func (r *runner) installGlobalPersonas() {
	if r.home == nil {
		return
	}
	home, err := r.home.Home()
	if err != nil || strings.TrimSpace(home) == "" {
		reason := "the system reported no home"
		if err != nil {
			reason = oneLine(err.Error())
		}
		r.pendGlobal("could not resolve the home to install the global agent: " + reason + "; run odachi init again")
		return
	}

	for _, client := range r.clients {
		file, ok := persona.GlobalFilesFor(client.Agent)
		if !ok {
			continue
		}

		display := "~/" + file.Path
		dir := "~/" + client.HomeDir
		path := filepath.Join(home, filepath.FromSlash(file.Path))

		exists, err := r.files.Exists(path)
		if err != nil {
			r.pendGlobal("could not check " + display + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
			continue
		}
		if exists {
			current, err := r.files.Read(path)
			if err != nil {
				r.pendGlobal("could not read " + display + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
				continue
			}
			if string(current) == file.Content {
				r.addPersonaFile(client, dir, display, true)
				r.lines = append(r.lines, personaLine(dir, client.Switch, nil, []string{persona.FileName}, false, r.dryRun))
				continue
			}
			if _, err := r.files.Backup(path); err != nil {
				r.pendGlobal("could not back up " + display + " before rewriting it: " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
				continue
			}
		}

		if err := r.files.Write(path, []byte(file.Content)); err != nil {
			r.pendGlobal("could not write " + display + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
			continue
		}
		r.addPersonaFile(client, dir, display, false)
		r.personaFiles = append(r.personaFiles, display)
		r.lines = append(r.lines, personaLine(dir, client.Switch, []string{persona.FileName}, nil, false, r.dryRun))
	}

	r.installGlobalSubagents(home)
	r.installRuntimeSections(home)
}

// installRuntimeSections installs or updates the short marked runtime section
// in each chosen client's user-level instruction file. The section names the
// client and its gate command; bytes outside its markers are the human's and
// are preserved, a differing file is backed up before the rewrite, and a client
// that is not chosen is never touched. A home that cannot be written is
// pending, like the door.
func (r *runner) installRuntimeSections(home string) {
	voice := r.voiceName
	if voice == "" {
		voice = r.voice()
	}
	for _, client := range r.clients {
		note, ok, err := rules.RuntimeFileFor(client.Agent, voice, r.skillsScope)
		if err != nil {
			r.pendGlobal("could not build the runtime section of " + client.Agent + ": " + oneLine(err.Error()) + "; run odachi init again")
			continue
		}
		if !ok {
			continue
		}
		display := "~/" + note.Path
		path := filepath.Join(home, filepath.FromSlash(note.Path))

		// ProfileState is the same gate the PATH block uses: a symlinked,
		// read-only or non-regular user-level file is never followed, replaced
		// or widened; the run names it and leaves it alone.
		state, err := r.files.ProfileState(path)
		if err != nil {
			r.pendGlobal("could not check " + display + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
			continue
		}
		if state != "absent" && state != "file" {
			r.pendGlobal(display + ": it is " + state + ", so I did not edit it; fix or replace it and run odachi init again")
			continue
		}

		exists, err := r.files.Exists(path)
		if err != nil {
			r.pendGlobal("could not check " + display + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
			continue
		}
		current := ""
		if exists {
			data, err := r.files.Read(path)
			if err != nil {
				r.pendGlobal("could not read " + display + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
				continue
			}
			current = string(data)
		}

		updated, changed := persona.WithRuntimeBlock(current, note.Content)
		if !changed {
			r.lines = append(r.lines, display+": runtime section unchanged")
			continue
		}
		verb, past := "write", "written"
		if exists {
			verb, past = "update", "updated"
			if _, err := r.files.Backup(path); err != nil {
				r.pendGlobal("could not back up " + display + " before rewriting it: " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
				continue
			}
		}
		// WriteProfile keeps the mode an existing user-level file already has:
		// a private CLAUDE.md/AGENTS.md at 0600 must not be widened to 0644 by
		// the rewrite, and a new file gets the adapter's default mode.
		if err := r.files.WriteProfile(path, []byte(updated)); err != nil {
			r.pendGlobal("could not write " + display + ": " + oneLine(err.Error()) + "; check the permissions and run odachi init again")
			continue
		}
		r.personaFiles = append(r.personaFiles, display)
		if r.dryRun {
			r.lines = append(r.lines, display+": would "+verb+" the runtime section")
		} else {
			r.lines = append(r.lines, display+": runtime section "+past)
		}
	}
}

// addPersonaFile records one generated agent file under the directory row this
// run owns for that client. A missing row is created once per client and
// directory, and personaLabels keeps each directory once for the summary.
func (r *runner) addPersonaFile(client persona.Client, dir, display string, kept bool) {
	var dest *PersonaDest
	for i := range r.personaDests {
		if r.personaDests[i].Client == client.Agent && r.personaDests[i].Dir == dir {
			dest = &r.personaDests[i]
			break
		}
	}
	if dest == nil {
		r.personaDests = append(r.personaDests, PersonaDest{Client: client.Agent, Scope: ScopeHome, Dir: dir})
		dest = &r.personaDests[len(r.personaDests)-1]
		if !slices.Contains(r.personaLabels, dir) {
			r.personaLabels = append(r.personaLabels, dir)
		}
	}
	if kept {
		dest.Kept++
	} else {
		dest.Written++
	}
	dest.Files = append(dest.Files, display)
}

// installGlobalSubagents writes the worker, the verifier and the reviewer in the
// human's home: the door is global, so the agents it invokes are global too, and
// a project that never writes `.opencode/` still has them.
func (r *runner) installGlobalSubagents(home string) {
	for _, client := range r.clients {
		if len(persona.GlobalSubagentFilesForWithModels(client.Agent, r.subagentModels)) == 0 {
			continue
		}

		dir := "~/" + client.HomeSubagentDir
		written := make([]string, 0)
		kept := make([]string, 0)
		// A failed file is reported and the next one still runs: init has
		// always finished the client's set, and the line below says what
		// arrived. The walk's error is that report, so it is never also
		// returned.
		_ = subagentSync{
			files: r.files, home: home, clients: []persona.Client{client}, models: r.subagentModels,
			file: func(client persona.Client, display, base string, isKept bool) {
				r.addPersonaFile(client, dir, display, isKept)
				if isKept {
					kept = append(kept, base)
					return
				}
				written = append(written, base)
				r.personaFiles = append(r.personaFiles, display)
			},
			fail: func(err error) bool {
				r.pendGlobal(oneLine(err.Error()) + "; check the permissions and run odachi init again")
				return true
			},
		}.run()
		r.lines = append(r.lines, personaLine(dir, "", written, kept, true, r.dryRun))
	}
}

// subagentSync brings the generated subagent files of the named clients to the
// bytes the model table renders. It is the one walk `odachi init` and the
// models hub's regeneration share, so the keep/backup/write rule cannot drift
// between the full install and the hub's rewrite (0490).
type subagentSync struct {
	files   Files
	home    string
	clients []persona.Client
	models  map[string]string
	// file is told what each synced file did: which client, the path a human
	// reads, its base name and whether it was already right.
	file func(client persona.Client, display, base string, kept bool)
	// fail is told a file that could not be synced, and answers whether the
	// walk goes on. Nil stops at the first failure, which is the hub's rule;
	// init reports it and keeps the rest of the set.
	fail func(err error) bool
}

// run walks the set and returns the first error a caller asked to stop on.
func (s subagentSync) run() error {
	for _, client := range s.clients {
		for _, file := range persona.GlobalSubagentFilesForWithModels(client.Agent, s.models) {
			display := "~/" + file.Path
			path := filepath.Join(s.home, filepath.FromSlash(file.Path))
			kept, err := syncGeneratedFile(s.files, display, path, file.Content)
			if err != nil {
				if s.fail == nil || !s.fail(err) {
					return err
				}
				continue
			}
			if s.file != nil {
				s.file(client, display, filepath.Base(file.Path), kept)
			}
		}
	}
	return nil
}

// syncGeneratedFile writes one generated file: an identical file is kept without
// a backup, a differing one is backed up before the rewrite, and a missing one is
// written. The sentence it fails with names the file, because both callers show
// it to a human.
func syncGeneratedFile(files Files, display, path, content string) (bool, error) {
	exists, err := files.Exists(path)
	if err != nil {
		return false, fmt.Errorf("could not check %s: %w", display, err)
	}
	if exists {
		current, err := files.Read(path)
		if err != nil {
			return false, fmt.Errorf("could not read %s: %w", display, err)
		}
		if string(current) == content {
			return true, nil
		}
		if _, err := files.Backup(path); err != nil {
			return false, fmt.Errorf("could not back up %s before rewriting it: %w", display, err)
		}
	}
	if err := files.Write(path, []byte(content)); err != nil {
		return false, fmt.Errorf("could not write %s: %w", display, err)
	}
	return false, nil
}

// RegenerateSubagents rewrites the global subagent files of the named clients
// with the assigned models declared -the same files installGlobalSubagents
// writes, through the same walk, rendered from the same table. It is the writer
// the models hub calls after it writes odd/review.toml's [subagents]: the file
// is the record, and this is how the record reaches the agent files without a
// full install (0490). A file already right is kept; a differing one is backed
// up first; the first failure stops and is returned.
func RegenerateSubagents(files Files, home string, clients []persona.Client, models map[string]string) error {
	return subagentSync{files: files, home: home, clients: clients, models: models}.run()
}

// pendGlobal keeps one pending line for the home half. It never changes the exit
// code: the project is ready, and the human can retry the home half alone.
func (r *runner) pendGlobal(message string) {
	if r.homePending == "" {
		r.homePending = "pending: " + message
	}
	r.lines = append(r.lines, "pending: "+message)
}

// personaLine is one destination in one line: what arrived, what was already
// there, and how the human selects the agent in that client. The last part is the
// point of the whole job — a file nobody knows how to pick is a file nobody uses.
//
// dry is the rehearsal: the line names the file as one it would write, because a
// report that says "wrote" over zero bytes is the lie the flag exists to avoid.
func personaLine(dir, switchText string, written, kept []string, subagents, dry bool) string {
	parts := make([]string, 0, 2)
	if len(written) > 0 {
		verb := "wrote "
		if dry {
			verb = "would write "
		}
		parts = append(parts, verb+humanList(written))
	}
	if len(kept) > 0 {
		parts = append(parts, humanList(kept)+" unchanged")
	}
	line := dir + ": " + strings.Join(parts, ", ")
	if len(written) > 0 && switchText != "" {
		line += "; " + switchText
	}
	if subagents {
		line += "; " + humanList(persona.SubagentNames()) + " are invoked by the agent"
	}
	return line
}
