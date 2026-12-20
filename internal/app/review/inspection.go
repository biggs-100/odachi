package review

import (
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// ForecastModelLines turns the model-plan lines --show already printed into
// the forecast a human reads before paying: one line per required lens naming
// the model that lens would pay for and how many draws it would pay. It runs
// nobody - it only rewrites lines the read-only form produced, so the lenses
// are still the ones the candidate required and no reviewer or verifier is
// started to price them.
//
// The model resolves exactly as the exec path resolves it: the --model flag,
// then odd/review.toml, then the session's model. The session is asked at
// most once and only when a lens has no declared model, because asking the
// host probes the session the tool runs under. When nobody declares a model
// the line says "session model" instead of inventing a name. A count below
// one means the caller never chose one and prices the default single draw.
func ForecastModelLines(lines []string, runs int, flagModel string, lensModels map[string]string, session func() string) []string {
	return forecastModelLinesWithReviewer(lines, runs, flagModel, lensModels, "", domain.SourceDefault, nil, false, session)
}

// ForecastModelLinesWithSources is ForecastModelLines with provenance: each
// repriced line also names the layer its model came from -the --model flag
// for this run, the machine's global file, the project's fallback, the
// session's model, or the shipped default when nobody declared one- so a
// human reads whose decision each price rests on (0495). Sources is the
// resolved per-lens map; a lens with no entry declared no model anywhere.
func ForecastModelLinesWithSources(lines []string, runs int, flagModel string, lensModels map[string]string, sources map[string]domain.Source, session func() string) []string {
	return forecastModelLinesWithReviewer(lines, runs, flagModel, lensModels, "", domain.SourceDefault, sources, true, session)
}

// ForecastModelLinesWithReviewer is ForecastModelLinesWithSources with the
// reviewer that fills every lens without its own line: the same order the paid
// run resolves, so the forecast cannot quote a session model the reviewer
// overrides. reviewerSource is the layer that declared it, for the line's
// provenance.
func ForecastModelLinesWithReviewer(lines []string, runs int, flagModel string, lensModels map[string]string, reviewer string, reviewerSource domain.Source, sources map[string]domain.Source, session func() string) []string {
	return forecastModelLinesWithReviewer(lines, runs, flagModel, lensModels, reviewer, reviewerSource, sources, true, session)
}

func forecastModelLinesWithReviewer(lines []string, runs int, flagModel string, lensModels map[string]string, reviewer string, reviewerSource domain.Source, sources map[string]domain.Source, withSources bool, session func() string) []string {
	if len(lines) == 0 {
		return lines
	}
	draws := domain.ForecastDraws(runs)

	sessionModel, sessionAsked := "", false
	sessionOnce := func() string {
		if !sessionAsked {
			sessionAsked = true
			if session != nil {
				sessionModel = strings.TrimSpace(session())
			}
		}
		return sessionModel
	}

	out := make([]string, len(lines))
	copy(out, lines)
	for i, line := range lines {
		lens, ok := modelLineLens(line)
		if !ok {
			continue
		}
		// The host is asked only when neither the flag, the project's
		// table nor the reviewer declared this lens's model;
		// ResolveLensModel then reads the same order the paid run will.
		declared := domain.ResolveLensModel(flagModel, lensModels, reviewer, lens, "")
		model := declared
		if model == "" {
			model = domain.ResolveLensModel(flagModel, lensModels, reviewer, lens, sessionOnce())
		}
		if model == "" {
			model = domain.SessionModelLabel
		}
		line := "model " + lens + ": " + model + " (" + drawCount(draws) + ")"
		if withSources {
			line += " · from " + forecastSource(flagModel, declared, sources[lens], reviewer, reviewerSource, model)
		}
		out[i] = line
	}
	return out
}

// forecastSource is the layer one repriced model came from, in the words
// the line carries: the flag first (it outranks every layer for this run),
// then the resolved layer that declared the lens, then the session whose
// model answered undeclared, else the shipped default.
func forecastSource(flagModel, declared string, source domain.Source, reviewer string, reviewerSource domain.Source, model string) string {
	if strings.TrimSpace(flagModel) != "" {
		return "--model"
	}
	// A lens with no line of its own takes the reviewer, so its source is the
	// reviewer's layer: asking the lens's own source table would find nothing
	// and blame the project file for a model the global file declared (0519).
	if source == "" && strings.TrimSpace(reviewer) != "" {
		return domain.ModelSourceLabel(reviewerSource)
	}
	if declared != "" {
		switch source {
		case domain.SourceGlobal:
			return "the global file"
		case domain.SourceProject:
			return "odd/review.toml"
		case domain.SourceClone:
			return "this clone"
		}
		// A declared model arriving without its source entry came through
		// the effective table, whose fallback layer is the project file.
		return "odd/review.toml"
	}
	if model != domain.SessionModelLabel {
		return "the session model"
	}
	return "the default"
}

// modelLineLens reads the lens one model-plan line is about, or refuses the
// line: only "model <lens>: ..." for one of the four lenses is a plan line, so
// a finding or a sentence that happens to start with the word is never
// rewritten into a price.
func modelLineLens(line string) (string, bool) {
	rest, ok := strings.CutPrefix(line, "model ")
	if !ok {
		return "", false
	}
	lens, _, ok := strings.Cut(rest, ":")
	if !ok {
		return "", false
	}
	lens = strings.ToLower(strings.TrimSpace(lens))
	if !domain.IsLens(lens) {
		return "", false
	}
	return lens, true
}
