// Package evidence implements `odachi evidence export` and
// `odachi evidence import`: a close's evidence leaves the clone as one
// portable JSON bundle, keyed by the tree it proves, and a receiving clone
// deposits a bundle's parts at the exact paths its gate reads them from.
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
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/app/tasks"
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

// ImportOptions is one `odachi evidence import` invocation. Bundle is the
// exported bundle's path, as the human named it. Store is the receiving
// clone's store root, resolved through store.Root by the caller when empty,
// exactly as export resolves its own.
type ImportOptions struct {
	Dir    string
	Store  string
	Bundle string
}

// deposit is one planned landing: a logical part of the bundle, the exact
// path the receiving clone's gate reads it from, and the raw bytes to put
// there. The plan is built and validated whole before any byte is written,
// so a refused import writes nothing anywhere.
type deposit struct {
	part   string
	target string
	data   []byte
}

// importVerb is the lock owner, named like store move's two words.
const importVerb = "evidence import"

// RunImport performs one import: validate the whole bundle, then deposit
// each part at the path this clone's gate reads. Nothing the bundle carries
// is executed or consented to -a bundle with unknown fields refuses whole,
// and a part whose hash or tree disagrees refuses by name- and the deposit
// runs under the store lock, the way store move takes it. A part whose
// target already holds bytes is never overwritten: it is skipped and named,
// identical or different, and the rest of the import proceeds. The
// verdict's own answers -its refutations and the dismissal- follow the
// verdict's landing: when the verdict is skipped for different bytes
// already standing here, or no verdict travelled in the bundle at all, they
// are skipped with it and named for that cause, because the gate reads them
// against the standing verdict and an answer to another verdict there is
// invalid evidence. The output lines name every part deposited or skipped:
// they are the record, because the gate re-validates each part on every
// check (P2).
func RunImport(opts ImportOptions, files Files, git store.Git, guard lock.Lock) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	if strings.TrimSpace(opts.Bundle) == "" {
		return blocked("evidence import needs a bundle path: the bundle must have a place to come from")
	}

	root := opts.Store
	if root == "" {
		resolved, err := store.Root(opts.Dir, git)
		if err != nil {
			return blocked(oneLine(err.Error()) + "; odachi evidence import needs the clone's store")
		}
		root = resolved
	}

	data, err := files.Read(opts.Bundle)
	if err != nil {
		return blocked(fmt.Sprintf("could not read the bundle %s: %s", opts.Bundle, oneLine(err.Error())))
	}
	parsed, err := parseBundle(data)
	if err != nil {
		return blocked(err.Error())
	}
	switch {
	case parsed.Schema > SchemaSidecars:
		return blocked(fmt.Sprintf("this bundle was written by a newer odachi (schema %d); this binary reads schema %d - upgrade odachi, or use the binary that wrote it", parsed.Schema, SchemaSidecars))
	case parsed.Schema < Schema:
		return blocked(fmt.Sprintf("the bundle declares schema %d, which is not a version odachi writes", parsed.Schema))
	}
	if err := validateTree(parsed.Tree); err != nil {
		return blocked(err.Error())
	}

	plan, err := importPlan(opts, root, files, parsed)
	if err != nil {
		return blocked(err.Error())
	}

	held := lock.Take(guard, root, importVerb)
	if held.Refusal != "" {
		return blocked(held.Refusal)
	}
	defer func() { _ = held.Release() }()

	// The conflict policy, decided for every part under the lock before
	// anything is written: an absent target is deposited; a target holding
	// identical bytes is skipped as already present; a target holding
	// different bytes is skipped and named, its bytes untouched. Skipping
	// is per part -one part's conflict never blocks the others- with one
	// bond: refutations and the dismissal answer the verdict that stands
	// beside them, so they follow the verdict's landing (the plan decides
	// the verdict first). A target that exists but cannot be read refuses
	// the deposit whole, because guessing its bytes is how evidence gets
	// overwritten.
	type landing struct {
		part deposit
		line string
		skip bool
	}
	landings := make([]landing, 0, len(plan))
	verdictSeen := false
	verdictStands := false // the sender's verdict is the one standing here: deposited, or already present byte-identical
	for _, part := range plan {
		label := depositLabel(opts.Dir, part.target)
		if isVerdictBoundSidecar(part.part) && !verdictStands {
			reason := "no verdict travelled in the bundle"
			if verdictSeen {
				reason = "the verdict was skipped (different bytes are already there)"
			}
			landings = append(landings, landing{part: part, skip: true, line: fmt.Sprintf("skipped %s -> %s: %s", part.part, label, reason)})
			continue
		}
		exists, err := files.Exists(part.target)
		if err != nil {
			return blocked(fmt.Sprintf("could not check whether %s exists: %s", label, oneLine(err.Error())))
		}
		if !exists {
			landings = append(landings, landing{part: part, line: fmt.Sprintf("imported %s -> %s", part.part, label)})
			if part.part == "verdict" {
				verdictSeen, verdictStands = true, true
			}
			continue
		}
		current, err := files.Read(part.target)
		if err != nil {
			return blocked(fmt.Sprintf("could not read %s: %s", label, oneLine(err.Error())))
		}
		if bytes.Equal(current, part.data) {
			landings = append(landings, landing{part: part, skip: true, line: fmt.Sprintf("skipped %s -> %s: already present with identical bytes", part.part, label)})
			if part.part == "verdict" {
				verdictSeen, verdictStands = true, true
			}
		} else {
			landings = append(landings, landing{part: part, skip: true, line: fmt.Sprintf("skipped %s -> %s: different bytes are already there", part.part, label)})
			if part.part == "verdict" {
				verdictSeen = true
			}
		}
	}

	message := "imported the evidence of tree " + parsed.Tree + " from " + opts.Bundle
	lines := []string{}
	if held.Notice != "" {
		lines = append(lines, held.Notice)
	}
	lines = append(lines, message)
	made := map[string]bool{}
	for _, landed := range landings {
		if landed.skip {
			lines = append(lines, landed.line)
			continue
		}
		part := landed.part
		parent := filepath.Dir(part.target)
		if !made[parent] {
			if err := files.MkdirAll(parent); err != nil {
				return blocked(fmt.Sprintf("could not create the directory of %s: %s", depositLabel(opts.Dir, part.target), oneLine(err.Error())))
			}
			made[parent] = true
		}
		if err := files.Write(part.target, part.data); err != nil {
			return blocked(fmt.Sprintf("could not write %s: %s", depositLabel(opts.Dir, part.target), oneLine(err.Error())))
		}
		lines = append(lines, landed.line)
	}
	return Result{Code: CodeOK, Message: message, Lines: lines}
}

