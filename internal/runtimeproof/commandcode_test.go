package runtimeproof

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestCommandCodeRuntimeControls is the opt-in, deterministic proof of the
// Command Code ACP runtime controls: one spawn per grant, replay refused with no
// spawn, distinct fresh sessions, no load/resume method, and a moved candidate
// that seals no receipt.
func TestCommandCodeRuntimeControls(t *testing.T) {
	if os.Getenv("ODACHI_COMMANDCODE_RUNTIME_TEST") != "1" {
		t.Skip("set ODACHI_COMMANDCODE_RUNTIME_TEST=1 to run the deterministic Command Code runtime-control harness")
	}

	root := t.TempDir()
	executable, err := BuildCommandCodeControl(t.Context(), filepath.Join(root, "control"))
	if err != nil {
		t.Fatalf("building the deterministic ACP control executable: %v", err)
	}

	proof, err := RunCommandCodeRuntimeProofs(t.Context(), RuntimeControl{Executable: executable}, filepath.Join(root, "work"))
	if err != nil {
		t.Fatalf("running the Command Code runtime-control proofs: %v", err)
	}

	if len(proof.SpawnsPerGrant) != 3 {
		t.Fatalf("observed %d grants, want 3 (two verify runs and one mutation run): %v", len(proof.SpawnsPerGrant), proof.SpawnsPerGrant)
	}
	for index, spawns := range proof.SpawnsPerGrant {
		if spawns != 1 {
			t.Errorf("grant %d spawned the control executable %d times, want exactly one", index+1, spawns)
		}
	}

	if len(proof.Sessions) != 2 {
		t.Fatalf("observed %d actor sessions, want 2", len(proof.Sessions))
	}
	if proof.Sessions[0] == proof.Sessions[1] {
		t.Errorf("two distinct grants received the same session %q", proof.Sessions[0])
	}
	for _, session := range proof.Sessions {
		if !strings.HasPrefix(session, "cc_ses_") {
			t.Errorf("the runtime reported %q, which is not a fresh Command Code session identity", session)
		}
	}

	if !proof.ReplayRefused {
		t.Error("replaying a completed grant was not refused")
	}
	if proof.ReplaySpawns != 0 {
		t.Errorf("a replay spawned the control executable %d times, want 0", proof.ReplaySpawns)
	}

	if proof.MutationBefore == "" || proof.MutationAfter == "" {
		t.Fatalf("the mutation proof did not read both snapshots: before %q after %q", proof.MutationBefore, proof.MutationAfter)
	}
	if proof.MutationBefore == proof.MutationAfter {
		t.Errorf("mutating the frozen candidate kept the snapshot %q", proof.MutationBefore)
	}
	if !proof.MutationRefused {
		t.Error("a moved frozen candidate was not refused")
	}
	if proof.MutationSealed {
		t.Error("a moved frozen candidate still sealed evidence")
	}

	if len(proof.Argv) != 3 {
		t.Fatalf("the control executable recorded %d argv entries, want 3: %v", len(proof.Argv), proof.Argv)
	}
	for index, argv := range proof.Argv {
		if !slices.Equal(argv, []string{"acp"}) {
			t.Errorf("spawn %d carried %q, want the ACP subcommand only [acp]", index+1, argv)
		}
		joined := strings.Join(argv, " ")
		for _, forbidden := range []string{"--continue", "--fork", "--resume", "--session", "sessionID", "parentID"} {
			if strings.Contains(joined, forbidden) {
				t.Errorf("spawn %d carried forbidden input %q: %q", index+1, forbidden, argv)
			}
		}
	}

	if !slices.Contains(proof.Methods, "session/prompt") {
		t.Errorf("the control never received session/prompt; methods = %v", proof.Methods)
	}
	for _, needed := range []string{"initialize", "session/new", "session/set_model"} {
		if !slices.Contains(proof.Methods, needed) {
			t.Errorf("the control did not receive %q; methods = %v", needed, proof.Methods)
		}
	}
	for _, method := range proof.Methods {
		switch strings.ToLower(method) {
		case "session/load", "session/resume", "session/continue", "continue", "resume", "fork":
			t.Errorf("the adapter sent a forbidden method: %q", method)
		}
	}

	t.Logf("spawns per grant: %v", proof.SpawnsPerGrant)
	t.Logf("actor sessions: %v", proof.Sessions)
	t.Logf("replay: refused=%v spawns=%d", proof.ReplayRefused, proof.ReplaySpawns)
	t.Logf("mutation: before=%s after=%s refused=%v sealed=%v", proof.MutationBefore, proof.MutationAfter, proof.MutationRefused, proof.MutationSealed)
	t.Logf("argv: %v", proof.Argv)
	t.Logf("methods: %v", proof.Methods)
}
