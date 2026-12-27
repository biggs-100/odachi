package design

import (
	"fmt"
	"path/filepath"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/design"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// HandoffCommit is one handoff decision to persist, from `odachi design handoff`
// or from the canvas's POST /api/design/<slug>/handoff.
type HandoffCommit struct {
	Slug     string
	Manifest domain.Manifest
	Handoffs domain.Handoffs
	File     string
	Status   string
	Preview  string
	Note     string
	At       string
}

// HandoffWritten is what CommitHandoff wrote.
type HandoffWritten struct {
	Handoffs      domain.Handoffs
	StatePath     string
	StateWritten  bool
	Status        string
	Preview       string
	FeaturePath   string
	FeatureLogged bool
}

// HandoffRefusal is a handoff refused because its input is not valid: nothing
// was written.
type HandoffRefusal struct{ Message string }

func (r *HandoffRefusal) Error() string { return r.Message }

// HandoffFiles is the part of the disk port a handoff commit uses: it reads
// and writes files and takes a backup. Files satisfies it, and a caller that
// only commits a handoff declares no more than this.
type HandoffFiles interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
	Write(path string, data []byte) error
	Backup(path string) (string, error)
}

// CommitHandoff records one decision in design/<slug>/handoffs.json, backing up
// the existing file first, and appends the chosen artboard to the linked feature
// document's History with the same sentence the command has always written. A
// retry of the very same decision (the last History line is identical) does not
// add a second line; choosing another artboard and coming back logs the new
// choice. It is the one write path shared by the command and the canvas.
func CommitHandoff(dir string, in HandoffCommit, files HandoffFiles) (HandoffWritten, error) {
	slug := strings.TrimSpace(in.Slug)
	file := strings.TrimSpace(in.File)
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = domain.HandoffSent
	}
	switch status {
	case domain.HandoffSent, domain.HandoffInProgress, domain.HandoffImplemented:
	default:
		return HandoffWritten{}, &HandoffRefusal{fmt.Sprintf("a handoff is %s, %s or %s: %s is none of them", domain.HandoffSent, domain.HandoffInProgress, domain.HandoffImplemented, status)}
	}

	preview := ""
	if strings.TrimSpace(in.Preview) != "" {
		normalized, err := domain.LoopbackURL(in.Preview)
		if err != nil {
			return HandoffWritten{}, &HandoffRefusal{err.Error()}
		}
		preview = normalized
	}

	feature := strings.TrimSpace(in.Manifest.Feature)
	featurePath := ""
	var featureRaw []byte
	if feature != "" {
		if !domain.ValidFeatureDoc(feature) {
			return HandoffWritten{}, &HandoffRefusal{"the design links " + feature + ": a feature is a task document under odd/tasks/, a relative .md path"}
		}
		featurePath = filepath.Join(dir, filepath.FromSlash(feature))
		exists, err := files.Exists(featurePath)
		if err != nil {
			return HandoffWritten{}, &HandoffRefusal{"the design links " + feature + ", and that document cannot be read: " + err.Error()}
		}
		if !exists {
			return HandoffWritten{}, &HandoffRefusal{"the design links " + feature + ", and that document cannot be read"}
		}
		raw, err := files.Read(featurePath)
		if err != nil {
			return HandoffWritten{}, &HandoffRefusal{"the design links " + feature + ", and that document cannot be read: " + err.Error()}
		}
		featureRaw = raw
	}

	handoffs := in.Handoffs.Apply(domain.HandoffDecision{
		File:    file,
		Feature: feature,
		Note:    strings.TrimSpace(in.Note),
		Preview: preview,
		Status:  status,
		At:      in.At,
	})
	statePath := filepath.Join(dir, filepath.FromSlash(domain.Dir), slug, domain.HandoffsFile)
	written := HandoffWritten{Handoffs: handoffs, StatePath: statePath, Status: status, Preview: preview, FeaturePath: featurePath}

	exists, err := files.Exists(statePath)
	if err != nil {
		return written, fmt.Errorf("could not read %s: %w", statePath, err)
	}
	if exists {
		if _, err := files.Backup(statePath); err != nil {
			return written, fmt.Errorf("could not back up %s before rewriting it: %w", statePath, err)
		}
	}
	if err := files.Write(statePath, domain.RenderHandoffs(handoffs)); err != nil {
		return written, fmt.Errorf("could not write %s: %w", statePath, err)
	}
	written.StateWritten = true

	if feature == "" {
		return written, nil
	}
	alternatives := []string{}
	for _, artboard := range in.Manifest.Artboards {
		if artboard.File != file {
			alternatives = append(alternatives, artboard.File)
		}
	}
	quoted := fmt.Sprintf("%q", domain.HandoffChosenText(slug, file, alternatives))
	doc := taskdoc.Parse(string(featureRaw))
	events := doc.Events()
	if len(events) > 0 && events[len(events)-1].Kind == taskdoc.KindNote && events[len(events)-1].Text == quoted {
		return written, nil
	}
	doc = doc.AppendHistory(fmt.Sprintf("L%d · %s", doc.NextLine(), quoted))
	if _, err := files.Backup(featurePath); err != nil {
		return written, fmt.Errorf("the handoff is recorded, and the feature document could not be backed up: %w", err)
	}
	if err := files.Write(featurePath, []byte(doc.Render())); err != nil {
		return written, fmt.Errorf("the handoff is recorded, and the feature document could not be written: %w", err)
	}
	written.FeatureLogged = true
	return written, nil
}