// parseBundle strict-decodes the bundle: DisallowUnknownFields refuses any
// key this binary does not carry a part for -nothing executable or
// operational may smuggle fields in beside the evidence- and a second JSON
// value after the object refuses the same way.
func parseBundle(data []byte) (bundle, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var parsed bundle
	if err := decoder.Decode(&parsed); err != nil {
		return bundle{}, fmt.Errorf("the bundle is not a valid evidence bundle: %s", oneLine(err.Error()))
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return bundle{}, errors.New("the bundle is not a valid evidence bundle: it carries more than one JSON object")
		}
		return bundle{}, fmt.Errorf("the bundle is not a valid evidence bundle: %s", oneLine(err.Error()))
	}
	return parsed, nil
}

// importPlan validates every part of the bundle and names where each one
// lands in the receiving clone. Hashes are checked over the raw bytes first
// -the runtime receipt over its canonical re-render, the bytes export
// hashed, since the bundle's own indentation of that object is not them-
// then each part is read with the same parser the gate and the export use,
// and the proof's home is derived from this clone's task docs. A refusal
// here writes nothing: the plan is the whole validation.
func importPlan(opts ImportOptions, root string, files Files, bnd bundle) ([]deposit, error) {
	tree := bnd.Tree

	if bnd.Verdict != nil {
		if err := checkPartHash("verdict", []byte(*bnd.Verdict), bnd.SHA256.Verdict); err != nil {
			return nil, err
		}
	} else if err := checkAbsentHash("verdict", bnd.SHA256.Verdict); err != nil {
		return nil, err
	}
	if bnd.Verification != nil {
		if err := checkPartHash("verification", []byte(*bnd.Verification), bnd.SHA256.Verification); err != nil {
			return nil, err
		}
	} else if err := checkAbsentHash("verification", bnd.SHA256.Verification); err != nil {
		return nil, err
	}
	if bnd.Proof != nil {
		if err := checkPartHash("proof", []byte(*bnd.Proof), bnd.SHA256.Proof); err != nil {
			return nil, err
		}
	} else if err := checkAbsentHash("proof", bnd.SHA256.Proof); err != nil {
		return nil, err
	}

	runtimePresent := len(bnd.Runtime) > 0 && string(bnd.Runtime) != "null"
	var runtimeCanonical []byte
	if runtimePresent {
		canonical, err := canonicalRuntime(bnd.Runtime)
		if err != nil {
			return nil, fmt.Errorf("the runtime part of the bundle cannot be imported: %s", oneLine(err.Error()))
		}
		runtimeCanonical = canonical
		if err := checkPartHash("runtime", canonical, bnd.SHA256.Runtime); err != nil {
			return nil, err
		}
	} else if err := checkAbsentHash("runtime", bnd.SHA256.Runtime); err != nil {
		return nil, err
	}

	for _, key := range sortedKeys(bnd.SHA256.Sidecars) {
		if _, ok := bnd.Sidecars[key]; !ok {
			return nil, fmt.Errorf("the bundle hashes a %q sidecar it does not carry: refusing to import a hash without its part", key)
		}
	}
	for _, key := range sortedKeys(bnd.Sidecars) {
		want, ok := bnd.SHA256.Sidecars[key]
		if !ok {
			return nil, fmt.Errorf("the bundle carries a %q sidecar without its sha256: refusing to import evidence nobody hashed", key)
		}
		if want != hash([]byte(bnd.Sidecars[key])) {
			return nil, fmt.Errorf("the sha256 of the %q sidecar does not match the bundle: refusing to import a part that was altered in transit", key)
		}
	}
	for _, key := range sortedKeys(bnd.Sidecars) {
		if !knownSidecar(key) {
			return nil, fmt.Errorf("the bundle carries a sidecar %q that odachi does not read: refusing to import a part with no name in the receiving clone", key)
		}
	}

	// Sidecars never substitute for a primary part here either: a refutation
	// or a dismissal without the verdict it answers is meaningless, exactly
	// as export refused to gather one.
	if bnd.Verdict == nil && bnd.Verification == nil && bnd.Proof == nil {
		return nil, fmt.Errorf("tree %s has no evidence to import: no verdict, verification or proof in the bundle", tree)
	}

	var record *verify.VerificationRecord
	if bnd.Verification != nil {
		parsed, err := verify.ParseVerificationRecord([]byte(*bnd.Verification))
		if err != nil {
			return nil, fmt.Errorf("the verification of tree %s cannot be imported: %s", tree, oneLine(err.Error()))
		}
		if !parsed.Covers(tree) {
			return nil, fmt.Errorf("the verification in the bundle names the tree %s, not %s: a record for another tree covers nothing", parsed.Tree, tree)
		}
		record = &parsed
	}

	// The runtime key is no part of its own: export hashed the receipt the
	// verification itself carries, and the deposit is those verification
	// bytes. A runtime that disagrees with its record, or rides without
	// one, is evidence nobody sealed.
	if runtimePresent {
		switch {
		case record == nil:
			return nil, errors.New("the bundle carries a runtime receipt without a verification: the receipt travels inside the verification it sealed, and there is none to carry it")
		case record.Runtime == nil:
			return nil, errors.New("the bundle carries a runtime receipt but its verification carries none: refusing to import a receipt nobody sealed into its record")
		}
		sealed, err := verify.RenderRuntimeReceipt(*record.Runtime)
		if err != nil {
			return nil, fmt.Errorf("the runtime receipt of tree %s cannot be imported: %s", tree, oneLine(err.Error()))
		}
		if !bytes.Equal(runtimeCanonical, sealed) {
			return nil, errors.New("the runtime receipt in the bundle does not match the receipt its verification carries: refusing to import evidence that disagrees with itself")
		}
	}

	if bnd.Verdict != nil {
		verdict, err := reviewdomain.Parse([]byte(*bnd.Verdict))
		if err != nil {
			return nil, fmt.Errorf("the verdict of tree %s cannot be imported: %s", tree, oneLine(err.Error()))
		}
		if verdict.Tree != tree {
			return nil, fmt.Errorf("the verdict in the bundle names the tree %s, not %s: a verdict for another tree covers nothing", verdict.Tree, tree)
		}
	}

	_, hasUndone := bnd.Sidecars["undone"]
	_, hasMutated := bnd.Sidecars["mutated"]
	var proofPath, proofName string
	if bnd.Proof != nil {
		parsedProof, err := proof.Parse(*bnd.Proof)
		if err != nil {
			return nil, fmt.Errorf("the proof of tree %s cannot be imported: %s", tree, oneLine(err.Error()))
		}
		if parsedProof.Tree != tree {
			return nil, fmt.Errorf("the proof in the bundle names the tree %s, not %s: a proof for another tree covers nothing", parsedProof.Tree, tree)
		}
		feature, err := featureRecordingTree(files, opts.Dir, tree)
		if err != nil {
			return nil, err
		}
		proofPath = receiverProofPath(opts.Dir, feature)
		proofName = filepath.Base(proofPath)
	} else if hasUndone || hasMutated {
		key := "undone"
		if hasMutated && !hasUndone {
			key = "mutated"
		}
		return nil, fmt.Errorf("the bundle carries a %q sidecar without a proof: beside which placed proof would it land? refusing to import a part with no home here", key)
	}

	var plan []deposit
	storePart := func(part, rel string, data []byte) {
		plan = append(plan, deposit{part: part, target: filepath.Join(root, filepath.FromSlash(rel)), data: data})
	}
	if bnd.Verdict != nil {
		rel, err := reviewdomain.Path(tree)
		if err != nil {
			return nil, fmt.Errorf("the tree %q cannot name a verdict file: %s", tree, oneLine(err.Error()))
		}
		storePart("verdict", rel, []byte(*bnd.Verdict))
	}
	if bnd.Verification != nil {
		rel, err := verifydomain.Path(tree)
		if err != nil {
			return nil, fmt.Errorf("the tree %q cannot name a verification file: %s", tree, oneLine(err.Error()))
		}
		storePart("verification", rel, []byte(*bnd.Verification))
	}
	for _, round := range reviewdomain.Rounds() {
		key := refutedKey(round)
		text, ok := bnd.Sidecars[key]
		if !ok {
			continue
		}
		rel, err := reviewdomain.RefutationPath(tree, round)
		if err != nil {
			return nil, fmt.Errorf("the tree %q cannot name a refutation file: %s", tree, oneLine(err.Error()))
		}
		storePart(key, rel, []byte(text))
	}
	if text, ok := bnd.Sidecars["dismissed"]; ok {
		rel, err := reviewdomain.DismissedPath(tree)
		if err != nil {
			return nil, fmt.Errorf("the tree %q cannot name a dismissals file: %s", tree, oneLine(err.Error()))
		}
		storePart("dismissed", rel, []byte(text))
	}
	if bnd.Proof != nil {
		plan = append(plan, deposit{part: "proof", target: proofPath, data: []byte(*bnd.Proof)})
		base := strings.TrimSuffix(proofName, ".txt")
		if hasUndone {
			plan = append(plan, deposit{part: "undone", target: filepath.Join(filepath.Dir(proofPath), base+".undone.txt"), data: []byte(bnd.Sidecars["undone"])})
		}
		if hasMutated {
			plan = append(plan, deposit{part: "mutated", target: filepath.Join(filepath.Dir(proofPath), base+".mutated.txt"), data: []byte(bnd.Sidecars["mutated"])})
		}
	}
	return plan, nil
}

