package brief_test

import (
	"reflect"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/brief"
)

// TestParseReadsShortNotIncludedAndDecisionsHeaders: a human drafting a brief
// writes `## Not included` and `## Decisions` as often as the canonical
// parenthetical headers. The parser must read those bullets instead of dropping
// the whole section in silence.
func TestParseReadsShortNotIncludedAndDecisionsHeaders(t *testing.T) {
	md := `# demo

## What must exist
- reservar un turno

## Done when
- el turno aparece en la agenda

## Not included
- pagos con tarjeta
- login social

## Decisions
- la agenda se guarda local
`

	got := brief.Parse(md)

	if want := []string{"reservar un turno"}; !reflect.DeepEqual(got.Outcome, want) {
		t.Errorf("Outcome = %q, want %q", got.Outcome, want)
	}
	if want := []string{"el turno aparece en la agenda"}; !reflect.DeepEqual(got.DoneWhen, want) {
		t.Errorf("DoneWhen = %q, want %q", got.DoneWhen, want)
	}
	if want := []string{"pagos con tarjeta", "login social"}; !reflect.DeepEqual(got.NonGoals, want) {
		t.Errorf("NonGoals = %q, want %q", got.NonGoals, want)
	}
	if want := []string{"la agenda se guarda local"}; !reflect.DeepEqual(got.Decisions, want) {
		t.Errorf("Decisions = %q, want %q", got.Decisions, want)
	}
}

// TestParseReadsAQualifiedNotIncludedHeader: the parenthetical after "Not
// included" is prose, not a different section, so a draft that adds its own
// qualifier still feeds the non-goals list.
func TestParseReadsAQualifiedNotIncludedHeader(t *testing.T) {
	md := `# demo

## What must exist
- reservar un turno

## Done when
- el turno aparece en la agenda

## Not included (this slice)
- pagos con tarjeta
`

	got := brief.Parse(md)

	if want := []string{"pagos con tarjeta"}; !reflect.DeepEqual(got.NonGoals, want) {
		t.Errorf("NonGoals = %q, want %q", got.NonGoals, want)
	}
}
