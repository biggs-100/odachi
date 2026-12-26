package designserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	domain "github.com/biggs-100/odachi/internal/domain/design"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// maxHandoffBody bounds one handoff decision: a file name and an optional note.
const (
	maxHandoffBody = 8 << 10
	maxHandoffNote = 2000
)

// setHandoff records the human's decision from the canvas: the chosen artboard
// becomes the handoff in status sent, the same state `odachi design handoff`
// writes, and when the design links a feature the decision is logged there too.
// Only the human decision is written; in_progress, implemented and previewUrl
// stay with the agent through the command.
func (s *Server) setHandoff(w http.ResponseWriter, r *http.Request, slug string) {
	if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, maxHandoffBody) {
		return
	}

	var in struct {
		File string `json:"file"`
		Note string `json:"note"`
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		if bodyTooLarge(err) {
			writeTooLarge(w, maxHandoffBody)
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the handoff is not JSON: " + err.Error()})
		return
	}
	if !oneValue(w, dec, maxHandoffBody) {
		return
	}
	file := strings.TrimSpace(in.File)
	note := strings.TrimSpace(in.Note)
	if file == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a handoff needs its artboard"})
		return
	}
	if len(note) > maxHandoffNote {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("a handoff note is at most %d bytes; this one is %d", maxHandoffNote, len(note))})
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
	design := designs[0]
	listed := false
	for _, artboard := range design.Manifest.Artboards {
		if artboard.File == file {
			listed = true
			break
		}
	}
	if !listed {
		names := make([]string, 0, len(design.Manifest.Artboards))
		for _, artboard := range design.Manifest.Artboards {
			names = append(names, artboard.File)
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": file + " is not an artboard of " + slug + ": the artboards are " + strings.Join(names, ", ")})
		return
	}

	feature := strings.TrimSpace(design.Manifest.Feature)
	featurePath := ""
	if feature != "" {
		if !domain.ValidFeatureDoc(feature) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the design links " + feature + ": a feature is a task document under odd/tasks/, a relative .md path"})
			return
		}
		featurePath = filepath.Join(s.opts.Dir, filepath.FromSlash(feature))
		if _, err := os.ReadFile(featurePath); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the design links " + feature + ", and that document cannot be read: " + oneline.Line(err.Error())})
			return
		}
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	handoffs, err := s.readHandoffs(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	entry := handoffs.Handoffs[file]
	if entry.SentAt == "" {
		entry.SentAt = now
	}
	entry.Status = domain.HandoffSent
	entry.UpdatedAt = now
	entry.Feature = feature
	entry.Note = note
	handoffs.Version = domain.Version
	handoffs.Chosen = file
	handoffs.Handoffs[file] = entry
	if err := s.writeHandoffs(slug, handoffs); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if featurePath != "" {
		if err := logHandoffInFeature(featurePath, slug, file, design.Manifest); err != nil {
			s.broadcast("handoffs")
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the handoff is recorded, and the feature document could not be written: " + oneline.Line(err.Error())})
			return
		}
	}
	s.broadcast("handoffs")
	writeJSON(w, http.StatusOK, handoffs)
}

// logHandoffInFeature appends the chosen artboard to the feature document's
// History, with the same wording `odachi design handoff` uses. The previous
// version is backed up first, like the command does.
func logHandoffInFeature(featurePath, slug, file string, manifest domain.Manifest) error {
	raw, err := os.ReadFile(featurePath)
	if err != nil {
		return err
	}
	alternatives := []string{}
	for _, artboard := range manifest.Artboards {
		if artboard.File != file {
			alternatives = append(alternatives, artboard.File)
		}
	}
	text := "design/" + slug + "/" + file + " chosen for this feature"
	if len(alternatives) > 0 {
		text += "; the alternatives are " + strings.Join(alternatives, ", ")
	} else {
		text += "; it is the only artboard"
	}
	doc := taskdoc.Parse(string(raw))
	doc = doc.AppendHistory(fmt.Sprintf("L%d · %q", doc.NextLine(), text))
	if _, err := fsx.Backup(featurePath); err != nil {
		return err
	}
	return fsx.WriteAtomic(featurePath, []byte(doc.Render()), 0o644)
}
