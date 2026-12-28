package review

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
)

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
