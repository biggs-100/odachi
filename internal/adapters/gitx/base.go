package gitx

import (
	"errors"
	"fmt"
	"strings"
)

// FeatureBase is the base a new feature records when its task document is
// written: the commit HEAD points at when there is one, and otherwise the
// empty tree. A repository with no commit is not a feature with no start -
// the empty tree is where it started, and every line in the tree since is
// the feature's own count (0487).
//
// A folder git cannot read answers the Head error: there is no object
// database to write a tree into and no commit to record, and the caller
// reads that as "record nothing", which is what such a folder has always
// meant.
func FeatureBase(root string) (string, error) {
	head, err := Head(root)
	if err == nil {
		return head, nil
	}
	base, baseErr := EmptyTreeBase(root)
	if baseErr != nil {
		return "", err
	}
	if base == "" {
		// EmptyTreeBase answered nothing although Head failed: git read
		// the repository and found a commit the rev-parse just missed,
		// so the honest answer is the failure, not a guessed base.
		return "", err
	}
	return base, nil
}

// EmptyTreeBase answers the base a document that records none may stamp at
// its first plan in a repository with no commit yet (0487): the empty tree,
// written into the object database so a diff can read it. It answers ""
// when a commit already exists -stamping HEAD then would name the
// feature's own first commits as where it started, and stamping the empty
// tree over a project that did start from a commit would count history
// nobody here authored- and the Head error when git cannot read the
// repository at all.
func EmptyTreeBase(root string) (string, error) {
	if _, err := Head(root); err == nil {
		return "", nil
	}
	// Only an unborn HEAD is "no commit yet". symbolic-ref answers whenever
	// HEAD names a branch, with or without a commit behind it -the same
	// distinction Messages draws (0207)- so a folder that is not a
	// repository, or whose HEAD git cannot read, refuses instead of
	// stamping a tree into a database that is not there.
	if _, err := run(root, "symbolic-ref", "-q", "HEAD"); err != nil {
		_, headErr := Head(root)
		return "", headErr
	}
	return ensureEmptyTree(root)
}

// IsEmptyTree reports whether base names this repository's empty tree.
// This is the one recognition every empty-tree path in gitx routes
// through -compareBase, the diff-target substitutions, Messages,
// CommitTrees- so they cannot disagree about a placeholder (0487 sha256
// correction). The caller decides what an empty-tree base means -a
// placeholder to restamp once a commit exists- so the adapter answers in
// the repository's own hash: git's two empty-tree constants (sha1 and
// sha256, diff.go) answer true without asking git, a full sha in either
// format that is neither constant cannot be an empty tree and answers
// false the same way, and any other spelling is compared against the
// sha git computes for this repository (`hash-object -t tree` on empty
// input, no write needed for the comparison; ensureEmptyTree is the
// writing form, used where git must diff against the object). "" and
// garbage answer false.
func IsEmptyTree(root, base string) bool {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		return false
	}
	if trimmed == EmptyTree || trimmed == emptyTreeSHA256 {
		return true
	}
	if isFullHexSHA(trimmed) {
		return false
	}
	computed, err := emptyTreeObject(root, false)
	return err == nil && trimmed == computed
}

// EmptyTreeOf answers this repository's empty tree, written into the
// object database so a later diff can read it: the same computation
// ensureEmptyTree already does, asked directly by a caller that needs
// the placeholder even though commits exist -a correction whose anchor
// is a root commit judged from the empty tree (0488 F1). EmptyTreeBase
// cannot answer that: it stamps only a commit-less repository.
func EmptyTreeOf(root string) (string, error) {
	return ensureEmptyTree(root)
}

// HasRef reports whether a short spelling names an existing ref: a
// branch, a tag, or a remote-tracking ref. A character set cannot tell a
// ref from a sha -a branch named deadbeef is all hex- so the correction
// lane asks the repository before it treats a predecessor's spelling as
// a commit id: a ref resolves to today's tip, the wrong epoch (0488 F2).
// A spelling git cannot read answers false, and the caller's other rules
// still refuse what they cannot anchor.
func HasRef(root, name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	for _, prefix := range []string{"refs/heads/", "refs/tags/", "refs/remotes/"} {
		if _, err := run(root, "show-ref", "--verify", "--quiet", prefix+trimmed); err == nil {
			return true
		}
	}
	if strings.HasPrefix(trimmed, "refs/") {
		if _, err := run(root, "show-ref", "--verify", "--quiet", trimmed); err == nil {
			return true
		}
	}
	return false
}

// RepairedBase answers the commit a stored verdict base judged from, in
// the epoch it judged (0488): a spelling that is no ref and parses as hex
// names one commit in every epoch, so it resolves as a sha; a symbolic
// spelling -"HEAD", a branch name, a pre-fix literal- would resolve to
// today's tip, the wrong epoch, so it anchors instead: the commit that
// landed the verdict's tree is its candidate commit, and the base it
// compared against is that commit's parent. A root anchor judged from the
// empty tree, which answers as-is. The empty tree itself seals
// unchanged. false means no commit can be named: an empty spelling, a sha
// git cannot resolve, or a symbolic base whose tree no commit anchors
// with a readable parent. The review correction lane seals through this
// (0488 T1) and check reads covering through it (0488 T2), so the two
// verbs cannot repair the same literal differently.
func RepairedBase(root, tree, base string) (string, bool) {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		return "", false
	}
	if IsEmptyTree(root, trimmed) {
		return trimmed, true
	}
	if HasRef(root, trimmed) || !IsHexSpelling(trimmed) {
		return anchoredBase(root, tree)
	}
	if isFullHexSHA(trimmed) {
		// A full object name already names its commit in every epoch;
		// resolving it again would only re-ask git what the spelling
		// says, and the covering question downstream verifies the
		// object exists. A short spelling still resolves, so a seal
		// stores the full commit it judged against.
		return trimmed, true
	}
	resolved, err := Resolve(root, trimmed)
	if err != nil || strings.TrimSpace(resolved) == "" {
		return "", false
	}
	return strings.TrimSpace(resolved), true
}

