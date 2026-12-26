// Package designserver is the canvas: a local HTTP surface over the design folder
// that a person can open in a browser.
//
// It is an adapter and nothing else. It reads the same files the command reads,
// writes the same comments file, and serves the artboards as they are: the folder
// stays the protocol, so a canvas that is closed loses nothing and an agent that
// never opens it loses nothing either.
package designserver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// Options is one canvas: the project it serves, the design it opens first and the
// browser it may open.
type Options struct {
	// Dir is the project root: the server reads design/ under it.
	Dir string
	// Slug is the design the page opens first; empty opens the first one.
	Slug string
	// Canvas is the page served at /.
	Canvas []byte
}

// Server is a canvas over one project. One server serves one project: a second
// project is a second process, because the folder is the address.
type Server struct {
	opts Options

	mu      sync.Mutex
	clients map[chan string]bool
	last    map[string]time.Time
	// writeMu serialises the comment writes: two clicks at once must not read,
	// append and replace the same file in an order nobody chose.
	writeMu sync.Mutex

	http *http.Server
	// host is the address the canvas listens on: the origin a request must carry
	// to be its own. The Host header is the caller's, so it cannot decide.
	host string
	// token is the one secret in the address: every route lives under it, so a
	// web page that finds the loopback port still cannot comment, move or stop a
	// canvas it never opened.
	token string
	done  chan struct{}
	once  sync.Once
}

// New builds the canvas. It reads nothing until it is asked to.
func New(opts Options) *Server {
	return &Server{opts: opts, token: newToken(), clients: map[chan string]bool{}, last: map[string]time.Time{}, done: make(chan struct{})}
}

// Done is closed when the canvas stops, so `open` can block for as long as a person
// is looking at it and return the moment somebody stops it.
func (s *Server) Done() <-chan struct{} { return s.done }

// Token is the secret every route lives under, for the process that records the
// address a person clicks.
func (s *Server) Token() string { return s.token }

// Listen starts the server on a loopback port and returns the address and the URL
// a person clicks. The port is the kernel's choice unless the caller names one.
func (s *Server) Listen(port int) (addr, url string, err error) {
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return "", "", err
	}

	s.http = &http.Server{Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second}
	addr = listener.Addr().String()
	s.host = addr
	url = "http://" + addr + "/" + s.token + "/"
	if slug := strings.TrimSpace(s.opts.Slug); slug != "" {
		url += "?design=" + slug
	}
	go func() { _ = s.http.Serve(listener) }()
	return addr, url, nil
}

// Close stops the server. It never waits for a person to leave: the state file is
// the address, and a canvas nobody can reach is not running.
func (s *Server) Close() error {
	s.once.Do(func() { close(s.done) })
	if s.http == nil {
		return nil
	}
	return s.http.Close()
}

// The body cap each POST route declares, beside the surface it belongs to: a
// route states here the largest body it will read, and bodyWithin refuses
// anything past it before a decoder sees a byte. show carries a slug, a
// comment carries a note (whose text maxCommentLength bounds) and optionally
// a screenshot of at most maxScreenshotBytes in base64, which sizes its cap,
// and the routes that read no body at all declare the same small cap, so the
// table names every POST instead of only the decoding ones.
const (
	maxShowBody    = 4 << 10
	maxCommentBody = 8 << 20
	maxEmptyBody   = 4 << 10
)

// routes is the whole surface: the page, the artboards, the JSON the page reads and
// the stream that tells it to reload. Every route lives under the server's token, and
// a request that does not name this address is refused before it reaches the mux.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.page)
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/designs", s.designs)
	mux.HandleFunc("/api/design/", s.design)
	mux.HandleFunc("/api/events", s.events)
	mux.HandleFunc("/api/show", s.show)
	mux.HandleFunc("/api/stop", s.stop)
	mux.HandleFunc("/artboard/", s.artboard)
	mux.HandleFunc("/system", s.system)
	mux.HandleFunc("/api/system/tokens", s.systemTokens)
	mux.HandleFunc("/api/system/match", s.systemMatch)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.host {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "a canvas answers its own address only"})
			return
		}
		prefix := "/" + s.token
		if !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}
		r.URL.Path = strings.TrimPrefix(r.URL.Path, prefix)
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		mux.ServeHTTP(w, r)
	})
}

