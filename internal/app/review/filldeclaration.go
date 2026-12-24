package review

import (
	"fmt"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// This file owns the fill lane's second gap: the inspection declaration.
//
// Coverage asks whether every (path, lens) row was answered; the declaration
// says which paths the reviewer read. A kept answer can cover every row and
// still declare a path the candidate does not change -- or leave a changed
// path out -- and before this file that defect had no way forward: --fill
// measured only rows and answered "already covers every row", --attach
// refused the same declaration again, and the refusal kept the answer under
// next: --attach. A loop only hand-editing JSON escaped.
//
// The predicate is inspectionRefusal's, reused rather than forked: foreign
// paths and missing changed paths are exactly what it refuses today, judged
// against the candidate's changed paths on both sides. The fill re-asks that
// declaration, and a fill answer that carries one replaces the kept
// declaration outright -- merged declarations are a union everywhere else,
// and a union can never remove a foreign path, so replacing is the only rule
// that ends the loop. Non-fill lanes keep the union: correction-lane merges
// still combine the declarations of paid halves.

// declarationFault is a declaration inspectionRefusal would refuse for this
// candidate: its kind is the refusal's identity, core its sentence without
// the refusal tail, detail the lines under it.
type declarationFault struct {
	kind    inspectionKind
	message string
	core    string
	detail  []string
}

// declarationFaultFor is the declaration half of a fill gap, or nil when the
// declaration already describes the candidate exactly. allowed is the set of
// paths the declaration may name; empty means the changed paths themselves.
func declarationFaultFor(verdict domain.Verdict, changed, allowed []string) *declarationFault {
	if len(allowed) == 0 {
		allowed = changed
	}
	outcome, ok := inspectionRefusal(verdict, changed, allowed)
	if ok {
		return nil
	}
	return &declarationFault{kind: outcome.kind, message: outcome.message, core: outcome.core, detail: outcome.detail}
}

// correctionDeclarationFaultFor is declarationFaultFor with the correction lane's
// allowed set: a correction declaration may name the root range, the moved delta
// or the predecessor's declaration, the same set storeIn validates against. A
// failure to read that set is returned, never swallowed: falling back to the
// delta would misjudge a whole-candidate declaration and could spend a reviewer.
func (r *runner) correctionDeclarationFaultFor(verdict domain.Verdict, changed []string) (*declarationFault, *Result) {
	allowed := changed
	if r.sinceNextTree() != "" {
		paths, problem := r.correctionInspectionPaths(changed)
		if problem != nil {
			return nil, problem
		}
		if len(paths) > 0 {
			allowed = paths
		}
	}
	return declarationFaultFor(verdict, changed, allowed), nil
}

// fillGroups is the lens groups a fill pays for, plus the one declaration-only
// call when no row is missing: with no lens to ask, the declaration is the
// whole question, so one group with no lens carries it -- and with the model
// this run resolved for a non-lens ask (declarationModel).
func (r *runner) fillGroups(groups []lensGroup, fault *declarationFault) []lensGroup {
	if len(groups) == 0 && fault != nil {
		return []lensGroup{{model: r.declarationModel()}}
	}
	return groups
}

// declarationModel is the model a declaration-only call carries. A
// declaration is not a lens judgment, so the project's per-lens table has no
// entry to consult -- inventing a lens for the call would name a judge the
// table never chose. The resolution is modelFor's without its table: the
// --model flag this run was given wins; failing that, the session's model
// when the command carries a {model} placeholder to fill; failing that, ""
// -- a command with no placeholder runs as-is, and a placeholder with no
// model to fill meets reviewerCommand's refusal, which now names the flag
// accurately because the flag was honestly consulted first. The catalog
// preflight (modelNotServed) stays with the lens groups: it guards a
// project-chosen model per lens, and this call chose no lens.
func (r *runner) declarationModel() string {
	if model := strings.TrimSpace(r.opts.Model); model != "" {
		return model
	}
	if strings.Contains(r.opts.Exec, modelToken) {
		return r.hostModelFor()
	}
	return ""
}

// fillGroupHas reports whether a gap belongs to a group's lens. A
// declaration-only group has no lens and answers no row.
func fillGroupHas(lenses []string, lens string) bool {
	return len(lenses) > 0 && strings.EqualFold(strings.TrimSpace(lens), lenses[0])
}

// mergeFillVerdicts is mergeVerdicts with the fill lane's declaration rule:
// a fill answer that carries a declaration replaces the kept one outright,
// so a foreign path the kept answer declared cannot survive the merge. An
// answer that omits the declaration leaves the kept one standing, and the
// inspection validation in storeIn refuses it again -- kept, with --fill as
// the next step instead of the --attach loop.
func mergeFillVerdicts(existing, incoming domain.Verdict) domain.Verdict {
	merged := mergeVerdicts(existing, incoming)
	if incoming.Inspection != nil {
		merged.Inspection = incoming.Inspection
	}
	return merged
}

// mergeForStore is the store merge with the same rule at the last seam: when
// a fill lands over a stored verdict, merging the stored record back in must
// not union the declaration the fill just replaced back into the file. Every
// other lane merges declarations as a union, unchanged.
func (r *runner) mergeForStore(existing, incoming domain.Verdict) domain.Verdict {
	merged := mergeVerdicts(existing, incoming)
	if r.opts.Fill && incoming.Inspection != nil {
		merged.Inspection = incoming.Inspection
	}
	return merged
}

// fillPromptPaths is the changed-path list the prompt below the fill
// preamble carries. While a declaration fault is in play it is every path
// the candidate changes, rows or no rows: the prompt's own changed-paths
// block and the declaration section must name the same list, or a reviewer
// who trusts the block declares a subset and lands in the same refusal. With
// no fault the list narrows to the missing rows' paths, as it always did.
func fillPromptPaths(ordered, missing, changed []string, fault *declarationFault) []string {
	if fault != nil {
		return append([]string{}, changed...)
	}
	if len(ordered) > 0 {
		return ordered
	}
	return missing
}

// fillPreamble is the fill prompt's opening instruction. With no declaration
// fault it is the rows-only wording fill has always used; with one, the same
// prompt also asks for the declaration, and with no missing rows it asks for
// nothing else.
func fillPreamble(fault *declarationFault, hasRows bool) string {
	switch {
	case fault != nil && hasRows:
		return "An earlier answer for this candidate was refused because it did not cover every row\n" +
			"and its inspection declaration did not describe this candidate.\n" +
			"The kept answer is below. Answer ONLY the rows listed as still missing and the inspection\n" +
			"declaration: do not re-answer a row the kept answer already covers, and do not add rows\n" +
			"for any other (path, lens) pair. Return the same verdict-answer shape the prompt below\n" +
			"asks for, for those rows and that declaration only.\n\n"
	case fault != nil:
		return "An earlier answer for this candidate was refused because its inspection declaration\n" +
			"did not describe this candidate; every row it owed is already answered.\n" +
			"The kept answer is below. Answer ONLY the inspection declaration: do not re-answer a row\n" +
			"the kept answer already covers. Return the same verdict-answer shape the prompt below\n" +
			"asks for, for that declaration only.\n\n"
	default:
		return "An earlier answer for this candidate was refused because it did not cover every row.\n" +
			"The kept answer is below. Answer ONLY the rows listed as still missing: do not\n" +
			"re-answer a row the kept answer already covers, and do not add rows for any other\n" +
			"(path, lens) pair. Return the same verdict-answer shape the prompt below asks\n" +
			"for, for those rows only.\n\n"
	}
}

// fillAskSection is what a fill re-asks, listed: the missing rows when there
// are any, and the declaration with exactly the paths it must name when the
// kept declaration is wrong. One section shape serves both gaps, so a prompt
// that asks for rows and declaration together is still the one prompt.
//
// allowed is the correction lane's wider allowed set (root range, moved delta
// and the predecessor's declaration), empty outside a correction. When it is
// set the section says what the gate enforces: every moved path is required,
// the whole allowed set is accepted, and moved-only is accepted too -- the
// same rule the correction paragraph in domain.Prompt states.
func fillAskSection(gaps []domain.Gap, fault *declarationFault, changed, allowed []string) string {
	var out strings.Builder
	if len(gaps) > 0 {
		out.WriteString("## Rows still missing\n")
		for _, gap := range gaps {
			out.WriteString("- " + gap.Path + " (" + gap.Lens + ")\n")
		}
		out.WriteString("\n")
	}
	if fault != nil {
		out.WriteString("## The inspection declaration\n\n")
		out.WriteString(fault.core + "\n")
		for _, line := range fault.detail {
			out.WriteString(line + "\n")
		}
		if len(allowed) > 0 {
			out.WriteString("Answer the \"inspection\" declaration with status \"completed\" and the paths this candidate changes, and no other path. Every path under \"The changed paths\" must be listed; listing the whole candidate's changed paths is also accepted, because the predecessor verdict already answers the unchanged ones. Allowed paths:\n")
			for _, path := range allowed {
				out.WriteString("- " + path + "\n")
			}
		} else {
			out.WriteString("Answer the \"inspection\" declaration with status \"completed\" and exactly the paths this candidate changes -- every changed path, and no other path:\n")
			for _, path := range changed {
				out.WriteString("- " + path + "\n")
			}
		}
		out.WriteString("\n")
	}
	return out.String()
}

// fillPlainMessage names what a plain --fill still owes: the missing rows,
// the wrong declaration, or both.
func fillPlainMessage(tree string, rows int, fault *declarationFault) string {
	switch {
	case fault != nil && rows == 0:
		return fmt.Sprintf("fill prompt for tree %s: the inspection declaration still needs answering", tree)
	case fault != nil:
		return fmt.Sprintf("fill prompt for tree %s: %d row(s) still missing and the inspection declaration still needs answering", tree, rows)
	default:
		return fmt.Sprintf("fill prompt for tree %s: %d row(s) still missing", tree, rows)
	}
}

// finishFillStore closes a fill's store-in. A landing that was declaration-
// only and carried a replacement declaration says the declaration was
// replaced. A refusal that is the inspection validation -- recognized by
// the refusal kind the store-in stamped on its result, never by matching
// message prose -- keeps the merged answer the store already kept and names
// --fill next instead of the --attach loop a fillable defect would
// otherwise spin in.
func (r *runner) finishFillStore(result Result, merged domain.Verdict, changed []string, declarationOnly, replaced bool, notes []string) Result {
	if result.Code == CodeOK {
		result.Lines = append(result.Lines, notes...)
		if declarationOnly && replaced {
			result.Lines = append(result.Lines, "the inspection declaration was replaced with the fill answer's declaration")
		}
		return result
	}

	fault, problem := r.correctionDeclarationFaultFor(merged, changed)
	if problem != nil {
		result.Lines = append(result.Lines, problem.Message)
		return result
	}
	if fault == nil || result.inspectionKind == inspectionOK {
		return result
	}
	named := false
	for i, line := range result.Lines {
		switch {
		case strings.HasPrefix(line, "next: odachi review --attach "):
			result.Lines[i] = "next: " + r.fillNext()
			named = true
		case strings.HasPrefix(line, "next: odachi review") && strings.Contains(line, "--fill --exec"):
			named = true
		case strings.Contains(line, "and attach the answer again"):
			result.Lines[i] = strings.Replace(line, "and attach the answer again", "with "+r.fillNext(), 1)
		}
	}
	if !named {
		result.Lines = append(result.Lines, "next: "+r.fillNext())
	}
	return result
}
