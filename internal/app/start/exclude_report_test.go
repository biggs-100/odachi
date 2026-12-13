package start_test

import (
	"strings"
	"testing"
	"unicode"

	"github.com/biggs-100/odachi/internal/adapters/fencetoml"
	"github.com/biggs-100/odachi/internal/app/start"
)

// TestStartReportsHowEachExclusionOfThisRunWasParsed pins 0486/T2: one line per
// --exclude given in THIS run, in flag order -a fence rule naming the exact
// paths that landed in it, or a brief non-goal naming no paths, quoted. Before
// this, a free-text exclusion silently stayed in the brief behind an aggregate
// count, and the human could not tell which of their exclusions the fence
// actually protects (BUG-10).
func TestStartReportsHowEachExclusionOfThisRunWasParsed(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"pagos", "datos de pacientes"}

	got := start.Run(opts, nil, newFakeFiles(nil, nil), nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	for _, line := range got.Lines {
		assertOneLine(t, line)
	}
	said := strings.Join(got.Lines, "\n")

	fenceLine := `--exclude "pagos" became a fence rule for payment*, **/payments/**`
	if !strings.Contains(said, fenceLine) {
		t.Errorf("the run does not report the keyed exclusion as a fence rule with its paths:\n%s", said)
	}
	briefLine := `--exclude "datos de pacientes" names no paths, so it stays in brief.md as a non-goal`
	if !strings.Contains(said, briefLine) {
		t.Errorf("the run does not report the free-text exclusion as a brief non-goal naming no paths:\n%s", said)
	}
	if fence, brief := strings.Index(said, fenceLine), strings.Index(said, briefLine); fence < 0 || brief < 0 || fence > brief {
		t.Errorf("the per-exclusion lines are not in flag order (fence at %d, brief at %d):\n%s", fence, brief, said)
	}
	if !strings.Contains(said, "to prove a rule works") {
		t.Errorf("the run stopped teaching how to prove the rule it wrote:\n%s", said)
	}
}

