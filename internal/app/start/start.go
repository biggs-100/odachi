// Package start implements `odachi start`: the interview that turns a human's
// answers into the four artifacts (brief, profile, fence and task document).
//
// It is pure orchestration. It declares two ports — Interview (the human) and
// Files (the disk) — and never touches os: the adapters in cmd/odachi do the
// I/O and the domain packages own the artifact formats.
//
// Exit codes are the CLI contract: 0 artifacts written, 1 blocked, 2 a human
// answer is missing. Every message is English, one line, and names the next
// action when the run is blocked.
package start

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/domain/brief"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/profile"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// Exit codes (Contract III).
const (
	// CodeOK means the artifacts were written.
	CodeOK = 0
	// CodeBlocked means an invalid flag or an existing brief.md without --force.
	CodeBlocked = 1
	// CodeNeedsAnswer means a human answer is missing and cannot be asked here.
	CodeNeedsAnswer = 2
)

// The artifact paths, relative to the project root.
const (
	briefFile   = "brief.md"
	taskDir     = "odd/tasks"
	profileFile = layout.Profile
	fenceFile   = layout.Fence
)

// Question is one interview question. Why is the one-line explanation the tutor
// shows with the question, never as a separate message.
type Question struct {
	Text    string
	Why     string
	Options []string
}

// Interview is the human port. Ask returns the raw answer, Say shows one line.
type Interview interface {
	Ask(q Question) (string, error)
	Say(line string) error
}

// Files is the disk port. Write replaces a file atomically and creates its
// parent directory; Backup copies an existing file aside before a rewrite. The
// application calls Backup itself, so "never lose the human's file" is
// observable at this seam instead of hidden inside the adapter.
type Files interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
	List(dir string) ([]string, error)
	Backup(path string) (string, error)
	Write(path string, data []byte) error
	// SameFile reports whether two paths name one file. The filesystem answers:
	// case folding and links make a string comparison the wrong question, and a
	// path that does not exist is "not the same file", never an error.
	SameFile(a, b string) (bool, error)
}

// Options is one `odachi start` invocation. Every answer flag is optional: what
// is not answered on the command line is asked, unless the profile forbids it.
type Options struct {
	Dir string

	Outcome   string
	Audience  string
	Done      []string
	Exclude   []string
	Sensitive string
	Deadline  string
	Learn     []string

	BriefPath string
	Force     bool
	Machine   bool

	// Base is where this feature starts from, as the caller read it from the
	// repository: HEAD's commit, or git's empty tree when the repository has
	// no commit yet -written into its object database, so a diff can read
	// it (0487). The task doc records it so the closing gate can name the
	// review of the feature instead of the commit that closes it. Empty
	// only when no repository answered.
	Base string

	// WaiveReview writes the human's decision that this feature lands without a
	// review verdict. It is the one ceremony a small change may skip without
	// breaking a hard rule: the proof and the fence still apply, and the waiver
	// is recorded in the task doc so the gate names it instead of hiding it.
	WaiveReview bool

	// WaiveUndo is the same decision for the row that reverts the change, and it
	// is only a decision with its reason: a refactor whose behavior did not
	// change stays green when reverted, and the tool does not guess which one it
	// is. A waiver nobody can read is a silence with a flag (0052).
	WaiveUndo       bool
	WaiveUndoReason string

	// Light opens a feature that fits one line: the requirement is quoted, one
	// step carries the same words, and there is no brief. It writes the task doc
	// and nothing else -the fence and the voice belong to the project, not to this
	// change- and the feature owes the same proof at its close (0166).
	Light bool

	// Profile is the already-resolved profile loaded by the caller from
	// odd/profile.toml. Nil means "infer it from what we can see".
	Profile *profile.Profile

	// Agents is the stored client selection, already resolved by the caller
	// from the clone's store. Empty means both, the default of a project
	// that never chose.
	Agents string

	// ExternalState says the profile lives in the user's odachi home instead of
	// the project: start records the other documents but never writes a project
	// odd/profile.toml.
	ExternalState bool

	// Store is the absolute root of the clone's state, resolved by the caller
	// from the repository's git common directory. It is where the write lock
	// lives. Empty means the project is not a git repository: there is no store
	// to lock, and the run proceeds without the lock instead of inventing one.
	Store string
}

// Result is what the CLI prints and exits with.
type Result struct {
	Code    int
	Message string
	// Lines is the block a successful run prints, one item per line. It is
	// empty for a run with nothing extra to say, which prints Message.
	Lines   []string
	Profile string
	Task    string
	Files   []string
}

