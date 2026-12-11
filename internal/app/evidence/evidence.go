// Package evidence implements `odachi evidence export`: a close's evidence
// leaves the clone as one portable JSON bundle, keyed by the tree it proves.
//
// The three parts -the verdict, the verification and the proof- live in three
// different places and two of them are outside the worktree. A bundle gathers
// the raw bytes of whichever parts exist, hashes each one, and names the tree
// they all answer for. Beside the verdict live the sidecars a receiving clone's
// gate reads without asking again -the refutations and the human dismissal-
// and beside the proof live the undo and mutation rows check judged it by; the
// bundle carries those too, under logical names, whenever they are there. A
// managed verification also carries the tool's validated runtime receipt, and
// the export refuses a verification whose receipt is missing or invalid instead
// of shipping evidence nobody sealed. The bundle carries no timestamp and
// writes no path other than the output the human chose, so exporting the same
// tree twice gives the same bytes and cannot surprise a commit.
package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/biggs-100/odachi/internal/app/verify"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/proof"
	reviewdomain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/store"
	verifydomain "github.com/biggs-100/odachi/internal/domain/verify"
)

// Exit codes, the same shape as the other verbs.
const (
	CodeOK      = 0
	CodeBlocked = 1
)

// Schema is the bundle a tree with no runtime receipt exports: the three parts
// and their hashes. SchemaRuntime is the bundle that also carries the validated
// runtime receipt of a managed verification; the receipt's hash is over its
// canonical bytes, not over the escaped string the verification carries.
// SchemaSidecars supersedes both: a bundle that carries any sidecar is schema 3
// whether or not it also carries a receipt (whose key and hash it keeps), while
// a bundle without sidecars keeps the schema -and the exact bytes- it always
// exported.
const (
	Schema         = 1
	SchemaRuntime  = 2
	SchemaSidecars = 3
)

// proofDir is where check --run leaves the proof of a tree, inside the project.
const proofDir = "proof"

// Options is one `odachi evidence export` invocation. Store is the clone's
// store root, resolved through store.Root by the caller; Run resolves it from
// Dir and Git when the caller left it empty.
type Options struct {
	Dir   string
	Store string
	Tree  string
	Out   string
}

// Files is the disk port. Read and Exists find the parts and guard the output;
// List finds the proof; MkdirAll creates only the output's parent and Write
// puts the bundle there. The app never asks for another directory.
type Files interface {
	Read(path string) ([]byte, error)
	Exists(path string) (bool, error)
	List(dir string) ([]string, error)
	MkdirAll(dir string) error
	Write(path string, data []byte) error
}

// Result is what the CLI prints and exits with. Lines carries the one-line
// summary so the verb can print it the same way it prints every other result.
type Result struct {
	Code    int
	Message string
	Lines   []string
}

// hashes holds the digest of each part that exists. A nil pointer is omitted,
// so an absent part leaves no key instead of a null that claims a hash.
type hashes struct {
	Verdict      *string           `json:"verdict,omitempty"`
	Verification *string           `json:"verification,omitempty"`
	Runtime      *string           `json:"runtime,omitempty"`
	Proof        *string           `json:"proof,omitempty"`
	Sidecars     map[string]string `json:"sidecars,omitempty"`
}

// bundle is the canonical file. Pointer strings emit null for a missing part:
// an empty string would say the part was there and held nothing. The runtime key
// is absent from a bundle without a receipt, so a legacy export keeps its exact
// bytes; the sidecars key is absent from a bundle without sidecars, for the same
// reason, and its hashes sit beside the primary ones under the same logical
// names. Struct fields fix the key order, map keys marshal sorted by name, and
// there is no clock, so two exports of one tree are the same bytes.
type bundle struct {
	Schema       int               `json:"schema"`
	Tree         string            `json:"tree"`
	Verdict      *string           `json:"verdict"`
	Verification *string           `json:"verification"`
	Runtime      json.RawMessage   `json:"runtime,omitempty"`
	Proof        *string           `json:"proof"`
	Sidecars     map[string]string `json:"sidecars,omitempty"`
	SHA256       hashes            `json:"sha256"`
}

