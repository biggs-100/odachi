package cli

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/delegate"
)

// TestProductionDispatchRuntimeBuildsTheChosenAdapter pins the real switch the
// --runtime flag promises: opencode builds the OpenCode adapter, commandcode
// builds the ACP adapter and an unknown name is refused naming both.
func TestProductionDispatchRuntimeBuildsTheChosenAdapter(t *testing.T) {
	opencodeRuntime, err := productionDispatchRuntime(delegate.RuntimeOpenCode)
	if err != nil {
		t.Fatalf("productionDispatchRuntime(opencode): %v", err)
	}
	fresh, ok := opencodeRuntime.(runFreshRuntime)
	if !ok || fresh.adapter == nil {
		t.Fatalf("opencode runtime = %T, want a wired runFreshRuntime", opencodeRuntime)
	}

	commandCodeRuntime, err := productionDispatchRuntime(delegate.RuntimeCommandCode)
	if err != nil {
		t.Fatalf("productionDispatchRuntime(commandcode): %v", err)
	}
	acp, ok := commandCodeRuntime.(runCommandCodeFreshRuntime)
	if !ok || acp.adapter == nil {
		t.Fatalf("commandcode runtime = %T, want a wired runCommandCodeFreshRuntime", commandCodeRuntime)
	}

	if _, err := productionDispatchRuntime("inventado"); err == nil {
		t.Fatal("productionDispatchRuntime accepted an unknown runtime")
	} else {
		for _, want := range []string{"inventado", "opencode", "commandcode"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to name %q", err, want)
			}
		}
	}
}
