package cli

import "github.com/biggs-100/odachi/internal/adapters/runstate"

// trackRun records one long proof, review or verify run in the clone's private
// status folder. Observability must never block the verb: if the status file
// cannot be written, the run still proceeds.
func trackRun(dir, purpose, command string) func() {
	tree := ""
	if hash, err := (Git{}).TreeHash(dir); err == nil {
		tree = hash
	}
	stop, err := runstate.Begin(runstate.Options{
		Store: StoreRoot(dir), Purpose: purpose, Command: command, Tree: tree,
	})
	if err != nil {
		return func() {}
	}
	return stop
}
