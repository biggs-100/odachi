package designserver

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The layout round-trips through its routes: what the canvas saves is what
// the next session reads, version included, and never through the manifest.
func TestTheLayoutIsSavedAndServed(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	body := `{"version":1,"arrangement":"free","positions":{"01-a.html":{"x":120,"y":40},"system":{"x":0,"y":0}}}`
	response, err := http.Post(base+"/api/design/pricing/layout", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST layout: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST layout = %d, want 200", response.StatusCode)
	}

	var served struct {
		Version     int                       `json:"version"`
		Arrangement string                    `json:"arrangement"`
		Positions   map[string]map[string]int `json:"positions"`
	}
	get(t, base+"/api/design/pricing/layout", &served)
	if served.Version != 1 || served.Arrangement != "free" {
		t.Errorf("served layout = %+v, want version 1 free", served)
	}
	if served.Positions["01-a.html"]["x"] != 120 || served.Positions["system"]["y"] != 0 {
		t.Errorf("served positions = %+v, want the saved ones", served.Positions)
	}
	raw, err := os.ReadFile(filepath.Join(root, "design", "pricing", "layout.json"))
	if err != nil {
		t.Fatalf("layout.json: %v", err)
	}
	if !strings.Contains(string(raw), `"version": 1`) {
		t.Errorf("layout.json carries no version:\n%s", raw)
	}
}

// A layout file nobody can parse is not an error that stops the canvas: the
// GET answers the default row layout, and the next valid save replaces the
// broken file instead of preserving its damage forever.
func TestAnUnreadableLayoutNeverStopsTheCanvas(t *testing.T) {
	root := project(t)
	base := canvas(t, root)
	path := filepath.Join(root, "design", "pricing", "layout.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	var served struct {
		Arrangement string `json:"arrangement"`
	}
	get(t, base+"/api/design/pricing/layout", &served)
	if served.Arrangement != "row" {
		t.Errorf("unreadable layout served arrangement %q, want the row default", served.Arrangement)
	}

	body := `{"version":1,"arrangement":"grid","positions":{}}`
	response, err := http.Post(base+"/api/design/pricing/layout", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST layout over broken file: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST layout over broken file = %d, want 200", response.StatusCode)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"grid"`) {
		t.Errorf("the broken file was not replaced:\n%s", raw)
	}
}

