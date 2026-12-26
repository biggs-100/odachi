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
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	domain "github.com/biggs-100/odachi/internal/domain/design"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/store"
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

	design, ok := s.artboardOf(w, slug, file)
	if !ok {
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

	now := time.Now().UTC().Format(domain.TimestampLayout)
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	handoffs, err := s.readHandoffs(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	// The same transition the command uses, in one place.
	handoffs = handoffs.Apply(domain.HandoffDecision{
		File:    file,
		Feature: feature,
		Note:    note,
		Status:  domain.HandoffSent,
		At:      now,
	})
	statePath := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, domain.HandoffsFile)
	if _, err := os.Stat(statePath); err == nil {
		if _, err := s.backupProjectFile(statePath); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not back up handoffs.json before rewriting it: " + oneline.Line(err.Error())})
			return
		}
	}
	if err := s.writeHandoffs(slug, handoffs); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if featurePath != "" {
		if err := s.logHandoffInFeature(featurePath, slug, file, design.Manifest); err != nil {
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
func (s *Server) logHandoffInFeature(featurePath, slug, file string, manifest domain.Manifest) error {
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
	text := domain.HandoffChosenText(slug, file, alternatives)
	doc := taskdoc.Parse(string(raw))
	// A retried handoff POST (or a second click before the badge refreshed)
	// must not append the same History line twice. Only the last entry counts:
	// choosing A, then B, then A again is a new decision and is logged.
	quoted := fmt.Sprintf("%q", text)
	events := doc.Events()
	if len(events) > 0 {
		last := events[len(events)-1]
		if last.Kind == taskdoc.KindNote && last.Text == quoted {
			return nil
		}
	}
	doc = doc.AppendHistory(fmt.Sprintf("L%d · %s", doc.NextLine(), quoted))
	if _, err := s.backupProjectFile(featurePath); err != nil {
		return err
	}
	return fsx.WriteAtomic(featurePath, []byte(doc.Render()), 0o644)
}

// backupProjectFile keeps the previous version of a file the canvas rewrites.
// In a repository it goes under the clone's store (fsx.BackupIn), never into
// the project tree; outside one it falls back to the beside-file backup.
func (s *Server) backupProjectFile(path string) (string, error) {
	if common, err := gitx.CommonDir(s.opts.Dir); err == nil {
		return fsx.BackupIn(s.opts.Dir, filepath.Join(common, store.DirName), path)
	}
	return fsx.Backup(path)
}