// verbName is the lock owner: what the next run reads when this one is still
// writing.
const verbName = "start"

// Run performs one `odachi start`.
func Run(opts Options, interview Interview, files Files, guard lock.Lock) Result {
	r := &runner{opts: opts, interview: interview, files: files}
	if r.opts.Dir == "" {
		r.opts.Dir = "."
	}

	// The lock comes before the first read that decides anything. These four
	// artifacts are written one by one, so two interleaved runs would leave every
	// file valid and the set incoherent; the defer is what releases it when the
	// run stops on its own rules, not only when it succeeds.
	//
	// A run outside a git repository has no store to hold a lock in. That is the
	// one case where this verb writes more than one file unlocked, and it is
	// named here instead of hidden: there is nowhere else to put the file.
	held := lock.Held{}
	if r.opts.Store != "" {
		held = lock.Take(guard, r.opts.Store, verbName)
	}
	if held.Refusal != "" {
		return blocked(held.Refusal)
	}
	defer func() { _ = held.Release() }()
	return withNotice(r.run(), held.Notice)
}

// run does the work once the lock is held.
func (r *runner) run() Result {
	fromFlags, err := answersFromFlags(r.opts)
	if err != nil {
		return blocked(err.Error())
	}
	r.answers = fromFlags

	if r.opts.Light {
		return r.runLight()
	}
	if r.opts.BriefPath != "" {
		return r.runFromBrief()
	}
	return r.runFromInterview()
}

// runLight opens a one-line feature: it writes the task doc and touches nothing
// else. The fence and the voice belong to the project -a light change does not
// get to rewrite the rules it must obey- and there is no brief, because the line
// is the vision.
func (r *runner) runLight() Result {
	outcome := strings.TrimSpace(r.opts.Outcome)
	if outcome == "" {
		return blocked(`a light feature is one line: write it with odachi start --light "<the requirement>"`)
	}
	if r.opts.BriefPath != "" {
		return blocked("a light feature has no brief: drop --brief, or open a normal feature with one")
	}
	if r.hasInterviewFlags() {
		return blocked(`do not mix --light with --audience, --done, --exclude, --sensitive, --deadline or --learn; a light feature is one line: odachi start --light "<the requirement>"`)
	}

	title := taskSlug(outcome)
	path, existing, problem := r.taskPathFor(title)
	if problem != nil {
		return *problem
	}
	if existing {
		return blocked("a feature named " + title + " is already open at " + filepath.ToSlash(path) +
			"; finish it, or say what this change is in different words")
	}

	doc := taskdoc.TaskDoc{
		Title:        title,
		Base:         r.opts.Base,
		Mirror:       mirrorTopicFor(path),
		Light:        true,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: outcome}},
		History:      []string{`L1 · "` + outcome + `"`},
	}
	// The plan of a one-line change is one line. Without a step the gate treats
	// the feature as open forever and never asks for its proof. The step
	// cites S1: a light feature's one line is its only spec, and there is
	// no brief block to read it from (0496).
	grown, err := doc.AddStepBySkillsSpecs(outcome, "R1", taskdoc.Route{}, nil, []string{"S1"})
	if err != nil {
		return blocked(oneLine(err.Error()))
	}

	if problem := r.put(path, []byte(grown.Render())); problem != nil {
		return *problem
	}

	rel := filepath.ToSlash(path)
	return Result{
		Code:    CodeOK,
		Message: "done: wrote " + rel + "; slug: " + title + "; a light feature is one line, and it owes the same proof at its close; mirror to " + mirrorTopicFor(path),
		Task:    rel,
		Files:   []string{rel},
	}
}

// withNotice puts the lock's announcement in front of the run's own answer: a
// run that took over an abandoned lock says so, on its own line when it
// succeeded and at the front of the message when it did not.
func withNotice(result Result, notice string) Result {
	if notice == "" {
		return result
	}

	if result.Code == CodeOK {
		result.Lines = append([]string{notice}, result.Message)
	}
	if result.Message == "" {
		result.Message = notice
		return result
	}
	result.Message = notice + " " + result.Message
	return result
}

// runner holds the mutable state of one run.
type runner struct {
	opts      Options
	interview Interview
	files     Files
	answers   answers
	profile   profile.Profile
	written   []string
}