// anchoredBase repairs a symbolic verdict base to the epoch its tree
// judged: the parent of the commit that landed the tree, or the empty
// tree when that commit is the root. A tree no commit carries, or a
// parent git cannot read, answers false - unknown, never a guess at
// today's commit.
func anchoredBase(root, tree string) (string, bool) {
	anchor, err := CommitWithTree(root, tree)
	if err != nil || strings.TrimSpace(anchor) == "" {
		return "", false
	}
	parent, isRoot, err := Parent(root, anchor)
	if err != nil {
		return "", false
	}
	if isRoot {
		empty, err := EmptyTreeOf(root)
		if err != nil || strings.TrimSpace(empty) == "" {
			return "", false
		}
		return strings.TrimSpace(empty), true
	}
	if strings.TrimSpace(parent) == "" {
		return "", false
	}
	return strings.TrimSpace(parent), true
}

// IsHexSpelling reports whether a base spelling is made only of hex
// characters: a sha in full or abbreviated by shape. Shape alone cannot
// tell a sha from an all-hex ref name -the repository can, and
// RepairedBase probes refs (HasRef) before trusting it (0488). This
// package is the one home for spelling classification: RepairedBase
// decides anchor-vs-resolve through it and HasRef, and callers must not
// fork a second copy (0488 correction F8). Four characters is git's
// shortest useful abbreviation; below that a spelling is a name, not a sha.
func IsHexSpelling(s string) bool {
	if len(s) < 4 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

// isFullHexSHA reports whether s has the shape of a full object name in
// either object format git computes here: 40 or 64 hex characters. It is
// only a gate on asking git -a full sha that is neither empty-tree
// constant is some other object in whichever format this repository
// uses, so the comparison can answer without a git process.
func isFullHexSHA(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return true
}

// ErrParentUnreadable marks Parent's third state: the commit object
// names a parent that this repository cannot read -a shallow or partial
// clone's boundary. It is unknown, not a root, and never a sha a caller
// may trust or persist: git cannot diff against an absent object.
var ErrParentUnreadable = errors.New("gitx: the parent commit is not readable in this repository")

// Parent answers the commit commission directly before commit, in the
// three states a restamping caller must keep apart:
//
//   - true root: the commit object has no parent header -("", true, nil);
//   - readable parent: the header names a parent this repository can
//     read as a commit -(sha, false, nil);
//   - unreadable parent: the header is present but the parent object is
//     absent here -("", false, an ErrParentUnreadable).
//
// A commit git cannot read at all is a plain error in every state. The
// header is read from the commit object itself (`git cat-file -p`),
// never from `rev-parse <commit>^`: in a shallow clone git grafts the
// boundary, so resolving ^ fails exactly like a root commit's would and
// the two states collapse. The parent header separates them, and probing
// the parent object (`cat-file -e <parent>^{commit}`) separates a
// readable parent from a present-but-absent one (0487 third correction).
func Parent(root, commit string) (string, bool, error) {
	trimmed := strings.TrimSpace(commit)
	if trimmed == "" {
		return "", false, fmt.Errorf("gitx: no commit to read a parent from")
	}
	resolved, err := run(root, "rev-parse", "--verify", trimmed+"^{commit}")
	if err != nil {
		return "", false, err
	}
	raw, err := run(root, "cat-file", "-p", strings.TrimSpace(resolved))
	if err != nil {
		return "", false, err
	}
	for line := range strings.SplitSeq(raw, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			break
		}
		if parent, ok := strings.CutPrefix(line, "parent "); ok {
			fields := strings.Fields(parent)
			if len(fields) == 0 {
				break
			}
			if _, err := run(root, "cat-file", "-e", fields[0]+"^{commit}"); err != nil {
				return "", false, fmt.Errorf("%w: %s", ErrParentUnreadable, err)
			}
			return fields[0], false, nil
		}
	}
	return "", true, nil
}

// ensureEmptyTree writes git's empty tree into the object database and
// answers the sha git computed for it.
func ensureEmptyTree(root string) (string, error) {
	return emptyTreeObject(root, true)
}

// emptyTreeObject answers the sha git computes for the empty tree, writing
// the object first when write is set. The sha comes from git, not from a
// typed constant, so a repository using a longer hash answers its own
// empty tree; in a sha1 repository the answer is EmptyTree (diff.go), the
// well-known hash of the tree with nothing in it. Writing the object
// matters: a stamped base git cannot diff against would trade "no base"
// for a count that was never taken.
func emptyTreeObject(root string, write bool) (string, error) {
	args := []string{"hash-object", "-t", "tree"}
	if write {
		args = append(args, "-w")
	}
	args = append(args, "--stdin")
	out, err := runInput(root, "", args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
