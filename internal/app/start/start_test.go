package start_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/domain/brief"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
	"github.com/biggs-100/odachi/internal/domain/rules"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// The seven questions and their why, verbatim from Contract III. They live in
// the test on purpose: a reworded question would silently stop teaching. The why
// is two or three lines: what the answer decides and what changes with it.
var wantQuestions = []string{
	"What do you want to exist when we finish? (one sentence, in your own words)",
	"Who uses it, and from where? (1 phone · 2 computer · 3 both)",
	"How will you know it worked? (I propose three; you can write your own)",
	"What do you NOT want in this first version? (choose as many as you like)",
	"Is there sensitive data? (1 none · 2 names · 3 health · 4 money)",
	"How much time do you have for the first usable version? (1 today · 2 this week · 3 no rush)",
	"What would you like to learn along the way? (choose one or two)",
}

var wantWhys = []string{
	"this sentence is the project's north: without it there is nothing to build.\n" +
		"in your own words it is what you reread later to know whether we are still on track.",
	"it changes every later decision -where the data lives, how the screen is built, what testing means-.\n" +
		"it is the most expensive answer to change late, so decide it now.",
	"these are acceptance criteria: they separate \"it works\" from \"I think it works\".\n" +
		"each one must be observable, because the gate will ask for a command that shows it.",
	"this is the fence: what you name here the agent may not touch, even if it looks easy.\n" +
		"it prevents 40 half-done things, and a senior says no before building.",
	"it decides what cannot leave the project from day one.\n" +
		"if there is any, the brief names it and every later decision respects it.",
	"it decides how much we cut: a shorter deadline buys a smaller first version, not a faster whole one.\n" +
		"a project that never finishes teaches nothing.",
	"the tutor needs to know which concepts deserve a deeper explanation and which can stay a sentence.\n" +
		"this is what takes you past novice: the work becomes the lesson.",
}

const outcome = "Quiero reservar turnos desde el teléfono"

// expectedBrief is the exact artifact the interview produces for the answers
// below: canonical headers (Contract A), the outcome verbatim, and one durable
// decision per answered question.
const expectedBrief = `# quiero-reservar-turnos

## What must exist
- ` + outcome + `

## Done when
- Reservo un turno y aparece en la agenda

## Not included (first version)
- pagos
- login

## Decisions taken
- It is used from the phone.
- Sensitive data: money; it does not leave the project from day one.
- First usable version: this week.
- Wants to learn: tests.
`

const expectedProfile = `name         = "novato"
extends      = ""
brief_source = "interview"
questions    = "one-by-one"
assumptions  = "never"
output       = "line"
proof        = "command"
explain      = "why"
`

const expectedFence = `[[rule]]
not   = "pagos"
paths = ["payment*", "**/payments/**"]
deps  = ["stripe", "mercadopago"]

[[rule]]
not   = "login"
paths = ["**/login*", "**/auth/login*"]
deps  = []
`

const expectedTask = `# quiero-reservar-turnos
Mirror: odd/0001-quiero-reservar-turnos/tasks

## Requirements (verbatim, from the user)
R1 · "` + outcome + `"

## Done when
- Reservo un turno y aparece en la agenda

## Steps

## History
L1 · "` + outcome + `"
`

// interviewAnswers answers all seven questions in the order the interview asks
// them, mixing numbers (the human types "1") with free text.
func interviewAnswers() []string {
	return []string{
		outcome,
		"1",
		"Reservo un turno y aparece en la agenda",
		"pagos, login",
		"4",
		"2",
		"tests",
	}
}

// flagsCarryTheSameAnswers describes the same run without a human: every
// answer arrives as a flag. Store is the root the caller resolved from the
// repository; the lock lives there, so the run that passes a port takes it.
func flagsCarryTheSameAnswers() start.Options {
	return start.Options{
		Store:     "store",
		Outcome:   outcome,
		Audience:  "phone",
		Done:      []string{"Reservo un turno y aparece en la agenda"},
		Exclude:   []string{"pagos", "login"},
		Sensitive: "money",
		Deadline:  "week",
		Learn:     []string{"tests"},
	}
}

func novatoProfile(t *testing.T) *profile.Profile {
	t.Helper()
	p, err := profile.Resolve(profile.Builtin(), "novato")
	if err != nil {
		t.Fatalf("resolve novato: %v", err)
	}
	return &p
}

func TestScriptedInterviewWritesExactlyTheFourArtifacts(t *testing.T) {
	var events []string
	files := newFakeFiles(nil, &events)
	interview := newScriptedInterview(&events, interviewAnswers()...)

	got := start.Run(start.Options{}, interview, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	wantFiles := []string{
		"brief.md",
		"odd/profile.toml",
		"odd/fence.toml",
		"odd/tasks/0001-quiero-reservar-turnos.md",
	}
	if strings.Join(got.Files, "|") != strings.Join(wantFiles, "|") {
		t.Errorf("Files = %v, want %v", got.Files, wantFiles)
	}

	if briefPath := filepath.Join("odd", "profile.toml"); files.content(t, briefPath) != expectedProfile {
		t.Errorf("profile.toml =\n%s\nwant\n%s", files.content(t, briefPath), expectedProfile)
	}
	if fencePath := filepath.Join("odd", "fence.toml"); files.content(t, fencePath) != expectedFence {
		t.Errorf("fence.toml =\n%s\nwant\n%s", files.content(t, fencePath), expectedFence)
	}
	taskPath := filepath.Join("odd", "tasks", "0001-quiero-reservar-turnos.md")
	if got := files.content(t, taskPath); got != expectedTask {
		t.Errorf("task doc =\n%s\nwant\n%s", got, expectedTask)
	}

	parsed := brief.Parse(files.content(t, "brief.md"))
	if len(parsed.Outcome) != 1 || parsed.Outcome[0] != outcome {
		t.Errorf("brief outcome = %q, want the answer verbatim %q", parsed.Outcome, outcome)
	}
	if len(parsed.DoneWhen) != 1 || parsed.DoneWhen[0] != "Reservo un turno y aparece en la agenda" {
		t.Errorf("brief done-when = %q", parsed.DoneWhen)
	}
	if len(parsed.NonGoals) != 2 || parsed.NonGoals[0] != "pagos" || parsed.NonGoals[1] != "login" {
		t.Errorf("brief non-goals = %q, want [pagos login]", parsed.NonGoals)
	}
	if missing := parsed.Missing(); len(missing) != 0 {
		t.Errorf("the generated brief is incomplete: %q", missing)
	}

	doc := taskdoc.Parse(files.content(t, taskPath))
	if len(doc.Requirements) != 1 || doc.Requirements[0].ID != "R1" || doc.Requirements[0].Text != outcome {
		t.Errorf("R1 = %+v, want the outcome verbatim", doc.Requirements)
	}
	if len(doc.History) != 1 || doc.History[0] != `L1 · "`+outcome+`"` {
		t.Errorf("L1 = %q, want the outcome verbatim", doc.History)
	}
	if len(doc.Steps) != 0 {
		t.Errorf("Steps = %v, want none: the agent writes them, not start", doc.Steps)
	}

	if got := files.content(t, "brief.md"); got != expectedBrief {
		t.Errorf("brief.md =\n%s\nwant\n%s", got, expectedBrief)
	}
}

// TestWhyTravelsWithTheQuestionAndNeverAlone is the tutor rule: the explanation
// is part of the question block, never a follow-up message the human can miss.
// TestStartTellsTheAgentToCommitThePlan: start writes four artifacts (brief,
// profile, fence and task doc) and the plan is all of them. If they do not land
// together, the pair can split (0031) or a reset can lose them.
func TestStartTellsTheAgentToCommitThePlan(t *testing.T) {
	var events []string
	files := newFakeFiles(nil, &events)
	interview := newScriptedInterview(&events, interviewAnswers()...)

	got := start.Run(start.Options{}, interview, files, nil)

	for _, want := range []string{"commit what start wrote", "the plan", "before you build"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("Message = %q, want it to contain %q", got.Message, want)
		}
	}
}