// page serves the canvas. It is one file with its script inline: no build, no CDN,
// and the same instinct the artboards follow.
func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", canvasCSP)
	_, _ = w.Write(s.opts.Canvas)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) stop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	if !s.ownPage(w, r) || !bodyWithin(w, r, maxEmptyBody) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopping"})
	go func() {
		time.Sleep(100 * time.Millisecond)
		_ = s.Close()
	}()
}

// show switches the page to one design and tells every open canvas to re-render.
// It is how a second `odachi design open <slug>` refreshes the tab a person
// already has instead of opening another one: the server stays, the page moves.
func (s *Server) show(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, maxShowBody) {
		return
	}

	var in struct {
		Slug string `json:"slug"`
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		if bodyTooLarge(err) {
			writeTooLarge(w, maxShowBody)
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the design is not JSON: " + err.Error()})
		return
	}
	if !oneValue(w, dec, maxShowBody) {
		return
	}
	slug := strings.TrimSpace(in.Slug)
	if slug != "" {
		all, err := s.readDesigns(slug)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if len(all) == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "no design " + slug})
			return
		}
	}

	s.mu.Lock()
	s.opts.Slug = slug
	s.mu.Unlock()
	s.broadcast("show:" + slug)
	writeJSON(w, http.StatusOK, map[string]string{"slug": slug})
}

// designs lists the designs the project keeps, with their artboards and comments.
func (s *Server) designs(w http.ResponseWriter, r *http.Request) {
	all, err := s.readDesigns("")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	system := ""
	if _, err := os.Stat(filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), "system.html")); err == nil {
		system = "/" + s.token + "/system"
	}
	writeJSON(w, http.StatusOK, map[string]any{"designs": all, "system": system})
}

// system serves design/system.html: the project's tokens as a board, shown first on
// the canvas. It is not a design (it has no manifest); it is the system every
// artboard follows.
func (s *Server) system(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), "system.html")
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	root, err := filepath.EvalSymlinks(filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir)))
	if err != nil || !strings.HasPrefix(real, root+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}
	raw, err := os.ReadFile(real)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", artboardCSP(s.host))
	_, _ = w.Write(injectBeforeBody(raw, systemBridge))
}

// design returns one design, or adds and resolves its comments.
func (s *Server) design(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/design/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" || !isSlug(parts[0]) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no design"})
		return
	}
	slug := parts[0]

	switch {
	case len(parts) == 1 && r.Method == http.MethodGet:
		all, err := s.readDesigns(slug)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if len(all) == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "no design " + slug})
			return
		}
		writeJSON(w, http.StatusOK, all[0])
	case len(parts) == 2 && parts[1] == "comments" && r.Method == http.MethodPost:
		s.addComment(w, r, slug)
	case len(parts) == 2 && parts[1] == "send" && r.Method == http.MethodPost:
		s.sendComments(w, r, slug)
	case len(parts) == 3 && parts[1] == "comments" && r.Method == http.MethodPost:
		s.resolveComment(w, r, slug, parts[2])
	case len(parts) == 4 && parts[1] == "comments" && parts[3] == "reopen" && r.Method == http.MethodPost:
		s.reopenComment(w, r, slug, parts[2])
	case len(parts) == 2 && parts[1] == "layout":
		s.designLayout(w, r, slug)
	case len(parts) == 3 && parts[1] == "export" && r.Method == http.MethodGet:
		s.exportArtboard(w, r, slug, parts[2])
	case len(parts) == 3 && parts[1] == "screenshots" && r.Method == http.MethodGet:
		s.serveScreenshot(w, r, slug, parts[2])
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "not here"})
	}
}

