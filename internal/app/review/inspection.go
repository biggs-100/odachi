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
		// The host is asked only when neither the flag nor the project's
		// table declared this lens's model; ResolveLensModel then reads
		// the same order the paid run will.
		model := domain.ResolveLensModel(flagModel, lensModels, lens, "")
		if model == "" {
			model = domain.ResolveLensModel(flagModel, lensModels, lens, sessionOnce())
		}
		if model == "" {
			model = domain.SessionModelLabel
		}
		out[i] = "model " + lens + ": " + model + " (" + drawCount(draws) + ")"
	}
	return out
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
