// Package layout names every path odachi writes inside the project.
//
// There used to be a `.odachi/` folder that meant "the tool's", and it mixed two
// owners: the fence and the profile are the team's decisions — they travel with
// the repository and a teammate obeys them — while verdicts, versions and the
// client selection are the clone's and live in the store.
//
// So the worktree keeps what the team reads, next to the plan: `odd/`. The store
// keeps what only this clone produced. One spelling each, because a path written
// twice is a path that drifts.
package layout

import (
	"fmt"
	"path/filepath"
	"strings"
)

const (
	// Odd is the folder the team reads: the plan and the rules.
	Odd = "odd"
	// Tasks is the plan: one document per feature.
	Tasks = "odd/tasks"
	// Memory is the durable notes folder: one topic per file, read via recall.
	Memory = "odd/memory"
	// Roles is the team's knowledge: one document per professional role.
	Roles = "odd/roles"

	// Brief is the vision of the feature being built.
	Brief = "brief.md"
	// Fence is what the project refuses to do.
	Fence = "odd/fence.toml"
	// Flaky is the declared quarantine of flaky tests: one [[flaky]] per test.
	Flaky = "odd/flaky.toml"
	// Proof is the evidence folder: a green run of this tree, named by the tree
	// that produced it.
	Proof = "proof"
	// Profile is the ceremony and the voice: how the agent talks to the human.
	Profile = "odd/profile.toml"
	// Review is the review switch and the lens table.
	Review = "odd/review.toml"
	// Rules is the table that pairs each rule the catalog states with the
	// mechanism that enforces it, and the count of rows nothing holds is the debt
	// `odachi doctor` reports.
	Rules = "odd/rules.toml"
)

// GlobalReview is the machine's review file inside the machine folder: the
// switch and the models this machine judges with, declared once instead of
// once per repository (0495).
const GlobalReview = "review.toml"

// MachineDir is the machine's odachi folder: ODACHI_HOME when the human set
// one, otherwise .odachi under the home folder. An override that is not an
// absolute path is refused by name, because a relative one would follow
// whatever folder the command ran from instead of the machine.
func MachineDir(odachiHome, home string) (string, error) {
	if override := strings.TrimSpace(odachiHome); override != "" {
		if !filepath.IsAbs(override) {
			return "", fmt.Errorf("ODACHI_HOME %q is not an absolute path: set ODACHI_HOME to an absolute path or unset it", odachiHome)
		}
		return override, nil
	}
	if strings.TrimSpace(home) == "" {
		return "", fmt.Errorf("could not find the home folder for .odachi/%s: check the environment and run the command again", GlobalReview)
	}
	return filepath.Join(home, ".odachi"), nil
}

// LegacyDir is the folder older releases used for everything: the rules, the
// store and the lock. It is read only to point a project at today's layout.
const LegacyDir = ".odachi"

// LegacyRules is the tracked half of the old folder, in the order a human reads
// the move: the profile, the fence, the review table, and the roles folder.
// Verdicts, versions and the client choice were never the team's and are adopted
// by `odachi store move`.
var LegacyRules = []string{Profile, Fence, Review, Roles}

// LegacyMoves is the git commands that move one old rule into today's layout.
// present are the old paths that still exist (`.odachi/fence.toml`, ...). The
// tool prints these and never runs them: a tracked file is moved by git and
// committed by the human, so a migration cannot rewrite somebody's history
// behind their back.
func LegacyMoves(present []string) []string {
	in := make(map[string]bool, len(present))
	for _, path := range present {
		in[path] = true
	}

	moves := make([]string, 0, len(present))
	for _, to := range LegacyRules {
		from := filepath.ToSlash(filepath.Join(LegacyDir, filepath.Base(to)))
		if in[from] {
			moves = append(moves, "git mv "+from+" "+to)
		}
	}
	return moves
}
