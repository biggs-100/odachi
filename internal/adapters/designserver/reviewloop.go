package designserver

import (
	"net/http"
	"path/filepath"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// reopenComment puts a resolved comment back to open: the human may have
// resolved it by mistake, or the artboard changed and the note applies again.
// Like resolve, it never drops or reorders an entry and keeps every other field.
func (s *Server) reopenComment(w http.ResponseWriter, r *http.Request, slug, id string) {
	applyStateRoute(s, w, r, "comment", "comments", domain.StatusOpen,
		func() (domain.Comments, error) { return s.readComments(slug) },
		func(comments domain.Comments) (domain.Comments, []string) { return comments.Reopen([]string{id}) },
		func(comments domain.Comments) error { return s.writeComments(slug, comments) })
}

// serveScreenshot returns one comment's attached image. Only a bare image name
// from the design's own .screenshots folder is served, and readInsideDesign
// refuses a symlink that resolves outside the design folder.
func (s *Server) serveScreenshot(w http.ResponseWriter, r *http.Request, slug, name string) {
	if !isSlug(slug) || name == "" || name != filepath.Base(name) || strings.HasPrefix(name, ".") {
		http.NotFound(w, r)
		return
	}
	contentType, ok := screenshotContentType(name)
	if !ok {
		http.NotFound(w, r)
		return
	}
	raw, ok := s.readInsideDesign(slug, ".screenshots/"+name)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", assetCSP)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(raw)
}

// screenshotContentType names what a comment screenshot may be: the same
// png/jpeg/webp/gif types decodeScreenshot sniffs from the bytes.
func screenshotContentType(name string) (string, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png":
		return "image/png", true
	case ".jpg", ".jpeg":
		return "image/jpeg", true
	case ".gif":
		return "image/gif", true
	case ".webp":
		return "image/webp", true
	default:
		return "", false
	}
}
