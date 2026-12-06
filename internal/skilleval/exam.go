// Package skilleval carries the exams that ship with odachi: the task an agent is
// given, and the small project it is given it in. The skills are the product, so
// the exam for one of them travels with the binary, the way the lens probe's
// fixture does: a project's copy of a skill is odachi's copy, and a measurement
// that lives in the project measures the project.
package skilleval

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	domaineval "github.com/biggs-100/odachi/internal/domain/skilleval"
)

//go:embed all:testdata/exams
var bundled embed.FS

// Root is where the exams live inside the embedded tree.
// (The pattern was written before the projects existed; the comment moves the build.)
const Root = "testdata/exams"

// Bundled is the tree this binary carries, for the tests that check what a build
// ships: an exam whose project was left out of the build is a question with no
// world to answer it in.
func Bundled() fs.FS { return bundled }

// TaskFile is the file an exam always carries: the prompt the agent is given.
// Every other file is the project the prompt is about, except the folders the
// exam uses to keep its own answer key, which start with a dot.
const TaskFile = "task.md"

// KeyFile is the criterion the exam declares: the behaviours its run is read for.
// It lives beside the task, outside the project, so it never lands in the world the
// agent works in (0401).
const KeyFile = "key.json"

// hiddenName is the suffix a fixture file carries when its real name would take
// the folder out of this module. A project's go.mod is embedded as go.mod.exam,
// because the go tool will not embed a subtree that looks like another module,
// and the run writes it back under the name the project needs.
const hiddenName = ".exam"

// AnswerDir is the folder an exam carries its own answer in: a test the exam writes
// into the arm after the run and runs, so the delivery -the number the brief decides-
// is what one behaviour reads (0411). It lives beside the key, outside the project,
// so it never lands in the world the agent works in.
const AnswerDir = "answer"

// RespondFile is the answer the exam gives when a run asks: the text the
// evaluator writes back with `odachi ask --answer` while the run is still
// going, so asking can be the path to a decision rather than a gesture
// (0433). It is optional: an exam without it leaves questions unanswered.
const RespondFile = "respond.txt"

// File is one file of the skill an exam measures: the text the client loads, and
// the path it lives at inside the skill's folder.
type File struct {
	Path    string
	Content []byte
}

// Exam is one skill's exam: which skill it measures, the prompt, the key that
// states what its run is read for, and the files of the project the prompt is
// worked in, keyed by their path under the project root with forward slashes.
type Exam struct {
	Skill string
	Task  string
	Key   domaineval.Key
	Files map[string][]byte
	// Answer is the test the exam runs on the delivered project, keyed by the path
	// it is written at under the arm. Only a key that reads the delivery carries
	// one: an answer nobody reads is a hole in the criterion (0411).
	Answer map[string][]byte
	// Respond is what the evaluator answers when a run asks in the arm, or
	// empty when the exam carries no response and questions go unanswered.
	Respond string
}

// Load answers the exam for one skill, or a refusal that names the ones that
// exist: a typo in the skill's name is answered with the list, not with an empty
// measurement.
func Load(skill string) (Exam, error) {
	names, err := Names()
	if err != nil {
		return Exam{}, err
	}
	found := false
	for _, name := range names {
		if name == skill {
			found = true
			break
		}
	}
	if !found {
		return Exam{}, fmt.Errorf("there is no exam for %q: the exams that ship are %s", skill, strings.Join(names, ", "))
	}

	return load(bundled, skill)
}