// Run performs one export.
func Run(opts Options, files Files, git store.Git) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	if err := validateTree(opts.Tree); err != nil {
		return blocked(err.Error())
	}
	if strings.TrimSpace(opts.Out) == "" {
		return blocked("evidence export needs --out <path>: the bundle must have a place to go")
	}

	root := opts.Store
	if root == "" {
		resolved, err := store.Root(opts.Dir, git)
		if err != nil {
			return blocked(oneLine(err.Error()) + "; odachi evidence export needs the clone's store")
		}
		root = resolved
	}

	// Guard before reading: an existing output is never overwritten, even by
	// the same bytes, and even when there is nothing to export.
	exists, err := files.Exists(opts.Out)
	if err != nil {
		return blocked(fmt.Sprintf("could not check whether %s exists: %s", opts.Out, oneLine(err.Error())))
	}
	if exists {
		return blocked(fmt.Sprintf("refusing to overwrite %s: the file already exists; choose another --out", opts.Out))
	}

	verdict, err := readPart(files, filepath.Join(root, store.Reviews, opts.Tree+".json"))
	if err != nil {
		return blocked(err.Error())
	}
	verification, err := readPart(files, filepath.Join(root, verifydomain.Dir, opts.Tree+".json"))
	if err != nil {
		return blocked(err.Error())
	}
	// The verdict's sidecars live beside it in the store: every refutation round
	// the gate reads and the human dismissal. They are gathered before the
	// no-evidence refusal below, so an unreadable one is refused by name while
	// a readable one still cannot stand in for a primary part.
	sidecars, err := readStoreSidecars(files, root, opts.Tree)
	if err != nil {
		return blocked(err.Error())
	}
	// The verification is the part that may carry the runtime receipt, so it is
	// parsed before the bundle is written. A record this binary cannot validate -
	// an unsealed receipt, a receipt for another tree, a newer schema - is a
	// refusal: exporting it would hand the reader evidence nobody sealed.
	var runtimeReceipt []byte
	if verification != nil {
		record, err := verify.ParseVerificationRecord(verification)
		if err != nil {
			return blocked(fmt.Sprintf("the verification of tree %s cannot be exported: %s", opts.Tree, oneLine(err.Error())))
		}
		if !record.Covers(opts.Tree) {
			return blocked(fmt.Sprintf("the verification stored for tree %s names the tree %s: a record for another tree covers nothing", opts.Tree, record.Tree))
		}
		if record.Runtime != nil {
			runtimeReceipt, err = verify.RenderRuntimeReceipt(*record.Runtime)
			if err != nil {
				return blocked(fmt.Sprintf("the runtime receipt of tree %s cannot be exported: %s", opts.Tree, oneLine(err.Error())))
			}
		}
	}
	proofName, proofText, err := findProof(files, opts.Dir, opts.Tree)
	if err != nil {
		return blocked(err.Error())
	}
	if proofText != nil {
		// The proof's own side rows live beside the file check found, under the
		// names check derives from that file; without a proof there is no base
		// name to derive them from, and they stay absent like any other part.
		proofSidecars, err := readProofSidecars(files, opts.Dir, proofName)
		if err != nil {
			return blocked(err.Error())
		}
		for name, data := range proofSidecars {
			sidecars[name] = data
		}
	}
	// Sidecars never substitute for a primary part: a tree with only sidecars
	// has no evidence to export, because a refutation or a dismissal without
	// the verdict it answers is meaningless.
	if verdict == nil && verification == nil && proofText == nil {
		return blocked(fmt.Sprintf("tree %s has no evidence to export: no verdict, verification or proof found", opts.Tree))
	}

	data, err := render(opts.Tree, verdict, verification, runtimeReceipt, proofText, sidecars)
	if err != nil {
		return blocked(err.Error())
	}
	if err := files.MkdirAll(filepath.Dir(opts.Out)); err != nil {
		return blocked(fmt.Sprintf("could not create the directory of %s: %s", opts.Out, oneLine(err.Error())))
	}
	if err := files.Write(opts.Out, data); err != nil {
		return blocked(fmt.Sprintf("could not write %s: %s", opts.Out, oneLine(err.Error())))
	}

	message := "exported the evidence of tree " + opts.Tree + " to " + opts.Out
	return Result{Code: CodeOK, Message: message, Lines: []string{message}}
}

// validateTree pins the two shapes git gives a tree: the 40-character SHA-1
// and the 64-character SHA-256. Anything else is a name, not a tree.
func validateTree(tree string) error {
	if len(tree) != 40 && len(tree) != 64 {
		return fmt.Errorf("the tree %q is not a hash: expected 40 or 64 hexadecimal characters", tree)
	}
	for _, r := range tree {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':
			continue
		default:
			return fmt.Errorf("the tree %q is not a hash: expected 40 or 64 hexadecimal characters", tree)
		}
	}
	return nil
}

// readPart returns nil for a part that is not there. A part that is there but
// cannot be read is a refusal: guessing it was absent would export a bundle
// that lies about the tree.
func readPart(files Files, path string) ([]byte, error) {
	data, err := files.Read(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %s", filepath.ToSlash(path), oneLine(err.Error()))
	}
	return data, nil
}