// checkPartHash names the part whose digest disagrees with the bundle.
func checkPartHash(part string, data []byte, want *string) error {
	if want == nil {
		return fmt.Errorf("the bundle carries a %s part without its sha256: refusing to import evidence nobody hashed", part)
	}
	if *want != hash(data) {
		return fmt.Errorf("the sha256 of the %s part does not match the bundle: refusing to import a part that was altered in transit", part)
	}
	return nil
}

// checkAbsentHash refuses a hash for a part the bundle does not carry: a
// digest without its bytes is a claim about evidence nobody handed over.
func checkAbsentHash(part string, want *string) error {
	if want != nil {
		return fmt.Errorf("the bundle hashes a %s part it does not carry: refusing to import a hash without its part", part)
	}
	return nil
}

// canonicalRuntime renders the bundle's runtime receipt back to the canonical
// bytes export hashed. The object as it sits in the bundle file is indented
// by the bundle itself, so hashing those raw bytes could never match the
// hash export recorded; parsing and re-rendering is the only honest check,
// and it validates the receipt on the way.
func canonicalRuntime(raw json.RawMessage) ([]byte, error) {
	receipt, err := verify.ParseRuntimeReceipt(raw)
	if err != nil {
		return nil, err
	}
	return verify.RenderRuntimeReceipt(receipt)
}

