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
	// CanvasCSS is the stylesheet served at /canvas.css.
	CanvasCSS []byte
	// CanvasJS is the script served at /canvas.js.
	CanvasJS []byte
}

// Server is a canvas over one project. One server serves one project: a second
// project is a second process, because the folder is the address.
type Server struct {
	opts Options

	mu      sync.Mutex
	clients map[chan string]bool
	last    map[string]time.Time
	// seeded is true once the watcher baseline was taken: by the first
	// changed() poll (or a failed first read) or by the first /api/designs
	// answer. A system board already there then is not a change; one created
	// after it is announced.
	seeded bool
	// writeMu serialises the writes to a design's comments, handoffs and parts
	// (create, send, resolve, reopen and the canvas handoff): two clicks at once
	// must not read, append and replace the same file in an order nobody chose.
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
	mux.HandleFunc(canvasCSSPath, s.canvasCSS)
	mux.HandleFunc(canvasJSPath, s.canvasJS)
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
			// The page loads its stylesheet and script relative to its own
			// directory, so the address without the trailing slash redirects
			// to the canonical one instead of breaking those links.
			target := prefix + "/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusTemporaryRedirect)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// page serves the canvas: the markup only, with its stylesheet and script
// embedded and served from the same origin. No build, no CDN, and the same
// instinct the artboards follow.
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
	s.mu.Lock()
	// The page just asked what exists: record the baseline now, so a system
	// board created after this answer (even before the first watcher tick) is
	// announced as new, while one already here is not reported as a change.
	s.seeded = true
	if info, err := os.Stat(filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), "system.html")); err == nil && !info.IsDir() {
		system = "/" + s.token + "/system"
		if _, seen := s.last["system.html"]; !seen {
			s.last["system.html"] = info.ModTime()
		}
	}
	s.mu.Unlock()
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
	case len(parts) == 2 && parts[1] == "handoff" && r.Method == http.MethodPost:
		s.setHandoff(w, r, slug)
	case len(parts) == 2 && parts[1] == "parts" && r.Method == http.MethodPost:
		s.addPart(w, r, slug)
	case len(parts) == 3 && parts[1] == "parts" && parts[2] == "send" && r.Method == http.MethodPost:
		s.sendParts(w, r, slug)
	case len(parts) == 3 && parts[1] == "parts" && r.Method == http.MethodPost:
		s.resolvePart(w, r, slug, parts[2])
	case len(parts) == 4 && parts[1] == "parts" && parts[3] == "reopen" && r.Method == http.MethodPost:
		s.reopenPart(w, r, slug, parts[2])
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

	now := time.Now().UTC().Format(domain.TimestampLayout)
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

	queueError := ""
	if in.Send {
		// Persist first, then queue: a message the plugin delivers for a comment the
		// file never recorded is a comment nobody can apply or resolve.
		last := len(comments.Comments) - 1
		_, queueErr := s.queueOne(
			queueEntry{index: last, id: comment.ID, createdAt: comment.CreatedAt, text: commentQueueText(slug, comment)},
			func(index int, sentAt string) {
				comments.Comments[index].SentAt = &sentAt
				comment.SentAt = &sentAt
			},
			func() {
				comments.Comments[last].SentAt = nil
				comment.SentAt = nil
			},
			func() error { return s.writeComments(slug, comments) },
			now,
		)
		if queueErr != nil {
			queueError = queueErr.Error()
		}
	}
	s.writeMu.Unlock()
	s.broadcast("comments")
	writeJSON(w, http.StatusCreated, commentReply{Comment: comment, QueueError: queueError})
}