// runFromInterview asks what the flags did not answer, then writes the four
// artifacts.
func (r *runner) runFromInterview() Result {
	if r.briefExists() && !r.opts.Force {
		return blocked(fmt.Sprintf(
			"there is already %s; --force appends this feature as a new block and keeps the previous ones (the file is backed up first): run odachi start --force again",
			briefFile))
	}

	resolved, problem := r.resolveProfile()
	if problem != nil {
		return *problem
	}
	r.profile = resolved

	if problem := r.collect(); problem != nil {
		return *problem
	}
	return r.writeArtifacts(artifactInput{
		title:         taskSlug(r.answers.outcome),
		nonGoals:      r.answers.exclude,
		excludeReport: r.answers.exclude,
		extract:       r.answers.exclude,
		writeBrief:    true,
	})
}

// runFromBrief uses an existing brief instead of asking, and records it as
// brief.md when the draft lives somewhere else: a run that read the vision is the
// one that leaves it written. A draft that is already brief.md is the human's file
// and is never rewritten, and appending a new block to an existing brief.md needs --force.
func (r *runner) runFromBrief() Result {
	if r.hasAnswerFlags() {
		return blocked("do not mix --brief with --outcome, --audience, --done, --exclude, --sensitive, --deadline or --learn; use one of the two (odachi start --brief <file>)")
	}

	loaded, problem := r.loadBrief()
	if problem != nil {
		return *problem
	}

	record, namedBrief, problem := r.recordBrief()
	if problem != nil {
		return *problem
	}

	resolved, problem := r.resolveProfile()
	if problem != nil {
		return *problem
	}
	r.profile = resolved
	r.answers = answersFromBrief(loaded)

	title := strings.TrimSpace(loaded.Name)
	if len(slugWords(title)) == 0 {
		title = taskSlug(r.answers.outcome)
	}

	// Extraction mines what this run received as its exclusions. An external
	// draft declares its non-goals for the first time in this run, so they are
	// mined; a draft that IS brief.md carries the accumulated union every
	// older feature left behind, and mining it would mint permanent rules
	// from old prose in silence -so that lane mines nothing, exactly as the
	// flags lane mines nothing it did not flag (0486 corrections). Presets
	// keep minting from the union on both lanes either way.
	extract := loaded.NonGoals
	if namedBrief {
		extract = nil
	}

	return r.writeArtifacts(artifactInput{
		title:      title,
		nonGoals:   loaded.NonGoals,
		extract:    extract,
		writeBrief: record,
		briefDoc:   &loaded,
	})
}

// recordBrief answers whether this run writes brief.md from the draft it read: a
// draft that is already the artifact is never rewritten, whatever shape the human
// wrote it in, and a brief.md it would append to is the human's and needs --force.
// A draft that lives anywhere else is recorded, because the run that read the
// vision is the one that leaves it written (0186). The second answer is that
// same briefIsTheDraft verdict, returned so the caller threads one filesystem
// comparison into both decisions that hang on it -never rewrite brief.md, and
// never mine its accumulated non-goals for extracted rules.
func (r *runner) recordBrief() (record bool, namedBrief bool, problem *Result) {
	same, problem := r.briefIsTheDraft()
	if problem != nil {
		return false, false, problem
	}
	if same {
		return false, true, nil
	}

	target := filepath.Join(r.opts.Dir, briefFile)
	exists, err := r.files.Exists(target)
	if err != nil {
		problem := blocked(fmt.Sprintf(
			"could not check %s: %s; check the permissions and run odachi start --brief %s again",
			briefFile, oneLine(err.Error()), r.opts.BriefPath))
		return false, false, &problem
	}
	if exists && !r.opts.Force {
		problem := blocked(fmt.Sprintf(
			"there is already %s; --force appends this brief as a new block and keeps the previous ones (the file is backed up first): run odachi start --force --brief %s again",
			briefFile, r.opts.BriefPath))
		return false, false, &problem
	}
	return true, false, nil
}

// briefIsTheDraft reports whether --brief names brief.md itself: that file is the
// human's and is never rewritten by a run that only reads it. The filesystem
// answers, not a string: on Windows and macOS `Brief.md` names the same file, and
// a comparison would rewrite the artifact it promises to leave alone (0186).
func (r *runner) briefIsTheDraft() (bool, *Result) {
	source := r.opts.BriefPath
	if !filepath.IsAbs(source) {
		source = filepath.Join(r.opts.Dir, source)
	}

	same, err := r.files.SameFile(source, filepath.Join(r.opts.Dir, briefFile))
	if err != nil {
		problem := blocked(fmt.Sprintf(
			"could not compare the draft with %s: %s; check the path and run odachi start --brief %s again",
			briefFile, oneLine(err.Error()), r.opts.BriefPath))
		return false, &problem
	}
	return same, nil
}

