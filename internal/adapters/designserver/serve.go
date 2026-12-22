package designserver

import (
	"net/http"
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

// writeVendored answers one file of a design's vendor folder with the headers it
// needs, and reports whether its type is one an artboard can load: a type it
// does not know is answered as absent, never served with a guess.
func writeVendored(w http.ResponseWriter, name string, raw []byte) bool {
	contentType, known := assetContentType(name)
	if !known {
		return false
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", assetCSP)
	// The artboard's origin is opaque, so a font it loads is a CORS request whose
	// Origin is "null": only the wildcard satisfies it, and these are the design's
	// own public assets behind the canvas token.
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_, _ = w.Write(raw)
	return true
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
	case ".woff2":
		return "font/woff2", true
	case ".woff":
		return "font/woff", true
	case ".ttf":
		return "font/ttf", true
	case ".otf":
		return "font/otf", true
	default:
		return "", false
	}
}