// commentReply is what POST /comments answers: the saved comment flat, with the
// queue error named when a session exists but the delivery could not be queued.
type commentReply struct {
	domain.Comment
	QueueError string `json:"queueError,omitempty"`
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

	now := time.Now().UTC().Format(domain.TimestampLayout)
	entries := []queueEntry{}
	for i := range comments.Comments {
		comment := &comments.Comments[i]
		if comment.Status != domain.StatusOpen || comment.SentAt != nil {
			continue
		}
		entries = append(entries, queueEntry{index: i, id: comment.ID, createdAt: comment.CreatedAt, text: commentQueueText(slug, *comment)})
	}
	queued, err := s.queueBatch(entries,
		func(index int, sentAt string) { comments.Comments[index].SentAt = &sentAt },
		func() error { return s.writeComments(slug, comments) },
		now)
	if err != nil {
		var failure *queueFailure
		if errors.As(err, &failure) && failure.stage == queueEnqueue {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the comments were saved but not queued: " + failure.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the comments were not marked sent; nothing was delivered: " + err.Error()})
		return
	}
	s.broadcast("comments")
	writeJSON(w, http.StatusOK, map[string]any{
		"queued":  queued,
		"session": strings.TrimSpace(os.Getenv("OPENCODE_SESSION_ID")) != "",
	})
}

// commentQueueText is what the OpenCode plugin delivers for one comment: the
// artboard, the element and the note, with the screenshot path when one exists.
func commentQueueText(slug string, comment domain.Comment) string {
	text := "Design comment on design/" + slug + "/" + comment.File
	if comment.Selector != "" {
		text += " (" + comment.Selector + ")"
	}
	text += ": " + comment.Comment
	if comment.Screenshot != "" {
		text += "\nScreenshot: design/" + slug + "/" + comment.Screenshot
	}
	return text
}

// enqueue writes one message a plugin can deliver: a file per message in the clone's
// store, so the canvas and the plugin never write the same file. It reports false
// when there is no session to deliver to: the comment or part stays saved, unsent.
func (s *Server) enqueue(id, createdAt, text string) (bool, error) {
	session := strings.TrimSpace(os.Getenv("OPENCODE_SESSION_ID"))
	if session == "" {
		return false, nil
	}
	dir := filepath.Join(s.opts.Dir, ".git", "odachi", "design-queue")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}

	message := struct {
		ID        string `json:"id"`
		SessionID string `json:"sessionID"`
		Text      string `json:"text"`
		CreatedAt string `json:"createdAt"`
	}{
		ID:        id,
		SessionID: session,
		Text:      text,
		CreatedAt: createdAt,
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
	final := filepath.Join(dir, "queue-"+id+".json")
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
	applyStateRoute(s, w, r, "comment", "comments", domain.StatusResolved,
		func() (domain.Comments, error) { return s.readComments(slug) },
		func(comments domain.Comments) (domain.Comments, []string) {
			return comments.Resolve([]string{id}, time.Now().UTC().Format(domain.TimestampLayout))
		},
		func(comments domain.Comments) error { return s.writeComments(slug, comments) })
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

// panelEvent names the SSE event for a design file that is a panel rather than
// an artboard: the comments, handoffs and parts files reload their UI in place.
func panelEvent(name string) string {
	switch name {
	case domain.CommentsFile:
		return "comments"
	case domain.HandoffsFile:
		return "handoffs"
	case domain.PartsFile:
		return "parts"
	default:
		return ""
	}
}

// changed reports what moved since the last look: one artboard, the manifest, or
// the comments, handoffs and parts panels of a design. It keeps the opinion to
// itself and tells the page the name.
func (s *Server) changed() []string {
	root := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir))
	designs, err := os.ReadDir(root)
	if err != nil {
		// A canvas can open before design/ exists: this is still the first
		// look, so a design folder and system board created later are new
		// and must be announced.
		s.mu.Lock()
		s.seeded = true
		s.mu.Unlock()
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	moved := []string{}
	if info, err := os.Stat(filepath.Join(root, "system.html")); err == nil && !info.IsDir() {
		if before, seen := s.last["system.html"]; !seen {
			s.last["system.html"] = info.ModTime()
			// The first look records what is already there; a board created
			// after the canvas opened (for example by `odachi design sync`) is
			// the change to announce.
			if s.seeded {
				moved = append(moved, "system.html")
			}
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
				if event := panelEvent(file.Name()); event != "" {
					moved = append(moved, event)
				}
				continue
			} else if info.ModTime() != before {
				s.last[key] = info.ModTime()
				// The comments, handoffs and parts files are panels, not artboards:
				// the page reloads one of them, and telling it "design.json" would
				// reload a frame.
				if event := panelEvent(file.Name()); event != "" {
					moved = append(moved, event)
				} else {
					moved = append(moved, entry.Name()+"/"+file.Name())
				}
			}
		}
	}
	s.seeded = true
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

