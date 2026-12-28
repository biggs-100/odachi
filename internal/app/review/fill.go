package review

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/canary"
	domain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/scope"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
)

// fill completes the answer a coverage refusal kept for this tree, or the
// partial verdict this tree already stored. Both are the paid-for half of a
// verdict: re-asking only its missing rows is cheaper and more honest than
// asking a human to transcribe JSON by hand, and a verdict is still never
// edited to pass the gate -- the reviewer answers the missing rows, odachi
// merges, and the merged answer goes through the same validation an
// attached or executed one does. A stored verdict is the sealed record, so
// when one stands for this tree it is the fill's base and a refused draft
// merges into it first; the refused draft alone is the base only when no
// verdict was ever stored.
//
// Without --exec the fill is a question: it prints the fill prompt and
// stores nothing, exactly as the bare review prints its prompt. With
// --exec it runs the reviewer command under the same placeholder contract
// the exec lane uses ({prompt} on stdin and as a path, {verdict} as a file
// to write, {model} replaced, --timeout obeyed), merges the partial answer
// into the kept one programmatically, and saves through storeIn -- so a
// still-incomplete merge is refused by the same coverage rule and kept
// again under its new bytes, ready for the next fill.
func (r *runner) fill() (result Result) {
	cand, problem := r.candidateForReview()
	if problem != nil {
		return *problem
	}
	work := &worktree{tree: cand.tree, base: cand.base, paths: cand.paths, diff: cand.diff}

	// An attached answer is read before the kept answer is chosen: a bad file
	// must refuse before any store decision, and the fill merges it the same
	// way an --exec answer merges, without running a reviewer.
	var attached *domain.Verdict
	if strings.TrimSpace(r.opts.Attach) != "" {
		parsed, problem := r.attachedFillAnswer()
		if problem != nil {
			return *problem
		}
		attached = &parsed
	}

	stored, problem := r.storedRawVerdict(cand.tree)
	if problem != nil {
		return *problem
	}
	kept, keptRel, gaps, problem := r.keptAnswerFor(work)
	if problem != nil {
		return *problem
	}
	if stored != nil {
		return r.fillFromStored(cand, work, *stored, kept, keptRel, attached)
	}
	if kept == nil {
		return r.noKeptAnswer(cand.tree)
	}
	fault, problem := r.correctionDeclarationFaultFor(*kept, work.paths)
	if problem != nil {
		return *problem
	}
	if len(gaps) == 0 && fault == nil {
		message := fmt.Sprintf("the kept answer in %s already covers every row for this tree (%s): there is no missing row to fill", keptRel, cand.tree)
		return Result{
			Code:    CodeBlocked,
			Message: message,
			Lines: []string{
				message,
				"next: " + r.attachNext(keptRel),
			},
		}
	}

	missing := missingLenses(gaps)
	if attached != nil {
		return r.attachFill(cand, work, *kept, keptRel, gaps, missing, nil, fault, *attached)
	}
	if strings.TrimSpace(r.opts.Exec) == "" {
		return r.plainFill(cand, *kept, keptRel, gaps, missing, fault)
	}
	return r.execFill(cand, work, *kept, keptRel, gaps, missing, nil, fault)
}

// attachedFillAnswer reads and validates the answer --fill --attach hands in.
// It is the attach lane's parse and validation, without storing: the fill merges
// it into the kept or stored answer and saves the merged record through storeIn.
func (r *runner) attachedFillAnswer() (domain.Verdict, *Result) {
	if sensitive.Path(filepath.ToSlash(r.opts.Attach)) {
		problem := blocked(fmt.Sprintf("the attach path %s is sensitive; choose another file and run odachi review%s --fill --attach <path> again", r.opts.Attach, r.contextNext()))
		return domain.Verdict{}, &problem
	}
	data, err := r.files.Read(explicitPath(r.opts.Dir, r.opts.Attach))
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read the fill answer %s: %s; check the path and run odachi review%s --fill --attach <path> again", r.opts.Attach, oneLine(err.Error()), r.contextNext()))
		return domain.Verdict{}, &problem
	}
	if domain.Sniff(data) == domain.KindRefutation {
		problem := r.refusedFillAttach(r.opts.Attach, "it is a refutation, and a fill completes rows, it does not refute them")
		return domain.Verdict{}, &problem
	}
	parsed, err := domain.Parse(data)
	if err != nil {
		problem := r.refusedFillAttach(r.opts.Attach, err.Error())
		return domain.Verdict{}, &problem
	}
	if err := parsed.Validate(); err != nil {
		problem := r.refusedFillAttach(r.opts.Attach, err.Error())
		return domain.Verdict{}, &problem
	}
	if _, err := domain.NormalizeModel(parsed.Model); err != nil {
		problem := r.refusedFillAttach(r.opts.Attach, err.Error())
		return domain.Verdict{}, &problem
	}
	return parsed, nil
}

// refusedFillAttach is the one-line refusal for a bad --fill --attach file.
func (r *runner) refusedFillAttach(path, reason string) Result {
	message := fmt.Sprintf("the fill answer %s is no good: %s; fix the file and run %s again",
		path, oneLine(reason), r.fillAttachNext(path))
	return Result{Code: CodeBlocked, Message: message, Lines: []string{message}}
}

