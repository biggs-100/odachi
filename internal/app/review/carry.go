package review

import (
	"fmt"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// carrySince is the documents-only correction lane (0488 T3): the delta from
// the predecessor asks for no lens, so there is no reviewer to pay and no
// lens to demand - the predecessor's verdict moves to the new tree as it
// stands. Its rows travel verbatim because documents moved and no code bytes
// did: filtering them by blob could only drop receipts for bytes still
// standing, and downgrading a blocker the feature's root range does not
// reach would launder a changes-requested verdict into an approval. The
// verdict seals under the current tree with the predecessor's base repaired
// through the same RepairedBase the correction lane and check read, and the
// current candidate's snapshot, so check finds it by tree and covering base
// exactly where the predecessor was found.
func (r *runner) carrySince(cand candidate) Result {
	predecessor, problem := r.sinceVerdict()
	if problem != nil {
		return *problem
	}
	if strings.TrimSpace(predecessor.Tree) == "" {
		return nothingDue(domain.Reason(cand.paths, cand.diff))
	}

	rel, err := domain.Path(cand.tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; run odachi review --since " + predecessor.Tree + " again; I wrote nothing")
	}
	existing, problem := r.storedVerdict(cand.tree)
	if problem != nil {
		return *problem
	}
	if existing != nil {
		message := "this tree already has a verdict: " + r.storeLabel(rel)
		return Result{
			Code:    CodeBlocked,
			Message: message,
			Lines:   []string{message, "next: odachi review --show"},
		}
	}

	repairedBase, problem := r.sealedCorrectionBase(predecessor, r.correctionBase(predecessor))
	if problem != nil {
		return *problem
	}

	// The snapshot is measured on the current candidate, frozen the way an
	// exec run freezes it before paying: the predecessor's digest describes
	// the predecessor's bytes, and sealing it under a new tree would claim
	// those are the bytes this verdict names. No reviewer runs, so nothing
	// is measured twice.
	run, frozen, err := r.git.ArchiveRun(r.opts.Dir, cand.tree)
	if err != nil {
		return blocked("could not freeze the candidate to carry the verdict: " + oneLine(err.Error()) +
			"; check the permissions and run odachi review again; I wrote nothing")
	}
	r.frozen = frozen
	if problem := r.measureFrozen(); problem != nil {
		result := *problem
		if note := discardNote(r.git, run); note != "" {
			result.Lines = append(result.Lines, note)
		}
		return result
	}

	carried := predecessor
	carried.Tree = cand.tree
	carried.At = ""
	carried.DeclaredAt = ""
	carried.Findings = append([]domain.Finding{}, predecessor.Findings...)
	// The same dismissal application the successor and correction lanes
	// use (0500 correction 27): a row the predecessor's witnesses killed
	// at quorum, or the human retired on it, travels dismissed — never as
	// the open row the predecessor file still shows.
	names, err := r.files.List(r.storePath(domain.Dir))
	if err != nil {
		result := blocked(oneLine(err.Error()) + "; run odachi review --since " + predecessor.Tree + " again; I wrote nothing")
		if note := discardNote(r.git, run); note != "" {
			result.Lines = append(result.Lines, note)
		}
		return result
	}
	applied, carryNotes := r.dismissedCopies(predecessor.Tree, carried.Findings, names)
	carried.Findings = applied
	// The carried declaration no longer describes the rows it now holds
	// (a dismissed blocker derives approved): clear it so Seal derives
	// the verdict instead of refusing the contradiction.
	carried.Verdict = ""
	carried.Passes = append([]domain.Pass{}, predecessor.Passes...)
	carried.Lenses = append([]string{}, predecessor.Lenses...)
	if predecessor.Draws != nil {
		carried.Draws = make(map[string]int, len(predecessor.Draws))
		for lens, draws := range predecessor.Draws {
			carried.Draws[lens] = draws
		}
	}
	if predecessor.Models != nil {
		carried.Models = make(map[string]string, len(predecessor.Models))
		for lens, model := range predecessor.Models {
			carried.Models[lens] = model
		}
	}
	if predecessor.Inspection != nil {
		inspection := *predecessor.Inspection
		inspection.Paths = append([]string{}, predecessor.Inspection.Paths...)
		carried.Inspection = &inspection
	}
	// Corrects inherits the predecessor's link instead of naming the
	// predecessor: a carry judges nothing, so it must not count as a
	// correction round - correctionRounds(carry) then equals
	// correctionRounds(predecessor) by construction, and a chain that
	// already holds two real corrections still closes its chore with no
	// --because (0488 T3).
	carried.Corrects = strings.TrimSpace(predecessor.Corrects)
	carried.Snapshot = strings.TrimSpace(r.snapshotDigest)

	sealed, err := domain.Seal(carried, cand.tree, repairedBase, r.opts.Now)
	if err != nil {
		result := blocked(oneLine(err.Error()) + "; run odachi review --since " + predecessor.Tree + " again; I wrote nothing")
		if note := discardNote(r.git, run); note != "" {
			result.Lines = append(result.Lines, note)
		}
		return result
	}
	if err := r.files.Write(r.storePath(rel), domain.Render(sealed)); err != nil {
		result := blocked(fmt.Sprintf("could not write the verdict %s: %s; check the permissions and run odachi review --since %s again",
			rel, oneLine(err.Error()), predecessor.Tree))
		if note := discardNote(r.git, run); note != "" {
			result.Lines = append(result.Lines, note)
		}
		return result
	}
	r.dropRefused(cand.tree)
	pruneNote := r.prunePrompts()

	message := "verdict saved in " + r.storeLabel(rel) + ": " + sealed.Verdict
	lines := []string{
		message,
		"reviewer: " + whoAndWhen(sealed),
		lenses(sealed.Lenses),
		fmt.Sprintf("completed the verdict of %s -> %s: documents only, no lens was paid, same base %s",
			predecessor.Tree, cand.tree, repairedBase),
	}
	lines = append(lines, carryNotes...)
	if pruneNote != "" {
		lines = append(lines, pruneNote)
	}
	result := Result{
		Code:    CodeOK,
		Message: message,
		Lines:   lines,
		Verdict: &sealed,
		Lenses:  sealed.Lenses,
		Files:   []string{r.storeLabel(rel)},
	}
	if note := discardNote(r.git, run); note != "" {
		result.Lines = append(result.Lines, note)
	}
	return result
}

// discardNote removes the frozen run and, when the removal fails, answers
// the cleanup line the success path has always printed: the copy ArchiveRun
// made stayed behind, and a refusal that says it wrote nothing must name
// that leftover instead of discarding the cleanup error in silence
// (0488 correction F5).
func discardNote(git Git, run string) string {
	if err := git.Discard(run); err != nil {
		return "the frozen candidate stayed in " + run + ": " + oneLine(err.Error())
	}
	return ""
}
