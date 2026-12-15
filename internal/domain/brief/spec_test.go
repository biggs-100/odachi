package brief_test

import (
	"reflect"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/brief"
)

// specBrief holds three numbered blocks: the block read for one feature
// must carry only that feature's "What must exist" bullets, in order.
const specBrief = `# turnos

## 0001 · primero

## What must exist
- spec ajena

## 0496 · los-pasos-de

## What must exist
- primera spec
- segunda spec
- tercera spec

## Done when
- no es una spec

## 0497 · otra-cosa

## What must exist
- spec de otra
`

// TestParseBlockReturnsOnlyItsFeatureSpecsInOrder: S1, S2, S3 are the
// bullets of the feature's own block, by order, and nothing else.
func TestParseBlockReturnsOnlyItsFeatureSpecsInOrder(t *testing.T) {
	block, ok := brief.ParseBlock(specBrief, 496, "los-pasos-de")
	if !ok {
		t.Fatal("ParseBlock did not find the 0496 block")
	}
	if want := []string{"primera spec", "segunda spec", "tercera spec"}; !reflect.DeepEqual(block.Specs, want) {
		t.Errorf("Specs = %v, want %v", block.Specs, want)
	}
}

// TestParseBlockMatchesByNumberAndSlug: the number alone does not name a
// block when the header also carries a different slug.
func TestParseBlockMatchesByNumberAndSlug(t *testing.T) {
	if _, ok := brief.ParseBlock(specBrief, 496, "otra-cosa"); ok {
		t.Error("ParseBlock matched 0496 with the wrong slug")
	}
	if _, ok := brief.ParseBlock(specBrief, 9999, "los-pasos-de"); ok {
		t.Error("ParseBlock matched a number the brief does not carry")
	}
}

// TestParseStillReturnsTheUnionOfEveryBlock: the block-scoped read does not
// change the union the gate has always read.
func TestParseStillReturnsTheUnionOfEveryBlock(t *testing.T) {
	got := brief.Parse(specBrief)
	want := []string{"spec ajena", "primera spec", "segunda spec", "tercera spec", "spec de otra"}
	if !reflect.DeepEqual(got.Outcome, want) {
		t.Errorf("Outcome = %v, want the union %v", got.Outcome, want)
	}
}

// TestParseBlockFindsTheUnnumberedFirstFeatureByTitle: the first feature's
// block is the brief's opening block, named by the title line, before any
// numbered block starts.
func TestParseBlockFindsTheUnnumberedFirstFeatureByTitle(t *testing.T) {
	md := `# reserva-de-turno

## What must exist
- uno
- dos

## 0002 · segunda

## What must exist
- tres
`
	block, ok := brief.ParseBlock(md, 1, "reserva-de-turno")
	if !ok {
		t.Fatal("ParseBlock did not find the unnumbered first block")
	}
	if want := []string{"uno", "dos"}; !reflect.DeepEqual(block.Specs, want) {
		t.Errorf("Specs = %v, want %v", block.Specs, want)
	}
}

// TestBlockSpecResolvesByOrder: S2 is the second bullet of the block, and a
// number the block does not have resolves to nothing.
func TestBlockSpecResolvesByOrder(t *testing.T) {
	block, ok := brief.ParseBlock(specBrief, 496, "los-pasos-de")
	if !ok {
		t.Fatal("ParseBlock did not find the 0496 block")
	}
	if got, ok := block.Spec("S2"); !ok || got != "segunda spec" {
		t.Errorf("Spec(S2) = %q, %v, want the second bullet", got, ok)
	}
	if got, ok := block.Spec("s3"); !ok || got != "tercera spec" {
		t.Errorf("Spec(s3) = %q, %v, want the third bullet, case aside", got, ok)
	}
	for _, bad := range []string{"S9", "S0", "R1", "2"} {
		if text, ok := block.Spec(bad); ok {
			t.Errorf("Spec(%q) = %q, true, want not resolved", bad, text)
		}
	}
}

// TestResolveSpecResolvesAgainstAPlainList: a caller that already holds the
// bullets in order -a light feature's one line- resolves S1 against them
// without a block.
func TestResolveSpecResolvesAgainstAPlainList(t *testing.T) {
	if got, ok := brief.ResolveSpec([]string{"la unica linea"}, "S1"); !ok || got != "la unica linea" {
		t.Errorf("ResolveSpec(S1) = %q, %v, want the one line", got, ok)
	}
	if _, ok := brief.ResolveSpec([]string{"la unica linea"}, "S2"); ok {
		t.Error("ResolveSpec(S2) resolved against a one-line feature")
	}
}

// TestSpecRangeNamesTheValidOnes: the refusal names the range a feature
// actually has, a single spec when it has one, and none when it has none.
func TestSpecRangeNamesTheValidOnes(t *testing.T) {
	cases := map[int]string{0: "none", 1: "S1", 3: "S1..S3"}
	for count, want := range cases {
		if got := brief.SpecRange(count); got != want {
			t.Errorf("SpecRange(%d) = %q, want %q", count, got, want)
		}
	}
}