// attachFill merges an attached answer into the kept or stored fill base and
// saves through the same store every fill uses: no reviewer runs, the rows
// land, and still-missing rows are refused with the next fill command.
func (r *runner) attachFill(cand candidate, work *worktree, kept domain.Verdict, keptRel string, gaps []domain.Gap, missing []string, landed []string, fault *declarationFault, attached domain.Verdict) Result {
	if _, err := domain.Path(cand.tree); err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing: run odachi review" + r.contextNext() + " --fill --attach " + r.opts.Attach + " again")
	}

	if strings.TrimSpace(attached.Reviewer) == "" {
		attached.Reviewer = "attached answer"
	}
	// Attribute the model that answered the attached rows: a declared model
	// stays, the flag or session fills a silence, and a lens nobody can name
	// refuses here before anything is written.
	attributed := make(map[string]string)
	for _, lens := range fillAnswerLenses(attached, missing) {
		model, refusal := r.fillModelFor(attached, lens, "")
		if refusal != nil {
			return *refusal
		}
		attributed[lens] = model
	}
	if len(attributed) > 0 {
		if attached.Models == nil {
			attached.Models = make(map[string]string, len(attributed))
		}
		for lens, model := range attributed {
			attached.Models[lens] = model
		}
	}

	merged := mergeFillVerdicts(kept, attached)
	for lens, model := range attributed {
		if merged.Models == nil {
			merged.Models = make(map[string]string, len(attributed))
		}
		merged.Models[lens] = model
	}
	stored := r.storeIn(merged, work, cand.base, nil, landed, nil, true)
	return r.finishFillStore(stored, merged, cand.paths, len(gaps) == 0 && fault != nil, attached.Inspection != nil, nil)
}

// fillAnswerLenses names the lenses an attached fill answer actually answered:
// the lens of every finding and pass it carries, the lenses it names, and the
// one missing lens when the answer has a single unnamed row to fill.
func fillAnswerLenses(answer domain.Verdict, missing []string) []string {
	var lenses []string
	add := func(lens string) {
		lens = strings.ToLower(strings.TrimSpace(lens))
		if lens == "" {
			if len(missing) == 1 {
				lens = strings.ToLower(strings.TrimSpace(missing[0]))
			} else {
				return
			}
		}
		lenses = appendUnique(lenses, lens)
	}
	for _, finding := range answer.Findings {
		if strings.TrimSpace(finding.Check) != "" {
			continue
		}
		add(finding.Lens)
	}
	for _, pass := range answer.Passes {
		add(pass.Lens)
	}
	for _, lens := range answer.Lenses {
		add(lens)
	}
	for lens := range answer.Models {
		add(lens)
	}
	return lenses
}

// storedRawVerdict is the verdict this tree already holds, exactly as it
// stands in the store, or nil when it holds none. The fill's base is that
// record, not the effective reading dismissals leave behind: the rows a
// stored verdict paid for must survive byte-identical, and the save lane
// re-applies the sidecars itself.
func (r *runner) storedRawVerdict(tree string) (*domain.Verdict, *Result) {
	rel, err := domain.Path(tree)
	if err != nil {
		return nil, nil
	}
	path := r.storePath(rel)
	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check the review of this tree (%s): %s; fix the permissions and run odachi review%s --fill again",
			rel, oneLine(err.Error()), r.contextNext()))
		return nil, &problem
	}
	if !exists {
		return nil, nil
	}
	data, err := r.files.Read(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read the review of this tree (%s): %s; fix the permissions and run odachi review%s --fill again",
			rel, oneLine(err.Error()), r.contextNext()))
		return nil, &problem
	}
	parsed, err := domain.Parse(data)
	if err != nil {
		problem := blocked(fmt.Sprintf("the review of this tree cannot be read (%s): %s; write it again with odachi review%s --attach <file>",
			rel, oneLine(err.Error()), r.contextNext()))
		return nil, &problem
	}
	return &parsed, nil
}

