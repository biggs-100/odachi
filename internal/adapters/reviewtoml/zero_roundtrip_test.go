package reviewtoml_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestRenderGlobalPreservesAnExplicitZeroBudgetAndTimeout: a global layer
// that wrote max_prompt_kb = 0 / lens_timeout_s = 0 decided something -no
// prompt limit, the shipped lens budget, over whatever the project wrote-
// and a read-modify-write must not silently drop those lines and resurrect
// the project's numbers (0495 review correction).
func TestRenderGlobalPreservesAnExplicitZeroBudgetAndTimeout(t *testing.T) {
	partial, err := reviewtoml.DecodeGlobal([]byte("mode = \"off\"\nmax_prompt_kb = 0\nlens_timeout_s = 0\n"))
	if err != nil {
		t.Fatalf("DecodeGlobal = %v", err)
	}
	if !partial.MaxPromptKBSet || !partial.LensTimeoutSet {
		t.Fatalf("DecodeGlobal lost the explicit zeros' presence: %+v", partial)
	}

	rendered, err := reviewtoml.RenderGlobal(partial)
	if err != nil {
		t.Fatalf("RenderGlobal = %v", err)
	}
	for _, want := range []string{"max_prompt_kb = 0", "lens_timeout_s = 0"} {
		if !strings.Contains(string(rendered), want) {
			t.Errorf("RenderGlobal dropped %q:\n%s", want, rendered)
		}
	}

	back, err := reviewtoml.DecodeGlobal(rendered)
	if err != nil {
		t.Fatalf("DecodeGlobal(RenderGlobal) = %v", err)
	}
	if !back.MaxPromptKBSet || back.MaxPromptKB != 0 || !back.LensTimeoutSet || back.LensTimeout != 0 {
		t.Errorf("round trip = %+v, want both zeros still declared", back)
	}

	// Resolution honors the declared zeros over the project's numbers.
	resolved := review.ResolveLayers(false, back, review.PartialConfig{
		MaxPromptKB: 96, MaxPromptKBSet: true,
		LensTimeout: 900, LensTimeoutSet: true,
	})
	if resolved.Config.MaxPromptKB != 0 || resolved.Sources.MaxPromptKB != review.SourceGlobal {
		t.Errorf("max_prompt_kb resolved = %d from %q, want the global zero", resolved.Config.MaxPromptKB, resolved.Sources.MaxPromptKB)
	}
	if resolved.Config.LensTimeout != 0 || resolved.Sources.LensTimeout != review.SourceGlobal {
		t.Errorf("lens_timeout_s resolved = %d from %q, want the global zero (the shipped budget arriving as a global choice)", resolved.Config.LensTimeout, resolved.Sources.LensTimeout)
	}
}

// TestRenderGlobalPreservesAnExplicitZeroProofTimeout: the proof budget's
// zero is presence too — a global layer that wrote proof_timeout_s = 0
// declared the shipped default over the project's number, and a
// read-modify-write must not drop the line and resurrect the project value
// (0495 presence semantics, 0498).
func TestRenderGlobalPreservesAnExplicitZeroProofTimeout(t *testing.T) {
	partial, err := reviewtoml.DecodeGlobal([]byte("proof_timeout_s = 0\n"))
	if err != nil {
		t.Fatalf("DecodeGlobal = %v", err)
	}
	if !partial.ProofTimeoutSet || partial.ProofTimeout != 0 {
		t.Fatalf("DecodeGlobal = %+v, want the explicit zero declared", partial)
	}

	rendered, err := reviewtoml.RenderGlobal(partial)
	if err != nil {
		t.Fatalf("RenderGlobal = %v", err)
	}
	if !strings.Contains(string(rendered), "proof_timeout_s = 0") {
		t.Fatalf("RenderGlobal dropped the explicit zero:\n%s", rendered)
	}

	back, err := reviewtoml.DecodeGlobal(rendered)
	if err != nil {
		t.Fatalf("DecodeGlobal(RenderGlobal) = %v", err)
	}
	if !back.ProofTimeoutSet || back.ProofTimeout != 0 {
		t.Errorf("round trip = %+v, want the zero still declared", back)
	}

	resolved := review.ResolveLayers(false, back, review.PartialConfig{
		ProofTimeout: 1200, ProofTimeoutSet: true,
	})
	if resolved.Config.ProofTimeout != review.DefaultProofTimeout || resolved.Sources.ProofTimeout != review.SourceGlobal {
		t.Errorf("proof_timeout_s resolved = %d from %q, want the shipped default %d declared by the global zero",
			resolved.Config.ProofTimeout, resolved.Sources.ProofTimeout, review.DefaultProofTimeout)
	}
}