// addComment appends one comment to the file the agents read, and never overwrites
// one it cannot parse: a canvas that destroys a person's notes is worse than no
// canvas.
func (s *Server) addComment(w http.ResponseWriter, r *http.Request, slug string) {
	if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, maxCommentBody) {
		return
	}

	var in struct {
		File           string `json:"file"`
		Selector       string `json:"selector"`
		Excerpt        string `json:"excerpt"`
		Comment        string `json:"comment"`
		Screenshot     string `json:"screenshot"`
		ScreenshotData string `json:"screenshotData"`
		Send           bool   `json:"send"`
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		if bodyTooLarge(err) {
			writeTooLarge(w, maxCommentBody)
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the comment is not JSON: " + err.Error()})
		return
	}
	if !oneValue(w, dec, maxCommentBody) {
		return
	}
	if strings.TrimSpace(in.Comment) == "" || strings.TrimSpace(in.File) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a comment needs its artboard and its text"})
		return
	}
	if len(in.Comment) > maxCommentLength {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("a comment is at most %d bytes; this one is %d", maxCommentLength, len(in.Comment))})
		return
	}

	// The route cap is sized for a base64 screenshot, so it cannot bound the
	// text fields: each carries its own cap, past which the comment is refused
	// whole instead of written into the file every agent reads.
	for _, field := range []struct {
		name  string
		value string
		max   int
	}{
		{"file", in.File, 512},
		{"selector", in.Selector, 2000},
		{"excerpt", in.Excerpt, 1000},
		{"screenshot", in.Screenshot, 512},
	} {
		if len(field.value) > field.max {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("the %s is at most %d bytes; this one is %d", field.name, field.max, len(field.value))})
			return
		}
	}

	// The screenshot arrives as bytes from the canvas or as a path an agent
	// already placed: both at once would leave which one is real to argue
	// about, so a comment carries one or the other, never both.
	var shot *screenshotBytes
	if in.ScreenshotData != "" {
		if in.Screenshot != "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a comment carries the screenshot path or its bytes, never both"})
			return
		}
		decoded, err := decodeScreenshot(in.ScreenshotData)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, errScreenshotTooLarge) {
				status = http.StatusRequestEntityTooLarge
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		shot = &decoded
	}

	s.writeMu.Lock()

	comments, err := s.readComments(slug)
	if err != nil {
		s.writeMu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	id := newID()
	screenshot := in.Screenshot
	shotPath := ""
	if shot != nil {
		stored, absolute, err := s.storeScreenshot(slug, id, *shot)
		if err != nil {
			s.writeMu.Unlock()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		screenshot = stored
		shotPath = absolute
	}
	comment := domain.Comment{
		ID:         id,
		File:       in.File,
		Selector:   in.Selector,
		Excerpt:    in.Excerpt,
		Comment:    in.Comment,
		Screenshot: screenshot,
		CreatedAt:  now,
		Status:     domain.StatusOpen,
	}
	comments.Comments = append(comments.Comments, comment)
	if err := s.writeComments(slug, comments); err != nil {
		// The comment was not saved, so its screenshot must not stay behind
		// as an orphan nobody points at.
		if shotPath != "" {
			_ = os.Remove(shotPath)
		}
		s.writeMu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if in.Send {
		// Persist first, then queue: a message the plugin delivers for a comment the
		// file never recorded is a comment nobody can apply or resolve.
		if queued, err := s.enqueue(slug, comment); err == nil && queued {
			comment.SentAt = &now
			comments.Comments[len(comments.Comments)-1].SentAt = &now
			if err := s.writeComments(slug, comments); err != nil {
				// The comment is saved; the message goes too, so an unsent note is not
				// delivered twice. A failed removal is the next session's queue.
				s.dequeue(comment.ID)
				comment.SentAt = nil
			}
		}
	}
	s.writeMu.Unlock()
	s.broadcast("comments")
	writeJSON(w, http.StatusCreated, comment)
}

// sendComments queues every open comment nobody sent yet: the Collect mode saves
// notes without waking the agent, and "Send all" sends the batch in one message per
// comment. A canvas with no session behind it queues nothing and says so.
func (s *Server) sendComments(w http.ResponseWriter, r *http.Request, slug string) {
	if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, maxEmptyBody) {
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	comments, err := s.readComments(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	queued := 0
	queuedIDs := []string{}
	for i := range comments.Comments {
		comment := &comments.Comments[i]
		if comment.Status != domain.StatusOpen || comment.SentAt != nil {
			continue
		}
		sent, err := s.enqueue(slug, *comment)
		if err != nil {
			for _, id := range queuedIDs {
				s.dequeue(id)
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the comments were saved but not queued: " + err.Error()})
			return
		}
		if sent {
			comment.SentAt = &now
			queued++
			queuedIDs = append(queuedIDs, comment.ID)
		}
	}
	if len(queuedIDs) > 0 {
		if err := s.writeComments(slug, comments); err != nil {
			// Nothing was marked sent, so nothing may be delivered: remove the
			// messages this pass queued, and let the human send again.
			for _, id := range queuedIDs {
				s.dequeue(id)
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the comments were not marked sent; nothing was delivered: " + err.Error()})
			return
		}
	}
	s.broadcast("comments")
	writeJSON(w, http.StatusOK, map[string]any{
		"queued":  queued,
		"session": strings.TrimSpace(os.Getenv("OPENCODE_SESSION_ID")) != "",
	})
}

// enqueue writes one message a plugin can deliver: a file per message in the clone's
// store, so the canvas and the plugin never write the same file. It reports false
// when there is no session to deliver to: the comment stays saved, unsent.
func (s *Server) enqueue(slug string, comment domain.Comment) (bool, error) {
	session := strings.TrimSpace(os.Getenv("OPENCODE_SESSION_ID"))
	if session == "" {
		return false, nil
	}
	dir := filepath.Join(s.opts.Dir, ".git", "odachi", "design-queue")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}

	text := "Design comment on design/" + slug + "/" + comment.File
	if comment.Selector != "" {
		text += " (" + comment.Selector + ")"
	}
	text += ": " + comment.Comment
	if comment.Screenshot != "" {
		text += "\nScreenshot: design/" + slug + "/" + comment.Screenshot
	}

	message := struct {
		ID        string `json:"id"`
		SessionID string `json:"sessionID"`
		Text      string `json:"text"`
		CreatedAt string `json:"createdAt"`
	}{
		ID:        comment.ID,
		SessionID: session,
		Text:      text,
		CreatedAt: comment.CreatedAt,
	}
	data, err := json.MarshalIndent(message, "", "  ")
	if err != nil {
		return false, err
	}

	temp, err := os.CreateTemp(dir, ".queue-*")
	if err != nil {
		return false, err
	}
	name := temp.Name()
	if _, err := temp.Write(append(data, '\n')); err != nil {
		_ = temp.Close()
		_ = os.Remove(name)
		return false, err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(name)
		return false, err
	}
	final := filepath.Join(dir, "queue-"+comment.ID+".json")
	if err := os.Rename(name, final); err != nil {
		_ = os.Remove(name)
		return false, err
	}
	return true, nil
}

// dequeue removes a message this pass queued but could not mark sent. It is best
// effort: a file left behind is the next session's problem, not a duplicate note
// the human did not ask for.
func (s *Server) dequeue(id string) {
	_ = os.Remove(filepath.Join(s.opts.Dir, ".git", "odachi", "design-queue", "queue-"+id+".json"))
}

func (s *Server) resolveComment(w http.ResponseWriter, r *http.Request, slug, id string) {
	if !s.ownPage(w, r) || !bodyWithin(w, r, maxEmptyBody) {
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	comments, err := s.readComments(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	grown, missing := comments.Resolve([]string{id}, time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
	if len(missing) > 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no comment " + id})
		return
	}
	if err := s.writeComments(slug, grown); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.broadcast("comments")
	writeJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}

// artboard serves one HTML file of one design, or one file of its vendor
// folder. Only a file the manifest lists, or a library under vendor/, is
// served: the canvas is not a file browser over the project.
func (s *Server) artboard(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/artboard/")
	parts := strings.SplitN(strings.Trim(rest, "/"), "/", 2)
	if len(parts) != 2 || !isSlug(parts[0]) || parts[1] == "" {
		http.NotFound(w, r)
		return
	}
	name := parts[1]
	vendored := strings.HasPrefix(name, "vendor/")
	if vendored {
		name = strings.TrimPrefix(name, "vendor/")
	}
	if name == "" || name != filepath.Base(name) {
		http.NotFound(w, r)
		return
	}

	all, err := s.readDesigns(parts[0])
	if err != nil || len(all) == 0 {
		http.NotFound(w, r)
		return
	}
	listed := false
	for _, artboard := range all[0].Manifest.Artboards {
		if artboard.File == parts[1] {
			listed = true
			break
		}
	}
	if !listed && !vendored {
		http.NotFound(w, r)
		return
	}

	raw, ok := s.readInsideDesign(parts[0], parts[1])
	if !ok {
		http.NotFound(w, r)
		return
	}
	if vendored {
		if !writeVendored(w, name, raw) {
			http.NotFound(w, r)
		}
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", artboardCSP(s.host))
	_, _ = w.Write(injectInspector(raw))
}

// exportArtboard downloads one listed artboard exactly as it sits on disk:
// no injected picker, served as an attachment with its own name. The gate is
// serving's gate — manifest-listed, confined to its design folder — because
// the export is one read of the same file, minus the injection.
func (s *Server) exportArtboard(w http.ResponseWriter, r *http.Request, slug, file string) {
	if !isSlug(slug) || file == "" || file != filepath.Base(file) {
		http.NotFound(w, r)
		return
	}
	all, err := s.readDesigns(slug)
	if err != nil || len(all) == 0 {
		http.NotFound(w, r)
		return
	}
	listed := false
	for _, artboard := range all[0].Manifest.Artboards {
		if artboard.File == file {
			listed = true
			break
		}
	}
	if !listed {
		http.NotFound(w, r)
		return
	}
	raw, ok := s.readInsideDesign(slug, file)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", file))
	_, _ = w.Write(raw)
}

// events is the live reload: one line per change, and the page decides what to
// reload. It polls the folder instead of watching it, so the binary needs no
// dependency and the behaviour is the same on every OS.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan string, 8)
	s.mu.Lock()
	s.clients[ch] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, ch)
		s.mu.Unlock()
	}()

	ticker := time.NewTicker(700 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case what := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", what)
			flusher.Flush()
		case <-ticker.C:
			if changed := s.changed(); len(changed) > 0 {
				_, _ = fmt.Fprintf(w, "data: %s\n\n", strings.Join(changed, ","))
				flusher.Flush()
			}
		}
	}
}

// changed reports what moved since the last look: one artboard, or the manifest and
// comments of a design. It keeps the opinion to itself and tells the page the name.
func (s *Server) changed() []string {
	root := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir))
	designs, err := os.ReadDir(root)
	if err != nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	moved := []string{}
	if info, err := os.Stat(filepath.Join(root, "system.html")); err == nil && !info.IsDir() {
		if before, seen := s.last["system.html"]; !seen {
			// A system board created after the canvas opened is a change too:
			// `odachi design sync` can write it at any time.
			s.last["system.html"] = info.ModTime()
			moved = append(moved, "system.html")
		} else if info.ModTime() != before {
			s.last["system.html"] = info.ModTime()
			moved = append(moved, "system.html")
		}
	}
	for _, entry := range designs {
		if !entry.IsDir() || !isSlug(entry.Name()) {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, file := range files {
			if file.IsDir() {
				continue
			}
			info, err := file.Info()
			if err != nil {
				continue
			}
			key := entry.Name() + "/" + file.Name()
			if before, seen := s.last[key]; !seen {
				s.last[key] = info.ModTime()
				// A panel that appears for the first time is a change too: the
				// handoff file is created after the canvas is already open.
				switch file.Name() {
				case domain.CommentsFile:
					moved = append(moved, "comments")
				case domain.HandoffsFile:
					moved = append(moved, "handoffs")
				}
				continue
			} else if info.ModTime() != before {
				s.last[key] = info.ModTime()
				// The comments and handoffs files are panels, not artboards: the
				// page reloads one or the other, and telling it "design.json"
				// would reload a frame.
				switch file.Name() {
				case domain.CommentsFile:
					moved = append(moved, "comments")
				case domain.HandoffsFile:
					moved = append(moved, "handoffs")
				default:
					moved = append(moved, entry.Name()+"/"+file.Name())
				}
			}
		}
	}
	return moved
}

func (s *Server) broadcast(what string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.clients {
		select {
		case ch <- what:
		default:
		}
	}
}

// Design is one design as the page reads it: the manifest, the comments file and
// what happened to each artboard after somebody chose it.
type Design struct {
	Slug     string            `json:"slug"`
	Manifest domain.Manifest   `json:"manifest"`
	Comments domain.Comments   `json:"comments"`
	Handoffs domain.Handoffs   `json:"handoffs"`
	URL      map[string]string `json:"urls"`
}

func (s *Server) readDesigns(slug string) ([]Design, error) {
	root := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir))
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return []Design{}, nil
		}
		return nil, err
	}

	names := []string{}
	for _, entry := range entries {
		if entry.IsDir() && isSlug(entry.Name()) && (slug == "" || entry.Name() == slug) {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	out := make([]Design, 0, len(names))
	for _, name := range names {
		dir := filepath.Join(root, name)
		manifestRaw, err := os.ReadFile(filepath.Join(dir, domain.ManifestFile))
		if err != nil {
			continue
		}
		manifest, err := domain.ParseManifest(manifestRaw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		comments, err := s.readComments(name)
		if err != nil {
			return nil, err
		}
		handoffs, err := s.readHandoffs(name)
		if err != nil {
			return nil, err
		}
		urls := make(map[string]string, len(manifest.Artboards))
		for _, artboard := range manifest.Artboards {
			urls[artboard.File] = "/" + s.token + "/artboard/" + name + "/" + artboard.File
		}
		out = append(out, Design{Slug: name, Manifest: manifest, Comments: comments, Handoffs: handoffs, URL: urls})
	}
	return out, nil
}

func (s *Server) readComments(slug string) (domain.Comments, error) {
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, domain.CommentsFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.Comments{Version: domain.Version, Comments: []domain.Comment{}}, nil
		}
		return domain.Comments{}, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return domain.Comments{Version: domain.Version, Comments: []domain.Comment{}}, nil
	}
	return domain.ParseComments(raw)
}