func TestWhyTravelsWithTheQuestionAndNeverAlone(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)

	start.Run(start.Options{}, interview, newFakeFiles(nil, &events), nil)

	if len(interview.questions) != len(wantQuestions) {
		t.Fatalf("asked %d questions, want %d", len(interview.questions), len(wantQuestions))
	}
	for i, question := range interview.questions {
		if question.Text != wantQuestions[i] {
			t.Errorf("question %d = %q, want %q", i+1, question.Text, wantQuestions[i])
		}
		if question.Why != wantWhys[i] {
			t.Errorf("why %d = %q, want %q", i+1, question.Why, wantWhys[i])
		}
		if lines := strings.Split(question.Why, "\n"); len(lines) < 2 || len(lines) > 3 {
			t.Errorf("why %d has %d lines, want 2 or 3: %q", i+1, len(lines), question.Why)
		}
	}
	for _, line := range interview.said {
		for _, why := range wantWhys {
			if strings.Contains(line, why) {
				t.Errorf("the why was printed as its own message: %q", line)
			}
		}
	}
}

// TestEmptyOutcomeIsRejectedAndAskedAgain: question 1 carries the whole
// project, so an empty answer is never silently accepted.
func TestEmptyOutcomeIsRejectedAndAskedAgain(t *testing.T) {
	var events []string
	answers := append([]string{"", "   ", outcome}, interviewAnswers()[1:]...)
	interview := newScriptedInterview(&events, answers...)

	got := start.Run(start.Options{}, interview, newFakeFiles(nil, &events), nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if len(interview.questions) != len(wantQuestions)+2 {
		t.Fatalf("asked %d questions, want %d (question 1 asked three times)", len(interview.questions), len(wantQuestions)+2)
	}
	for i := 0; i < 3; i++ {
		if interview.questions[i].Text != wantQuestions[0] {
			t.Errorf("question %d = %q, want question 1", i+1, interview.questions[i].Text)
		}
	}
	if len(interview.said) != 2 {
		t.Fatalf("said %q, want two rejection messages", interview.said)
	}
	for _, line := range interview.said {
		assertOneLine(t, line)
		if !strings.Contains(line, "write it again") {
			t.Errorf("rejection message %q does not ask again", line)
		}
	}
}

// TestInvalidAudienceAnswerIsExplainedAndAskedAgain keeps the write path
// lenient: a human who types "tablet" gets told what the options are.
func TestInvalidAudienceAnswerIsExplainedAndAskedAgain(t *testing.T) {
	var events []string
	answers := []string{outcome, "tablet", "1"}
	answers = append(answers, interviewAnswers()[2:]...)
	interview := newScriptedInterview(&events, answers...)

	got := start.Run(start.Options{}, interview, newFakeFiles(nil, &events), nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if len(interview.said) != 1 {
		t.Fatalf("said %q, want one explanation for the invalid answer", interview.said)
	}
	if !strings.Contains(interview.said[0], "did not understand") {
		t.Errorf("explanation = %q, want it to name the invalid answer", interview.said[0])
	}
}

// TestBatchedShowsEveryAnswerTogetherBeforeWriting: a senior answers all seven
// and sees them as a block before a single byte hits the disk.
func TestBatchedShowsEveryAnswerTogetherBeforeWriting(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)
	senior, err := profile.Resolve(profile.Builtin(), "senior")
	if err != nil {
		t.Fatalf("resolve senior: %v", err)
	}

	got := start.Run(start.Options{Profile: &senior}, interview, newFakeFiles(nil, &events), nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if len(interview.questions) != len(wantQuestions) {
		t.Errorf("asked %d questions, want all %d", len(interview.questions), len(wantQuestions))
	}

	shown := strings.Join(interview.said, "\n")
	if !strings.Contains(shown, outcome) {
		t.Errorf("the answers were not shown together before writing: %q", shown)
	}
	for _, line := range interview.said {
		assertOneLine(t, line)
	}

	lastSay := -1
	for i, event := range events {
		if strings.HasPrefix(event, "say ") {
			lastSay = i
		}
	}
	firstWrite := firstIndex(events, "write ")
	if firstWrite < 0 {
		t.Fatal("nothing was written")
	}
	if lastSay < 0 || lastSay > firstWrite {
		t.Errorf("answers must be shown before the first write; last say at %d, first write at %d (%v)", lastSay, firstWrite, events)
	}
}

// TestForceBacksUpTheBriefAndWritesTheSameBytes: the same answers produce the
// same brief, and the file the human may have edited is never lost.
func TestForceBacksUpTheBriefBeforeAppendingASecondBlock(t *testing.T) {
	var firstEvents []string
	first := newFakeFiles(nil, &firstEvents)
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)

	if got := start.Run(opts, nil, first, nil); got.Code != start.CodeOK {
		t.Fatalf("first run Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	firstBrief := first.content(t, "brief.md")
	firstProfile := first.content(t, filepath.Join("odd", "profile.toml"))

	var secondEvents []string
	second := &fakeFiles{files: first.files, events: &secondEvents}
	opts.Force = true
	// A second feature: the same answers would append nothing, and the brief is a
	// record of decisions, not of attempts (0271).
	opts.Outcome = "quiero cancelar turnos"
	opts.Done = []string{"el turno cancelado desaparece de la agenda"}

	got := start.Run(opts, nil, second, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("second run Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	if backup, write := firstIndex(secondEvents, "backup brief.md"), firstIndex(secondEvents, "write brief.md"); backup < 0 || backup > write {
		t.Errorf("brief.md must be backed up before it is rewritten; events: %v", secondEvents)
	}
	merged := second.content(t, "brief.md")
	if !strings.HasPrefix(merged, strings.TrimRight(firstBrief, "\n")) {
		t.Errorf("the first block is not the head of the brief:\n%s", merged)
	}
	if !strings.Contains(merged, "quiero cancelar turnos") {
		t.Errorf("the second block was not appended:\n%s", merged)
	}
	if second.content(t, filepath.Join("odd", "profile.toml")) != firstProfile {
		t.Errorf("profile.toml changed with the same answers")
	}
	taskDoc := "odd/tasks/0002-quiero-cancelar-turnos.md"
	if got.Task != taskDoc {
		t.Errorf("second task doc = %q, want %q", got.Task, taskDoc)
	}
}

// closedDocument renders one task document whose only step is done: the memory of
// a finished feature, which a new one must not plan into.
func closedDocument(done bool) string {
	return taskdoc.TaskDoc{
		Title:        "the-review-prompt",
		Base:         "abc1234",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "the review prompt carries each row once"}},
		DoneWhen:     []string{"each row appears once"},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "the rows", Done: done, Requirement: "R1"}},
		History:      []string{`L1 · "the review prompt carries each row once"`},
	}.Render()
}

// openDocument is the same document with its only step still unchecked.
// openDocument is the same shape with its only step unchecked.
func openDocument() string {
	return closedDocument(false)
}

// TestStartDoesNotReuseAClosedDocument: a document with every step done is the
// memory of a finished feature. A new feature whose first three words repeat it
// gets the next number, instead of planning into that file and reporting done
// without writing anything - what happened to 0046.
func TestStartDoesNotReuseAClosedDocument(t *testing.T) {
	var events []string
	files := newFakeFiles(map[string]string{
		"odd/tasks/0046-the-review-prompt.md": closedDocument(true),
	}, &events)
	opts := flagsCarryTheSameAnswers()
	opts.Outcome = "the review prompt carries each row once, again"
	opts.Profile = novatoProfile(t)

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	want := "odd/tasks/0047-the-review-prompt.md"
	if got.Task != want {
		t.Fatalf("Task = %q, want the next number %q", got.Task, want)
	}
	if _, ok := files.files[want]; !ok {
		t.Errorf("%s was not written", want)
	}
	for _, event := range events {
		if event == "write odd/tasks/0046-the-review-prompt.md" || event == "backup odd/tasks/0046-the-review-prompt.md" {
			t.Errorf("the closed document was touched: %s", event)
		}
	}
}