// fillFromStored completes a partial verdict already stored for this tree.
// The stored record outranks a refused draft beside it: a draft's rows
// merge into the stored verdict first -- under the stored verdict's own
// model attribution for the lenses it paid for -- so a fill continues the
// work instead of re-asking rows a refusal already answered. What is still
// missing after that merge is measured against every lens the candidate
// requires plus the ones the stored verdict claimed, which is the gate's
// own question: a lens nobody answered and a row missing under an answered
// lens are both gaps, and both are re-asked. A stored verdict those
// measurements find complete has nothing to fill, and the refusal names
// the command that would re-pay a lens instead of a bare --show.
func (r *runner) fillFromStored(cand candidate, work *worktree, stored domain.Verdict, refused *domain.Verdict, refusedRel string, attached *domain.Verdict) Result {
	rel, err := domain.Path(cand.tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing: run odachi review" + r.contextNext() + " --fill again")
	}
	label := r.storeLabel(rel)
	required := r.requiredLenses(work)

	storedGaps, problem := r.uncoveredBy(stored, work, domain.Add(required, stored.Lenses), true)
	if problem != nil {
		return *problem
	}
	storedFault, problem := r.correctionDeclarationFaultFor(stored, work.paths)
	if problem != nil {
		return *problem
	}
	if len(storedGaps) == 0 && storedFault == nil {
		next := "next: there is nothing to fill for this tree"
		if asked := domain.Add(required, stored.Lenses); len(asked) > 0 {
			next = fmt.Sprintf("next: odachi review%s --lens %s --exec \"<command>\" re-pays that lens; --fill only completes what is missing", r.contextNext(), asked[0])
			if r.baseDiffersFromStored(&stored, cand.base) {
				if r.sinceNextTree() != "" {
					next = fmt.Sprintf("next: odachi review%s --lens %s --exec \"<command>\" re-pays that lens at that base; --fill only completes what is missing", r.contextNext(), asked[0])
				} else {
					base := r.explicitFeatureBase()
					if base == "" {
						base = strings.TrimSpace(cand.base)
					}
					next = fmt.Sprintf("next: odachi review --base %s --lens %s --exec \"<command>\" re-pays that lens at that base; --fill only completes what is missing", base, asked[0])
				}
			}
		}
		message := fmt.Sprintf("this tree already has a complete verdict in %s: every required lens and coverage row is answered, so there is nothing to fill", label)
		return Result{
			Code:    CodeBlocked,
			Message: message,
			Lines:   []string{message, next},
		}
	}

	base := stored
	if refused != nil {
		base = mergeStoredWithRefused(stored, *refused)
	}
	gaps, problem := r.uncoveredBy(base, work, domain.Add(required, base.Lenses), true)
	if problem != nil {
		return *problem
	}
	fault, problem := r.correctionDeclarationFaultFor(base, work.paths)
	if problem != nil {
		return *problem
	}
	if len(gaps) == 0 && fault == nil {
		// The stored verdict and the refused draft together already
		// answer every row. Nothing is left to re-ask: the exec form
		// saves the merged record without running a reviewer, the attach
		// form merges the file and saves it, and the printed form only says so.
		message := fmt.Sprintf("the stored verdict in %s plus the kept answer in %s already cover every row for this tree: there is no missing row to re-ask", label, refusedRel)
		if strings.TrimSpace(r.opts.Exec) == "" && attached == nil {
			return Result{
				Code:    CodeBlocked,
				Message: message,
				Lines: []string{
					message,
					"next: " + r.fillNext() + " saves the completed verdict",
				},
			}
		}
		if attached != nil {
			return r.attachFill(cand, work, base, label, nil, nil, stored.Lenses, fault, *attached)
		}
		return r.execFill(cand, work, base, label, nil, nil, stored.Lenses, fault)
	}

	missing := missingLenses(gaps)
	if attached != nil {
		return r.attachFill(cand, work, base, label, gaps, missing, stored.Lenses, fault, *attached)
	}
	if strings.TrimSpace(r.opts.Exec) == "" {
		return r.plainFill(cand, base, label, gaps, missing, fault)
	}
	return r.execFill(cand, work, base, label, gaps, missing, stored.Lenses, fault)
}

// mergeStoredWithRefused adds a refused draft's rows to the stored verdict
// without touching what the stored verdict already decided: rows merge by
// the store's dedupe (the stored row stands), and a lens the stored verdict
// claimed keeps the model it was sealed with -- the draft answered other
// rows, it did not re-judge the lenses already paid for.
func mergeStoredWithRefused(stored, refused domain.Verdict) domain.Verdict {
	merged := mergeVerdicts(stored, refused)
	for _, lens := range stored.Lenses {
		model := ""
		for key, named := range stored.Models {
			if strings.EqualFold(strings.TrimSpace(key), lens) && strings.TrimSpace(named) != "" {
				model = named
				break
			}
		}
		if strings.TrimSpace(model) == "" {
			model = stored.Model
		}
		if strings.TrimSpace(model) == "" {
			continue
		}
		if merged.Models == nil {
			merged.Models = make(map[string]string)
		}
		merged.Models[strings.ToLower(strings.TrimSpace(lens))] = strings.TrimSpace(model)
	}
	return merged
}