// readStoreSidecars gathers the sidecars the gate reads beside the verdict:
// each refutation round under "refuted" or "refuted.N", and the dismissal
// under "dismissed". The file names are the review domain's, so the bundle
// asks for exactly the rounds the gate reads, in the order they land; a file
// outside those rounds -a fourth refutation- has no name in either place.
// An absent sidecar stays absent, and an unreadable one refuses by name,
// exactly like a primary part.
func readStoreSidecars(files Files, root, tree string) (map[string][]byte, error) {
	sidecars := map[string][]byte{}
	for _, round := range reviewdomain.Rounds() {
		name, err := reviewdomain.RefutationName(tree, round)
		if err != nil {
			return nil, err
		}
		data, err := readPart(files, filepath.Join(root, store.Reviews, name))
		if err != nil {
			return nil, err
		}
		if data != nil {
			sidecars[refutedKey(round)] = data
		}
	}
	name, err := reviewdomain.DismissedName(tree)
	if err != nil {
		return nil, err
	}
	data, err := readPart(files, filepath.Join(root, store.Reviews, name))
	if err != nil {
		return nil, err
	}
	if data != nil {
		sidecars["dismissed"] = data
	}
	return sidecars, nil
}

// refutedKey is the logical name of one refutation round: the first keeps the
// name a refutation always had, the next ones carry their round.
func refutedKey(round int) string {
	if round == 1 {
		return "refuted"
	}
	return "refuted." + strconv.Itoa(round)
}

// readProofSidecars gathers the rows check derives from the proof file it
// found: the undo evidence as "undone" and the mutation evidence as
// "mutated", named by trimming ".txt" from the found proof's name and adding
// the row's suffix -the same derivation check uses to place them.
func readProofSidecars(files Files, dir, proofName string) (map[string][]byte, error) {
	sidecars := map[string][]byte{}
	base := strings.TrimSuffix(proofName, ".txt")
	for _, row := range []struct{ key, suffix string }{
		{"undone", ".undone.txt"},
		{"mutated", ".mutated.txt"},
	} {
		data, err := readPart(files, filepath.Join(dir, proofDir, base+row.suffix))
		if err != nil {
			return nil, err
		}
		if data != nil {
			sidecars[row.key] = data
		}
	}
	return sidecars, nil
}

// findProof scans proof/*.txt for the exact "# tree <hash>" header. A file that
// names another tree -or starts with "# failed"- is not this tree's proof. It
// returns the found file's name beside its bytes, because the proof's side
// rows are derived from that name.
func findProof(files Files, dir, tree string) (string, []byte, error) {
	names, err := files.List(filepath.Join(dir, proofDir))
	if err != nil {
		return "", nil, fmt.Errorf("could not list %s: %s", proofDir, oneLine(err.Error()))
	}
	header := proof.TreeHeader + tree
	for _, name := range names {
		if !strings.HasSuffix(name, ".txt") {
			continue
		}
		path := filepath.Join(dir, proofDir, name)
		data, err := files.Read(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", nil, fmt.Errorf("could not read %s: %s", filepath.ToSlash(path), oneLine(err.Error()))
		}
		first, _, _ := strings.Cut(string(data), "\n")
		if strings.TrimSuffix(first, "\r") == header {
			return name, data, nil
		}
	}
	return "", nil, nil
}

// render builds the canonical bytes. Each pointer is set only when its part
// exists, and each hash is over that part's raw bytes -not over the escaped
// string the JSON file carries. A bundle with a receipt is schema 2 and carries
// the canonical receipt as its own object. A bundle with any sidecar is schema
// 3 and carries them, with their hashes, under their logical names; map keys
// marshal sorted, so the section's order depends on no listing.
func render(tree string, verdict, verification, runtimeReceipt, proofText []byte, sidecars map[string][]byte) ([]byte, error) {
	out := bundle{Schema: Schema, Tree: tree}
	if verdict != nil {
		out.Verdict = new(string(verdict))
		out.SHA256.Verdict = new(hash(verdict))
	}
	if verification != nil {
		out.Verification = new(string(verification))
		out.SHA256.Verification = new(hash(verification))
	}
	if runtimeReceipt != nil {
		out.Schema = SchemaRuntime
		out.Runtime = json.RawMessage(runtimeReceipt)
		out.SHA256.Runtime = new(hash(runtimeReceipt))
	}
	if proofText != nil {
		out.Proof = new(string(proofText))
		out.SHA256.Proof = new(hash(proofText))
	}
	if len(sidecars) > 0 {
		out.Schema = SchemaSidecars
		out.Sidecars = make(map[string]string, len(sidecars))
		out.SHA256.Sidecars = make(map[string]string, len(sidecars))
		for name, data := range sidecars {
			out.Sidecars[name] = string(data)
			out.SHA256.Sidecars[name] = hash(data)
		}
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		// Unreachable: every field is a string, an int, a struct or map of strings
		// or the already-encoded receipt.
		return nil, errors.New("could not encode the evidence bundle")
	}
	return append(data, '\n'), nil
}

func hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func blocked(message string) Result {
	return Result{Code: CodeBlocked, Message: message, Lines: []string{message}}
}

func oneLine(message string) string {
	return oneline.Line(message)
}
