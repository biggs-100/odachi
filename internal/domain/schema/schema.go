// Package schema names the version of the files odachi writes and reads, so an
// older binary that meets a newer file says "upgrade" instead of calling a file
// that is perfectly well formed broken.
//
// It exists because five decoders -the verdict, the refutation, agents.toml,
// odd/review.toml and odd/rules.toml- are strict on purpose, and strictness cannot
// tell a typo from a newer writer. A field that arrived after the installed binary did reads as an
// unknown key, and the message sends the human to fix a file that is not broken.
// With a version written in the file, the binary that knows the field can answer
// the true thing: this file is newer than me.
package schema

import "fmt"

const (
	// First is the schema of every file written before the field existed. An
	// absent value means this one, today and always: the day Current moves, the
	// oldest files do not silently gain fields they never had.
	First = 1
	// Current is the schema this binary writes, and the newest it understands.
	//
	// One counter serves the five files on purpose: they are one answer to the
	// same question - can this binary read what is on disk - and a per-file
	// counter would let a file the binary cannot fully read pass a check that
	// only looks at its own number. The cost is accepted and paid at each move:
	// a key added to one file makes all five declare Current, so a binary older
	// than this one refuses a verdict whose shape did not change. The words are
	// still true where it matters - the file on disk is newer than that binary -
	// and the upgrade is the same command either way.
	//
	// 8: the refutation declares its shape and keeps the refuter's time as a claim.
	// 9: the verdict remembers the tree it corrects, so a chain of corrections can
	// be counted.
	// 10: a declared check names the repair its red asks for, and rulebook rows
	// name what enforces them.
	// 11: odd/review.toml names the model the verifier answers with, so the key is
	// not a typo to the binary that shipped before it.
	// 12: a finding carries the proof it stands on, so a verdict that requests
	// changes answers with a reference instead of prose.
	// 13: a refutation carries the diff it judged, so inheriting its row does not
	// need a prompt the store pruned.
	// 14: the verdict seals the snapshot digest of the frozen candidate it
	// judged, measured by the tool before and after the run.
	// 15: an approved verdict carries the acknowledgement that makes it final,
	// so a binary older than the verb refuses it by number instead of reading
	// the token as an unknown field.
	// 16: the verdict records the source that decided each lens model, so
	// --show can name who supplied the model that actually judged.
	// 17: a verdict carries the access canary it answered, so a reviewer has a
	// field to write it in instead of inventing one.
	Current = 17
)

// Read answers which schema a file with this value was written with. A value this
// binary does not know is refused in the words that name the way out: the file is
// not broken, the binary is old.
//
// A written zero is read as absence, because no odachi writes it and a decoder
// that counts cannot tell the two apart; the field is a number, not a pointer,
// and a schema-0 file would be shaped like the first schema anyway.
func Read(written int) (int, error) {
	switch {
	case written == 0:
		return First, nil
	case written < First:
		return 0, fmt.Errorf("schema %d is not a version odachi writes; remove the line or write schema %d", written, First)
	case written > Current:
		return 0, fmt.Errorf("this file was written by a newer odachi (schema %d); this binary reads schema %d - upgrade odachi, or use the current branch binary (build it from this tree, and run the commit-msg hook with ODACHI_BIN=<binary>)", written, Current)
	}
	return written, nil
}
