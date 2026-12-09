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

	cases := []struct {
		name     string
		path     string
		contains []string
	}{
		{"the canvas page", "/", []string{"default-src 'none'", "frame-src 'self'", "127.0.0.1:*", "[::1]:*"}},
		{"an artboard", "/artboard/pricing/01-a.html", []string{"default-src 'none'", "connect-src 'none'"}},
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