// TestStartReusesAnOpenDocument: the other half. Running start again on the same
// unfinished feature must not leave the agent two documents to choose from.
func TestStartReusesAnOpenDocument(t *testing.T) {
	var events []string
	// The steady state this feature creates: the finished feature's closed
	// document and the open one that followed it share the same three words.
	files := newFakeFiles(map[string]string{
		"odd/tasks/0046-the-review-prompt.md": closedDocument(true),
		"odd/tasks/0047-the-review-prompt.md": openDocument(),
	}, &events)
	opts := flagsCarryTheSameAnswers()
	opts.Outcome = "the review prompt carries each row once, again"
	opts.Profile = novatoProfile(t)

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if want := "odd/tasks/0047-the-review-prompt.md"; got.Task != want {
		t.Errorf("Task = %q, want the open document %q", got.Task, want)
	}
	if _, ok := files.files["odd/tasks/0048-the-review-prompt.md"]; ok {
		t.Error("a third document was written for the same open feature")
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "odd/tasks/0047-the-review-prompt.md") {
		t.Errorf("the run does not say which document it kept:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// TestExistingBriefWithoutForceIsBlocked names the flag that unblocks it.
func TestExistingBriefWithoutForceIsBlocked(t *testing.T) {
	var events []string
	files := newFakeFiles(map[string]string{"brief.md": "viejo\n"}, &events)
	opts := flagsCarryTheSameAnswers()

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	assertOneLine(t, got.Message)
	if !strings.Contains(got.Message, "--force") {
		t.Errorf("message %q does not name --force", got.Message)
	}
	if !strings.Contains(got.Message, "odachi") {
		t.Errorf("message %q does not name the next action", got.Message)
	}
	if files.content(t, "brief.md") != "viejo\n" {
		t.Errorf("brief.md changed even though the run was blocked")
	}
	if firstIndex(events, "write ") >= 0 || firstIndex(events, "backup ") >= 0 {
		t.Errorf("a blocked run wrote files: %v", events)
	}
}

// TestExistingBriefRefusalSaysForceAppendsInsteadOfDeleting: --force does not
// overwrite brief.md; it appends this feature's block and keeps the previous
// ones. The refusal must not invite the human to delete the accumulated brief.
func TestExistingBriefRefusalSaysForceAppendsInsteadOfDeleting(t *testing.T) {
	var events []string
	files := newFakeFiles(map[string]string{"brief.md": "viejo\n"}, &events)

	got := start.Run(flagsCarryTheSameAnswers(), nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, want := range []string{"--force", "appends", "keeps the previous", "backed up"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("message %q does not say %q", got.Message, want)
		}
	}
	if strings.Contains(strings.ToLower(got.Message), "delete brief.md") {
		t.Errorf("message %q suggests deleting the accumulated brief", got.Message)
	}
}

// assertMissingEnumFlagsNameTheirValues pins the 0486/T1 contract: a missing
// enum flag is named together with its accepted values in the same message, so
// a non-interactive run costs one round trip, not one per enum (BUG-5).
func assertMissingEnumFlagsNameTheirValues(t *testing.T, message string) {
	t.Helper()
	for _, want := range []string{
		"--audience (phone|cpu|both)",
		"--sensitive (none|names|health|money)",
		"--deadline (today|week|relaxed)",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not name the missing enum as %q", message, want)
		}
	}
	// Free-text flags carry no invented values.
	for _, bare := range []string{"--outcome (", "--done ("} {
		if strings.Contains(message, bare) {
			t.Errorf("message %q invents values for the free-text flag %s", message, bare)
		}
	}
}

// TestNonInteractiveWithoutAnswersAsksTheHuman: exit 2 names every missing flag
// and never invents an answer.
func TestNonInteractiveWithoutAnswersAsksTheHuman(t *testing.T) {
	var events []string
	files := newFakeFiles(nil, &events)

	got := start.Run(start.Options{Machine: true}, nil, files, nil)

	if got.Code != start.CodeNeedsAnswer {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeNeedsAnswer, got.Message)
	}
	assertOneLine(t, got.Message)
	for _, flag := range []string{"--outcome", "--audience", "--done", "--sensitive", "--deadline"} {
		if !strings.Contains(got.Message, flag) {
			t.Errorf("message %q does not name the missing %s", got.Message, flag)
		}
	}
	assertMissingEnumFlagsNameTheirValues(t, got.Message)
	if !strings.Contains(got.Message, "odachi") {
		t.Errorf("message %q does not name the next action", got.Message)
	}
	if len(files.files) != 0 {
		t.Errorf("files written without answers: %v", files.paths())
	}
}

// TestAnInterviewThatCannotReadNamesTheFlags: a terminal that dies mid-question
// and a run with no terminal are the same state. The message names the flags
// that unblock the run instead of the adapter's read error.
func TestAnInterviewThatCannotReadNamesTheFlags(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events) // no answers: Ask returns an error
	files := newFakeFiles(nil, &events)

	got := start.Run(start.Options{}, interview, files, nil)

	if got.Code != start.CodeNeedsAnswer {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeNeedsAnswer, got.Message)
	}
	assertOneLine(t, got.Message)
	for _, flag := range []string{"--outcome", "--audience", "--done", "--sensitive", "--deadline"} {
		if !strings.Contains(got.Message, flag) {
			t.Errorf("message %q does not name the missing %s", got.Message, flag)
		}
	}
	assertMissingEnumFlagsNameTheirValues(t, got.Message)
	if strings.Contains(got.Message, "could not read the answer") {
		t.Errorf("message %q still reports the adapter error instead of the flags", got.Message)
	}
	if len(files.files) != 0 {
		t.Errorf("files written without answers: %v", files.paths())
	}
}

// TestAllPacingNeverAsks: the machine profile uses the flags or fails, it never
// blocks waiting for a human who is not there.
func TestAllPacingNeverAsks(t *testing.T) {
	var events []string
	ci, err := profile.Resolve(profile.Builtin(), "ci")
	if err != nil {
		t.Fatalf("resolve ci: %v", err)
	}
	interview := newScriptedInterview(&events) // no answers: any ask would fail

	got := start.Run(start.Options{Profile: &ci, Machine: true}, interview, newFakeFiles(nil, &events), nil)

	if got.Code != start.CodeNeedsAnswer {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeNeedsAnswer, got.Message)
	}
	if len(interview.questions) != 0 {
		t.Errorf("all pacing asked %d questions, want 0", len(interview.questions))
	}

	// The same profile with the flags writes the artifacts and asks nothing.
	opts := flagsCarryTheSameAnswers()
	opts.Profile = &ci
	opts.Machine = true
	interview = newScriptedInterview(&events)

	got = start.Run(opts, interview, newFakeFiles(nil, &events), nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code with flags = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if len(interview.questions) != 0 || len(interview.said) != 0 {
		t.Errorf("all pacing talked to a human: asked %d, said %q", len(interview.questions), interview.said)
	}
}

// TestNonInteractiveMissingOnlyEnumsNamesTheirValues: when only the enums are
// missing, the refusal names each enum with its values and does not re-list
// the flags the human already gave.
func TestNonInteractiveMissingOnlyEnumsNamesTheirValues(t *testing.T) {
	var events []string
	opts := start.Options{
		Machine: true,
		Outcome: outcome,
		Done:    []string{"Reservo un turno y aparece en la agenda"},
	}

	files := newFakeFiles(nil, &events)
	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeNeedsAnswer {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeNeedsAnswer, got.Message)
	}
	assertOneLine(t, got.Message)
	assertMissingEnumFlagsNameTheirValues(t, got.Message)
	for _, given := range []string{"--outcome", "--done"} {
		if strings.Contains(got.Message, given) {
			t.Errorf("message %q re-lists %s, which the run already has", got.Message, given)
		}
	}
	if len(files.files) != 0 {
		t.Errorf("files written without answers: %v", files.paths())
	}
}

