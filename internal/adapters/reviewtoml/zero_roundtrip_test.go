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
