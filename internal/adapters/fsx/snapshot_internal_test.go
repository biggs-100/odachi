package fsx

import (
	"bytes"
	"errors"
	"io/fs"
	"testing"
)

// TestAnIrregularEntryIsNamedByItsReadableTarget: Go does not set ModeSymlink
// for every reparse point -a Windows junction is ModeIrregular- but os.Readlink
// still resolves its target, so it must hash as the link it is; an entry with
// no readable target must stay refused (0516). readlink is injected because
// only Windows can make the real entry, and this test runs on every OS.
func TestAnIrregularEntryIsNamedByItsReadableTarget(t *testing.T) {
	readable := func(string) (string, error) { return `C:\deps\node_modules`, nil }
	irregular := entry{path: `C:\candidate\node_modules`, rel: "node_modules", mode: fs.ModeIrregular}
	symlink := entry{path: `C:\candidate\node_modules`, rel: "node_modules", mode: fs.ModeSymlink}

	var asIrregular, asSymlink bytes.Buffer
	if err := snapshotEntry(&asIrregular, irregular, readable); err != nil {
		t.Fatalf("snapshotEntry(irregular): %v", err)
	}
	if err := snapshotEntry(&asSymlink, symlink, readable); err != nil {
		t.Fatalf("snapshotEntry(symlink): %v", err)
	}
	if asIrregular.String() != asSymlink.String() {
		t.Errorf("a junction and a symlink to one target are not one identity: %q and %q", asIrregular.String(), asSymlink.String())
	}

	noTarget := func(string) (string, error) { return "", errors.New("not a reparse point") }
	if err := snapshotEntry(&bytes.Buffer{}, irregular, noTarget); err == nil {
		t.Error("an entry with no readable target was accepted")
	}
}
