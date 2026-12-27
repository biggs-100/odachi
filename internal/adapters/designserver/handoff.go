package designserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	appdesign "github.com/biggs-100/odachi/internal/app/design"
	domain "github.com/biggs-100/odachi/internal/domain/design"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// maxHandoffBody bounds one handoff decision: a file name and an optional note.
const (
	maxHandoffBody = 8 << 10
	maxHandoffNote = 2000
)

// canvasFiles is the design server as the handoff commit's disk port: reads and
// writes are the real files, and a backup goes to the clone store, never into
// the project tree (outside a repository it falls back to a beside-file backup).
type canvasFiles struct{ server *Server }

func (f canvasFiles) List(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

func (f canvasFiles) Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (f canvasFiles) Read(path string) ([]byte, error) { return os.ReadFile(path) }

func (f canvasFiles) Write(path string, data []byte) error { return fsx.WriteAtomic(path, data, 0o644) }

func (f canvasFiles) Backup(path string) (string, error) { return f.server.backupProjectFile(path) }

// setHandoff records the human's decision from the canvas: the chosen artboard
// becomes the handoff in status sent, through the same commit function the
// `odachi design handoff` command uses (state transition, store backup, write
// and the feature document History line). Progress states (in_progress,
// implemented) and previewUrl stay with the agent through the command.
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

	now := time.Now().UTC().Format(domain.TimestampLayout)
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	handoffs, err := s.readHandoffs(slug)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	written, err := appdesign.CommitHandoff(s.opts.Dir, appdesign.HandoffCommit{
		Slug:     slug,
		Manifest: design.Manifest,
		Handoffs: handoffs,
		File:     file,
		Status:   domain.HandoffSent,
		Note:     note,
		At:       now,
	}, canvasFiles{server: s})
	if err != nil {
		var refusal *appdesign.HandoffRefusal
		if errors.As(err, &refusal) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": refusal.Message})
			return
		}
		// The state file may already be written even when logging in the
		// feature failed: tell every open canvas about the persisted change.
		if written.StateWritten {
			s.broadcast("handoffs")
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": oneline.Line(err.Error())})
		return
	}
	s.broadcast("handoffs")
	writeJSON(w, http.StatusOK, written.Handoffs)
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