// A layout past validation writes nothing: the file on disk keeps the last
// good document, because a refused save that half-writes is a layout nobody
// chose.
func TestAnInvalidLayoutWritesNothing(t *testing.T) {
	root := project(t)
	base := canvas(t, root)
	path := filepath.Join(root, "design", "pricing", "layout.json")
	good := `{"version":1,"arrangement":"row","positions":{}}`
	if err := os.WriteFile(path, []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}

	bad := `{"version":1,"arrangement":"spiral","positions":{}}`
	response, err := http.Post(base+"/api/design/pricing/layout", "application/json", strings.NewReader(bad))
	if err != nil {
		t.Fatalf("POST invalid layout: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("invalid layout = %d, want 400", response.StatusCode)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != good {
		t.Errorf("a refused layout rewrote the file:\n%s", raw)
	}
}

// A layout for a design that does not exist is refused, never materialized:
// the route answers like its siblings (404) instead of creating a folder no
// command lists beside no manifest.
func TestALayoutForAnUnknownDesignIsRefused(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	body := `{"version":1,"arrangement":"grid","positions":{}}`
	response, err := http.Post(base+"/api/design/ghost/layout", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST layout ghost: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("layout for an unknown design = %d, want 404", response.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(root, "design", "ghost", "layout.json")); err == nil {
		t.Error("a refused layout still materialized design/ghost/layout.json")
	}
}

// The matcher answers a measurement with the token that owns the value: an
// exact colour first, the nearest colour when nothing matches, nothing for a
// transparent or unparseable measurement, and the synced font stack as-is.
// Fractional alpha is never exact: rgba(16,16,24,0.5) may be nearest to a
// token, never the token itself.
func TestTheMatcherNamesTheTokenThatOwnsAMeasurement(t *testing.T) {
	root := project(t)
	system := "## Colors\n\n| Token | Value | Source |\n| --- | --- | --- |\n" +
		"| `--bg` | `#101018` | `src/app.css` |\n" +
		"| `--accent` | `#f095c8` | `src/theme.css` |\n" +
		"| `--hsl-red` | `hsl(0, 100%, 50%)` | `src/hsl.css` |\n" +
		"| `--hsl-red-10` | `hsl(0 100% 50% / 0.1)` | `src/hsl.css` |\n" +
		"| `--oklch-teal` | `oklch(0.65 0.1 180)` | `src/oklch.css` |\n" +
		"| `--oklch-pct` | `oklch(70% 20% 90deg)` | `src/oklch.css` |\n\n" +
		"## Typography\n\n| Family | Source |\n| --- | --- |\n" +
		"| `Inter, system-ui` | `src/app.css` |\n"
	if err := os.WriteFile(filepath.Join(root, "design", "system.md"), []byte(system), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	match := func(body string) map[string]any {
		t.Helper()
		response, err := http.Post(base+"/api/system/match", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST match: %v", err)
		}
		defer func() { _ = response.Body.Close() }()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("POST match %s = %d, want 200", body, response.StatusCode)
		}
		var out map[string]any
		if err := json.NewDecoder(response.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	got := match(`{"color":"rgb(240, 149, 200)"}`)
	if c, ok := got["color"].(map[string]any); !ok || c["name"] != "--accent" || c["match"] != "exact" {
		t.Errorf("exact colour = %v, want --accent exact", got["color"])
	}
	got = match(`{"color":"rgb(20, 20, 30)"}`)
	if c, ok := got["color"].(map[string]any); !ok || c["name"] != "--bg" || c["match"] != "nearest" {
		t.Errorf("nearest colour = %v, want --bg nearest", got["color"])
	}
	got = match(`{"color":"transparent"}`)
	if got["color"] != nil {
		t.Errorf("transparent colour match = %v, want none", got["color"])
	}
	got = match(`{"background":"rgba(0, 0, 0, 0)"}`)
	if got["background"] != nil {
		t.Errorf("transparent background match = %v, want none", got["background"])
	}
	got = match(`{"background":"rgba(16, 16, 24, 0.5)"}`)
	if b, ok := got["background"].(map[string]any); !ok || b["name"] != "--bg" || b["match"] != "nearest" {
		t.Errorf("fractional-alpha background = %v, want --bg nearest (never exact)", got["background"])
	}

	// HSL token matches its rgb exactly: hsl(0, 100%, 50%) is rgb(255, 0, 0).
	got = match(`{"color":"rgb(255, 0, 0)"}`)
	if c, ok := got["color"].(map[string]any); !ok || c["name"] != "--hsl-red" || c["match"] != "exact" {
		t.Errorf("hsl token vs rgb(255, 0, 0) = %v, want --hsl-red exact", got["color"])
	}

	// OKLCH token matches its rgb exactly: oklch(0.65 0.1 180) converts to
	// rgb(56, 163, 145) (the CSS Color 4 Ottosson matrix, in gamut).
	got = match(`{"background":"rgb(56, 163, 145)"}`)
	if b, ok := got["background"].(map[string]any); !ok || b["name"] != "--oklch-teal" || b["match"] != "exact" {
		t.Errorf("oklch token vs its rgb = %v, want --oklch-teal exact", got["background"])
	}
	// Alpha participates in nearest: the opaque twin is declared FIRST, so
	// only the alpha term in the distance can let the translucent token win
	// for a translucent measurement (RGB distances tie at zero).
	got = match(`{"color":"rgba(255, 0, 0, 0.12)"}`)
	if c, ok := got["color"].(map[string]any); !ok || c["name"] != "--hsl-red-10" || c["match"] != "nearest" {
		t.Errorf("translucent red = %v, want --hsl-red-10 nearest (alpha decides over the opaque twin)", got["color"])
	}
	got = match(`{"color":"rgba(255, 0, 0, 0.5)"}`)
	if c, ok := got["color"].(map[string]any); !ok || c["name"] != "--hsl-red" && c["name"] != "--hsl-red-10" {
		t.Errorf("half-alpha red = %v, want a red token as nearest", got["color"])
	}

	// Percentage chroma (100% = 0.4) and deg hue: oklch(70% 20% 90deg) is
	// L .7, C .08, H 90 — reads or the token is skipped and nearest wins.
	got = match(`{"background":"rgb(178, 157, 99)"}`)
	if b, ok := got["background"].(map[string]any); !ok || b["name"] != "--oklch-pct" || b["match"] != "exact" {
		t.Errorf("oklch percent form = %v, want --oklch-pct exact", got["background"])
	}

	got = match(`{"fontFamily":"Inter, system-ui"}`)
	if f, ok := got["fontFamily"].(map[string]any); !ok || f["family"] != "Inter, system-ui" {
		t.Errorf("font match = %v, want the synced stack Inter, system-ui", got["fontFamily"])
	}
	got = match(`{"fontFamily":"Comic Sans MS, cursive"}`)
	if got["fontFamily"] != nil {
		t.Errorf("unknown font match = %v, want none", got["fontFamily"])
	}
}

// An oversized system.md is unreadable, not absent: the match route answers
// 500 like its sibling tokens route, instead of presenting a partial table
// as "no token matches".
func TestAnOversizedSystemIsUnreadableNotAbsent(t *testing.T) {
	root := project(t)
	big := "## Colors\n\n| Token | Value | Source |\n| --- | --- | --- |\n" +
		"| `--bg` | `#101018` | `src/app.css` |\n" +
		strings.Repeat("<!-- pad -->\n", 90000)
	if err := os.WriteFile(filepath.Join(root, "design", "system.md"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	response, err := http.Post(base+"/api/system/match", "application/json",
		strings.NewReader(`{"color":"rgb(16, 16, 24)"}`))
	if err != nil {
		t.Fatalf("POST match oversized: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusInternalServerError {
		t.Errorf("match over an oversized system = %d, want 500 (unreadable, not no-match)", response.StatusCode)
	}
}

// Export is the artboard as it sits on disk: the file the manifest lists,
// byte for byte, WITHOUT the picker injected for the canvas. The served twin
// carries the injector; this one must not, or the download is not the
// original.
func TestTheExportIsTheOriginalArtboardWithoutTheInspector(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	exported := getText(t, base+"/api/design/pricing/export/01-a.html")
	if strings.Contains(exported, "odachi:pick") {
		t.Errorf("the export carries the injected inspector: %q", exported)
	}
	original, err := os.ReadFile(filepath.Join(root, "design", "pricing", "01-a.html"))
	if err != nil {
		t.Fatal(err)
	}
	if exported != string(original) {
		t.Errorf("export = %q, want the file on disk %q byte for byte", exported, original)
	}
	served := getText(t, base+"/artboard/pricing/01-a.html")
	if !strings.Contains(served, "odachi:pick") {
		t.Errorf("the served artboard lost its picker: %q", served)
	}
}

// The export route takes the same manifest gate as serving: a file the
// manifest does not list is not an artboard, and the export refuses it.
func TestTheExportRefusesAnUnlistedArtboard(t *testing.T) {
	base := canvas(t, project(t))

	response, err := http.Get(base + "/api/design/pricing/export/nope.html")
	if err != nil {
		t.Fatalf("GET export unlisted: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("export of an unlisted artboard = %d, want 404", response.StatusCode)
	}
}

// Every HTML surface the canvas serves carries a Content-Security-Policy: the
// canvas page is 'none' by default with a narrow frame-src for the loopback
// preview Compare needs, and an artboard — agent-written markup inside the
// canvas — may load nothing at all, connect nowhere, and only run its own
// inline script and style.
func TestEveryServedPageCarriesItsContentSecurityPolicy(t *testing.T) {
	root := project(t)
	if err := os.WriteFile(filepath.Join(root, "design", "system.html"), []byte("<!doctype html><h1>Tokens</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := canvas(t, root)

	origin := "http://" + strings.SplitN(strings.TrimPrefix(base, "http://"), "/", 2)[0]

	cases := []struct {
		name     string
		path     string
		contains []string
	}{
		{"the canvas page", "/", []string{"default-src 'none'", "script-src 'self'", "style-src 'self'", "frame-src 'self'", "127.0.0.1:*", "[::1]:*"}},
		{"an artboard", "/artboard/pricing/01-a.html", []string{"default-src 'none'", "connect-src 'none'", "script-src 'unsafe-inline' " + origin}},
		{"the system board", "/system", []string{"default-src 'none'", "connect-src 'none'"}},
	}
	for _, tc := range cases {
		response, err := http.Get(base + tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.name, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", tc.name, response.StatusCode)
		}
		policy := response.Header.Get("Content-Security-Policy")
		if policy == "" {
			t.Errorf("%s carries no Content-Security-Policy", tc.name)
			continue
		}
		for _, want := range tc.contains {
			if !strings.Contains(policy, want) {
				t.Errorf("%s policy %q lacks %q", tc.name, policy, want)
			}
		}
	}
}

// The artboard is framed with sandbox="allow-scripts" and no allow-same-origin
// (internal/assets/design/canvas.html), so its origin is opaque and 'self' can
// never match. The policy must name the canvas origin itself: a host source is
// matched against the request URL, and that is what lets a vendored library load.
func TestTheArtboardPolicyNamesTheCanvasOriginNotSelf(t *testing.T) {
	base := canvas(t, project(t))
	response, err := http.Get(base + "/artboard/pricing/01-a.html")
	if err != nil {
		t.Fatalf("GET the artboard: %v", err)
	}
	_ = response.Body.Close()
	policy := response.Header.Get("Content-Security-Policy")

	if strings.Contains(policy, "'self'") {
		t.Errorf("the artboard policy names 'self', which an opaque origin can never match: %q", policy)
	}
	origin := "http://" + strings.SplitN(strings.TrimPrefix(base, "http://"), "/", 2)[0]
	if !strings.Contains(policy, "script-src 'unsafe-inline' "+origin) {
		t.Errorf("the artboard policy does not name the canvas origin %s: %q", origin, policy)
	}
}

// Resolving changes state like adding does, so it takes the same origin door:
// a page this canvas did not serve cannot resolve a comment just because it
// found the loopback port and the token in an artboard URL.
func TestResolvingACommentRefusesAForeignOrigin(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	body := strings.NewReader(`{"file":"01-a.html","selector":"h1","comment":"Shorter."}`)
	created, err := http.Post(base+"/api/design/pricing/comments", "application/json", body)
	if err != nil {
		t.Fatal(err)
	}
	var comment struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(created.Body).Decode(&comment); err != nil {
		t.Fatal(err)
	}
	_ = created.Body.Close()

	request, err := http.NewRequest(http.MethodPost, base+"/api/design/pricing/comments/"+comment.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Origin", "http://evil.example")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("POST resolve foreign: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("foreign resolve = %d, want 403", response.StatusCode)
	}
}

// Every POST route declares the largest body it will read, beside the routes:
// a body past its cap is refused before a decoder touches it, on the routes
// that decode (show, add comment) and on the one that never reads a body
// (send) alike — the cap belongs to the route, not to the JSON.
func TestAPostBodyPastItsRouteCapIsRefused(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	// show reads a slug and nothing else: 5 KB of slug is past its cap.
	big := `{"slug":"` + strings.Repeat("x", 5<<10) + `"}`
	response, err := http.Post(base+"/api/show", "application/json", strings.NewReader(big))
	if err != nil {
		t.Fatalf("POST show past cap: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("show past its cap = %d, want 413", response.StatusCode)
	}

	// A padded selector past the comment route's cap never becomes a comment
	// on disk: the refusal happens before the file is touched.
	big = `{"file":"01-a.html","selector":"` + strings.Repeat("x", 9<<20) + `","comment":"needs this"}`
	response, err = http.Post(base+"/api/design/pricing/comments", "application/json", strings.NewReader(big))
	if err != nil {
		t.Fatalf("POST comment past cap: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("comment past its cap = %d, want 413", response.StatusCode)
	}
	if raw, err := os.ReadFile(filepath.Join(root, "design", "pricing", "comments.json")); err == nil && strings.Contains(string(raw), "needs this") {
		t.Errorf("a comment past the cap reached the file:\n%s", raw)
	}

	// A chunked body declares no length: the cap must still stop the decoder,
	// not only the header that promised a size.
	chunked := `{"file":"01-a.html","selector":"` + strings.Repeat("x", 9<<20) + `","comment":"chunked"}`
	request, err := http.NewRequest(http.MethodPost, base+"/api/design/pricing/comments", struct{ io.Reader }{strings.NewReader(chunked)})
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("POST chunked comment past cap: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("chunked comment past its cap = %d, want 413", response.StatusCode)
	}

	// send never decodes its body, and its declared cap still answers for it.
	response, err = http.Post(base+"/api/design/pricing/send", "application/json", strings.NewReader(strings.Repeat("x", 5<<10)))
	if err != nil {
		t.Fatalf("POST send past cap: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("send past its cap = %d, want 413", response.StatusCode)
	}
}

// A chunked body whose JSON value ends early is still bounded by its route's
// cap: the tail past the cap must be refused, not ignored because the decoder
// stopped reading. (Found by the verifier's probe, 0466: the decoder reading
// one value never meets the bytes after it.)
func TestAChunkedBodyWithATrailingPastCapTailIsRefused(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	postChunked := func(path, body string) *http.Response {
		t.Helper()
		request, err := http.NewRequest(http.MethodPost, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.ContentLength = -1 // chunked: no length for the pre-check to refuse on
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatalf("POST %s chunked: %v", path, err)
		}
		return response
	}

	// show: a complete slug in the first bytes, 64 KiB of tail past its 4 KiB cap.
	response := postChunked("/api/show", `{"slug":"pricing"}`+strings.Repeat(" ", 64<<10))
	_ = response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("chunked show with a past-cap tail = %d, want 413", response.StatusCode)
	}

	// add comment: a complete small comment, then a tail past the 8 MiB cap.
	response = postChunked("/api/design/pricing/comments",
		`{"file":"01-a.html","comment":"tail probe"}`+strings.Repeat(" ", 9<<20))
	_ = response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("chunked comment with a past-cap tail = %d, want 413", response.StatusCode)
	}
	if raw, err := os.ReadFile(filepath.Join(root, "design", "pricing", "comments.json")); err == nil && strings.Contains(string(raw), "tail probe") {
		t.Errorf("a chunked comment past its cap still reached the file:\n%s", raw)
	}
}

// A comment may carry the screenshot of what the person saw: the canvas sends
// the bytes, the server stores them under .screenshots/ named by the comment
// id, and comments.json carries the path every agent reads. The bytes on disk
// are the bytes sent — a name is never trusted to say what they are.
func TestACommentScreenshotIsStoredWhereAgentsReadIt(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8Xw8AAwMCAO+ip1sAAAAASUVORK5CYII="
	want, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.NewReader(`{"file":"01-a.html","comment":"the button jumps","screenshotData":"` + png + `"}`)
	response, err := http.Post(base+"/api/design/pricing/comments", "application/json", body)
	if err != nil {
		t.Fatalf("POST comment with screenshot: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST comment with screenshot = %d, want 201", response.StatusCode)
	}
	var comment struct {
		ID         string `json:"id"`
		Screenshot string `json:"screenshot"`
	}
	if err := json.NewDecoder(response.Body).Decode(&comment); err != nil {
		t.Fatal(err)
	}
	if want := ".screenshots/" + comment.ID + ".png"; comment.Screenshot != want {
		t.Errorf("screenshot = %q, want %q", comment.Screenshot, want)
	}
	stored, err := os.ReadFile(filepath.Join(root, "design", "pricing", filepath.FromSlash(comment.Screenshot)))
	if err != nil {
		t.Fatalf("stored screenshot: %v", err)
	}
	if string(stored) != string(want) {
		t.Errorf("stored bytes differ from sent bytes: %d bytes on disk, %d sent", len(stored), len(want))
	}
	raw, err := os.ReadFile(filepath.Join(root, "design", "pricing", "comments.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"screenshot": ".screenshots/`) {
		t.Errorf("comments.json does not carry the screenshot path:\n%s", raw)
	}
}

// Bytes that are not an image are refused whole: no file under .screenshots/
// and no comment on disk. A screenshot field is a promise an agent acts on;
// storing whatever arrived would break that promise at read time instead.
func TestANonImageScreenshotIsRefusedAndStoresNothing(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	notImage := base64.StdEncoding.EncodeToString([]byte("definitely not a png"))
	body := strings.NewReader(`{"file":"01-a.html","comment":"bogus shot","screenshotData":"` + notImage + `"}`)
	response, err := http.Post(base+"/api/design/pricing/comments", "application/json", body)
	if err != nil {
		t.Fatalf("POST comment with bogus screenshot: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("bogus screenshot = %d, want 400", response.StatusCode)
	}
	if raw, err := os.ReadFile(filepath.Join(root, "design", "pricing", "comments.json")); err == nil && strings.Contains(string(raw), "bogus shot") {
		t.Errorf("a refused screenshot still left its comment:\n%s", raw)
	}
	entries, err := os.ReadDir(filepath.Join(root, "design", "pricing", ".screenshots"))
	if err == nil && len(entries) > 0 {
		t.Errorf("a refused screenshot left %d file(s) under .screenshots/", len(entries))
	}
}

// The image cap is its own, past the comment route's body cap: a screenshot
// larger than the cap is refused as too large before anything is stored.
func TestAnOversizedScreenshotIsRefusedAndStoresNothing(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	big := make([]byte, 5<<20+1)
	copy(big, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	body := strings.NewReader(`{"file":"01-a.html","comment":"huge shot","screenshotData":"` + base64.StdEncoding.EncodeToString(big) + `"}`)
	response, err := http.Post(base+"/api/design/pricing/comments", "application/json", body)
	if err != nil {
		t.Fatalf("POST comment with oversized screenshot: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized screenshot = %d, want 413", response.StatusCode)
	}
	if raw, err := os.ReadFile(filepath.Join(root, "design", "pricing", "comments.json")); err == nil && strings.Contains(string(raw), "huge shot") {
		t.Errorf("an oversized screenshot still left its comment:\n%s", raw)
	}
	entries, err := os.ReadDir(filepath.Join(root, "design", "pricing", ".screenshots"))
	if err == nil && len(entries) > 0 {
		t.Errorf("an oversized screenshot left %d file(s) under .screenshots/", len(entries))
	}
}

// The comment route's body cap is sized for a base64 screenshot, so it cannot
// be the bound on the text fields: each field refuses past its own cap even
// when the body fits the route, and nothing refused reaches the file.
func TestACommentFieldPastItsOwnCapIsRefused(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	cases := []struct {
		name string
		body string
	}{
		{"file", `{"file":"` + strings.Repeat("f", 513) + `","comment":"field cap probe"}`},
		{"selector", `{"file":"01-a.html","selector":"` + strings.Repeat("s", 2001) + `","comment":"field cap probe"}`},
		{"excerpt", `{"file":"01-a.html","excerpt":"` + strings.Repeat("e", 1001) + `","comment":"field cap probe"}`},
		{"screenshot", `{"file":"01-a.html","screenshot":"` + strings.Repeat("p", 513) + `","comment":"field cap probe"}`},
	}
	for _, tc := range cases {
		response, err := http.Post(base+"/api/design/pricing/comments", "application/json", strings.NewReader(tc.body))
		if err != nil {
			t.Fatalf("POST comment with oversized %s: %v", tc.name, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("oversized %s = %d, want 400", tc.name, response.StatusCode)
		}
	}
	if raw, err := os.ReadFile(filepath.Join(root, "design", "pricing", "comments.json")); err == nil && strings.Contains(string(raw), "field cap probe") {
		t.Errorf("a comment past a field cap still reached the file:\n%s", raw)
	}
}

// The stored extension names the type sniffed from the bytes, for every format
// the canvas picker offers: a jpeg or a webp must not come back refused, nor
// stored under a png name.
func TestAScreenshotExtensionNamesTheSniffedType(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	cases := []struct {
		name string
		raw  []byte
		ext  string
	}{
		{"jpeg", []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0x10, 'J', 'F', 'I', 'F', 0}, ".jpg"},
		{"gif", append([]byte("GIF89a"), []byte{1, 0, 1, 0, 0, 0, 0}...), ".gif"},
		{"webp", []byte("RIFF\x00\x00\x00\x00WEBP\x00\x00\x00\x00"), ".webp"},
	}
	for _, tc := range cases {
		body := strings.NewReader(`{"file":"01-a.html","comment":"a ` + tc.name + ` shot","screenshotData":"` + base64.StdEncoding.EncodeToString(tc.raw) + `"}`)
		response, err := http.Post(base+"/api/design/pricing/comments", "application/json", body)
		if err != nil {
			t.Fatalf("POST %s screenshot: %v", tc.name, err)
		}
		var comment struct {
			Screenshot string `json:"screenshot"`
		}
		decodeErr := json.NewDecoder(response.Body).Decode(&comment)
		_ = response.Body.Close()
		if decodeErr != nil {
			t.Fatalf("decode %s comment: %v", tc.name, decodeErr)
		}
		if response.StatusCode != http.StatusCreated {
			t.Errorf("%s screenshot = %d, want 201", tc.name, response.StatusCode)
			continue
		}
		if !strings.HasSuffix(comment.Screenshot, tc.ext) {
			t.Errorf("%s screenshot stored as %q, want suffix %q", tc.name, comment.Screenshot, tc.ext)
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "design", "pricing", filepath.FromSlash(comment.Screenshot))); err != nil {
			t.Errorf("%s screenshot not on disk: %v", tc.name, err)
		}
	}
}
