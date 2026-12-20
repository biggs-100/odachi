package brief_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/brief"
)

// example reads the canonical brief artifact example. The path is relative to
// this package: internal/domain/brief -> module root -> testdata/examples.
func example(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", "..", "testdata", "examples", "brief.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestParseCanonicalBrief(t *testing.T) {
	got := brief.Parse(example(t))

	if got.Name != "turnos-consultorio" {
		t.Errorf("Name = %q, want %q", got.Name, "turnos-consultorio")
	}

	counts := []struct {
		field string
		got   int
		want  int
	}{
		{"Outcome", len(got.Outcome), 4},
		{"DoneWhen", len(got.DoneWhen), 5},
		{"NonGoals", len(got.NonGoals), 5},
		{"Decisions", len(got.Decisions), 5},
	}
	for _, c := range counts {
		if c.got != c.want {
			t.Errorf("len(%s) = %d, want %d", c.field, c.got, c.want)
		}
	}

	if len(got.Outcome) > 0 && got.Outcome[0] != "Un paciente reserva un turno con un médico en menos de 1 minuto desde el teléfono." {
		t.Errorf("Outcome[0] = %q", got.Outcome[0])
	}
	if len(got.NonGoals) > 0 && got.NonGoals[2] != "Aplicación móvil nativa." {
		t.Errorf("NonGoals[2] = %q", got.NonGoals[2])
	}
	if len(got.Decisions) > 0 && got.Decisions[4] != "Los datos de los pacientes no salen del servidor del consultorio." {
		t.Errorf("Decisions[4] = %q", got.Decisions[4])
	}

	if missing := got.Missing(); len(missing) != 0 {
		t.Errorf("Missing() = %q, want none", missing)
	}
}

func TestMissingReportsEveryRequiredPartOfAHeaderOnlyBrief(t *testing.T) {
	got := brief.Parse("# turnos-consultorio\n")

	if got.Name != "turnos-consultorio" {
		t.Errorf("Name = %q, want %q", got.Name, "turnos-consultorio")
	}
	want := []string{"what must exist", "done when"}
	if missing := got.Missing(); !reflect.DeepEqual(missing, want) {
		t.Errorf("Missing() = %q, want %q", missing, want)
	}
}

func TestMissingReportsOnlyTheEmptyPart(t *testing.T) {
	md := `# demo

## Qué tiene que existir
- algo

## NO incluye (primera versión)
- nada
`
	got := brief.Parse(md)
	want := []string{"done when"}
	if missing := got.Missing(); !reflect.DeepEqual(missing, want) {
		t.Errorf("Missing() = %q, want %q", missing, want)
	}
}

func TestParseMalformedInputNeverPanicsAndYieldsZeroBrief(t *testing.T) {
	inputs := map[string]string{
		"empty":            "",
		"blank lines":      "\n\n\n",
		"header only":      "#\n",
		"deep header":      "### no title\n",
		"orphan bullet":    "- sin sección\n",
		"section no items": "## Listo cuando\n",
		"empty bullets":    "## Qué tiene que existir\n-\n- \n",
		"no newline":       "## NO incluye (primera versión)",
	}
	for name, md := range inputs {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Parse panicked: %v", r)
				}
			}()
			got := brief.Parse(md)
			if !reflect.DeepEqual(got, brief.Brief{}) {
				t.Errorf("Parse(%q) = %+v, want zero Brief", md, got)
			}
		})
	}
}

// TestParseJoinsAWrappedBullet: a human drafts at 80 columns, so one bullet may
// run over several physical lines. The reader keeps the whole sentence instead
// of the first line (0256, review debt).
func TestParseJoinsAWrappedBullet(t *testing.T) {
	md := `# demo

## Qué tiene que existir
- un video para YouTube o
Shorts de hasta sesenta segundos,
con el movimiento como mensaje

## Listo cuando
- algo
`
	got := brief.Parse(md)

	want := []string{"un video para YouTube o Shorts de hasta sesenta segundos, con el movimiento como mensaje"}
	if !reflect.DeepEqual(got.Outcome, want) {
		t.Errorf("Outcome = %q, want the whole bullet", got.Outcome)
	}
}

