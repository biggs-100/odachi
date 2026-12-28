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
	// Attribute only the rows this answer actually filled: a kept or stored row
	// about a lens the answer did not answer keeps the model that judged it.
	attributed := make(map[string]string)
	for _, lens := range answeredLenses(attached, gaps, missing) {
		model, refusal := r.fillModelFor(attached, lens, "")
		if refusal != nil {
			return *refusal
		}
		attributed[lens] = model
	}
	attachedForMerge := attached
	attachedForMerge.Models = make(map[string]string, len(attributed))
	for lens, model := range attributed {
		attachedForMerge.Models[lens] = model
	}
	attachedForMerge.ModelSources = nil

	stampedBlobs, problem := r.stampBlobs(attachedForMerge)
	if problem != nil {
		return *problem
	}
	merged := mergeFillVerdicts(kept, stampedBlobs)
	stored := r.storeIn(merged, work, cand.base, nil, landed, nil, true)
	return r.finishFillStore(stored, merged, cand.paths, len(gaps) == 0 && fault != nil, attached.Inspection != nil, nil)
}

// fillModelFor names who judged one filled lens. The --model flag comes first:
// it is the human's statement and overrides any declaration. Then a usable model
// the answer arrived with -- its per-lens entry or its single model -- stays;
// placeholders such as "unknown" are treated as silence. The exec group's
// resolved model comes next, because that is the identity the command actually
// ran with; then the session's. With none of them the save refuses, naming the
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