// resolveProfile loads the profile the caller supplied or infers it from what
// the tool can observe. A profile changes ceremony, never rigor, so the only
// thing read here is how much to ask.
func (r *runner) resolveProfile() (profile.Profile, *Result) {
	if r.opts.Profile != nil {
		if err := profile.Validate(*r.opts.Profile); err != nil {
			return profile.Profile{}, failure(blocked("the profile is not valid: " + oneLine(err.Error()) + "; fix odd/profile.toml and run odachi start again"))
		}
		return *r.opts.Profile, nil
	}

	hasBrief, err := r.files.Exists(filepath.Join(r.opts.Dir, briefFile))
	if err != nil {
		return profile.Profile{}, failure(blocked("could not read the project directory: " + oneLine(err.Error()) + "; check the permissions and run odachi start again"))
	}

	name := profile.Infer(profile.Facts{HasBrief: hasBrief, Machine: r.opts.Machine})
	resolved, err := profile.Resolve(profile.Builtin(), name)
	if err != nil {
		return profile.Profile{}, failure(blocked("could not resolve the profile " + name + ": " + oneLine(err.Error())))
	}
	return resolved, nil
}

// collect asks for every answer that is still missing, following the pacing of
// the profile. It never asks when the run cannot reach a human.
func (r *runner) collect() *Result {
	if len(r.answers.missing()) == 0 {
		return nil
	}

	pacing := r.profile.Questions
	if pacing == "" {
		pacing = "one-by-one"
	}
	if pacing == "all" || r.interview == nil {
		return failure(r.needsAnswer())
	}

	for _, spec := range questionSpecs() {
		if r.answers.has(spec.field) {
			continue
		}
		value, problem := r.ask(spec)
		if problem != nil {
			return problem
		}
		r.set(spec.field, value)
	}

	// A senior sees all seven answers as one block before anything is written.
	if pacing == "batched" {
		r.showAnswers()
	}
	return nil
}

// ask runs the validation loop for one question. The write path is lenient: a
// human who types something unexpected is told what fits and asked again.
func (r *runner) ask(spec questionSpec) (string, *Result) {
	question := Question{Text: spec.text, Why: spec.why, Options: spec.options}

	for {
		raw, err := r.interview.Ask(question)
		if err != nil {
			// A terminal that died mid-question and a run with no terminal are
			// the same state: the human is not there. The actionable answer is
			// the flags that unblock the run, not the adapter's read error.
			return "", failure(r.needsAnswer())
		}
		value := strings.TrimSpace(raw)

		switch spec.field {
		case fieldOutcome:
			if len(slugWords(value)) == 0 {
				if problem := r.say(retryOutcome); problem != nil {
					return "", problem
				}
				continue
			}
			return value, nil
		case fieldAudience:
			if normalized, ok := normalizeAudience(value); ok {
				return normalized, nil
			}
			if problem := r.say("did not understand " + quote(value) + ": write 1 (phone), 2 (computer) or 3 (both)"); problem != nil {
				return "", problem
			}
		case fieldDone:
			if value == "" {
				if problem := r.say("I need at least one way to know it worked; write it on one line"); problem != nil {
					return "", problem
				}
				continue
			}
			return value, nil
		case fieldSensitive:
			if normalized, ok := normalizeSensitive(value); ok {
				return normalized, nil
			}
			if problem := r.say("did not understand " + quote(value) + ": write 1 (none), 2 (names), 3 (health) or 4 (money)"); problem != nil {
				return "", problem
			}
		case fieldDeadline:
			if normalized, ok := normalizeDeadline(value); ok {
				return normalized, nil
			}
			if problem := r.say("did not understand " + quote(value) + ": write 1 (today), 2 (this week) or 3 (no rush)"); problem != nil {
				return "", problem
			}
		default: // fieldExclude, fieldLearn: free text, empty is allowed
			return value, nil
		}
	}
}

// say shows one line to the human. A closed output is a missing human answer,
// not a crash.
func (r *runner) say(line string) *Result {
	if err := r.interview.Say(line); err != nil {
		return failure(Result{Code: CodeNeedsAnswer, Message: oneLine(
			"could not show the question: " + err.Error() + "; run odachi start again in a terminal")})
	}
	return nil
}

// set stores a raw answer in the field it belongs to.
func (r *runner) set(f field, value string) {
	switch f {
	case fieldOutcome:
		r.answers.outcome = value
	case fieldAudience:
		r.answers.audience = value
	case fieldDone:
		r.answers.done = appendUnique(r.answers.done, value)
	case fieldExclude:
		for _, item := range splitList(value) {
			if len(slugWords(item)) > 0 {
				r.answers.exclude = appendUnique(r.answers.exclude, item)
			}
		}
	case fieldSensitive:
		r.answers.sensitive = value
	case fieldDeadline:
		r.answers.deadline = value
	case fieldLearn:
		for _, item := range splitList(value) {
			r.answers.learn = appendUnique(r.answers.learn, item)
		}
	}
}

