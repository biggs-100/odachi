package designserver

import (
	"io"
	"net/http"
	"strings"
	"testing"

	assetsdesign "github.com/biggs-100/odachi/internal/assets/design"
)

// canvasWithAssets starts a canvas serving the real embedded page, stylesheet
// and script, and returns its token address without the trailing slash.
func canvasWithAssets(t *testing.T) string {
	t.Helper()
	server := New(Options{
		Dir:       project(t),
		Canvas:    assetsdesign.Canvas(),
		CanvasCSS: assetsdesign.CanvasCSS(),
		CanvasJS:  assetsdesign.CanvasJS(),
	})
	_, url, err := server.Listen(0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	return strings.TrimSuffix(url, "/")
}

// The canvas page, its stylesheet and its script are served same-origin under
// the canvas token, so the page CSP can refuse inline code.
func TestTheCanvasServesItsEmbeddedAssets(t *testing.T) {
	base := canvasWithAssets(t)

	cases := []struct {
		name        string
		path        string
		contentType string
		body        []byte
	}{
		{"the page", "/", "text/html; charset=utf-8", assetsdesign.Canvas()},
		{"the stylesheet", "/canvas.css", "text/css; charset=utf-8", assetsdesign.CanvasCSS()},
		{"the script", "/canvas.js", "text/javascript; charset=utf-8", assetsdesign.CanvasJS()},
	}
	for _, tc := range cases {
		response, err := http.Get(base + tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.name, err)
		}
		body, readErr := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if readErr != nil {
			t.Fatalf("read %s: %v", tc.name, readErr)
		}
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", tc.name, response.StatusCode)
		}
		if got := response.Header.Get("Content-Type"); got != tc.contentType {
			t.Errorf("%s Content-Type = %q, want %q", tc.name, got, tc.contentType)
		}
		if string(body) != string(tc.body) {
			t.Errorf("%s served bytes differ from the embedded asset", tc.name)
		}
	}

	for _, path := range []string{"/canvas.css", "/canvas.js"} {
		response, err := http.Get(base + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = response.Body.Close()
		if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s X-Content-Type-Options = %q, want nosniff", path, got)
		}
		if got := response.Header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s Cache-Control = %q, want no-store", path, got)
		}
	}
}

// The canvas policy names only the same origin for its script and stylesheet:
// inline code and inline styles are refused, and the page asks for both files.
func TestTheCanvasPolicyRefusesInlineCode(t *testing.T) {
	base := canvasWithAssets(t)
	response, err := http.Get(base + "/")
	if err != nil {
		t.Fatalf("GET the canvas page: %v", err)
	}
	page, readErr := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	policy := response.Header.Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "script-src 'self'", "style-src 'self'", "frame-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(policy, want) {
			t.Errorf("canvas policy %q lacks %q", policy, want)
		}
	}
	if strings.Contains(policy, "'unsafe-inline'") {
		t.Errorf("canvas policy still allows inline code: %q", policy)
	}
	for _, want := range []string{`href="canvas.css"`, `src="canvas.js"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("canvas page does not reference %q", want)
		}
	}
}

// The assets live behind the canvas token like every other route, and the
// address without the trailing slash redirects to the canonical one so the
// relative stylesheet and script links resolve.
func TestTheCanvasAssetsNeedTheTokenAndTheCanonicalAddress(t *testing.T) {
	base := canvasWithAssets(t)
	host := strings.SplitN(strings.TrimPrefix(base, "http://"), "/", 2)[0]

	for _, path := range []string{"/canvas.css", "/canvas.js"} {
		response, err := http.Get("http://" + host + path)
		if err != nil {
			t.Fatalf("GET %s without token: %v", path, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusNotFound {
			t.Errorf("%s without token = %d, want 404", path, response.StatusCode)
		}
	}

	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := noRedirect.Get(base + "?design=pricing")
	if err != nil {
		t.Fatalf("GET the address without the trailing slash: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusTemporaryRedirect {
		t.Errorf("address without the trailing slash = %d, want 307", response.StatusCode)
	}
	want := "/" + strings.TrimPrefix(base, "http://"+host+"/") + "/?design=pricing"
	if got := response.Header.Get("Location"); got != want {
		t.Errorf("redirect Location = %q, want %q", got, want)
	}
}