// keptAnswerFor loads the kept refused answer for this tree with the fewest
// rows still missing. Two different refusals can coexist for one tree --
// that is the store's rule for kept answers -- and the fill completes the
// closest one: every row a newer kept answer already merged stays merged,
// and the tie-break reads newest first so a fill after a fill continues the
// work instead of restarting it. An unreadable kept answer is evidence a
// human can repair by hand; it cannot be merged, so it is not a fill
// candidate. nil with no problem means the tree holds no kept answer at all.
func (r *runner) keptAnswerFor(work *worktree) (*domain.Verdict, string, []domain.Gap, *Result) {
	names, err := r.files.List(r.storePath(domain.Dir))
	if err != nil {
		problem := blocked(fmt.Sprintf("could not look for a kept answer for this tree (%s): %s; check the permissions and run odachi review%s --fill again",
			r.storeLabel(domain.Dir), oneLine(err.Error()), r.contextNext()))
		return nil, "", nil, &problem
	}
	sort.Strings(names)

	prefix := work.tree + ".refused-"
	var best *domain.Verdict
	bestRel := ""
	bestStoreRel := ""
	var bestGaps []domain.Gap
	for _, name := range names {
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".json") {
			continue
		}
		rel := domain.Dir + "/" + name
		data, err := r.files.Read(r.storePath(rel))
		if err != nil {
			problem := blocked(fmt.Sprintf("could not read the kept answer %s: %s; check the permissions and run odachi review%s --fill again",
				r.storeLabel(rel), oneLine(err.Error()), r.contextNext()))
			return nil, "", nil, &problem
		}
		parsed, err := domain.Parse(data)
		if err != nil {
			continue
		}
		if trimmed := strings.TrimSpace(parsed.Tree); trimmed != "" && trimmed != work.tree {
			continue
		}
		gaps, problem := r.uncoveredBy(parsed, work, parsed.Lenses, true)
		if problem != nil {
			return nil, "", nil, problem
		}
		if best == nil || len(gaps) < len(bestGaps) || (len(gaps) == len(bestGaps) && r.keptIsNewer(rel, bestStoreRel)) {
			best = &parsed
			bestRel = r.storeLabel(rel)
			bestStoreRel = rel
			bestGaps = gaps
		}
	}
	return best, bestRel, bestGaps, nil
}

// keptIsNewer reports whether one kept answer was written after another, so
// equal-gap candidates continue the newest merge. A file whose date cannot
// be read loses to one whose date can: guessing would restart a fill whose
// merged rows already answered part of the tree.
func (r *runner) keptIsNewer(rel, other string) bool {
	if other == "" {
		return true
	}
	at, err := r.files.ModTime(r.storePath(rel))
	if err != nil {
		return false
	}
	before, err := r.files.ModTime(r.storePath(other))
	if err != nil {
		return true
	}
	if at.After(before) {
		return true
	}
	if at.Before(before) {
		return false
	}
	return rel > other
}

// noKeptAnswer is the fill's empty-handed refusal: it names the missing
// kept answer and the two doors that create one, so the next step is a
// command and not a riddle.
func (r *runner) noKeptAnswer(tree string) Result {
	message := fmt.Sprintf("no kept answer for this tree (%s): no coverage refusal kept an answer for these bytes, so there are no missing rows to re-ask", tree)
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines: []string{
			message,
			"next: run odachi review" + r.contextNext() + " --exec \"<command>\" to judge this tree, or " + r.attachNext("<file>") + " to save an answer already written; an answer refused for missing rows is kept for --fill",
		},
	}
}

// missingLenses is every lens a gap names, once, in the order the gaps
// named them.
func missingLenses(gaps []domain.Gap) []string {
	var lenses []string
	for _, gap := range gaps {
		lenses = appendUnique(lenses, strings.ToLower(strings.TrimSpace(gap.Lens)))
	}
	return lenses
}

// plainFill prints the fill prompt and stores nothing: the printed form is
// the question a reviewer answers by hand through --fill --exec, and
// replacing the kept answer is that run's job, not this one's.
func (r *runner) plainFill(cand candidate, kept domain.Verdict, keptRel string, gaps []domain.Gap, missing []string, fault *declarationFault) Result {
	text, problem := r.fillPrompt(cand, kept, gaps, missing, fault)
	if problem != nil {
		return *problem
	}
	message := fillPlainMessage(cand.tree, len(gaps), fault)
	lines := []string{
		message,
		"printing the fill prompt replaces nothing until the answer arrives: run " + r.fillNext() + " to merge it into the kept answer in " + keptRel,
	}
	lines = append(lines, r.sizeNote(text)...)
	return Result{
		Code:    CodeOK,
		Message: message,
		Prompt:  text,
		Lenses:  missing,
		Lines:   lines,
	}
}

// fillPrompt builds the one question a fill asks: only the missing rows,
// the kept answer those rows complete, and the same candidate the original
// review judged -- through promptInput, so the brief, the diff, the floor
// and the lens bodies are the machinery every other prompt already uses and
// cannot drift from. With no declaration fault the changed paths narrow to
// the missing rows' paths: a covered path in that list would re-ask a row
// that is already answered. With one, the list widens to every changed path
// and the declaration is asked for in that same prompt (filldeclaration.go).
func (r *runner) fillPrompt(cand candidate, kept domain.Verdict, gaps []domain.Gap, lenses []string, fault *declarationFault) (string, *Result) {
	input, problem := r.promptInput(cand, lenses)
	if problem != nil {
		return "", problem
	}
	input.Scope = nil
	var paths []string
	for _, gap := range gaps {
		paths = appendUnique(paths, gap.Path)
	}
	// The candidate's own order, the missing rows' paths subsets of it:
	// the prompt lists paths the way git reported them everywhere else.
	var ordered []string
	for _, path := range cand.paths {
		for _, missing := range paths {
			if domain.RowPath(path) == domain.RowPath(missing) {
				ordered = append(ordered, path)
			}
		}
	}
	// A correction's prompt says the paths under "The changed paths" are an
	// accepted declaration, so that list must stay the whole moved delta even
	// when only rows are missing -- a subset there would promise a declaration
	// the gate refuses. Outside a correction the list narrows to the rows.
	if r.sinceNextTree() != "" {
		input.Paths = cand.paths
	} else {
		input.Paths = fillPromptPaths(ordered, paths, cand.paths, fault)
	}

	// In a correction the declaration may name the whole allowed set, not only
	// the moved delta: resolve that set once so the fill declaration section
	// asks for the same paths the gate accepts.
	var allowed []string
	if fault != nil && r.sinceNextTree() != "" {
		paths, problem := r.correctionInspectionPaths(cand.paths)
		if problem != nil {
			return "", problem
		}
		allowed = paths
	}

	var out strings.Builder
	out.WriteString("# odachi review --fill · tree " + cand.tree + " · base " + cand.base + "\n\n")
	out.WriteString(fillPreamble(fault, len(gaps) > 0))
	out.WriteString(fillAskSection(gaps, fault, cand.paths, allowed))
	out.WriteString("\n## The kept answer\n\n")
	out.WriteString(string(domain.Render(kept)))
	out.WriteString("\n")
	out.WriteString(domain.Prompt(input))
	return out.String(), nil
}

