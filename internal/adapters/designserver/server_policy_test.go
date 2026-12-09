package designserver

import (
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
		{"the canvas page", "/", []string{"default-src 'none'", "frame-src 'self'", "127.0.0.1:*"}},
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
	big = `{"file":"01-a.html","selector":"` + strings.Repeat("x", 20<<10) + `","comment":"needs this"}`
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
	chunked := `{"file":"01-a.html","selector":"` + strings.Repeat("x", 20<<10) + `","comment":"chunked"}`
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