// load reads one exam from a tree, so the embedded corpus and a three-file folder in
// a test are read by the same code (0401's shape, 0411).
func load(fsys fs.FS, skill string) (Exam, error) {
	root := path.Join(Root, skill)
	task, err := fs.ReadFile(fsys, path.Join(root, TaskFile))
	if err != nil {
		return Exam{}, fmt.Errorf("the exam for %q carries no %s: %w", skill, TaskFile, err)
	}

	key, err := loadKey(fsys, root, skill)
	if err != nil {
		return Exam{}, err
	}

	project, err := folder(fsys, root, "project")
	if err != nil {
		return Exam{}, fmt.Errorf("could not read the project of %q: %w", skill, err)
	}
	if len(project) == 0 {
		return Exam{}, fmt.Errorf("the exam for %q carries no project", skill)
	}

	answer, err := folder(fsys, root, AnswerDir)
	if err != nil {
		return Exam{}, fmt.Errorf("could not read the answer of %q: %w", skill, err)
	}

	respondRaw, err := fs.ReadFile(fsys, path.Join(root, RespondFile))
	respond := ""
	switch {
	case err == nil:
		respond = strings.TrimSpace(string(respondRaw))
		if respond == "" {
			return Exam{}, fmt.Errorf("the response of %q is empty in %s: an exam that carries the file must say something", skill, RespondFile)
		}
	case errors.Is(err, fs.ErrNotExist):
		// No response carried: questions in the arm go unanswered (0433).
	default:
		return Exam{}, fmt.Errorf("could not read the response of %q: %w", skill, err)
	}
	if strings.ContainsAny(respond, "\"%\n\r") {
		return Exam{}, fmt.Errorf("the response of %q carries characters the answer command cannot quote safely in %s", skill, RespondFile)
	}

	// The answer and the key have to say the same thing: a key that asks for the
	// delivery needs a test to run, and a test nobody reads is a file that looks like
	// a measurement and decides nothing (0411).
	wants := false
	for _, rule := range key.Behaviours {
		if rule.Check == domaineval.DeliversAnswer {
			wants = true
		}
	}
	switch {
	case wants && len(answer) == 0:
		return Exam{}, fmt.Errorf("the key of %q asks for the delivery and the exam carries no %s/: the behaviour would score a file nobody wrote", skill, AnswerDir)
	case !wants && len(answer) > 0:
		return Exam{}, fmt.Errorf("the exam for %q carries %s/ and no behaviour reads it: add %s to the key or remove the folder", skill, AnswerDir, domaineval.DeliversAnswer)
	}

	return Exam{
		Skill:   skill,
		Task:    strings.TrimSpace(string(task)) + "\n",
		Key:     key,
		Files:   project,
		Answer:  answer,
		Respond: respond,
	}, nil
}

// folder reads one folder of an exam whole, keyed by the path inside it: a missing
// folder is empty, and the caller decides whether that is an answer (0411).
func folder(fsys fs.FS, root, name string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(fsys, path.Join(root, name), func(one string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, one)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(one, path.Join(root, name)), "/")
		rel = strings.TrimSuffix(rel, hiddenName)
		files[rel] = data
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return map[string][]byte{}, nil
	}
	return files, err
}

// loadKey reads the criterion an exam declares, and refuses a key this binary
// cannot score: an exam without one would pay for a run nobody decided how to read.
func loadKey(fsys fs.FS, root, skill string) (domaineval.Key, error) {
	raw, err := fs.ReadFile(fsys, path.Join(root, KeyFile))
	if err != nil {
		return domaineval.Key{}, fmt.Errorf("the exam for %q carries no %s: an exam without a key measures nothing", skill, KeyFile)
	}
	var key domaineval.Key
	if err := json.Unmarshal(raw, &key); err != nil {
		return domaineval.Key{}, fmt.Errorf("the key of %q is not readable: %w", skill, err)
	}
	if err := key.Validate(); err != nil {
		return domaineval.Key{}, fmt.Errorf("the key of %q is refused: %w", skill, err)
	}
	return key, nil
}

// Names answers the skills that have an exam, sorted, so a message is stable.
func Names() ([]string, error) {
	entries, err := fs.ReadDir(bundled, Root)
	if err != nil {
		return nil, fmt.Errorf("the exams are not where this binary expects them: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}
