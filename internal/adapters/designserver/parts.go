package designserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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
		ID       string `json:"id"`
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
	id := strings.TrimSpace(in.ID)
	if id != "" && !isPartID(id) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a part id is 8 hex characters"})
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
	if _, ok := s.artboardOf(w, slug, file); !ok {
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	parts, err := s.readParts(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	// A retried request carries the same id: return the part it created instead
	// of appending a second copy and sending a second message to the agent.
	if id != "" {
		for i := range parts.Parts {
			if parts.Parts[i].ID != id {
				continue
			}
			existing := parts.Parts[i]
			writeJSON(w, http.StatusCreated, partReply{
				Part:    existing,
				Queued:  existing.SentAt != nil,
				Session: strings.TrimSpace(os.Getenv("OPENCODE_SESSION_ID")) != "",
			})
			return
		}
	}
	if id == "" {
		id = newID()
	}
	now := time.Now().UTC().Format(domain.TimestampLayout)
	part := domain.Part{
		ID:        id,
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

	queued := false
	queueError := ""
	session := strings.TrimSpace(os.Getenv("OPENCODE_SESSION_ID")) != ""
	if in.Send && session {
		ok, err := s.enqueue(part.ID, part.CreatedAt, partQueueText(slug, part))
		if err != nil {
			queueError = err.Error()
		} else if ok {
			part.SentAt = &now
			parts.Parts[len(parts.Parts)-1].SentAt = &now
			if err := s.writeParts(slug, parts); err != nil {
				// The part is saved; the message goes too, so an unsent part is not
				// delivered twice. A failed removal is the next session's queue.
				s.dequeue(part.ID)
				part.SentAt = nil
				queueError = err.Error()
			} else {
				queued = true
			}
		}
	}
	s.broadcast("parts")
	writeJSON(w, http.StatusCreated, partReply{Part: part, Queued: queued, Session: session, QueueError: queueError})
}

// partReply is what POST /parts answers: the saved part and whether its message
// was queued, so the canvas can say the truth about delivery instead of
// guessing from an empty sentAt.
type partReply struct {
	Part       domain.Part `json:"part"`
	Queued     bool        `json:"queued"`
	Session    bool        `json:"session"`
	QueueError string      `json:"queueError,omitempty"`
}

// sendParts queues every open part nobody sent yet: the same batch as
// sendComments, so a part saved while the queue was unavailable can be retried.
func (s *Server) sendParts(w http.ResponseWriter, r *http.Request, slug string) {
	if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, maxEmptyBody) {
		return
	}
	designs, err := s.readDesigns(slug)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(designs) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no design " + slug})
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	parts, err := s.readParts(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	now := time.Now().UTC().Format(domain.TimestampLayout)
	queued := 0
	queuedIDs := []string{}
	for i := range parts.Parts {
		part := &parts.Parts[i]
		if part.Status != domain.PartStatusOpen || part.SentAt != nil {
			continue
		}
		sent, err := s.enqueue(part.ID, part.CreatedAt, partQueueText(slug, *part))
		if err != nil {
			for _, id := range queuedIDs {
				s.dequeue(id)
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the parts were saved but not queued: " + err.Error()})
			return
		}
		if sent {
			part.SentAt = &now
			queued++
			queuedIDs = append(queuedIDs, part.ID)
		}
	}
	if len(queuedIDs) > 0 {
		if err := s.writeParts(slug, parts); err != nil {
			// Nothing was marked sent, so nothing may be delivered: remove the
			// messages this pass queued, and let the human send again.
			for _, id := range queuedIDs {
				s.dequeue(id)
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the parts were not marked sent; nothing was delivered: " + err.Error()})
			return
		}
	}
	s.broadcast("parts")
	writeJSON(w, http.StatusOK, map[string]any{
		"queued":  queued,
		"session": strings.TrimSpace(os.Getenv("OPENCODE_SESSION_ID")) != "",
	})
}

// isPartID reports whether a client-supplied part id has the shape newID
// mints: eight lowercase hex characters.
func isPartID(id string) bool {
	if len(id) != 8 {
		return false
	}
	for _, c := range id {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return false
		}
	}
	return true
}

// partQueueText is what the OpenCode plugin delivers for one part.
func partQueueText(slug string, part domain.Part) string {
	return "Design part on design/" + slug + "/" + part.File + " (" + part.Selector + "): " + part.Note
}

func (s *Server) resolvePart(w http.ResponseWriter, r *http.Request, slug, id string) {
	applyStateRoute(s, w, r, "part", "parts", domain.PartStatusResolved,
		func() (domain.Parts, error) { return s.readParts(slug) },
		func(parts domain.Parts) (domain.Parts, []string) {
			return parts.Resolve([]string{id}, time.Now().UTC().Format(domain.TimestampLayout))
		},
		func(parts domain.Parts) error { return s.writeParts(slug, parts) })
}

func (s *Server) reopenPart(w http.ResponseWriter, r *http.Request, slug, id string) {
	applyStateRoute(s, w, r, "part", "parts", domain.PartStatusOpen,
		func() (domain.Parts, error) { return s.readParts(slug) },
		func(parts domain.Parts) (domain.Parts, []string) { return parts.Reopen([]string{id}) },
		func(parts domain.Parts) error { return s.writeParts(slug, parts) })
}

// readParts reads parts.json; a design that never asked for a part has no file
// and that is an empty state, not a broken one.
func (s *Server) readParts(slug string) (domain.Parts, error) {
	raw, ok, err := s.readDesignFile(slug, domain.PartsFile)
	if err != nil {
		return domain.Parts{}, err
	}
	if !ok {
		return domain.Parts{Version: domain.Version, Parts: []domain.Part{}}, nil
	}
	return domain.ParseParts(raw)
}

func (s *Server) writeParts(slug string, parts domain.Parts) error {
	return s.writeDesignFile(slug, domain.PartsFile, domain.RenderParts(parts))
}