// TestParseDoesNotJoinProseAfterABlankLine: the join stops at a blank line, so
// a note the human wrote for themselves under a bullet is not swallowed into
// the requirement (0256).
func TestParseDoesNotJoinProseAfterABlankLine(t *testing.T) {
	md := `# demo

## Qué tiene que existir
- algo

Una nota que el humano escribió para sí.

## Listo cuando
- listo
`
	got := brief.Parse(md)

	if !reflect.DeepEqual(got.Outcome, []string{"algo"}) {
		t.Errorf("Outcome = %q, want [algo]", got.Outcome)
	}
}

// TestParseStopsAJoinAtAHeader: every header shape ends the bullet above it, so
// a note written under the next section is not glued to the previous section's
// last requirement (0257, review debt).
func TestParseStopsAJoinAtAHeader(t *testing.T) {
	cases := map[string]string{
		"section header": "## Listo cuando",
		"name header":    "# demo",
		"deeper header":  "### nota",
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			md := "## Qué tiene que existir\n- algo\n" + header + "\nuna nota\n"
			got := brief.Parse(md)

			if !reflect.DeepEqual(got.Outcome, []string{"algo"}) {
				t.Errorf("Outcome = %q, want [algo]: the note crossed the header", got.Outcome)
			}
		})
	}
}

// TestParseStopsAJoinAtAnEmptyBullet: an empty bullet ends the one above it, so
// the prose after it is not its continuation (0257, review debt).
func TestParseStopsAJoinAtAnEmptyBullet(t *testing.T) {
	md := `# demo

## Qué tiene que existir
- algo
-
una nota
`
	got := brief.Parse(md)

	if !reflect.DeepEqual(got.Outcome, []string{"algo"}) {
		t.Errorf("Outcome = %q, want [algo]: the note crossed the empty bullet", got.Outcome)
	}
}

func TestParseIgnoresUnknownSections(t *testing.T) {
	md := `# demo

## Notas internas
- esto no es parte del brief

## Qué tiene que existir
- algo

## Listo cuando
- algo observable

## NO incluye (primera versión)
- otra cosa
`
	got := brief.Parse(md)

	if !reflect.DeepEqual(got.Outcome, []string{"algo"}) {
		t.Errorf("Outcome = %q, want [algo]", got.Outcome)
	}
	if !reflect.DeepEqual(got.DoneWhen, []string{"algo observable"}) {
		t.Errorf("DoneWhen = %q, want [algo observable]", got.DoneWhen)
	}
	if !reflect.DeepEqual(got.NonGoals, []string{"otra cosa"}) {
		t.Errorf("NonGoals = %q, want [otra cosa]", got.NonGoals)
	}
	if len(got.Decisions) != 0 {
		t.Errorf("Decisions = %q, want none", got.Decisions)
	}
}

func TestParseAcceptsAnySectionOrderAndCRLF(t *testing.T) {
	md := "# demo\r\n\r\n## Decisiones tomadas\r\n- decidido\r\n\r\n## Listo cuando\r\n- listo\r\n\r\n## Qué tiene que existir\r\n- existe\r\n\r\n## NO incluye (primera versión)\r\n- afuera\r\n"
	got := brief.Parse(md)

	if got.Name != "demo" {
		t.Errorf("Name = %q, want demo", got.Name)
	}
	if !reflect.DeepEqual(got.Outcome, []string{"existe"}) {
		t.Errorf("Outcome = %q, want [existe]", got.Outcome)
	}
	if !reflect.DeepEqual(got.DoneWhen, []string{"listo"}) {
		t.Errorf("DoneWhen = %q, want [listo]", got.DoneWhen)
	}
	if !reflect.DeepEqual(got.NonGoals, []string{"afuera"}) {
		t.Errorf("NonGoals = %q, want [afuera]", got.NonGoals)
	}
	if !reflect.DeepEqual(got.Decisions, []string{"decidido"}) {
		t.Errorf("Decisions = %q, want [decidido]", got.Decisions)
	}
}

