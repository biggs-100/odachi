package check

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// memSeenFiles is the smallest Files double that can hold the seen record:
// bytes in a map, nothing else. It exists so a test inside the package can
// hand recordSeenWarnings the nil record no caller may build over a store
// that already remembers other trees.
type memSeenFiles struct {
	files map[string][]byte
}

func (f *memSeenFiles) Exists(path string) (bool, error) {
	_, ok := f.files[path]
	return ok, nil
}

func (f *memSeenFiles) Read(path string) ([]byte, error) {
	data, ok := f.files[path]
	if !ok {
		return nil, fmt.Errorf("missing file: %s", path)
	}
	return data, nil
}

func (f *memSeenFiles) List(string) ([]string, error) { return nil, nil }

func (f *memSeenFiles) Write(path string, data []byte) error {
	f.files[path] = data
	return nil
}

func (f *memSeenFiles) ModTime(string) (time.Time, error) { return time.Time{}, nil }

func (f *memSeenFiles) Remove(path string) error {
	delete(f.files, path)
	return nil
}

// TestANilSeenRecordNeverErasesOtherTrees: recording with no loaded record
// must reload before merging -never write an empty-based map over the
// store- or every other tree's printed warnings are silently forgotten and
// will repeat.
func TestANilSeenRecordNeverErasesOtherTrees(t *testing.T) {
	const otherTree = "9f2b7c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b"
	files := &memSeenFiles{files: map[string][]byte{}}
	r := &runner{opts: Options{Store: "/store"}, files: files, tree: "4a1c9f7d2e3b5a6c8d9e0f1a2b3c4d5e6f7a8b9c"}
	files.files[r.storeFile(seenWarningsFile)] = []byte(`{"` + otherTree + `":["self-judge"]}`)

	r.recordSeenWarnings(nil, warningSliceSize)

	seen := seenWarnings{}
	if err := json.Unmarshal(files.files[r.storeFile(seenWarningsFile)], &seen); err != nil {
		t.Fatalf("the record after a nil-record write is not readable: %v", err)
	}
	if !seen.has(otherTree, warningSelfJudge) {
		t.Errorf("the nil-record write erased another tree's entry: %v", seen)
	}
	if !seen.has(r.tree, warningSliceSize) || len(strings.Join(seen[r.tree], ",")) == 0 {
		t.Errorf("the nil-record write did not record its own kind: %v", seen)
	}
}
