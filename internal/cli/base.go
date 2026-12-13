package cli

import (
	"errors"
	"fmt"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/app/plan"
)

// FeatureBase is the base `odachi start` records in the new task document:
// HEAD's commit, or the empty tree -written into the object database- when
// the repository has no commit yet (0487). Both start lanes read it through
// this one adapter method, so the flags lane and the light lane can never
// disagree about where the feature started.
func (Git) FeatureBase(root string) (string, error) { return gitx.FeatureBase(root) }

// EmptyTreeBase is the stamp `odachi plan` writes on a document that
// records no base: the empty tree when the repository has no commit yet,
// and "" when one exists (0487). Plan asks it only at the first write over
// such a document; start asks FeatureBase instead, because start chooses
// between HEAD and the empty tree while plan only ever stamps the
// placeholder -restamping that placeholder once a commit exists is
// plan's own rule, answered by Head, IsEmptyTree, Parent and the
// CommitWithTree method Git already carries for progress.
func (Git) EmptyTreeBase(root string) (string, error) { return gitx.EmptyTreeBase(root) }

// EmptyTree is this repository's empty-tree placeholder, asked by review's
// correction lane when the commit that landed its predecessor's tree is a
// root: the predecessor judged from the empty tree, and the repository -
// not a constant typed in the caller - says which sha that is here.
func (Git) EmptyTree(root string) (string, error) { return gitx.EmptyTreeOf(root) }

// HasRef is review's correction-lane probe "does this spelling name a
// ref": an all-hex branch is a ref, not a sha, and resolving it would
// seal today's tip as a predecessor's base (0488 F2).
func (Git) HasRef(root, name string) bool { return gitx.HasRef(root, name) }

// IsEmptyTree answers whether a recorded base is this repository's empty
// tree, in the repository's own hash (0487 correction): plan restamps a
// placeholder base, never a real one, and the adapter is what knows which
// spelling the placeholder carries here.
func (Git) IsEmptyTree(root, base string) bool { return gitx.IsEmptyTree(root, base) }

// Parent answers the commit before a commit in plan's three states: a
// true root, a readable parent, or a parent this repository cannot read.
// Gitx's unreadable-parent sentinel is translated to plan's here, at the
// adapter boundary that implements plan's port, so plan never imports
// the git adapter to tell unknown from root (0487 third correction).
func (Git) Parent(root, commit string) (string, bool, error) {
	parent, isRoot, err := gitx.Parent(root, commit)
	if errors.Is(err, gitx.ErrParentUnreadable) {
		return "", false, fmt.Errorf("%w: %v", plan.ErrParentUnreadable, err)
	}
	return parent, isRoot, err
}