// readHandoffs reads the handoff state; a design that never chose an artboard has no
// file and that is an empty state, not a broken one.
func (s *Server) readHandoffs(slug string) (domain.Handoffs, error) {
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, domain.HandoffsFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.Handoffs{Version: domain.Version, Handoffs: map[string]domain.Handoff{}}, nil
		}
		return domain.Handoffs{}, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return domain.Handoffs{Version: domain.Version, Handoffs: map[string]domain.Handoff{}}, nil
	}
	return domain.ParseHandoffs(raw)
}

// writeComments replaces the file atomically: a crash mid-write leaves the old one,
// never half of the new one.
func (s *Server) writeComments(slug string, comments domain.Comments) error {
	dir := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug)
	path := filepath.Join(dir, domain.CommentsFile)
	data := domain.RenderComments(comments)

	temp, err := os.CreateTemp(dir, ".comments-*.json")
	if err != nil {
		return err
	}
	name := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Rename(name, path)
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func isSlug(name string) bool {
	return name != "" && name == filepath.Base(name) && !strings.HasPrefix(name, ".")
}

// newID is the comment identity: eight hex characters, the same shape the skill
// documents, minted without a dependency.
func newID() string {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%08x", time.Now().UnixNano()&0xffffffff)
	}
	return hex.EncodeToString(buf)
}

