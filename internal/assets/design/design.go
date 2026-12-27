// Package design bundles the canvas page: its markup, its stylesheet and its
// script, compiled into the binary.
//
// No build step, no CDN, no remote asset -the same rule the artboards follow. A
// canvas that needs the network to draw a local file breaks on a plane. The
// three files travel together because the page loads its stylesheet and script
// from its own origin, which lets the canvas Content-Security-Policy refuse
// inline code.
package design

import _ "embed"

//go:embed canvas.html
var canvas []byte

//go:embed canvas.css
var canvasCSS []byte

//go:embed canvas.js
var canvasJS []byte

//go:embed plugin.ts
var plugin []byte

// Canvas returns the page the server serves at /.
func Canvas() []byte { return canvas }

// CanvasCSS returns the stylesheet the page loads from its own origin.
func CanvasCSS() []byte { return canvasCSS }

// CanvasJS returns the script the page loads from its own origin.
func CanvasJS() []byte { return canvasJS }

// Plugin returns the OpenCode plugin that delivers the canvas queue to the
// session: one file per machine, watched per project.
func Plugin() []byte { return plugin }
