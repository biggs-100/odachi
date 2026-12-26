package designserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// A part is a small note with a selector, so its route cap is well under a
// comment's (which carries a screenshot); each field still has its own cap.
const (
	maxPartBody     = 16 << 10
	maxPartFile     = 512
	maxPartSelector = 2000
	maxPartExcerpt  = 1000
	maxPartNote     = 4000
)

// addPart appends a partial implementation request from the canvas to
// design/<slug>/parts.json. Like a comment it is saved first and queued second:
// a message for a part the file never recorded is never delivered.
func (s *Server) addPart(w http.ResponseWriter, r *http.Request, slug string) {
	if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, maxPartBody) {
		return
	}

	var in struct {
		File     string `json:"file"`
		Selector string `json:"selector"`
		Excerpt  string `json:"excerpt"`
		Note     string `json:"note"`
		Send     bool   `json:"send"`
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		if bodyTooLarge(err) {
			writeTooLarge(w, maxPartBody)
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the part is not JSON: " + err.Error()})
		return
	}
	if !oneValue(w, dec, maxPartBody) {
		return
	}
	file := strings.TrimSpace(in.File)
	selector := strings.TrimSpace(in.Selector)
	excerpt := strings.TrimSpace(in.Excerpt)
	note := strings.TrimSpace(in.Note)
	if file == "" || selector == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a part needs its artboard and its element"})
		return
	}
	if note == "" {
		note = "Implement only this element."
	}
	for _, field := range []struct {
		name  string
		value string
		max   int
	}{
		{"file", file, maxPartFile},
		{"selector", selector, maxPartSelector},
		{"excerpt", excerpt, maxPartExcerpt},
		{"note", note, maxPartNote},
	} {
		if len(field.value) > field.max {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("the %s is at most %d bytes; this one is %d", field.name, field.max, len(field.value))})
			return
		}
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	parts, err := s.readParts(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	part := domain.Part{
		ID:        newID(),
		File:      file,
		Selector:  selector,
		Excerpt:   excerpt,
		Note:      note,
		CreatedAt: now,
		Status:    domain.PartStatusOpen,
	}
	parts.Version = domain.Version
	parts.Parts = append(parts.Parts, part)
	if err := s.writeParts(slug, parts); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if in.Send {
		if queued, err := s.enqueue(part.ID, part.CreatedAt, partQueueText(slug, part)); err == nil && queued {
			part.SentAt = &now
			parts.Parts[len(parts.Parts)-1].SentAt = &now
			if err := s.writeParts(slug, parts); err != nil {
				// The part is saved; the message goes too, so an unsent part is not
				// delivered twice. A failed removal is the next session's queue.
				s.dequeue(part.ID)
				part.SentAt = nil
			}
		}
	}
	s.broadcast("parts")
	writeJSON(w, http.StatusCreated, part)
}

// partQueueText is what the OpenCode plugin delivers for one part.
func partQueueText(slug string, part domain.Part) string {
	return "Design part on design/" + slug + "/" + part.File + " (" + part.Selector + "): " + part.Note
}

func (s *Server) resolvePart(w http.ResponseWriter, r *http.Request, slug, id string) {
	if !s.ownPage(w, r) || !bodyWithin(w, r, maxEmptyBody) {
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	parts, err := s.readParts(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	updated, missing := parts.Resolve([]string{id}, time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
	if len(missing) > 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no part " + id})
		return
	}
	if err := s.writeParts(slug, updated); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.broadcast("parts")
	writeJSON(w, http.StatusOK, map[string]string{"status": domain.PartStatusResolved})
}

func (s *Server) reopenPart(w http.ResponseWriter, r *http.Request, slug, id string) {
	if !s.ownPage(w, r) || !bodyWithin(w, r, maxEmptyBody) {
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	parts, err := s.readParts(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	updated, missing := parts.Reopen([]string{id})
	if len(missing) > 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no part " + id})
		return
	}
	if err := s.writeParts(slug, updated); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.broadcast("parts")
	writeJSON(w, http.StatusOK, map[string]string{"status": domain.PartStatusOpen})
}

// readParts reads parts.json; a design that never asked for a part has no file
// and that is an empty state, not a broken one.
func (s *Server) readParts(slug string) (domain.Parts, error) {
	path := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, domain.PartsFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.Parts{Version: domain.Version, Parts: []domain.Part{}}, nil
		}
		return domain.Parts{}, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return domain.Parts{Version: domain.Version, Parts: []domain.Part{}}, nil
	}
	return domain.ParseParts(raw)
}

func (s *Server) writeParts(slug string, parts domain.Parts) error {
	return s.writeDesignFile(slug, domain.PartsFile, domain.RenderParts(parts))
}