// TestParseWithoutRetirementIsTheSameBrief: a brief that declares no retirement
// carries neither a retired entry nor a problem, so the new section is invisible
// to every brief written before it existed.
func TestParseWithoutRetirementIsTheSameBrief(t *testing.T) {
	got := brief.Parse(example(t))

	if got.Retired != nil {
		t.Errorf("Retired = %q, want none", got.Retired)
	}
	if got.RetireProblems != nil {
		t.Errorf("RetireProblems = %q, want none", got.RetireProblems)
	}
}

// TestParseRetiresAPastBulletByPrefix: a retirement names a bullet by a prefix,
// and the entry it resolved to is kept whole. Only the non-goals are filtered:
// they are the ones a machine reads as a fence, and a retired non-goal must stop
// protecting. The outcome stays: nothing else consumes it but the human.
func TestParseRetiresAPastBulletByPrefix(t *testing.T) {
	md := `# demo

## What must exist
- reservar turnos
- cancelar turnos

## Not included (first version)
- pagos con tarjeta
- login social

## Decisions taken
- la agenda se guarda local

## Retired
- pagos
- la agenda
`
	got := brief.Parse(md)

	if want := []string{"login social"}; !reflect.DeepEqual(got.NonGoals, want) {
		t.Errorf("NonGoals = %q, want %q", got.NonGoals, want)
	}
	wantRetired := []string{"pagos con tarjeta", "la agenda se guarda local"}
	if !reflect.DeepEqual(got.Retired, wantRetired) {
		t.Errorf("Retired = %q, want %q", got.Retired, wantRetired)
	}
	if len(got.RetireProblems) != 0 {
		t.Errorf("RetireProblems = %q, want none", got.RetireProblems)
	}
	if want := []string{"reservar turnos", "cancelar turnos"}; !reflect.DeepEqual(got.Outcome, want) {
		t.Errorf("Outcome = %q, want %q: only non-goals are filtered", got.Outcome, want)
	}
}

// TestParseRetiresOnlyTheDeclaredBullet: the same non-goal text declared again
// after the retirement is a different bullet. Matching by text would delete
// both, retiring a decision the human declared later.
func TestParseRetiresOnlyTheDeclaredBullet(t *testing.T) {
	md := `# demo

## Not included (first version)
- pagos con tarjeta

## Retired
- pagos

## Not included (first version)
- pagos con tarjeta
`
	got := brief.Parse(md)

	if want := []string{"pagos con tarjeta"}; !reflect.DeepEqual(got.NonGoals, want) {
		t.Errorf("NonGoals = %q, want the later bullet kept: %q", got.NonGoals, want)
	}
	if want := []string{"pagos con tarjeta"}; !reflect.DeepEqual(got.Retired, want) {
		t.Errorf("Retired = %q, want %q", got.Retired, want)
	}
	if len(got.RetireProblems) != 0 {
		t.Errorf("RetireProblems = %q, want none: the prefix names one bullet", got.RetireProblems)
	}
}

// TestParseReadsTheSpanishRetiredAlias: the artifacts are English now, and a
// brief written before the migration still parses.
func TestParseReadsTheSpanishRetiredAlias(t *testing.T) {
	md := `# demo

## NO incluye (primera versión)
- pagos con tarjeta

## Retirado
- pagos
`
	got := brief.Parse(md)

	if len(got.NonGoals) != 0 {
		t.Errorf("NonGoals = %q, want the retired entry gone", got.NonGoals)
	}
	if want := []string{"pagos con tarjeta"}; !reflect.DeepEqual(got.Retired, want) {
		t.Errorf("Retired = %q, want %q", got.Retired, want)
	}
}

// TestParseRefusesARetirementThatMatchesNothing: a typo would retire nothing
// while looking like a decision, so the brief says it and the gate blocks.
func TestParseRefusesARetirementThatMatchesNothing(t *testing.T) {
	md := `# demo

## Not included (first version)
- pagos con tarjeta

## Retired
- vuelos
`
	got := brief.Parse(md)

	want := []string{`retired "vuelos" matches no bullet`}
	if !reflect.DeepEqual(got.RetireProblems, want) {
		t.Errorf("RetireProblems = %q, want %q", got.RetireProblems, want)
	}
	if len(got.Retired) != 0 {
		t.Errorf("Retired = %q, want none", got.Retired)
	}
}