// fillCall is one lens group's fill question, ready to be paid for: the
// command with its model and answer file resolved, the prompt that asks
// only that lens's missing rows, and the rows themselves.
type fillCall struct {
	lenses    []string
	rows      []domain.Gap
	command   string
	model     string
	prompt    string
	answerRel string
	answerPth string
	declared  bool
}

// execFill re-asks the missing rows, one lens group at a time under the
// exec placeholder contract: every group is paid through the shared bounded
// pool first, then the answers merge into the kept one in call order, and the
// result saves through the same store an attached answer uses. The candidate
// is frozen and measured exactly as an exec run's is: the reviewer reads
// the same bytes the kept answer judged, and the sealed verdict carries
// that measurement.
// landed is what the store already holds for this tree when the fill's
// base is a stored verdict: the save lane merges into that record instead
// of refusing the lenses it paid for, which is the collision a plain
// attach over a stored verdict rightly refuses. A refused-draft fill
// lands over nothing and passes nil.
func (r *runner) execFill(cand candidate, work *worktree, kept domain.Verdict, keptRel string, gaps []domain.Gap, missing []string, landed []string, fault *declarationFault) (result Result) {
	if problem := r.validateCommand(); problem != nil {
		return *problem
	}

	rel, err := domain.Path(cand.tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing: run odachi review" + r.contextNext() + " --fill again")
	}

	// The sweep and its naming are the exec lane's — once, before the
	// freeze, and on every exit from here (see exec).
	swept := r.git.SweepStaleCandidates()
	defer func() {
		if line := sweptCandidatesLine(swept); line != "" {
			result.Lines = append(result.Lines, line)
		}
	}()
	run, frozen, err := r.git.ArchiveRun(r.opts.Dir, cand.tree)
	if err != nil {
		return blocked("could not freeze the candidate for the reviewer: " + oneLine(err.Error()) +
			"; check the permissions and run odachi review" + r.contextNext() + " --fill again")
	}
	defer func() {
		if line := discardLeftover(run, r.git.Discard(run)); line != "" {
			result.Lines = append(result.Lines, line)
		}
	}()
	if carried, carriedErr := scope.CarriesOwnRule(frozen, r.files.Exists); carriedErr != nil {
		return blocked("could not check the frozen candidate for its own client configuration: " + oneLine(carriedErr.Error()) +
			"; the reviewer was not started: run odachi review" + r.contextNext() + " --fill again")
	} else if carried != "" {
		return blocked("the candidate carries its own " + scope.FileName + " at " + carried +
			": the client reads the nearest configuration, so the candidate's is discovered after the rule written beside it and wins" +
			"; the reviewer was not started: remove it from the candidate and run odachi review" + r.contextNext() + " --fill again")
	}
	if err := r.files.Write(filepath.Join(run, scope.FileName), scope.Render()); err != nil {
		return blocked("could not write the rule that confines the reviewer: " + oneLine(err.Error()) +
			"; the reviewer was not started: run odachi review" + r.contextNext() + " --fill again")
	}
	r.frozen = frozen
	if problem := r.measureFrozen(); problem != nil {
		return *problem
	}
	// The access canary is built from the candidate the reviewer was given: one
	// real line it must quote and one path that is not there. It is empty when
	// no changed file could be read, and then nothing is asked and nothing is
	// refused.
	c := canary.Read(r.files, frozen, cand.paths)

	// Every call is resolved and every prompt built before any of them
	// runs: a group that cannot name its model, or a prompt that does not
	// fit, must refuse before the first command is paid for -- the same
	// promise the exec lane makes.
	var calls []fillCall
	var prompts []string
	for _, group := range r.fillGroups(r.lensGroups(missing), fault) {
		var rows []domain.Gap
		for _, gap := range gaps {
			if fillGroupHas(group.lenses, gap.Lens) {
				rows = append(rows, gap)
			}
		}
		text, problem := r.fillPrompt(cand, kept, rows, group.lenses, fault)
		if problem != nil {
			return *problem
		}
		text += c.Section()
		command, model, problem := r.reviewerCommand(group.model, group.lenses)
		if problem != nil {
			return *problem
		}
		call := fillCall{lenses: group.lenses, rows: rows, command: command, model: model, prompt: text}
		if strings.Contains(command, answerToken) {
			answerRel, err := domain.UnitAnswerPath(cand.tree, group.lenses, 1, 1)
			if err != nil {
				return blocked(oneLine(err.Error()) + "; the reviewer was not started: run odachi review" + r.contextNext() + " --fill again")
			}
			answerPath := r.storePath(answerRel)
			if err := r.files.Write(answerPath, nil); err != nil {
				return blocked("could not prepare " + r.storeLabel(answerRel) + " for the reviewer's answer: " +
					oneLine(err.Error()) + "; the reviewer was not started: run odachi review" + r.contextNext() + " --fill again")
			}
			call.answerRel, call.answerPth = answerRel, answerPath
			call.command = strings.ReplaceAll(command, answerToken, r.shell.Quote(answerPath))
		}
		calls = append(calls, call)
		prompts = append(prompts, text)
	}
	if problem := r.promptTooBig(prompts); problem != nil {
		return *problem
	}

	// Every group is paid before any answer is processed, through the same
	// bounded pool an exec round uses: the missing lens groups answer at the
	// same time, as slow as the slowest of them and not their sum. The attempt
	// is a single one — a fill timeout is refused at the budget it waited by
	// the sentences below, and payUnit's retry at a doubled default budget
	// would change that sentence, so the fill does not take it. Processing
	// stays in call order after the pool returns: an earlier group's failure
	// refuses with the merge built so far kept (fillStop), exactly as the
	// sequential loop did — the later groups were paid where they were not
	// started before, which is the price of paying them at once (0497).
	shell, dir := r.shell, r.frozen
	answers := r.payBounded(len(calls), func(i int) reply {
		return replyOf(shell.RunInput(dir, calls[i].command, calls[i].prompt, r.execTimeoutFor(calls[i].prompt)))
	})

	merged := kept
	joined, replaced := false, false
	var notes []string
	for ci, call := range calls {
		answer := answers[ci]
		stdout, stderr, exitCode, timedOut, runErr := answer.stdout, answer.stderr, answer.exitCode, answer.timedOut, answer.err
		diagnosis := stdout + stderr
		switch {
		case runErr != nil:
			return r.fillStop(call.command+" did not give a fill answer: could not run the reviewer: "+oneLine(runErr.Error()), diagnosis, merged, joined, keptRel, work, rel)
		case timedOut:
			return r.fillStop(fmt.Sprintf("%s did not give a fill answer: the review did not finish in %ds", call.command, r.execTimeoutFor(call.prompt)), diagnosis, merged, joined, keptRel, work, rel)
		case exitCode != 0:
			return r.fillStop(fmt.Sprintf("%s did not give a fill answer: the reviewer exited with code %d", call.command, exitCode), diagnosis, merged, joined, keptRel, work, rel)
		}

		answerText := stdout
		if call.answerPth != "" {
			data, problem := r.answerFrom(call.answerRel, call.answerPth, call.command)
			if problem != nil {
				return r.fillStop(problem.Message, diagnosis, merged, joined, keptRel, work, rel)
			}
			answerText = data
		}
		// The canary is the tool's read of the answer, not the reviewer's
		// claim: an answer that does not carry both lines cannot be told
		// from one that never opened the frozen candidate, and merging it
		// would make a blind guess a fill answer.
		if c.Asked() && !c.Answered(answerText) {
			return r.fillStop(call.command+" did not give a fill answer: the access canary is missing from its answer ("+canaryMissing(answerText, c)+"), and an answer that does not show it read the frozen candidate is not a fill answer",
				diagnosis, merged, joined, keptRel, work, rel)
		}
		if domain.Sniff([]byte(answerText)) == domain.KindRefutation {
			return r.fillStop(call.command+" did not give a fill answer: it answered with a refutation, and a fill completes rows, it does not refute them", diagnosis, merged, joined, keptRel, work, rel)
		}

		mergedNow, _, problem := r.fillPartial(answerText, &call, merged, joined, keptRel, work, rel, diagnosis)
		if problem != nil {
			return *problem
		}
		merged, joined, replaced = mergedNow, true, replaced || call.declared
		if call.answerPth != "" {
			if err := r.files.Remove(call.answerPth); err != nil {
				notes = appendUnique(notes, "the answer file stayed in "+r.storeLabel(call.answerRel)+": "+oneLine(err.Error()))
			}
		}

		// The prompt named one candidate and the fill answer belongs to
		// it: a reviewer that moved the worktree moved the bytes under
		// the merge, and sealing under the old tree would name bytes
		// nobody judged.
		live, problem := r.treeHash()
		if problem != nil {
			return *problem
		}
		if live != cand.tree {
			return blocked(fmt.Sprintf("%s changed the worktree: the fill answer was for tree %s and the tree now holds %s; no verdict was stored: run odachi review%s --fill --exec again",
				call.command, cand.tree, live, r.contextNext()))
		}
	}

	stored := r.storeIn(merged, work, cand.base, nil, landed, nil, true)
	return r.finishFillStore(stored, merged, cand.paths, len(gaps) == 0 && fault != nil, replaced, notes)
}