// TestInvalidFlagIsBlockedNamingTheFlagAndItsValues: the write path is lenient
// about what the human typed but never about what it silently accepts. Every
// invalid enum refusal names the flag, the value typed (quoted) and the full
// accepted list (0486/T1).
func TestInvalidFlagIsBlockedNamingTheFlagAndItsValues(t *testing.T) {
	cases := []struct {
		name       string
		mutate     func(*start.Options)
		wantFlag   string
		wantTyped  string
		wantValues []string
	}{
		{name: "audience", mutate: func(o *start.Options) { o.Audience = "tablet" },
			wantFlag: "--audience", wantTyped: `"tablet"`, wantValues: []string{"phone", "cpu", "both"}},
		{name: "sensitive", mutate: func(o *start.Options) { o.Sensitive = "everything" },
			wantFlag: "--sensitive", wantTyped: `"everything"`, wantValues: []string{"none", "names", "health", "money"}},
		{name: "deadline", mutate: func(o *start.Options) { o.Deadline = "someday" },
			wantFlag: "--deadline", wantTyped: `"someday"`, wantValues: []string{"today", "week", "relaxed"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var events []string
			opts := flagsCarryTheSameAnswers()
			tc.mutate(&opts)

			got := start.Run(opts, nil, newFakeFiles(nil, &events), nil)

			if got.Code != start.CodeBlocked {
				t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
			}
			assertOneLine(t, got.Message)
			if !strings.Contains(got.Message, tc.wantFlag) {
				t.Errorf("message %q does not name %s", got.Message, tc.wantFlag)
			}
			if !strings.Contains(got.Message, tc.wantTyped) {
				t.Errorf("message %q does not name the value typed (%s)", got.Message, tc.wantTyped)
			}
			for _, value := range tc.wantValues {
				if !strings.Contains(got.Message, value) {
					t.Errorf("message %q does not name the accepted value %q", got.Message, value)
				}
			}
			if len(events) != 0 {
				t.Errorf("invalid flags reached the filesystem: %v", events)
			}
		})
	}
}

// TestTaskNumberIsOneMoreThanTheHighestExisting: numbers are never reused, and
// a backup file is not a task document.
func TestTaskNumberIsOneMoreThanTheHighestExisting(t *testing.T) {
	seed := map[string]string{
		filepath.Join("odd", "tasks", "0007-viejo.md"):          "# viejo\n",
		filepath.Join("odd", "tasks", "0011-otro.md"):           "# otro\n",
		filepath.Join("odd", "tasks", "0002-respaldo.md.bak-x"): "# respaldo\n",
		filepath.Join("odd", "tasks", "notas.txt"):              "notas\n",
	}
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true

	got := start.Run(opts, nil, newFakeFiles(seed, nil), nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	want := "odd/tasks/0012-quiero-reservar-turnos.md"
	if got.Task != want {
		t.Errorf("Task = %q, want %q", got.Task, want)
	}
}

// TestAPhraseStaysInTheBrief: a preset uses its catalog paths and deps; a non-goal
// that arrived as free text is not a rule and not a template. A glob of the
// phrase's own words matches files named like the phrase and protects nothing, and
// a commented block beside the rules is the fence copying a sentence the brief
// already carries -and asking the same question on every run- (0299).
func TestAPhraseStaysInTheBrief(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Pagos", "datos de pacientes"}

	files := newFakeFiles(nil, nil)
	start.Run(opts, nil, files, nil)

	text := files.content(t, filepath.Join("odd", "fence.toml"))
	if !strings.Contains(text, `not   = "pagos"`) || !strings.Contains(text, `paths = ["payment*", "**/payments/**"]`) {
		t.Errorf("the preset lost its rule:\n%s", text)
	}
	if strings.Contains(text, `"datos-de-pacientes*"`) {
		t.Errorf("a phrase became a glob of its own words:\n%s", text)
	}
	if strings.Contains(text, "datos de pacientes") {
		t.Errorf("the phrase is copied into the fence:\n%s", text)
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			t.Errorf("the fence carries a comment beside its rules: %q\n%s", line, text)
		}
	}

	brief := files.content(t, "brief.md")
	if !strings.Contains(brief, "datos de pacientes") {
		t.Errorf("the phrase is not in the brief, which is where it lives:\n%s", brief)
	}

	// What the tool obeys is the rule somebody gave paths for.
	if active := strings.Count(text, "[[rule]]"); active != 1 {
		t.Errorf("the fence holds %d rules, want the one somebody gave paths for:\n%s", active, text)
	}
}

// TestPresetNonGoalIsMatchedCaseAndAccentInsensitively keeps a human from
// creating a second rule for the same thing by typing it differently.
func TestPresetNonGoalIsMatchedCaseAndAccentInsensitively(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Historia Clínica", "Recordatorios"}

	files := newFakeFiles(nil, nil)
	if got := start.Run(opts, nil, files, nil); got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	fenceText := files.content(t, filepath.Join("odd", "fence.toml"))
	if strings.Count(fenceText, "[[rule]]") != 2 {
		t.Errorf("fence.toml has %d rules, want 2:\n%s", strings.Count(fenceText, "[[rule]]"), fenceText)
	}
	for _, want := range []string{`not   = "historia-clinica"`, `not   = "recordatorios"`} {
		if !strings.Contains(fenceText, want) {
			t.Errorf("fence.toml is missing %q:\n%s", want, fenceText)
		}
	}
}

