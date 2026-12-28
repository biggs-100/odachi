package review

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// defaultExecTimeout is the budget one answer gets when nobody named one, for
// the prompt it actually asks about. Small prompts keep the shipped 600s; a
// larger prompt earns ten seconds per KB past 32.
func defaultExecTimeout(prompt string) int {
	sizeKB := (len(prompt) + 1023) / 1024
	if sizeKB <= execTimeoutBaseKB {
		return ExecTimeoutSeconds
	}
	budget := ExecTimeoutSeconds + (sizeKB-execTimeoutBaseKB)*execTimeoutPerKB
	if budget > domain.MaxLensTimeout {
		return domain.MaxLensTimeout
	}
	return budget
}

// execTimeoutFor is execTimeout for one prompt: an explicit budget wins, and a
// default scales with the prompt size so a large question earns more than the
// shipped 600s.
func (r *runner) execTimeoutFor(prompt string) int {
	if r.opts.Timeout > 0 {
		return r.opts.Timeout
	}
	return defaultExecTimeout(prompt)
}

// placeholderModel reports whether a declared model is a placeholder instead of
// an identity a human could compare: "unknown" and its kin say nobody knows who
// judged, and storing them as attribution is worse than storing silence.
func placeholderModel(model string) bool {
	switch strings.ToLower(strings.TrimSpace(domain.ModelIdentity(model))) {
	case "", "unknown", "n/a", "na", "none", "null", "?":
		return true
	}
	return false
}

// stampAttachModel attributes an attached or fill answer. With --model the flag
// is the human's statement of who judged it and overrides the answer's model and
// per-lens attribution; without it a usable declared model stands and the
// session fills only silence. Placeholders such as "unknown" are silence, never a
// judge, and a run with no model to name refuses the save.
func (r *runner) stampAttachModel(verdict domain.Verdict) (domain.Verdict, *Result) {
	flagModel := strings.TrimSpace(r.opts.Model)
	// A fill answer owns only the rows it filled: its --model names those rows'
	// judge in fillModelFor, never the kept or stored lenses it merged into.
	if flagModel != "" && !r.opts.Fill {
		checked, err := domain.NormalizeModel(flagModel)
		if err != nil {
			problem := r.refused(r.opts.Attach, err.Error())
			return domain.Verdict{}, &problem
		}
		if placeholderModel(checked) {
			problem := r.refused(r.opts.Attach, "model "+strconv.Quote(checked)+" is not a model identity; name the model that judged it with --model <provider/model>")
			return domain.Verdict{}, &problem
		}
		stamped := verdict
		stamped.Model = checked
		if len(stamped.Lenses) == 0 {
			return stamped, nil
		}
		if stamped.Models == nil {
			stamped.Models = make(map[string]string, len(stamped.Lenses))
		}
		if stamped.ModelSources == nil {
			stamped.ModelSources = make(map[string]domain.Source, len(stamped.Lenses))
		}
		for _, lens := range stamped.Lenses {
			name := strings.ToLower(strings.TrimSpace(lens))
			if name == "" {
				continue
			}
			stamped.Models[name] = checked
			stamped.ModelSources[name] = domain.SourceFlag
		}
		return stamped, nil
	}

	cleaned := verdict
	if placeholderModel(cleaned.Model) {
		cleaned.Model = ""
	}
	for key, model := range cleaned.Models {
		if placeholderModel(model) {
			delete(cleaned.Models, key)
			delete(cleaned.ModelSources, key)
		}
	}

	declared := make(map[string]bool, len(cleaned.Models))
	for key, model := range cleaned.Models {
		if strings.TrimSpace(model) != "" {
			declared[strings.ToLower(strings.TrimSpace(key))] = true
		}
	}
	var omitted []string
	for _, lens := range cleaned.Lenses {
		name := strings.ToLower(strings.TrimSpace(lens))
		if name == "" {
			continue
		}
		if declared[name] || strings.TrimSpace(cleaned.Model) != "" {
			continue
		}
		omitted = append(omitted, name)
	}
	if len(omitted) == 0 {
		return cleaned, nil
	}

	stamp := r.hostModelFor()
	checked, err := domain.NormalizeModel(stamp)
	if err != nil {
		problem := r.refused(r.opts.Attach, err.Error())
		return domain.Verdict{}, &problem
	}
	if placeholderModel(checked) {
		checked = ""
	}
	if checked == "" {
		remedy := fmt.Sprintf("run %s --model <id> to stamp the model that judged it", r.attachNext(r.opts.Attach))
		if r.opts.Fill {
			remedy = fmt.Sprintf("run %s --model <id> to stamp the model that judged it", r.fillNext())
		}
		problem := r.refused(r.opts.Attach, fmt.Sprintf("the answer for %s does not say who judged it, and no model can be named to stamp: pass --model <provider/model> or let the session name one (ODACHI_MODEL or the session would also fill it): %s",
			strings.Join(omitted, ", "), remedy))
		return domain.Verdict{}, &problem
	}

	stamped := cleaned
	if stamped.Models == nil {
		stamped.Models = make(map[string]string, len(omitted))
	}
	if stamped.ModelSources == nil {
		stamped.ModelSources = make(map[string]domain.Source, len(omitted))
	}
	for _, lens := range omitted {
		stamped.Models[lens] = checked
		stamped.ModelSources[lens] = domain.SourceSession
	}
	return stamped, nil
}

