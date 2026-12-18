package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/skillhome"
	skillevalapp "github.com/biggs-100/odachi/internal/app/skilleval"
	"github.com/biggs-100/odachi/internal/app/start"
	domaineval "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/domain/store"
	corpus "github.com/biggs-100/odachi/internal/skilleval"
	"github.com/biggs-100/odachi/skills"
)

const skillsEvalUsage = `usage: odachi skills eval <skill> [--exec "<command>"] [--model <id>] [--runs N] [--timeout N] [--move-home] [--recover]`

// runSkillsEval wires the exam: the corpus that ships with the binary, the disk
// the arms are built on, the shell the human named, and the home the control arm
// has to take the skill out of.
func runSkillsEval(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi skills eval", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var opts skillevalapp.Options
	flags.StringVar(&opts.Exec, "exec", "", "run this command once per draw with {prompt} as the file to read; it answers the exam")
	flags.StringVar(&opts.Model, "model", "", "the model the command runs: the record names it, so the number can be attributed")
	flags.IntVar(&opts.Runs, "runs", 3, "draws each arm answers")
	flags.IntVar(&opts.Timeout, "timeout", 600, "seconds one draw may take")
	flags.BoolVar(&opts.MoveHome, "move-home", false, "take the skill out of ~/.agents/skills for the run, and put it back")
	flags.BoolVar(&opts.Again, "again", false, "measure even when the store already holds a record for this text")
	flags.BoolVar(&opts.Recover, "recover", false, "put back what a run left out, and measure nothing")

	// The documented shape starts with the skill, so a leading argument is the
	// skill and the flags may come after it; the parser stops at the first word
	// that is not a flag, and the verb is refusal-shaped enough already.
	name := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name = args[0]
		args = args[1:]
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(stdout, skillsEvalUsage)
			return start.CodeOK
		}
		_, _ = fmt.Fprintf(stderr, "odachi: invalid flag: %s; %s\n", OneLine(err.Error()), skillsEvalUsage)
		return start.CodeBlocked
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", flags.Arg(0), skillsEvalUsage)
		return start.CodeBlocked
	}
	if name == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: the exam names one skill; "+skillsEvalUsage)
		return start.CodeBlocked
	}

	exam, err := corpus.Load(name)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Exam = exam
	opts.Skill, err = skillForEval(dir, name)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	text := map[string][]byte{}
	for _, file := range opts.Skill {
		text[file.Path] = file.Content
	}
	opts.Identity = domaineval.Identity(name, text, exam.Task, exam.Key, exam.Files, exam.Answer, exam.Respond)
	sourceNote := ""
	if _, embedded, err := worktreeSkill(dir, name); err == nil && embedded {
		if bundled, err := bundledSkill(name); err == nil {
			bundledText := map[string][]byte{}
			for _, file := range bundled {
				bundledText[file.Path] = file.Content
			}
			embeddedID := domaineval.Identity(name, bundledText, exam.Task, exam.Key, exam.Files, exam.Answer, exam.Respond)
			if embeddedID != opts.Identity {
				sourceNote = fmt.Sprintf("skill %s measured from the worktree (identity %s); this binary embeds another text (identity %s)", name, opts.Identity, embeddedID)
			}
		}
	}
	opts.Now = time.Now()

	home, err := os.UserHomeDir()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: I cannot tell where the home is: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	mover := skillhome.Mover{Skills: filepath.Join(home, ".agents", "skills")}
	// The journal lives in the clone's store, and a run that only prints the
	// prompt never writes one: a clone is not owed a file for a question.
	if opts.Exec != "" || opts.Recover {
		root, err := store.Root(dir, Git{})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: the exam keeps its journal in the clone's store, and this folder has none: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		mover.Journal = filepath.Join(root, store.Evals, store.EvalsJournal)
		opts.Record = domaineval.Path(root, name, opts.Identity)
	}

	result := skillevalapp.Run(opts, evalDisk{}, Shell{}, mover)
	if sourceNote != "" {
		result.Lines = append([]string{sourceNote}, result.Lines...)
	}
	for _, line := range result.Lines {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if result.Code != start.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+result.Message)
	}
	return result.Code
}

// skillForEval prefers the skill files of the worktree when this directory is
// the repository that carries skills/<name>/SKILL.md: check hashes those same
// bytes, so reading the binary's embedded copy here would be a second truth.
func skillForEval(dir, name string) ([]corpus.File, error) {
	if files, ok, err := worktreeSkill(dir, name); err != nil {
		return nil, err
	} else if ok {
		return files, nil
	}
	return bundledSkill(name)
}

// worktreeSkill reads one skill folder from the repository, with the same files
// and order the embedded loader uses: SKILL.md, references/*.md and assets/*.
func worktreeSkill(dir, name string) ([]corpus.File, bool, error) {
	root := filepath.Join(dir, "skills", name)
	data, err := os.ReadFile(filepath.Join(root, "SKILL.md"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("the worktree skill %q cannot be read: %w", name, err)
	}
	files := []corpus.File{{Path: "SKILL.md", Content: data}}
	for _, group := range []struct {
		folder string
		only   string
	}{{folder: "references", only: ".md"}, {folder: "assets"}} {
		entries, err := os.ReadDir(filepath.Join(root, group.folder))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, false, fmt.Errorf("the worktree skill %q folder %s cannot be read: %w", name, group.folder, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || (group.only != "" && !strings.HasSuffix(entry.Name(), group.only)) {
				continue
			}
			content, err := os.ReadFile(filepath.Join(root, group.folder, entry.Name()))
			if err != nil {
				return nil, false, fmt.Errorf("the worktree skill %q file %s cannot be read: %w", name, entry.Name(), err)
			}
			files = append(files, corpus.File{Path: path.Join(group.folder, entry.Name()), Content: content})
		}
	}
	return files, true, nil
}

// bundledSkill answers the files of one shipping skill, which are what the arm
// with the skill writes into its project. The skill is the product: a name that
// does not ship has no text to measure.
func bundledSkill(name string) ([]corpus.File, error) {
	all, err := skills.All()
	if err != nil {
		return nil, fmt.Errorf("the bundled skills cannot be read: %w", err)
	}
	for _, skill := range all {
		if skill.Name != name {
			continue
		}
		files := make([]corpus.File, 0, len(skill.Files))
		for _, file := range skill.Files {
			files = append(files, corpus.File{Path: file.Path, Content: file.Content})
		}
		return files, nil
	}
	return nil, fmt.Errorf("the skill %q does not ship with this binary: there is no text to measure", name)
}

// evalDisk is the disk one eval run writes on: every draw gets its own folder
// under the temp directory, and the run removes it when the draw is scored.
type evalDisk struct{ Files }

func (evalDisk) MkdirTemp(pattern string) (string, error) { return os.MkdirTemp("", pattern) }
func (evalDisk) MkdirAll(path string) error               { return os.MkdirAll(path, 0o755) }
