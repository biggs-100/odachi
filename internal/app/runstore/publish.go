package runstore

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// publishSnapshot claims the revision name. The name is the compare-and-swap
// cell: identical bytes mean this command is the one already recorded, and
// different bytes mean another command won the revision.
func publishSnapshot(dir string, id run.RunID, next run.Run, data []byte) error {
	path, err := snapshotPath(dir, next.Revision)
	if err != nil {
		return err
	}
	err = publish(path, data)
	if err == nil {
		return nil
	}
	if !errors.Is(err, fsx.ErrRecordExists) {
		return err
	}
	_, storedData, readErr := readSnapshot(dir, id, next.Revision)
	if readErr != nil {
		return readErr
	}
	if !bytes.Equal(storedData, data) {
		return fmt.Errorf("%w: revision %d already records another command over %d", run.ErrRevisionConflict, next.Revision, next.Revision-1)
	}
	return nil
}

// publishLink records the event after its snapshot. An existing link with the
// same bytes is the same fact; different bytes mean two histories claim one
// revision.
func publishLink(dir string, id run.RunID, sequence run.Revision, data []byte) error {
	path, err := eventPath(dir, sequence)
	if err != nil {
		return err
	}
	err = publish(path, data)
	if err == nil {
		return nil
	}
	if !errors.Is(err, fsx.ErrRecordExists) {
		return err
	}
	existing, _, readErr := readEvent(dir, id, sequence)
	if readErr != nil {
		return readErr
	}
	existingData, err := marshalLink(existing)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	if !bytes.Equal(existingData, data) {
		return fmt.Errorf("%w: event %d already records another link", ErrSnapshotCorrupt, sequence)
	}
	return nil
}

// listRevisions names every record in one directory. A name the layout does not
// produce fails closed, so a foreign file cannot hide beside a revision. The one
// exception is the file fsx stages before linking it: a publisher killed between
// the two leaves a temp name it never published, which is a leftover, not damage.
func listRevisions(dir string) ([]run.Revision, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	revisions := make([]run.Revision, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			return nil, fmt.Errorf("%w: %s is a directory, not a record", ErrSnapshotCorrupt, filepath.Join(dir, entry.Name()))
		}
		if isStagedRecord(entry.Name()) {
			continue
		}
		revision, err := parseRevisionName(entry.Name())
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
		}
		revisions = append(revisions, revision)
	}
	slices.Sort(revisions)
	return revisions, nil
}

// isStagedRecord reports whether name is exactly what fsx stages beside a record:
// a dot, one valid revision name and the ".stage-" token os.CreateTemp appends.
// Only that shape is ignored; every other hidden name still fails closed.
func isStagedRecord(name string) bool {
	rest, ok := strings.CutPrefix(name, ".")
	if !ok {
		return false
	}
	base, suffix, ok := strings.Cut(rest, ".stage-")
	if !ok || !isDecimal(suffix) {
		return false
	}
	_, err := parseRevisionName(base)
	return err == nil
}

// isDecimal reports whether value is a non-empty run of ASCII digits, the shape
// os.CreateTemp gives the staging suffix.
func isDecimal(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
