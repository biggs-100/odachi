package designserver

import "net/http"

// The canvas page loads its stylesheet and its script from its own origin, so
// its Content-Security-Policy can refuse inline code (script-src 'self';
// style-src 'self'). Both files are embedded in the binary and served under
// the canvas token like the page itself: no build step, no CDN, no network.
const (
	canvasCSSPath = "/canvas.css"
	canvasJSPath  = "/canvas.js"
)

// canvasCSS serves the canvas stylesheet embedded in the binary.
func (s *Server) canvasCSS(w http.ResponseWriter, r *http.Request) {
	writeCanvasAsset(w, r, canvasCSSPath, "text/css; charset=utf-8", s.opts.CanvasCSS)
}

// canvasJS serves the canvas script embedded in the binary.
func (s *Server) canvasJS(w http.ResponseWriter, r *http.Request) {
	writeCanvasAsset(w, r, canvasJSPath, "text/javascript; charset=utf-8", s.opts.CanvasJS)
}

// writeCanvasAsset answers one embedded canvas asset: the exact path only, its
// content type, nosniff, and no-store so a new binary is never masked by a
// cached old script.
func writeCanvasAsset(w http.ResponseWriter, r *http.Request, path, contentType string, content []byte) {
	if r.URL.Path != path {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(content)
}
