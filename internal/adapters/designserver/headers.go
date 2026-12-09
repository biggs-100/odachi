package designserver

// The Content-Security-Policy each served page carries. The sandbox attribute
// on the artboard iframes is one layer; the header is the second, and it
// survives an artboard opened without the canvas around it.
//
// canvasCSP pins the canvas page itself: nothing loads by default, its own
// inline script and style run, the API and the reload stream stay same-origin,
// and frame-src admits exactly the two things the page frames — the artboards
// it serves ('self') and the loopback preview Compare puts beside them. A
// page elsewhere still cannot frame the canvas (frame-ancestors 'none').
//
// artboardCSP pins agent-written markup: the artboard runs its own inline
// script and style, embeds data: images, and connects nowhere — an artboard
// that needs the network is a page that breaks tomorrow, not a mockup.
const (
	canvasCSP = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-src 'self' http://127.0.0.1:* http://localhost:* http://[::1]:*; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
	// artboardCSP is the policy of an artboard and of the system board, which
	// is one more artboard the sync wrote.
	artboardCSP = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'none'; base-uri 'none'; form-action 'none'"
)