// fillPartial parses one group's answer, attributes the lenses it actually
// answered, stamps its blobs, and merges it into the working answer. The
// exec lane's own stamps apply -- the reviewer defaults to the command and
// the snapshot digest is the tool's measurement -- with the model's
// attribution following the fill rule instead: a declared model stays, the
// run's resolved model fills a silence, and a lens nobody can name refuses
// the save here, before anything is written.
func (r *runner) fillPartial(answerText string, call *fillCall, merged domain.Verdict, joined bool, keptRel string, work *worktree, rel, diagnosis string) (domain.Verdict, bool, *Result) {
	unusable := func(reason string) (domain.Verdict, bool, *Result) {
		keptRaw, keepProblem := r.keepAnswer([]byte(answerText), rel)
		if keepProblem == nil && keptRaw != "" {
			reason += "; the answer is kept in " + keptRaw
		}
		stop := r.fillStop(reason, diagnosis, merged, joined, keptRel, work, rel)
		return domain.Verdict{}, joined, &stop
	}

	parsed, err := domain.Parse([]byte(answerText))
	if err != nil {
		return unusable(call.command + " did not give a fill answer: " + err.Error())
	}
	if strings.TrimSpace(parsed.Reviewer) == "" {
		parsed.Reviewer = call.command
	}
	results, _, problem := r.ranChecks()
	if problem != nil {
		return domain.Verdict{}, joined, problem
	}
	if err := reviewerCheckClaims(parsed.Findings, r.opts.Checks, results); err != nil {
		return unusable(call.command + " did not give a fill answer: " + err.Error())
	}
	parsed.Findings = withoutReviewerCheckRows(parsed.Findings)
	if err := parsed.Validate(); err != nil {
		return unusable(call.command + " did not give a fill answer: " + err.Error())
	}
	if _, err := domain.NormalizeModel(parsed.Model); err != nil {
		return unusable(call.command + " did not give a fill answer: " + err.Error())
	}

	attributed := make(map[string]string)
	for _, lens := range answeredLenses(parsed, call.rows, call.lenses) {
		model, refusal := r.fillModelFor(parsed, lens, call.model)
		if refusal != nil {
			return domain.Verdict{}, joined, refusal
		}
		attributed[lens] = model
	}

	stamped, problem := r.stampBlobs(parsed)
	if problem != nil {
		return domain.Verdict{}, joined, problem
	}
	stamped.Snapshot = r.snapshotDigest
	if len(attributed) > 0 {
		if stamped.Models == nil {
			stamped.Models = make(map[string]string, len(attributed))
		}
		for lens, model := range attributed {
			stamped.Models[lens] = model
		}
	}

	call.declared = stamped.Inspection != nil
	merged = mergeFillVerdicts(merged, stamped)
	for lens, model := range attributed {
		if merged.Models == nil {
			merged.Models = make(map[string]string, len(attributed))
		}
		merged.Models[lens] = model
	}
	return merged, true, nil
}