// maxCommentLength bounds what a page can write into the comments file: a comment is
// a note to an agent, not a document.
const maxCommentLength = 4000

// newToken is the one secret in the canvas address: 128 random bits, so a page that
// finds the loopback port cannot guess the path that reaches the routes.
func newToken() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return newID() + newID() + newID() + newID()
	}
	return hex.EncodeToString(buf)
}

// inspector is the script every artboard receives: a sandboxed page cannot be read
// by the canvas, so the page itself names the element a person clicks, and in
// inspect mode measures it. It stays quiet until the canvas opens comment or
// inspect mode.
const inspector = `<script>(function () {
  "use strict";
  if (window.parent === window) { return; }
  var commenting = false;
  var inspecting = false;
  window.addEventListener("message", function (event) {
    if (event.data && event.data.type === "odachi:comment-mode") { commenting = !!event.data.on; }
    if (event.data && event.data.type === "odachi:inspect-mode") { inspecting = !!event.data.on; }
    if (event.data && event.data.type === "odachi:pins") {
      var pins = [];
      (event.data.pins || []).forEach(function (pin) {
        var node = document.querySelector(pin.selector);
        if (!node) { return; }
        var rect = node.getBoundingClientRect();
        pins.push({ id: pin.id, selector: pin.selector, status: pin.status, x: rect.left + window.scrollX + rect.width / 2, y: rect.top + window.scrollY });
      });
      window.parent.postMessage({ type: "odachi:pins", pins: pins }, "*");
    }
  });
  document.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && event.shiftKey) {
      window.parent.postMessage({ type: "odachi:blur" }, "*");
    }
  });
  function selectorFor(node) {
    var parts = [];
    while (node && node.nodeType === 1 && parts.length < 5) {
      var part = node.tagName.toLowerCase();
      if (node.id) { parts.unshift(part + "#" + node.id); break; }
      var parent = node.parentElement;
      if (parent) {
        var index = 1;
        for (var i = 0; i < parent.children.length; i++) {
          if (parent.children[i] === node) { break; }
          if (parent.children[i].tagName === node.tagName) { index++; }
        }
        part += ":nth-of-type(" + index + ")";
      }
      parts.unshift(part);
      node = parent;
    }
    return parts.join(" > ");
  }
  document.addEventListener("click", function (event) {
    if (inspecting) {
      var style = window.getComputedStyle(event.target);
      event.preventDefault();
      event.stopPropagation();
      window.parent.postMessage({
        type: "odachi:measured",
        selector: selectorFor(event.target),
        color: style.color,
        background: style.backgroundColor,
        fontFamily: style.fontFamily
      }, "*");
      return;
    }
    if (!commenting) { return; }
    event.preventDefault();
    event.stopPropagation();
    window.parent.postMessage({
      type: "odachi:pick",
      selector: selectorFor(event.target),
      excerpt: (event.target.textContent || "").trim().slice(0, 80),
      x: event.clientX,
      y: event.clientY
    }, "*");
  }, true);
})();</script>`

