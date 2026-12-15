package doctor

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/domain/layout"
	reviewdomain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// effectiveReview resolves the review configuration through the same chain
// the gate obeys -clone override, machine global, project file, shipped
// default- so doctor's mode and quorum lines name the layer that actually
// decides instead of reading the project file alone (0495). The middle
// return is false when no home seam can locate the machine file at all
// (no home and no ODACHI_HOME): the caller then keeps its legacy
// project-only reading rather than inventing a layer. A resolution error
// (a corrupt layer) is reported by the caller as that check's problem,
// naming the file -never a silent fall back to project values.
func (r *runner) effectiveReview() (reviewdomain.ResolvedConfig, bool, error) {
	if r.resolvedDone {
		return r.resolved, r.resolvedOK, r.resolvedErr
	}
	r.resolvedDone = true
	if _, err := layout.MachineDir(os.Getenv("ODACHI_HOME"), r.opts.Home); err != nil {
		return reviewdomain.ResolvedConfig{}, false, nil
	}
	resolved, err := reviewapp.ResolvedConfig(r.opts.Dir, reviewFiles{r}, reviewCodec{})
	if err != nil {
		// The cache must remember resolution was available and failed:
		// resolvedOK stays true so later checks report the same corrupt
		// layer instead of falling back to a legacy reading that
		// contradicts the first caller's answer.
		r.resolvedErr = err
		r.resolvedOK = true
		return reviewdomain.ResolvedConfig{}, true, err
	}
	r.resolved, r.resolvedOK = resolved, true
	return resolved, true, nil
}

// reviewFiles adapts doctor's read-only disk port to the layered read the
// resolver asks for. The resolver only ever reads; Write and Backup refuse
// by type, so "doctor never writes" survives the adaptation.
type reviewFiles struct{ r *runner }

func (f reviewFiles) Exists(path string) (bool, error) { return f.r.files.Exists(path) }
func (f reviewFiles) Read(path string) ([]byte, error) { return f.r.files.Read(path) }

func (reviewFiles) Write(string, []byte) error {
	return errors.New("doctor is read-only")
}

func (reviewFiles) Backup(string) (string, error) {
	return "", errors.New("doctor is read-only")
}

// GlobalReviewPath is the machine layer's path through the same seam the
// gate uses: ODACHI_HOME when set, else .odachi under the resolved home.
func (f reviewFiles) GlobalReviewPath() (string, error) {
	dir, err := layout.MachineDir(os.Getenv("ODACHI_HOME"), f.r.opts.Home)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, layout.GlobalReview), nil
}

// CloneReviewPath is this clone's override inside its store, when the
// runner was wired a repository port that can name the common directory.
// Without one there is no clone layer to consult, exactly as a folder
// with no repository has no store.
func (f reviewFiles) CloneReviewPath(dir string) (string, error) {
	if f.r.opts.Git == nil {
		return "", nil
	}
	root, err := store.Root(dir, commonDirOf{f.r.opts.Git})
	if err != nil {
		return "", nil
	}
	return store.Path(root, reviewdomain.CloneOverrideName), nil
}

type commonDirOf struct{ git Git }

func (c commonDirOf) CommonDir(dir string) (string, error) { return c.git.CommonDir(dir) }

// reviewCodec is the format port over the adapter doctor already reads the
// project file through, extended with the layered decoders the resolver
// asks for.
type reviewCodec struct{}

func (reviewCodec) Decode(data []byte) (reviewdomain.ProjectConfig, error) {
	return reviewtoml.Decode(data)
}

func (reviewCodec) Render(config reviewdomain.ProjectConfig) ([]byte, error) {
	return reviewtoml.Render(config)
}

func (reviewCodec) DecodePartial(data []byte) (reviewdomain.PartialConfig, error) {
	return reviewtoml.DecodePartial(data)
}

func (reviewCodec) DecodeGlobal(data []byte) (reviewdomain.PartialConfig, error) {
	return reviewtoml.DecodeGlobal(data)
}

func (reviewCodec) DecodeCloneOverride(data []byte) (bool, error) {
	return reviewtoml.DecodeCloneOverride(data)
}

func (reviewCodec) RenderPartial(partial reviewdomain.PartialConfig, global bool) ([]byte, error) {
	return reviewtoml.RenderPartial(partial, global)
}

func (reviewCodec) RenderGlobal(partial reviewdomain.PartialConfig) ([]byte, error) {
	return reviewtoml.RenderGlobal(partial)
}

func (reviewCodec) RenderCloneOverride(mode string) ([]byte, error) {
	return reviewtoml.RenderCloneOverride(mode)
}