// showAnswers prints the seven answers together, before anything is written.
func (r *runner) showAnswers() {
	lines := []string{
		"this is how your answers look; if they are right, I write the files",
		"1 · what you want to exist: " + r.answers.outcome,
		"2 · who uses it: " + audienceLabel(r.answers.audience),
		"3 · how you know it worked: " + strings.Join(r.answers.done, "; "),
		"4 · what it does not include: " + orNone(r.answers.exclude),
		"5 · sensitive data: " + sensitiveLabel(r.answers.sensitive),
		"6 · time: " + deadlineLabel(r.answers.deadline),
		"7 · what you want to learn: " + orNone(r.answers.learn),
	}
	for _, line := range lines {
		if problem := r.say(line); problem != nil {
			return
		}
	}
}

// needsAnswer reports every flag that would unblock a run with no human.
func (r *runner) needsAnswer() Result {
	flags := readableFlags(r.answers.missing())
	return Result{Code: CodeNeedsAnswer, Message: oneLine(
		"answers are missing and this run cannot ask: " +
			strings.Join(flags, ", ") +
			"; run odachi start again with those flags (or pass --brief <file>)")}
}

// briefExists reports whether brief.md is already there.
func (r *runner) briefExists() bool {
	exists, err := r.files.Exists(filepath.Join(r.opts.Dir, briefFile))
	return err == nil && exists
}

// hasAnswerFlags reports whether the caller also supplied answers on the
// command line, which would otherwise be silently ignored next to --brief.
func (r *runner) hasAnswerFlags() bool {
	return r.opts.Outcome != "" || r.hasInterviewFlags()
}

// hasInterviewFlags reports whether the caller supplied interview answers
// other than the outcome itself. Next to --light they would be silently
// ignored: the lane writes one line and no brief, fence or profile, so an
// exclusion or an audience given beside it would promise what never lands.
func (r *runner) hasInterviewFlags() bool {
	return r.opts.Audience != "" ||
		len(r.opts.Done) > 0 ||
		len(r.opts.Exclude) > 0 ||
		r.opts.Sensitive != "" ||
		r.opts.Deadline != "" ||
		len(r.opts.Learn) > 0
}

// loadBrief reads and parses the brief named by --brief.
func (r *runner) loadBrief() (brief.Brief, *Result) {
	if sensitive.Path(filepath.ToSlash(r.opts.BriefPath)) {
		return brief.Brief{}, failure(blocked(fmt.Sprintf(
			"the brief path %s is sensitive; choose another file and run odachi start --brief <path> again", r.opts.BriefPath)))
	}
	path := r.opts.BriefPath
	if !filepath.IsAbs(path) {
		path = filepath.Join(r.opts.Dir, path)
	}

	data, err := r.files.Read(path)
	if err != nil {
		return brief.Brief{}, failure(blocked(fmt.Sprintf(
			"could not read the brief %s: %s; check --brief and run odachi start again",
			r.opts.BriefPath, oneLine(err.Error()))))
	}

	loaded := brief.Parse(string(data))
	if len(loaded.Outcome) == 0 {
		return brief.Brief{}, failure(blocked(fmt.Sprintf(
			`the brief %s has no "## What must exist"; add it and run odachi start --brief %s again`,
			r.opts.BriefPath, r.opts.BriefPath)))
	}
	// A draft with outcomes but no "done when" is a vision nobody can check:
	// recording it would leave brief.md incomplete and let the gate say so
	// later. The run that reads the draft refuses it here, naming the missing
	// sections, and writes nothing.
	if missing := loaded.Missing(); len(missing) > 0 {
		return brief.Brief{}, failure(blocked(fmt.Sprintf(
			"the brief %s is incomplete: missing %s; add %s and run odachi start --brief %s again",
			r.opts.BriefPath, strings.Join(missing, ", "), strings.Join(missing, ", "), r.opts.BriefPath)))
	}
	return loaded, nil
}

// failure boxes a blocked/needs-answer result for the internal call chain.
func failure(result Result) *Result {
	return &result
}

// blocked is a Result with exit code 1.
func blocked(message string) Result {
	return Result{Code: CodeBlocked, Message: oneLine(message)}
}

// oneLine keeps every message to a single line, whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}