// TestStartReportsNoParsedExclusionWhenTheRunGivesNone: the report is scoped to
// this run's --exclude values, so a run without any prints no such lines.
func TestStartReportsNoParsedExclusionWhenTheRunGivesNone(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = nil

	got := start.Run(opts, nil, newFakeFiles(nil, nil), nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if said := strings.Join(got.Lines, "\n"); strings.Contains(said, "--exclude") {
		t.Errorf("a run with no exclusions reported a parsed exclusion:\n%s", said)
	}
}

// TestStartTruncatesAQuotedExclusionThatProtectsNothing: a very long free-text
// exclusion is still quoted, but on one sane line -the brief carries it whole,
// the report only has to name it.
func TestStartTruncatesAQuotedExclusionThatProtectsNothing(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{strings.TrimSpace(strings.Repeat("una frase muy larga ", 20))}

	got := start.Run(opts, nil, newFakeFiles(nil, nil), nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	var line string
	for _, candidate := range got.Lines {
		if strings.HasPrefix(candidate, "--exclude ") {
			line = candidate
		}
	}
	if line == "" {
		t.Fatalf("no per-exclusion line was reported:\n%s", strings.Join(got.Lines, "\n"))
	}
	assertOneLine(t, line)
	if !strings.Contains(line, "…") {
		t.Errorf("the quoted long exclusion is not marked as truncated: %q", line)
	}
	if strings.Contains(line, strings.Repeat("una frase muy larga ", 15)) {
		t.Errorf("the quoted long exclusion was not truncated to a sane length: %q", line)
	}
}

// TestStartDoesNotMintARuleFromAPathAnOlderBriefNamed: path extraction is
// scoped to the exclusions THIS run received as --exclude. A path an older
// brief named in prose ("no se toca odd/fence.toml") must not become a fence
// rule forbidding that very path on every later run: it brings no rule, stays
// in the brief, and the report counts it only in the aggregate of phrases
// that brought no rule (0486 correction).
func TestStartDoesNotMintARuleFromAPathAnOlderBriefNamed(t *testing.T) {
	const previous = "# otra\n\n## What must exist\n- lo de antes\n\n## Not included (first version)\n- no se toca odd/fence.toml\n"
	files := newFakeFiles(map[string]string{"brief.md": previous}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Force = true
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"frase nueva de este run"}

	got := start.Run(opts, nil, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	rules, err := fencetoml.Decode([]byte(files.content(t, "odd/fence.toml")))
	if err != nil {
		t.Fatalf("the fence start wrote does not parse: %v", err)
	}
	if len(rules) != 0 {
		t.Errorf("the fence minted %d rule(s) from phrases this run did not flag: %+v", len(rules), rules)
	}
	if brief := files.content(t, "brief.md"); !strings.Contains(brief, "no se toca odd/fence.toml") {
		t.Errorf("the older non-goal left the brief:\n%s", brief)
	}

	said := strings.Join(got.Lines, "\n")
	if strings.Contains(said, `--exclude "no se toca`) {
		t.Errorf("the run reported a parsed exclusion for a phrase it never received:\n%s", said)
	}
	if !strings.Contains(said, `--exclude "frase nueva de este run" names no paths`) {
		t.Errorf("the run does not quote this run's phrase:\n%s", said)
	}
	if !strings.Contains(said, "the fence protects files, so what brought no rule stays in brief.md: 2 non-goals") {
		t.Errorf("the old phrase is not counted only in the aggregate of rule-less non-goals:\n%s", said)
	}
}

// TestStartDoesNotQuotePhrasesAnOlderRunLeftBehind: the union is still counted,
// never listed (0299) -only this run's exclusions get a line each (0486/T2).
func TestStartDoesNotQuotePhrasesAnOlderRunLeftBehind(t *testing.T) {
	const previous = "# otra\n\n## What must exist\n- lo de antes\n\n## Not included (first version)\n- no se toca el esquema viejo\n"
	files := newFakeFiles(map[string]string{"brief.md": previous}, nil)
	opts := flagsCarryTheSameAnswers()
	opts.Force = true
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"Pagos", "frase nueva de este run"}

	got := start.Run(opts, nil, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	said := strings.Join(got.Lines, "\n")
	if strings.Contains(said, "no se toca el esquema viejo") {
		t.Errorf("the run quoted a phrase an older run left behind:\n%s", said)
	}
	if !strings.Contains(said, `--exclude "frase nueva de este run" names no paths`) {
		t.Errorf("the run does not quote this run's phrase:\n%s", said)
	}
	if !strings.Contains(said, "the fence protects files, so what brought no rule stays in brief.md: 2 non-goals") {
		t.Errorf("the union of brief-only phrases is no longer counted:\n%s", said)
	}
}

// TestStartFreeTextNamingPathsBecomesAFenceRule is the human decision on
// 0486/T2 follow-up: a free-text exclusion that names path-like tokens becomes
// a fence rule named by the whole sentence with exactly those tokens (deduped,
// in order); a catalog key keeps its preset rule; prose naming no paths stays
// brief-only and is the only one the aggregate counts.
func TestStartFreeTextNamingPathsBecomesAFenceRule(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{
		"Pagos",
		"no tocar legacy/** ni legacy/** ni src/domain/",
		"datos de pacientes",
	}

	files := newFakeFiles(nil, nil)
	got := start.Run(opts, nil, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	fenceText := files.content(t, "odd/fence.toml")
	for _, want := range []string{
		`not   = "pagos"`,
		`paths = ["payment*", "**/payments/**"]`,
		`not   = "no tocar legacy/** ni legacy/** ni src/domain/"`,
		`paths = ["legacy/**", "src/domain/**"]`,
	} {
		if !strings.Contains(fenceText, want) {
			t.Errorf("fence.toml is missing %q:\n%s", want, fenceText)
		}
	}
	if active := strings.Count(fenceText, "[[rule]]"); active != 2 {
		t.Errorf("fence.toml holds %d rules, want the preset and the extracted one:\n%s", active, fenceText)
	}
	for _, line := range strings.Split(fenceText, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			t.Errorf("the extracted exclusion left a commented template beside its rule: %q\n%s", line, fenceText)
		}
	}

	said := strings.Join(got.Lines, "\n")
	for _, want := range []string{
		`--exclude "Pagos" became a fence rule for payment*, **/payments/**`,
		`--exclude "no tocar legacy/** ni legacy/** ni src/domain/" became a fence rule for legacy/**, src/domain/**`,
		`--exclude "datos de pacientes" names no paths, so it stays in brief.md as a non-goal`,
		"the fence protects files, so what brought no rule stays in brief.md: 1 non-goal",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the run does not report %q:\n%s", want, said)
		}
	}
}

// TestStartBriefPathPrintsNoExcludeLines: the per-exclusion report is only for
// values this run received as --exclude (0486/T2 correction), so on the
// --brief path nobody typed the draft's non-goals as flags and no --exclude
// lines are printed -the noise 0299 removed stays removed. But extraction
// mines what this run received as its exclusions, and on this lane that is
// the draft itself: its path-naming phrase mints its rule, and only the
// pathless phrase is counted in the aggregate (0486 second correction).
func TestStartBriefPathPrintsNoExcludeLines(t *testing.T) {
	draft := "# demo\n\n## What must exist\n- reservar turnos\n\n## Done when\n- reservo un turno\n\n## Not included (first version)\n- no tocar legacy/**\n- datos de pacientes\n"
	files := newFakeFiles(map[string]string{"draft.md": draft}, nil)

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	said := strings.Join(got.Lines, "\n")
	if strings.Contains(said, "--exclude") {
		t.Errorf("the --brief path printed per-exclusion lines for phrases nobody flagged:\n%s", said)
	}
	rules, err := fencetoml.Decode([]byte(files.content(t, "odd/fence.toml")))
	if err != nil {
		t.Fatalf("the fence start wrote does not parse: %v", err)
	}
	if len(rules) != 1 || strings.Join(rules[0].Paths, ",") != "legacy/**" {
		t.Errorf("the draft's path-naming non-goal did not mint its extracted rule: %+v", rules)
	}
	if !strings.Contains(said, "the fence protects files, so what brought no rule stays in brief.md: 1 non-goal") {
		t.Errorf("only the rule-less phrase is counted in the aggregate, under the truthful wording:\n%s", said)
	}
}

// TestStartBriefLaneOnBriefItselfMinesNothingExtracted: when --brief names
// brief.md itself, the draft's non-goals are the whole accumulated union
// every older feature left behind -not this run's new input- so extraction
// mines nothing and no rule is minted from old prose, silently or otherwise
// (0486 third correction). Presets still mint from the union, as they always
// did, and the artifact is left alone (0186).
func TestStartBriefLaneOnBriefItselfMinesNothingExtracted(t *testing.T) {
	const artifact = "# turnos\n\n## 0001 · primera\n\n## What must exist\n- reservar turnos\n\n## Done when\n- reservo un turno\n\n## Not included (first version)\n- no tocar legacy/**\n\n## 0002 · segunda\n\n## What must exist\n- otra cosa\n\n## Done when\n- otra prueba\n\n## Not included (first version)\n- pagos\n- datos de pacientes\n"
	files := newFakeFiles(map[string]string{"brief.md": artifact}, nil)

	got := start.Run(start.Options{BriefPath: "brief.md", Machine: true}, nil, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	if files.content(t, "brief.md") != artifact {
		t.Errorf("the run rewrote the artifact it was pointed at:\n%s", files.content(t, "brief.md"))
	}

	rules, err := fencetoml.Decode([]byte(files.content(t, "odd/fence.toml")))
	if err != nil {
		t.Fatalf("the fence start wrote does not parse: %v", err)
	}
	if len(rules) != 1 || rules[0].Not != "pagos" {
		t.Fatalf("only the preset minted from the union, want just the pagos rule: %+v", rules)
	}
	for _, rule := range rules {
		for _, path := range rule.Paths {
			if path == "legacy/**" {
				t.Errorf("an extracted rule was minted from accumulated prose: %+v", rule)
			}
		}
	}

	said := strings.Join(got.Lines, "\n")
	if strings.Contains(said, "--exclude") {
		t.Errorf("the --brief path printed per-exclusion lines for phrases nobody flagged:\n%s", said)
	}
	if !strings.Contains(said, "the fence protects files, so what brought no rule stays in brief.md: 2 non-goals") {
		t.Errorf("the old path phrase and the pathless one are counted as brought-no-rule:\n%s", said)
	}
}

// TestStartControlByteInExclusionStillWritesAFenceItCanRead: human text pasted
// with a control byte (ESC) must never reach fence.toml raw -strconv.Quote
// would write a \x1b escape TOML basic strings reject, and start would write a
// fence its own reader refuses. The rule is still produced, its name folded,
// and the file as written parses cleanly with no control byte in it.
func TestStartControlByteInExclusionStillWritesAFenceItCanRead(t *testing.T) {
	opts := flagsCarryTheSameAnswers()
	opts.Profile = novatoProfile(t)
	opts.Machine = true
	opts.Exclude = []string{"no tocar\x1b legacy/**"}

	files := newFakeFiles(nil, nil)
	got := start.Run(opts, nil, files, nil)
	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}

	fenceText := files.content(t, "odd/fence.toml")
	for _, r := range fenceText {
		if unicode.IsControl(r) && r != '\n' {
			t.Fatalf("fence.toml carries a control byte (%q):\n%s", r, fenceText)
		}
	}
	rules, err := fencetoml.Decode([]byte(fenceText))
	if err != nil {
		t.Fatalf("the fence start wrote does not parse with its own reader: %v\n%s", err, fenceText)
	}
	if len(rules) != 1 || rules[0].Not != "no tocar legacy/**" || strings.Join(rules[0].Paths, ",") != "legacy/**" {
		t.Errorf("the extracted rule is not the folded sentence with its path: %+v", rules)
	}
}