// answeredLenses is the missing rows' lenses this partial answer actually
// answered -- a finding or a pass naming the row, with an unnamed finding
// counting for the one lens the group was asked about. Only those lenses
// take the fill's model stamp: a lens the answer never touched keeps the
// attribution the kept answer already carries.
func answeredLenses(partial domain.Verdict, rows []domain.Gap, group []string) []string {
	var lenses []string
	for _, gap := range rows {
		if partialAnswers(partial, gap, group) {
			lenses = appendUnique(lenses, strings.ToLower(strings.TrimSpace(gap.Lens)))
		}
	}
	return lenses
}

// partialAnswers reports whether one partial answer carries a row for one
// missing cell.
func partialAnswers(partial domain.Verdict, gap domain.Gap, group []string) bool {
	lensOf := func(lens string) string {
		if strings.TrimSpace(lens) == "" && len(group) == 1 {
			return group[0]
		}
		return lens
	}
	for _, finding := range partial.Findings {
		if domain.RowPath(finding.Path) == domain.RowPath(gap.Path) &&
			strings.EqualFold(strings.TrimSpace(lensOf(finding.Lens)), strings.TrimSpace(gap.Lens)) {
			return true
		}
	}
	for _, pass := range partial.Passes {
		if domain.RowPath(pass.Path) == domain.RowPath(gap.Path) &&
			strings.EqualFold(strings.TrimSpace(lensOf(pass.Lens)), strings.TrimSpace(gap.Lens)) {
			return true
		}
	}
	return false
}

