// Package store names the clone's state: the part of odachi's own state that
// never travels with the project.
//
// The split is ownership, not taste. A rule the team decided — the fence, the
// profile, the plan — is committed and belongs to the repository. Evidence that
// only this checkout produced — a verdict, an undo backup, a lock — belongs to
// the clone and stays out of the worktree, so a teammate opening the repo sees
// the rules and the plan and nothing else.
//
// It hangs from the git common directory for three reasons. It needs no key: git
// already knows which clone this is, so there is no path hash to invent and no
// orphan to repair when a repository moves. It is shared by every worktree of the
// same clone, which is what one plan wants. And it dies with the clone: deleting
// the checkout deletes the evidence, so nothing accumulates invisibly in the
// human's home.
//
// One limitation follows from the same choice, and it is accepted: two clones of
// the same repository do not share their evidence.
package store

import (
	"fmt"
	"path/filepath"
)

// DirName is the folder inside the git common directory. It is the single
// spelling of the field; nothing outside this package should build the path.
const DirName = "odachi"

// Entries the store holds, spelled once so a message and a test name the same
// path.
const (
	// Reviews holds one verdict per tree.
	Reviews = "reviews"
	// Evals holds one record per measured skill text: the score an exam left,
	// named by what it measured so a second run over the same bytes is refused.
	// The journal of a run that took a skill out of the home lives beside them,
	// and it is not a record: a class that pruned it would leave the skill aside
	// for good.
	Evals = "evals"
	// EvalsJournal is the file inside Evals that remembers what left the home.
	EvalsJournal = "home.json"
	// Backups holds the undo copies of the artifacts this tool rewrites.
	Backups = "backups"
	// Proof holds the generated evidence of a green run: the external-store
	// layout keeps it under the clone's git store instead of the worktree.
	Proof = "proof"
	// Lock is the write lock the multi-file verbs hold.
	Lock = "lock"
	// Scratch is where an agent keeps the note it is working with -the commit
	// message, the pull request body- while it works. It lives here because the
	// tree must stay clean and the git directory is not a place for a writer
	// that nobody owns: a fixed folder is one `clean` knows how to empty.
	Scratch = "scratch"
	// Agents is the client selection: which clients receive the native agent.
	// It is the person's choice, not the team's, so it does not travel.
	Agents = "agents.toml"
	// Checks is the clone's agreement to run the deterministic tools the project
	// declares. It lives here for the same reason: a repository's review.toml
	// must not be able to run anything by being cloned, and the agreement to
	// execute it belongs to the person who cloned it.
	Checks = "checks.toml"
	// Runs holds one directory per local run: the versioned snapshots and the
	// hash-linked events that reconstruct it. A run is evidence only this clone
	// produced, so it stays beside the other clone-local records.
	Runs = "runs"
	// Worktrees holds one detached worktree per managed attempt: the directory a
	// leased worker edits. It hangs from the store so it dies with the clone and
	// is shared by every worktree of the same clone, never by the project's tree.
	Worktrees = "worktrees"
	// Leases holds one record per managed attempt: the durable binding of a
	// worktree to its run, attempt, owner, base tree and edit surfaces.
	Leases = "leases"
)

// Git is the one fact the store needs from the repository: where its common
// directory is. It answers absolute, or the store cannot be built from it.
type Git interface {
	CommonDir(dir string) (string, error)
}

// Root returns the absolute store root for the repository that contains dir.
//
// It does not create anything. Reading a verdict, listing backups or checking
// whether a feature has a proof must never leave a directory behind, so only the
// verbs that write create the entries they need.
//
// A folder that is not a repository keeps the adapter's sentinel error, so a
// caller can tell "there is no store here" from "git could not answer"; the
// message still names the question that failed.
func Root(dir string, git Git) (string, error) {
	common, err := git.CommonDir(dir)
	if err != nil {
		return "", fmt.Errorf("could not find the repository's git directory: %w", err)
	}
	return filepath.Join(common, DirName), nil
}

// Path resolves an entry inside the store, accepted with forward slashes.
func Path(root, entry string) string {
	return filepath.Join(root, filepath.FromSlash(entry))
}