// systemBridge is the one thing the system board needs from the canvas parent:
// Shift+Esc leaves focus. The system board takes no comments, so it gets no
// picker and its clicks stay its own.
const systemBridge = `<script>(function () {
  "use strict";
  window.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && event.shiftKey) {
      window.parent.postMessage({ type: "odachi:blur" }, "*");
    }
  });
})();</script>`

// injectBeforeBody puts a script before the closing body tag, or at the end of a
// document that has none.
func injectBeforeBody(raw []byte, script string) []byte {
	page := string(raw)
	if index := strings.LastIndex(strings.ToLower(page), "</body>"); index >= 0 {
		return []byte(page[:index] + script + page[index:])
	}
	return []byte(page + script)
}

// injectInspector puts the picker before the closing body tag, or at the end of a
// document that has none.
func injectInspector(raw []byte) []byte {
	return injectBeforeBody(raw, inspector)
}

// ownPage refuses a caller this canvas did not serve: a browser sends Origin on a
// cross-origin POST, and a page from the web must not append a comment or stop the
// canvas just because the port answers on loopback.
func (s *Server) ownPage(w http.ResponseWriter, r *http.Request) bool {
	// The address is the one this canvas listens on. When it is not known the
	// request is refused, with or without an Origin: a control whose unknown state
	// trusts the caller is not a control.
	if s.host == "" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "the canvas does not know its own address: the request is refused"})
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host != s.host {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin request refused: the canvas answers only its own page"})
		return false
	}
	return true
}