// fillModelFor names who judged one filled lens. A model the answer
// arrived with -- its own map entry or its single model -- is kept. The
// exec group's resolved model comes next, because that is the identity
// the command actually ran with; then the T3 stamp, the --model flag or
// the session's. With none of the three the save refuses, naming the
// stamp the way an unattributed attach does.
func (r *runner) fillModelFor(partial domain.Verdict, lens, groupModel string) (string, *Result) {
	// --model beside --fill is the human's statement of who judged the answer:
	// it overrides a declaration the answer carries, the same rule --attach obeys.
	if flag := strings.TrimSpace(r.opts.Model); flag != "" {
		checked, err := domain.NormalizeModel(flag)
		if err != nil {
			problem := blocked(oneLine(err.Error()) + "; no verdict was stored: run odachi review" + r.contextNext() + " --fill again")
			return "", &problem
		}
		if placeholderModel(checked) {
			problem := blocked("model " + strconv.Quote(checked) + " is not a model identity; name the model that judged it with --model <provider/model>; no verdict was stored: run odachi review" + r.contextNext() + " --fill again")
			return "", &problem
		}
		return checked, nil
	}

	declared := ""
	for key, model := range partial.Models {
		if strings.EqualFold(strings.TrimSpace(key), lens) && strings.TrimSpace(model) != "" && !placeholderModel(model) {
			declared = model
		}
	}
	if declared == "" && !placeholderModel(partial.Model) {
		declared = partial.Model
	}
	if strings.TrimSpace(declared) != "" {
		checked, err := domain.NormalizeModel(declared)
		if err != nil {
			problem := blocked(oneLine(err.Error()) + "; no verdict was stored: run odachi review" + r.contextNext() + " --fill again")
			return "", &problem
		}
		return checked, nil
	}

	stamp := strings.TrimSpace(groupModel)
	if stamp == "" {
		stamp = r.hostModelFor()
	}
	checked, err := domain.NormalizeModel(stamp)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; no verdict was stored: run odachi review" + r.contextNext() + " --fill again")
		return "", &problem
	}
	if placeholderModel(checked) {
		checked = ""
	}
	if checked == "" {
		message := fmt.Sprintf("the fill answer for %s does not say who judged it, and no model can be named to stamp: pass --model <provider/model> or let the session name one (ODACHI_MODEL or the session would also fill it): run %s --model <id> to stamp the model that judged it",
			lens, r.fillNext())
		problem := Result{Code: CodeBlocked, Message: message, Lines: []string{message}}
		return "", &problem
	}
	return checked, nil
}

// canaryMissing names the canary lines an answer does not carry: the quotation
// of a real candidate line, the absence of the path that is not there, or both.
// It is read only after Answered refused, so it always names at least one.
func canaryMissing(answer string, c canary.Canary) string {
	var missing []string
	if !strings.Contains(answer, "canary: "+c.Line) {
		missing = append(missing, "the quoted line (canary: "+c.Line+")")
	}
	if !strings.Contains(answer, "canary: "+c.Absent+" is absent") {
		missing = append(missing, "the absence of "+c.Absent+" (canary: "+c.Absent+" is absent)")
	}
	return strings.Join(missing, " and ")
}

// fillStop is a fill run that could not finish: the groups already merged
// are kept as the new kept answer -- they are rows a reviewer was paid for
// -- and the refusal names what is still missing with the fill command
// that asks for it next. With nothing merged yet the original kept answer
// simply stays, and is named as staying.
func (r *runner) fillStop(reason, diagnosis string, merged domain.Verdict, joined bool, keptRel string, work *worktree, rel string) Result {
	message := oneLine(reason)
	if !joined {
		return Result{
			Code:    CodeBlocked,
			Message: message,
			Lines: []string{
				message,
				"the kept answer stays in " + keptRel + ": no fill answer was merged",
				"next: " + r.fillNext(),
			},
			Output: diagnosis,
		}
	}

	// The kept rows seal through the same resolution every verdict does:
	// the file they land in is a verdict a later fill merges into, and a
	// literal base kept today is the loop of 0488 planted tomorrow.
	sealBase, baseProblem := r.sealedBase(work.base)
	var sealed domain.Verdict
	var err error
	if baseProblem != nil {
		err = fmt.Errorf("%s", baseProblem.Message)
	} else {
		sealed, err = domain.Seal(merged, work.tree, sealBase, r.opts.Now)
	}
	if err != nil {
		return Result{
			Code:    CodeBlocked,
			Message: message + "; the fill rows answered so far could not be kept: " + oneLine(err.Error()),
			Lines: []string{
				message + "; the fill rows answered so far could not be kept: " + oneLine(err.Error()),
				"the kept answer stays in " + keptRel + ": no fill rows were merged into it",
				"next: " + r.fillNext(),
			},
			Output: diagnosis,
		}
	}
	keptNew, problem := r.keepRefused(sealed, rel)
	if problem != nil {
		return Result{
			Code:    CodeBlocked,
			Message: message + "; I could not keep the fill rows answered so far: " + problem.Message,
			Lines: []string{
				message + "; I could not keep the fill rows answered so far: " + problem.Message,
				"next: run " + r.fillAgain(),
			},
			Output: diagnosis,
		}
	}
	lines := []string{
		message,
		"the fill rows answered so far are kept in " + keptNew + ": ask the reviewer for the rows still missing with " + r.fillNext() + " - a verdict is not edited to pass the gate",
	}
	if gaps, problem := r.uncoveredBy(sealed, work, sealed.Lenses, true); problem == nil && len(gaps) > 0 {
		rows := make([]string, 0, len(gaps))
		for _, gap := range gaps {
			rows = append(rows, gap.Path+" ("+gap.Lens+")")
		}
		lines = append(lines, "rows missing: "+strings.Join(rows, ", "))
	}
	lines = append(lines, "next: "+r.fillNext())
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   lines,
		Output:  diagnosis,
	}
}