// knownSidecar reports whether a logical sidecar name is one export gathers
// and this clone has a reader path for: a refutation round, the dismissal,
// or a proof side row.
func knownSidecar(key string) bool {
	switch key {
	case "dismissed", "undone", "mutated":
		return true
	}
	_, ok := refutedRound(key)
	return ok
}

// isVerdictBoundSidecar reports whether a part answers the verdict beside
// which it lives: a refutation round or the human dismissal. Proof side
// rows are not verdict answers -they are keyed by tree and the question
// they answered, and the gate reads a row for another tree or question as
// absent- so they keep their own landings.
func isVerdictBoundSidecar(part string) bool {
	return part == "dismissed" || part == "refuted" || strings.HasPrefix(part, "refuted.")
}

// refutedRound reads a refutation's logical name back to its round: the
// first keeps "refuted", the next ones carry their round -the reverse of
// refutedKey, bounded by the rounds the gate reads.
func refutedRound(key string) (int, bool) {
	if key == "refuted" {
		return 1, true
	}
	rest, ok := strings.CutPrefix(key, "refuted.")
	if !ok {
		return 0, false
	}
	round, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	for _, want := range reviewdomain.Rounds() {
		if want == round && refutedKey(round) == key {
			return round, true
		}
	}
	return 0, false
}

