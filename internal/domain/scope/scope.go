// Package scope carries the one configuration that turns "read only this tree"
// from a sentence in a prompt into a rule the client enforces.
//
// The prompt still says it, because a reviewer that knows the boundary does not
// waste a call probing it. But a model answers to its tools, not to its
// instructions: the field run of 0323 watched a reviewer told to read one
// directory glob the whole temp folder and cite a file it was never given. The
// rule below is the boundary, and it is why the run's working directory has a
// parent odachi owns.
package scope

import "path/filepath"

// FileName is the configuration the opencode client discovers when it starts: it
// reads it from the location it runs in and from every ancestor, so a file in
// the parent of the reviewer's directory governs the whole run.
const FileName = "opencode.json"

// carried is every name a client may discover in the directory it runs in. The
// .jsonc form is what an older configuration uses, and a candidate that ships
// either one is read where the run starts.
var carried = []string{FileName, "opencode.jsonc"}

// Carried answers the configuration a candidate brings at its root, or "" when it
// brings none. exists is the caller's disk: the domain names what a client would
// read, and the adapter says whether it is there.
//
// A file at the root is the one that governs a run started there, because the
// client merges from the farthest ancestor to the nearest and the nearest wins.
// What sits deeper only governs a run started deeper, and this run starts at the
// candidate's root.
func Carried(candidate string, exists func(string) bool) string {
	for _, name := range carried {
		path := filepath.Join(candidate, name)
		if exists(path) {
			return path
		}
	}
	return ""
}

// CarriesOwnRule answers the configuration a candidate brings at its root, or
// "" when it brings none, together with the first error the caller's disk
// raised while answering. The client merges from the farthest ancestor to the
// nearest, so a file inside the candidate is discovered after the rule written
// beside it and wins: the boundary becomes whatever the candidate says. A disk
// that cannot answer blocks, because a boundary nobody could check is not one
// a run may claim — so the first error is kept even when a later path is found,
// and both travel back for the caller to refuse on the error first.
func CarriesOwnRule(candidate string, exists func(string) (bool, error)) (string, error) {
	var checkErr error
	carried := Carried(candidate, func(path string) bool {
		ok, err := exists(path)
		if err != nil && checkErr == nil {
			checkErr = err
		}
		return ok
	})
	return carried, checkErr
}

// Render is the configuration. Every path outside the location is refused before
// a tool touches it, which is what stops `read`, `glob` and `grep` together: the
// last two take a pattern and a query instead of a path, so no per-path rule can
// bind them, but the directory a path resolves to is checked for all three.
//
// The bytes are fixed and pinned by a test: a project whose boundary drifts is a
// project that measures what a model felt like doing.
func Render() []byte {
	return []byte(`{
  "$schema": "https://opencode.ai/config.json",
  "permissions": [
    { "action": "external_directory", "resource": "*", "effect": "deny" }
  ]
}
`)
}