// TestStartKeepsTheRulesTheFenceAlreadyHas is 0266: the fence is the memory of
// what the project refuses, not a draft of the last interview. A run that starts
// again with a new non-goal must find the rules already there and add to them.
func TestStartKeepsTheRulesTheFenceAlreadyHas(t *testing.T) {
	existing := "[[rule]]\n" +
		"not   = \"the stored proofs are the evidence this tree ran\"\n" +
		"paths = [\"proof/**\"]\n" +
		"deps  = []\n"
	files := newFakeFiles(map[string]string{"odd/fence.toml": existing}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Pagos"}

	if got := start.Run(opts, nil, files, nil); got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	text := files.content(t, filepath.Join("odd", "fence.toml"))
	if !strings.Contains(text, `not   = "the stored proofs are the evidence this tree ran"`) ||
		!strings.Contains(text, `paths = ["proof/**"]`) {
		t.Errorf("the rule the fence already had is gone:\n%s", text)
	}
	if !strings.Contains(text, `paths = ["payment*", "**/payments/**"]`) {
		t.Errorf("the rule this run brought did not land:\n%s", text)
	}
}

// TestStartDoesNotAddATwinForARuleAlreadyThere: the rule's name is its identity,
// so a non-goal the fence already protects must not add a second copy.
func TestStartDoesNotAddATwinForARuleAlreadyThere(t *testing.T) {
	existing := "[[rule]]\n" +
		"not   = \"pagos\"\n" +
		"paths = [\"internal/pay/**\"]\n" +
		"deps  = []\n"
	files := newFakeFiles(map[string]string{"odd/fence.toml": existing}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Pagos"}

	if got := start.Run(opts, nil, files, nil); got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	text := files.content(t, filepath.Join("odd", "fence.toml"))
	if count := strings.Count(text, `not   = "pagos"`); count != 1 {
		t.Errorf("the fence holds %d rules named pagos, want 1:\n%s", count, text)
	}
	if !strings.Contains(text, `paths = ["internal/pay/**"]`) {
		t.Errorf("the rule the fence had was rewritten by this run:\n%s", text)
	}
}

// TestStartSaysHowManyRulesItKept: a merge nobody reports is a merge nobody can
// audit, and the human reads this line to know the policy survived.
func TestStartSaysHowManyRulesItKept(t *testing.T) {
	existing := "[[rule]]\n" +
		"not   = \"pagos\"\n" +
		"paths = [\"payment*\", \"**/payments/**\"]\n" +
		"deps  = []\n\n" +
		"[[rule]]\n" +
		"not   = \"login\"\n" +
		"paths = [\"**/login*\", \"**/auth/login*\"]\n" +
		"deps  = []\n"
	files := newFakeFiles(map[string]string{"odd/fence.toml": existing}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"recordatorios"}

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if said := strings.Join(got.Lines, "\n"); !strings.Contains(said, "kept 2") {
		t.Errorf("the run does not say how many rules it kept:\n%s", said)
	}
}

// TestStartRefusesAFenceItCannotRead: a file it cannot parse is a policy it
// cannot merge, and overwriting it would delete what it could not understand.
func TestStartRefusesAFenceItCannotRead(t *testing.T) {
	broken := "[[rule]]\nnot =\n"
	files := newFakeFiles(map[string]string{"odd/fence.toml": broken}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	assertOneLine(t, got.Message)
	if !strings.Contains(got.Message, "odd/fence.toml") {
		t.Errorf("message %q does not name the fence", got.Message)
	}
	if files.content(t, filepath.Join("odd", "fence.toml")) != broken {
		t.Error("the fence the run could not read was overwritten")
	}
}

// TestStartReportsAFenceThatHadNoRules: the teaching file a first run writes holds
// no rule, and the next run that adds one still has to say what it saved and what
// it brought, because a merge nobody reports is a merge nobody can audit.
func TestStartReportsAFenceThatHadNoRules(t *testing.T) {
	files := newFakeFiles(map[string]string{"odd/fence.toml": ""}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Pagos"}

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	said := strings.Join(got.Lines, "\n")
	if !strings.Contains(said, "kept 0") || !strings.Contains(said, "added 1") {
		t.Errorf("the run does not report a merge into an empty fence:\n%s", said)
	}
}

// TestStartTouchesNothingWhenTheFenceCannotBeRead: the fence is read before the
// brief, the profile or the voice are written, so a run that blocks leaves the
// human's files as they were instead of replacing the vision and then refusing.
func TestStartTouchesNothingWhenTheFenceCannotBeRead(t *testing.T) {
	files := newFakeFiles(map[string]string{"odd/fence.toml": "[[rule]]\nnot =\n"}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, path := range []string{"brief.md", "odd/profile.toml"} {
		if _, ok := files.files[path]; ok {
			t.Errorf("%s was written by a run that blocked on the fence", path)
		}
	}
}

// TestStartKeepsTheBriefAFeatureAlreadyWrote is 0271: the brief is the project's
// vision, and every run replaced it, so the sentence behind a fence rule died with
// the feature that wrote it while the rule itself survived.
func TestStartKeepsTheBriefAFeatureAlreadyWrote(t *testing.T) {
	const previous = "# el-requisito-con-guion\n\n## What must exist\n- un requisito que empieza con guion se puede pasar\n\n## Not included (first version)\n- el verbo conserva su forma\n"
	files := newFakeFiles(map[string]string{"brief.md": previous}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Force = true
	opts.Profile = novatoProfile(t)
	opts.Machine = true

	if got := start.Run(opts, nil, files, nil); got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	text := files.content(t, "brief.md")
	if !strings.Contains(text, "un requisito que empieza con guion se puede pasar") {
		t.Errorf("the previous block is gone:\n%s", text)
	}
	if !strings.Contains(text, outcome) {
		t.Errorf("the run did not write its own block:\n%s", text)
	}
	if !strings.Contains(text, "## 0001 · ") {
		t.Errorf("the new block does not carry the feature number:\n%s", text)
	}
	if parsed := brief.Parse(text); len(parsed.Outcome) != 2 {
		t.Errorf("the brief reads %d outcomes, want the union of two blocks: %q", len(parsed.Outcome), parsed.Outcome)
	}
}

// TestStartDoesNotCopyAnOlderBlocksPhraseIntoTheFence: the brief accumulates, and
// the fence is built from the rules it can protect. A phrase an older feature left
// stays in the brief, where it is written verbatim: copying it into the fence as a
// commented template asked the same question on every run and grew the file by nine
// lines each time (0299).
func TestStartDoesNotCopyAnOlderBlocksPhraseIntoTheFence(t *testing.T) {
	const previous = "# otra\n\n## What must exist\n- lo de antes\n\n## Not included (first version)\n- no se toca el esquema viejo\n"
	files := newFakeFiles(map[string]string{"brief.md": previous}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Force = true
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Pagos"}

	if got := start.Run(opts, nil, files, nil); got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	fence := files.content(t, filepath.Join("odd", "fence.toml"))
	if strings.Contains(fence, "no se toca el esquema viejo") {
		t.Errorf("the fence copied a phrase that belongs to the brief:\n%s", fence)
	}
	if !strings.Contains(fence, `paths = ["payment*", "**/payments/**"]`) {
		t.Errorf("the fence dropped this run's rule:\n%s", fence)
	}
	if brief := files.content(t, "brief.md"); !strings.Contains(brief, "no se toca el esquema viejo") {
		t.Errorf("the brief lost the non-goal an older block carried:\n%s", brief)
	}
}

// TestStartDoesNotWriteTheSameBlockTwice: running the same requirement again is
// the same feature, and the brief is a record of decisions, not a log of attempts.
func TestStartDoesNotWriteTheSameBlockTwice(t *testing.T) {
	files := newFakeFiles(nil, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Force = true
	opts.Profile = novatoProfile(t)
	opts.Machine = true

	for i := 0; i < 2; i++ {
		if got := start.Run(opts, nil, files, nil); got.Code != start.CodeOK {
			t.Fatalf("run %d: Code = %d, want %d (message: %s)", i+1, got.Code, start.CodeOK, got.Message)
		}
	}

	text := files.content(t, "brief.md")
	if count := strings.Count(text, "- "+outcome); count != 1 {
		t.Errorf("the requirement appears %d times, want once:\n%s", count, text)
	}
}

// TestStartTouchesNothingWhenTheBriefCannotBeRead: the brief is read before the
// profile, the voice and the fence are written, so a probe or a read that fails
// blocks with the human's files as they were (0271).
func TestStartTouchesNothingWhenTheBriefCannotBeRead(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*fakeFiles)
	}{
		{
			name: "the read fails",
			setup: func(f *fakeFiles) {
				f.failRead = func(path string) error {
					if filepath.ToSlash(path) == "brief.md" {
						return errors.New("denied")
					}
					return nil
				}
			},
		},
		{
			name: "the probe fails",
			setup: func(f *fakeFiles) {
				f.failExists = func(path string) error {
					if filepath.ToSlash(path) == "brief.md" {
						return errors.New("denied")
					}
					return nil
				}
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := newFakeFiles(map[string]string{"brief.md": "# a\n\n## What must exist\n- a\n"}, nil)
			c.setup(files)
			opts := flagsCarryTheSameAnswers()
			opts.Force = true
			opts.Profile = novatoProfile(t)
			opts.Machine = true

			got := start.Run(opts, nil, files, nil)

			if got.Code != start.CodeBlocked {
				t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
			}
			assertOneLine(t, got.Message)
			if !strings.Contains(got.Message, "brief.md") {
				t.Errorf("message %q does not name the brief", got.Message)
			}
			for _, path := range []string{"odd/profile.toml", "odd/fence.toml"} {
				if _, ok := files.files[path]; ok {
					t.Errorf("%s was written by a run that blocked on the brief", path)
				}
			}
		})
	}
}

// TestBriefFlagRecordsTheDraftAsTheArtifact covers the senior/ci path: the run
// reads the draft instead of asking, and records it as brief.md -a run that leaves
// no brief.md leaves the project without the vision it just read (0186).
func TestBriefFlagRecordsTheDraftAsTheArtifact(t *testing.T) {
	examplePath := filepath.Join("..", "..", "..", "testdata", "examples", "brief.md")
	data, err := os.ReadFile(examplePath)
	if err != nil {
		t.Fatalf("read %s: %v", examplePath, err)
	}

	var events []string
	files := newFakeFiles(map[string]string{"my-brief.md": string(data)}, &events)
	opts := start.Options{BriefPath: "my-brief.md", Machine: true}

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	recorded, ok := files.files["brief.md"]
	if !ok {
		t.Fatalf("--brief left no brief.md: the run that read the vision must record it")
	}
	parsed := brief.Parse(string(recorded))
	if parsed.Name != "turnos-consultorio" {
		t.Errorf("brief.md names %q, want the draft's name", parsed.Name)
	}
	if len(parsed.Outcome) != 4 || len(parsed.DoneWhen) != 5 || len(parsed.NonGoals) != 5 {
		t.Errorf("brief.md = %d outcomes, %d done-when, %d non-goals; want the draft's 4/5/5",
			len(parsed.Outcome), len(parsed.DoneWhen), len(parsed.NonGoals))
	}
	if files.content(t, "my-brief.md") != string(data) {
		t.Errorf("the draft was rewritten; the run records a copy and leaves the source alone")
	}
	wantFiles := []string{
		"brief.md",
		"odd/profile.toml",
		"odd/fence.toml",
		"odd/tasks/0001-turnos-consultorio.md",
	}
	if strings.Join(got.Files, "|") != strings.Join(wantFiles, "|") {
		t.Errorf("Files = %v, want %v", got.Files, wantFiles)
	}

	firstOutcome := "Un paciente reserva un turno con un médico en menos de 1 minuto desde el teléfono."
	taskPath := filepath.Join("odd", "tasks", "0001-turnos-consultorio.md")
	doc := taskdoc.Parse(files.content(t, taskPath))
	if len(doc.Requirements) != 1 || doc.Requirements[0].Text != firstOutcome {
		t.Errorf("R1 = %+v, want the brief outcome verbatim", doc.Requirements)
	}
	if !strings.Contains(files.content(t, taskPath), `L1 · "`+firstOutcome+`"`) {
		t.Errorf("task doc does not quote the outcome in L1:\n%s", files.content(t, taskPath))
	}
	if len(doc.DoneWhen) != 5 {
		t.Errorf("task doc done-when = %q, want the five lines from the brief", doc.DoneWhen)
	}

	fenceText := files.content(t, filepath.Join("odd", "fence.toml"))
	// Every non-goal in this brief is a phrase, so the fence holds no rule: a rule
	// protects files, and a phrase belongs to the brief. A fence that protects
	// nothing explains what it is for and nothing else (0299).
	if active := activeRules(fenceText); active != 0 {
		t.Errorf("fence.toml holds %d rules for a brief of phrases, want none:\n%s", active, fenceText)
	}
	if !strings.Contains(fenceText, "Empty on purpose") {
		t.Errorf("the fence does not explain itself when it protects nothing:\n%s", fenceText)
	}
	if strings.Contains(fenceText, "Historia clínica y recetas.") {
		t.Errorf("the fence copied a phrase that lives in the brief:\n%s", fenceText)
	}
}

// TestBriefFlagKeepsAWrappedBulletWhole: the draft may be written at 80
// columns; the brief this run records must carry the whole requirement, not its
// first physical line (0256, review debt).
func TestBriefFlagKeepsAWrappedBulletWhole(t *testing.T) {
	draft := `# demo

## What must exist
- un video para YouTube o
Shorts de hasta sesenta segundos,
con el movimiento como mensaje

## Done when
- el video se ve en el teléfono
`
	files := newFakeFiles(map[string]string{"draft.md": draft}, nil)

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	recorded, ok := files.files["brief.md"]
	if !ok {
		t.Fatalf("--brief left no brief.md: the run that read the vision must record it")
	}
	want := "un video para YouTube o Shorts de hasta sesenta segundos, con el movimiento como mensaje"
	if parsed := brief.Parse(string(recorded)); len(parsed.Outcome) != 1 || parsed.Outcome[0] != want {
		t.Errorf("brief.md outcomes = %q, want the whole bullet", parsed.Outcome)
	}
}

// TestBriefFlagRefusesAnIncompleteDraft: a draft with outcomes but no "done
// when" is a vision nobody can check. Recording it would leave brief.md
// incomplete and let the gate be the one to say so, later and elsewhere: the
// run that reads the draft refuses it here, naming what is missing, and
// writes nothing.
func TestBriefFlagRefusesAnIncompleteDraft(t *testing.T) {
	draft := "# demo\n\n## What must exist\n- un video que se ve bien\n"
	files := newFakeFiles(map[string]string{"draft.md": draft}, nil)

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)

	if got.Code == start.CodeOK {
		t.Fatalf("an incomplete draft was accepted: %s", got.Message)
	}
	if !strings.Contains(got.Message, "done when") {
		t.Errorf("the refusal does not name what is missing: %q", got.Message)
	}
	if _, ok := files.files["brief.md"]; ok {
		t.Errorf("the refused draft was recorded as brief.md")
	}
}

// TestBriefFlagLeavesTheArtifactAlone: when --brief names brief.md itself, the
// human's bytes are the artifact. The run reads them and writes no second version,
// so a note the parser ignores survives (0186).
func TestBriefFlagLeavesTheArtifactAlone(t *testing.T) {
	const artifact = `# turnos

## What must exist
- reservar turnos

## Done when
- reservo un turno

## Notes
- this line is the human's and survives
`

	var events []string
	files := newFakeFiles(map[string]string{"brief.md": artifact}, &events)

	got := start.Run(start.Options{BriefPath: "brief.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if files.content(t, "brief.md") != artifact {
		t.Errorf("the run rewrote the artifact it was pointed at:\n%s", files.content(t, "brief.md"))
	}
	for _, written := range got.Files {
		if written == "brief.md" {
			t.Errorf("the run wrote brief.md over the human's file: %v", got.Files)
		}
	}
}

// TestBriefFlagRefusesToReplaceAnExistingBrief: a draft elsewhere beside a
// brief.md the run would replace is a permission, not a default. The refusal names
// the flag and writes nothing (0186).
func TestBriefFlagRefusesToReplaceAnExistingBrief(t *testing.T) {
	const previous = "# otra\n\n## What must exist\n- lo de antes\n"
	draft := `# turnos

## What must exist
- reservar turnos

## Done when
- reservo un turno
`

	var events []string
	files := newFakeFiles(map[string]string{"brief.md": previous, "draft.md": draft}, &events)

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, want := range []string{"brief.md", "--force", "--brief", "draft.md", "appends"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("the refusal does not name %q: %s", want, got.Message)
		}
	}
	if strings.Contains(strings.ToLower(got.Message), "delete brief.md") {
		t.Errorf("the refusal suggests deleting the accumulated brief: %s", got.Message)
	}
	if files.content(t, "brief.md") != previous {
		t.Errorf("the refusal replaced the previous brief:\n%s", files.content(t, "brief.md"))
	}
	if strings.Contains(strings.Join(got.Files, "|"), "odd/tasks") {
		t.Errorf("the refusal wrote a task doc: %v", got.Files)
	}
}

// TestBriefFlagWithForceAppendsTheDraftAfterBackingItUp: --force is the way out
// the refusal itself names, and it no longer replaces brief.md: the draft's block
// is appended, and the previous bytes are kept in a backup the human can undo
// (0186, 0271).
func TestBriefFlagWithForceAppendsTheDraftAfterBackingItUp(t *testing.T) {
	const previous = "# otra\n\n## What must exist\n- lo de antes\n"
	draft := `# turnos

## What must exist
- reservar turnos

## Done when
- reservo un turno
`

	var events []string
	files := newFakeFiles(map[string]string{"brief.md": previous, "draft.md": draft}, &events)

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true, Force: true}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	recorded := brief.Parse(files.content(t, "brief.md"))
	want := []string{"lo de antes", "reservar turnos"}
	if len(recorded.Outcome) != len(want) || recorded.Outcome[0] != want[0] || recorded.Outcome[1] != want[1] {
		t.Errorf("brief.md holds %+v, want the previous block and the draft's", recorded.Outcome)
	}
	if backup, write := firstIndex(events, "backup brief.md"), firstIndex(events, "write brief.md"); backup < 0 || backup > write {
		t.Errorf("brief.md was not backed up before it was written: %v", events)
	}
}

// TestBriefFlagBlocksWhenTheTargetCannotBeChecked: a probe that fails is not
// "there is no brief.md". The run blocks with the reason instead of writing over a
// file it could not read (0125, 0186).
func TestBriefFlagBlocksWhenTheTargetCannotBeChecked(t *testing.T) {
	draft := `# turnos

## What must exist
- reservar turnos

## Done when
- reservo un turno
`

	var events []string
	files := newFakeFiles(map[string]string{"draft.md": draft}, &events)
	files.failExists = func(path string) error {
		if strings.HasSuffix(path, "brief.md") {
			return errors.New("access denied")
		}
		return nil
	}

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, want := range []string{"brief.md", "access denied"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("the refusal does not name %q: %s", want, got.Message)
		}
	}
	if _, written := files.files["brief.md"]; written {
		t.Errorf("the run wrote a brief.md it could not check")
	}
}

// TestBriefFlagAsksTheFilesystemWhetherTheDraftIsTheArtifact: on a
// case-insensitive disk `Brief.md` names `brief.md`. A string comparison would
// either refuse the run or rewrite the human's file; the port answers and the
// artifact survives (0186).
func TestBriefFlagAsksTheFilesystemWhetherTheDraftIsTheArtifact(t *testing.T) {
	const artifact = `# turnos

## What must exist
- reservar turnos

## Done when
- reservo un turno

## Notes
- this line is the human's and survives
`

	var events []string
	files := newFakeFiles(map[string]string{"brief.md": artifact, "Brief.md": artifact}, &events)
	files.sameFile = func(a, b string) (bool, error) { return true, nil }

	got := start.Run(start.Options{BriefPath: "Brief.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if files.content(t, "brief.md") != artifact {
		t.Errorf("the run rewrote brief.md through another spelling:\n%s", files.content(t, "brief.md"))
	}
	for _, written := range got.Files {
		if written == "brief.md" {
			t.Errorf("the run wrote brief.md over the human's file: %v", got.Files)
		}
	}
}

// TestBriefFlagBlocksWhenTheComparisonCannotBeMade: the filesystem answers
// whether the draft is brief.md, and a comparison that fails is not "not the same
// file": the run blocks instead of recording over a file it could not identify
// (0125, 0186).
func TestBriefFlagBlocksWhenTheComparisonCannotBeMade(t *testing.T) {
	draft := `# turnos

## What must exist
- reservar turnos

## Done when
- reservo un turno
`

	var events []string
	files := newFakeFiles(map[string]string{"draft.md": draft}, &events)
	files.sameFile = func(a, b string) (bool, error) { return false, errors.New("access denied") }

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, want := range []string{"brief.md", "access denied", "--brief", "draft.md"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("the refusal does not name %q: %s", want, got.Message)
		}
	}
	if _, written := files.files["brief.md"]; written {
		t.Errorf("the run wrote a brief.md it could not compare")
	}
}

// activeRules counts the rules a fence will obey: the ones not commented out.
func activeRules(fenceText string) int {
	active := 0
	for _, line := range strings.Split(fenceText, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "[[rule]]" && !strings.HasPrefix(trimmed, "#") {
			active++
		}
	}
	return active
}

// TestMissingBriefFileIsBlocked: a path that does not exist costs one line, not
// a stack trace.
func TestMissingBriefFileIsBlocked(t *testing.T) {
	opts := start.Options{BriefPath: "does-not-exist.md", Machine: true}

	got := start.Run(opts, nil, newFakeFiles(nil, nil), nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	assertOneLine(t, got.Message)
	if !strings.Contains(got.Message, "--brief") || !strings.Contains(got.Message, "does-not-exist.md") {
		t.Errorf("message %q does not name --brief and the path", got.Message)
	}
}

// TestStartDoesNotInferSeniorFromRepository: `odachi init` creates `.git` before
// `start` decides the profile, so a repository is not evidence of experience. A
// beginner's first project must start on novato; senior is earned with
// `odachi level --to` or inferred from a brief the human brought.
func TestStartDoesNotInferSeniorFromRepository(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)
	files := newFakeFiles(map[string]string{".git": "gitdir: ../.git/worktrees/x\n"}, &events)

	got := start.Run(start.Options{}, interview, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (%s)", got.Code, start.CodeOK, got.Message)
	}
	profile := files.content(t, "odd/profile.toml")
	if !strings.Contains(profile, `name         = "novato"`) {
		t.Errorf("a repo without a brief must start on novato:\n%s", profile)
	}
}

// TestStartPutsTheVoiceOfTheProfileItWrote: the profile decides how the agent
// talks, and this run is what decided the profile. A block left at the old voice
// is an agent that speaks differently from what the project promises, which is
// the one thing doctor's eleventh check can catch and nobody wants to read.
func TestStartPutsTheVoiceOfTheProfileItWrote(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)
	files := newFakeFiles(map[string]string{"AGENTS.md": blockText(t, persona.Senior)}, &events)

	got := start.Run(start.Options{}, interview, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (%s)", got.Code, start.CodeOK, got.Message)
	}

	blockBytes, err := files.Read("AGENTS.md")
	if err != nil {
		t.Fatalf("AGENTS.md: %v", err)
	}
	if want := blockText(t, persona.Novato); string(blockBytes) != want {
		t.Errorf("the block kept the wrong voice:\n%s", blockBytes)
	}
}

// TestStartLeavesAProjectAgentLeftoverAlone: since 0242 the native agent lives in
// the home. A project file with that name is a leftover an older release wrote;
// start changes the block's voice and never touches the file, so the tool cannot
// keep alive what doctor calls unread.
func TestStartLeavesAProjectAgentLeftoverAlone(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)

	oldBody, err := rules.Body(persona.Senior)
	if err != nil {
		t.Fatalf("rules.Body(senior): %v", err)
	}
	seed := map[string]string{"AGENTS.md": blockText(t, persona.Senior)}
	for _, file := range persona.Files(oldBody) {
		seed[file.Path] = file.Content
	}
	files := newFakeFiles(seed, &events)

	got := start.Run(start.Options{Agents: persona.SelectionOpenCode}, interview, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (%s)", got.Code, start.CodeOK, got.Message)
	}
	for _, file := range persona.Files(oldBody) {
		if current := files.content(t, file.Path); current != file.Content {
			t.Errorf("%s was refreshed:\n%q\nvs\n%q", file.Path, current, file.Content)
		}
		for _, event := range *files.events {
			if strings.Contains(event, file.Path) {
				t.Errorf("start touched %s: %s", file.Path, event)
			}
		}
	}
	if current := files.content(t, "AGENTS.md"); current == blockText(t, persona.Senior) {
		t.Error("the block did not follow the profile")
	}
}

// TestStartLeavesAProjectWithoutABlockAlone: the block belongs to init. Creating
// it here would give the same artifact two owners.
func TestStartLeavesAProjectWithoutABlockAlone(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)
	files := newFakeFiles(nil, &events)

	start.Run(start.Options{}, interview, files, nil)

	if exists, _ := files.Exists("AGENTS.md"); exists {
		t.Error("start created AGENTS.md; the block belongs to odachi init")
	}
}