// featureRecordingTree finds the receiving feature whose task doc records
// this tree. plan --done writes the tree a step produced as "tree:<hash>" in
// the step's mark when git can read it (committedTree and canonicalMark in
// plan), and records nothing honest otherwise, so only that full spelling
// matches: an abbreviation would place the proof by a guess. Two documents
// recording one tree would name two homes, and the import refuses both.
func featureRecordingTree(files Files, dir, tree string) (*tasks.Document, error) {
	docs, err := tasks.All(files, dir)
	if err != nil {
		return nil, fmt.Errorf("the proof of tree %s has no home here: could not read %s: %s", tree, tasks.Dir, oneLine(err.Error()))
	}
	var found *tasks.Document
	for i := range docs {
		for _, step := range docs[i].Doc.Steps {
			recorded, ok := strings.CutPrefix(strings.TrimSpace(step.Commit), "tree:")
			if !ok || !strings.EqualFold(strings.TrimSpace(recorded), tree) {
				continue
			}
			if found == nil {
				found = &docs[i]
			} else if found.Number != docs[i].Number || found.Slug != docs[i].Slug {
				return nil, fmt.Errorf("the proof of tree %s has no home here: more than one task doc in %s records that tree, and a proof cannot land in two places", tree, tasks.Dir)
			}
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("the proof of tree %s has no home here: no task doc in %s records tree:%s; import it in the clone whose plan closed that tree", tree, tasks.Dir, tree)
	}
	return found, nil
}

// receiverProofPath mirrors check's proofPathFor: proof/NNNN-<slug>.txt from
// the feature's number and slug, the same shape as its task document, so one
// feature has exactly one proof and check finds the imported one where it
// looks for its own. (Check's helper is its own; this mirror keeps the
// derivation in one sentence here rather than importing the whole gate.)
func receiverProofPath(dir string, feature *tasks.Document) string {
	number, slug := 0, "check"
	if feature != nil {
		number, slug = feature.Number, feature.Slug
	}
	name := fmt.Sprintf("%04d-%s.txt", number, slug)
	if feature != nil && number == 0 {
		name = "change-" + slug + ".txt"
	}
	return filepath.Join(dir, proofDir, name)
}

// depositLabel names a deposited file the way a human reads it: relative to
// the worktree when it lives there -the store hangs inside .git, so its
// files read plainly- and as written otherwise.
func depositLabel(dir, target string) string {
	if rel, err := filepath.Rel(dir, target); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(target)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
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