// TestParseRefusesAnAmbiguousRetirement: two bullets share the prefix, and
// picking one for the human would retire a decision they did not make.
func TestParseRefusesAnAmbiguousRetirement(t *testing.T) {
	md := `# demo

## Not included (first version)
- pagos con tarjeta
- pagos en efectivo

## Retired
- pagos
`
	got := brief.Parse(md)

	if len(got.Retired) != 0 {
		t.Errorf("Retired = %q, want none", got.Retired)
	}
	if len(got.RetireProblems) != 1 {
		t.Fatalf("RetireProblems = %q, want one line", got.RetireProblems)
	}
	for _, want := range []string{"2 bullets", "pagos con tarjeta", "pagos en efectivo", "more characters"} {
		if !strings.Contains(got.RetireProblems[0], want) {
			t.Errorf("the problem does not say %q: %s", want, got.RetireProblems[0])
		}
	}
}

// TestParseRefusesRetiringTwice: the second declaration resolves to a bullet
// that is already gone from the non-goals, and saying so is the only way the
// human learns the first line already did the job.
func TestParseRefusesRetiringTwice(t *testing.T) {
	md := `# demo

## Not included (first version)
- pagos con tarjeta

## Retired
- pagos
- pagos con
`
	got := brief.Parse(md)

	if want := []string{"pagos con tarjeta"}; !reflect.DeepEqual(got.Retired, want) {
		t.Errorf("Retired = %q, want one entry %q", got.Retired, want)
	}
	if len(got.RetireProblems) != 1 || !strings.Contains(got.RetireProblems[0], "already retired") {
		t.Errorf("RetireProblems = %q, want one line saying it was already retired", got.RetireProblems)
	}
}

// TestParseOnlyRetiresThePast: the brief accumulates blocks, and a retirement
// under one feature cannot reach a bullet a later block declares.
func TestParseOnlyRetiresThePast(t *testing.T) {
	md := `# demo

## Retired
- futura decision

## Not included (first version)
- futura decision
`
	got := brief.Parse(md)

	if len(got.Retired) != 0 {
		t.Errorf("Retired = %q, want none: the bullet came after the retirement", got.Retired)
	}
	if len(got.NonGoals) != 1 {
		t.Errorf("NonGoals = %q, want the later bullet kept", got.NonGoals)
	}
	if len(got.RetireProblems) != 1 || !strings.Contains(got.RetireProblems[0], "matches no bullet") {
		t.Errorf("RetireProblems = %q, want the no-match line", got.RetireProblems)
	}
}

// TestParseReadsEveryBlock: the brief accumulates one block per feature, and the
// four lists are the union of every block, not the last one (0271).
func TestParseReadsEveryBlock(t *testing.T) {
	md := `# el-brief-acumula

## What must exist
- el brief deja de reemplazarse

## Not included (first version)
- no se reescribe el pasado

## 0271 · el-brief-acumula

## What must exist
- una feature agrega su seccion

## Not included (first version)
- no hay merge de bullets

## Decisions taken
- el bloque repite los headers canonicos
`

	got := brief.Parse(md)

	if want := []string{"el brief deja de reemplazarse", "una feature agrega su seccion"}; !reflect.DeepEqual(got.Outcome, want) {
		t.Errorf("Outcome = %q, want the union %q", got.Outcome, want)
	}
	if want := []string{"no se reescribe el pasado", "no hay merge de bullets"}; !reflect.DeepEqual(got.NonGoals, want) {
		t.Errorf("NonGoals = %q, want the union %q", got.NonGoals, want)
	}
	if want := []string{"el bloque repite los headers canonicos"}; !reflect.DeepEqual(got.Decisions, want) {
		t.Errorf("Decisions = %q, want %q", got.Decisions, want)
	}
	if got.Name != "el-brief-acumula" {
		t.Errorf("Name = %q, want the title line", got.Name)
	}
}