// Design is one design as the page reads it: the manifest, the comments file,
// the handoffs, the parts and what happened to each artboard after somebody
// chose it.
type Design struct {
	Slug     string            `json:"slug"`
	Manifest domain.Manifest   `json:"manifest"`
	Comments domain.Comments   `json:"comments"`
	Handoffs domain.Handoffs   `json:"handoffs"`
	Parts    domain.Parts      `json:"parts"`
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
		parts, err := s.readParts(name)
		if err != nil {
			return nil, err
		}
		urls := make(map[string]string, len(manifest.Artboards))
		for _, artboard := range manifest.Artboards {
			urls[artboard.File] = "/" + s.token + "/artboard/" + name + "/" + artboard.File
		}
		out = append(out, Design{Slug: name, Manifest: manifest, Comments: comments, Handoffs: handoffs, Parts: parts, URL: urls})
	}
	return out, nil
}

// artboardOf reads the design and checks that file is one of its manifest
// artboards, answering 404/400 itself when it is not. The handoff route and
// the parts route share this rule.
func (s *Server) artboardOf(w http.ResponseWriter, slug, file string) (Design, bool) {
	designs, err := s.readDesigns(slug)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return Design{}, false
	}
	if len(designs) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no design " + slug})
		return Design{}, false
	}
	design := designs[0]
	for _, artboard := range design.Manifest.Artboards {
		if artboard.File == file {
			return design, true
		}
	}
	names := make([]string, 0, len(design.Manifest.Artboards))
	for _, artboard := range design.Manifest.Artboards {
		names = append(names, artboard.File)
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": file + " is not an artboard of " + slug + ": the artboards are " + strings.Join(names, ", ")})
	return Design{}, false
}

// readDesignFile reads one optional file of a design: false means it does not
// exist or is blank, which every caller treats as its empty state; anything
// else is handed to that file's parser.
func (s *Server) readDesignFile(slug, name string) ([]byte, bool, error) {
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, name)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, false, nil
	}
	return raw, true, nil
}

func (s *Server) readComments(slug string) (domain.Comments, error) {
	raw, ok, err := s.readDesignFile(slug, domain.CommentsFile)
	if err != nil {
		return domain.Comments{}, err
	}
	if !ok {
		return domain.Comments{Version: domain.Version, Comments: []domain.Comment{}}, nil
	}
	return domain.ParseComments(raw)
}

// readHandoffs reads the handoff state; a design that never chose an artboard has no
// file and that is an empty state, not a broken one.
func (s *Server) readHandoffs(slug string) (domain.Handoffs, error) {
	raw, ok, err := s.readDesignFile(slug, domain.HandoffsFile)
	if err != nil {
		return domain.Handoffs{}, err
	}
	if !ok {
		return domain.Handoffs{Version: domain.Version, Handoffs: map[string]domain.Handoff{}}, nil
	}
	return domain.ParseHandoffs(raw)
}

// writeComments replaces the file atomically: a crash mid-write leaves the old one,
// never half of the new one.
func (s *Server) writeComments(slug string, comments domain.Comments) error {
	return s.writeDesignFile(slug, domain.CommentsFile, domain.RenderComments(comments))
}

// writeDesignFile writes one file of a design through a temporary file in the
// same folder and a rename, so a reader never sees half of it.
func (s *Server) writeDesignFile(slug, name string, data []byte) error {
	dir := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug)
	path := filepath.Join(dir, name)

	temp, err := os.CreateTemp(dir, "."+name+".*.tmp")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return os.Rename(tempPath, path)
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
