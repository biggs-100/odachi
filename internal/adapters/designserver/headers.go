package designserver

// The Content-Security-Policy each served page carries. The sandbox attribute
// on the artboard iframes is one layer; the header is the second, and it
// survives an artboard opened without the canvas around it.
//
// canvasCSP pins the canvas page itself: nothing loads by default, its own
// stylesheet and script load from the same origin ('self', never
// 'unsafe-inline': the page carries no inline code), the API and the reload
// stream stay same-origin, and frame-src admits exactly the two things the page
// frames — the artboards it serves ('self') and the loopback preview Compare
// puts beside them. A page elsewhere still cannot frame the canvas
// (frame-ancestors 'none').
//
// artboardCSP pins agent-written markup: the artboard runs its own inline
// script and style, embeds data: images, and connects nowhere — an artboard
// that needs the network is a page that breaks tomorrow, not a mockup.
const (
	canvasCSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-src 'self' http://127.0.0.1:* http://localhost:* http://[::1]:*; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
	// assetCSP pins a vendored file opened on its own: it is not a document, and
	// navigating to it must not turn it into one.
	assetCSP = "default-src 'none'; base-uri 'none'; form-action 'none'"
)

// artboardCSP is the policy of an artboard and of the system board, which is one
// more artboard the sync wrote. The canvas frames both with sandbox="allow-scripts",
// so the document has an opaque origin and 'self' can never match: the canvas
// origin is named as a host source instead, which CSP matches against the request
// URL. That admits the vendored library served from the design's own vendor folder
// and nothing else, and connect-src stays 'none', so a library can load but cannot
// fetch anything at runtime.
func artboardCSP(host string) string {
	origin := "http://" + host
	return "default-src 'none'; script-src 'unsafe-inline' " + origin + "; style-src 'unsafe-inline' " + origin + "; img-src " + origin + " data:; font-src " + origin + "; connect-src 'none'; base-uri 'none'; form-action 'none'"
}