// keptRefusedLines names the refused answers a tree still holds for --fill. A
// tree with no verdict and a kept answer used to answer "there is no review" and
// stop there; the refused file is the paid work and the fill command is the way
// to finish it. No listing error is reported here: --show is a read, and a store
// that cannot be listed simply has no kept answers to name.
func (r *runner) keptRefusedLines(tree string) []string {
	rel, err := domain.Path(tree)
	if err != nil {
		return nil
	}
	dir := filepath.Dir(r.storePath(rel))
	names, err := r.files.List(dir)
	if err != nil {
		return nil
	}
	prefix := tree + ".refused-"
	var kept []string
	for _, name := range names {
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".json") {
			continue
		}
		kept = append(kept, r.storeLabel(domain.Dir+"/"+name))
	}
	if len(kept) == 0 {
		return nil
	}
	sort.Strings(kept)
	return []string{
		"kept answer: " + strings.Join(kept, ", ") + " (a refused answer kept for --fill)",
		"next: " + r.fillNext() + " completes it, or " + r.fillAttachNext("<file>") + " merges a finished answer",
	}
}

// showRequiredLenses is requiredLenses for --show. A stored correction keeps the
// lens its delta asks for plus the predecessor's open-finding lenses, the same
// rule the prompt and the store use; without --since, the stored verdict's
// Corrects link is what makes the correction context known.
func (r *runner) showRequiredLenses(work *worktree, stored *domain.Verdict) []string {
	if strings.TrimSpace(r.opts.Since) == "" && stored != nil && strings.TrimSpace(stored.Corrects) != "" {
		predecessor, problem := r.storedVerdict(stored.Corrects)
		if problem == nil && predecessor != nil {
			tree, paths, diff, err := r.git.Correction(r.opts.Dir, stored.Corrects)
			if err == nil && tree == work.tree {
				required := r.evidenceLenses(r.correctionBase(*predecessor), paths, diff)
				for _, finding := range predecessor.Findings {
					if domain.IsDismissed(finding) {
						continue
					}
					if lens := strings.ToLower(strings.TrimSpace(finding.Lens)); lens != "" {
						required = domain.Add(required, []string{lens})
					}
				}
				if extra, problem := r.lensFlag(); problem == nil {
					required = domain.Add(required, extra)
				}
				return required
			}
		}
	}
	return r.requiredLenses(work)
}
