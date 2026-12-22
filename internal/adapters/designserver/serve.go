package designserver

import (
	"os"
	"path/filepath"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// readInsideDesign reads one file of a design and refuses anything that
// resolves outside it: a symlink inside the design folder can point anywhere,
// and the canvas is not a file browser over the project. Serving and exporting
// ask the same question, so they ask it once.
func (s *Server) readInsideDesign(slug, name string) ([]byte, bool) {
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, filepath.FromSlash(name))
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, false
	}
	root, err := filepath.EvalSymlinks(filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug))
	if err != nil || !strings.HasPrefix(real, root+string(os.PathSeparator)) {
		return nil, false
	}
	raw, err := os.ReadFile(real)
	if err != nil {
		return nil, false
	}
	return raw, true
}

// assetContentType names what a vendored library may be: the types an offline
// artboard can load from its own folder. Anything else is not a library, and the
// route answers as if it did not exist instead of serving bytes with a guess.
func assetContentType(name string) (string, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8", true
	case ".css":
		return "text/css; charset=utf-8", true
	case ".json":
		return "application/json; charset=utf-8", true
	case ".wasm":
		return "application/wasm", true
	default:
		return "", false
	}
}