// TestStartDoesNotRewriteABlockAlreadyInTheRightVoice: a second run that changes
// nothing must write nothing, byte for byte.
func TestStartDoesNotRewriteABlockAlreadyInTheRightVoice(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)
	files := newFakeFiles(map[string]string{"AGENTS.md": blockText(t, persona.Novato)}, &events)

	got := start.Run(start.Options{}, interview, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (%s)", got.Code, start.CodeOK, got.Message)
	}
	for _, written := range got.Files {
		if written == "AGENTS.md" {
			t.Errorf("start rewrote a block that was already right: %v", got.Files)
		}
	}
}

// TestStartRecordsTheFeatureBase: the task doc carries the commit the feature
// starts from, because the closing gate asks for the review of that diff, not of
// the commit that closes the feature. Without a commit, nothing is recorded.
func TestStartRecordsTheFeatureBase(t *testing.T) {
	const sha = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	var events []string
	files := newFakeFiles(nil, &events)
	interview := newScriptedInterview(&events, interviewAnswers()...)

	got := start.Run(start.Options{Base: sha}, interview, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	taskPath := filepath.Join("odd", "tasks", "0001-quiero-reservar-turnos.md")
	doc := taskdoc.Parse(files.content(t, taskPath))
	if doc.Base != sha {
		t.Errorf("Base = %q, want %q", doc.Base, sha)
	}
}

// TestStartNamesTheDocumentsItDoesNotRead: a project that keeps ODD names gets
// the truth once, at the moment it adopts odachi, instead of a summary that
// counts one feature where there are ten.
func TestStartNamesTheDocumentsItDoesNotRead(t *testing.T) {
	var events []string
	files := newFakeFiles(map[string]string{"odd/tasks/qonta-einvoicing.md": "# qonta-einvoicing\n"}, &events)
	interview := newScriptedInterview(&events, interviewAnswers()...)

	got := start.Run(start.Options{}, interview, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	block := strings.Join(got.Lines, "\n")
	if !strings.Contains(block, "not features odachi reads") || !strings.Contains(block, "qonta-einvoicing.md") {
		t.Errorf("the run does not name the document it skips:\n%s", block)
	}
}

// block renders the canonical block for one voice, so the tests compare against
// the renderer instead of a copy of its text.
func blockText(t *testing.T, voice string) string {
	t.Helper()
	content, err := rules.Block(voice)
	if err != nil {
		t.Fatalf("rules.Block(%s): %v", voice, err)
	}
	return content
}

// TestStartDoesNotInstallTheAgentsItDoesNotFind: the home door belongs to init.
// start installs no agent file, in the project or in the home.
func TestStartDoesNotInstallTheAgentsItDoesNotFind(t *testing.T) {
	var events []string
	interview := newScriptedInterview(&events, interviewAnswers()...)
	files := newFakeFiles(map[string]string{"AGENTS.md": blockText(t, persona.Novato)}, &events)

	got := start.Run(start.Options{}, interview, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (%s)", got.Code, start.CodeOK, got.Message)
	}
	body, err := rules.Body(persona.Novato)
	if err != nil {
		t.Fatalf("rules.Body(novato): %v", err)
	}
	for _, file := range persona.Files(body) {
		if _, ok := files.files[files.key(file.Path)]; ok {
			t.Errorf("%s was installed by start; start installs no agent file", file.Path)
		}
	}
}

// TestStartStopsWhenTheMatchingDocumentCannotBeRead: a document whose slug matches
// is read to tell a re-run from a new feature that repeats its first three words.
// A read that fails is a block the agent can fix - and it happens after the brief and
// the fence are written - so the message names the document instead of planning into
// one nobody could read.
func TestStartStopsWhenTheMatchingDocumentCannotBeRead(t *testing.T) {
	var events []string
	files := newFakeFiles(map[string]string{
		"odd/tasks/0001-el-turno-queda.md": closedDocument(true),
	}, &events)
	files.failRead = func(path string) error {
		if strings.HasSuffix(path, "0001-el-turno-queda.md") {
			return errors.New("permiso denegado")
		}
		return nil
	}
	opts := flagsCarryTheSameAnswers()
	opts.Outcome = "el turno queda"

	got := start.Run(opts, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, want := range []string{"could not read", "0001-el-turno-queda.md"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("Message = %q, want %q", got.Message, want)
		}
	}
}

// TestStartNamesANonGoalThatProtectsNothing: a non-goal in free text is a phrase,
// and a rule protects files. The run quotes the phrase on its own brief-only line
// and says where it lives -the brief, which the fence does not copy- (0486/T2). It
// used to claim the fence wrote a glob of the phrase's own words, then spent a line
// per phrase. A keyed non-goal already carries real paths and is reported as a rule.
func TestStartNamesANonGoalThatProtectsNothing(t *testing.T) {
	run := func(nonGoals []string) start.Result {
		var events []string
		files := newFakeFiles(nil, &events)
		opts := flagsCarryTheSameAnswers()
		opts.Outcome = "no tocar la base de datos"
		opts.Exclude = nonGoals
		return start.Run(opts, nil, files, nil)
	}

	loose := run([]string{"no tocar la base de datos"})
	if loose.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", loose.Code, start.CodeOK, loose.Message)
	}
	lines := strings.Join(loose.Lines, "\n")
	for _, want := range []string{"brief.md", "1 non-goal"} {
		if !strings.Contains(lines, want) {
			t.Errorf("the run does not carry %q:\n%s", want, lines)
		}
	}
	if !strings.Contains(lines, `--exclude "no tocar la base de datos" names no paths`) {
		t.Errorf("the run does not quote the phrase on its brief-only line:\n%s", lines)
	}
	if strings.Contains(lines, "odachi check - it must refuse") {
		t.Errorf("the run teaches a rule to a fence that protects nothing:\n%s", lines)
	}
	if strings.Contains(lines, "no-tocar-la-base-de-datos*") {
		t.Errorf("the run still claims a phrase became a glob:\n%s", lines)
	}

	keyed := run([]string{"pagos"})
	keyedLines := strings.Join(keyed.Lines, "\n")
	if strings.Contains(keyedLines, "came as free text") || strings.Contains(keyedLines, "non-goal") {
		t.Errorf("a keyed non-goal was reported as loose:\n%s", keyedLines)
	}
	if !strings.Contains(keyedLines, "odachi check - it must refuse") || !strings.Contains(keyedLines, "fence rule for payment*") {
		t.Errorf("the run does not report the keyed rule with its paths and how to prove it:\n%s", keyedLines)
	}
}

// TestStartQuotesThisRunsPhrasesAndCountsTheUnion: this run's phrases are quoted
// on their own brief-only lines, and the union is still only counted, never
// repeated: quoting every phrase the brief had ever been given spent ninety-one
// lines saying the same warning (0299); 0486/T2 scopes the quoting to this run.
func TestStartQuotesThisRunsPhrasesAndCountsTheUnion(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Pagos", "no se toca el logo", "no hay facturacion"}

	files := newFakeFiles(nil, nil)
	got := start.Run(opts, nil, files, nil)

	output := strings.Join(got.Lines, "\n")
	for _, phrase := range []string{"no se toca el logo", "no hay facturacion"} {
		if !strings.Contains(output, `--exclude "`+phrase+`" names no paths`) {
			t.Errorf("the run does not quote %q on its brief-only line:\n%s", phrase, output)
		}
	}
	if !strings.Contains(output, "the fence protects files, so what brought no rule stays in brief.md: 2 non-goals") {
		t.Errorf("the run does not say where the non-goals live, with the count:\n%s", output)
	}
}