// jsonOnly refuses a body that is not JSON: a simple text/plain form post needs no
// preflight, and refusing it is what keeps a web page from writing through a canvas
// it never opened.
func (s *Server) jsonOnly(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "the canvas reads application/json only"})
		return false
	}
	return true
}

// bodyWithin refuses a body past the cap its route declares. A declared
// ContentLength past the cap answers at once; the MaxBytesReader then bounds
// what a decoder can meet, chunked or not, so the cap is enforced by the
// reading itself and never by trusting the header.
func bodyWithin(w http.ResponseWriter, r *http.Request, limit int64) bool {
	if r.ContentLength > limit {
		writeTooLarge(w, limit)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	return true
}

func writeTooLarge(w http.ResponseWriter, limit int64) {
	writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": fmt.Sprintf("this route reads at most %d bytes of body; a body past that is refused whole", limit)})
}

// bodyTooLarge reports a decoder that stopped at its route's cap: the refusal
// names the cap, never the decoder's complaint.
func bodyTooLarge(err error) bool {
	var tooLarge *http.MaxBytesError
	return errors.As(err, &tooLarge)
}

// oneValue refuses anything after the first JSON value: a second decode must
// meet EOF. Meeting the cap on the way there is a 413 — the tail exists past
// the limit whether or not it is blank — and a second value or trailing junk
// is a 400. Without this check a decoder that stops at the first value never
// reads the rest, and a chunked body could hide any tail past the cap.
func oneValue(w http.ResponseWriter, dec *json.Decoder, limit int64) bool {
	var extra any
	err := dec.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return true
	}
	if bodyTooLarge(err) {
		writeTooLarge(w, limit)
		return false
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is one JSON value; trailing data is refused"})
	return false
}
