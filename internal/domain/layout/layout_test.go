package layout_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/layout"
)

// TestMachineDirRefusesARelativeOdachiHome: a relative override would make
// the global file depend on the folder the command ran from, so the variable
// is refused by name instead of being resolved against an accident.
func TestMachineDirRefusesARelativeOdachiHome(t *testing.T) {
	_, err := layout.MachineDir(filepath.Join("relative", "odachi"), "/home/human")
	if err == nil {
		t.Fatal("MachineDir accepted a relative ODACHI_HOME")
	}
	if !strings.Contains(err.Error(), "ODACHI_HOME") {
		t.Errorf("error = %q, want ODACHI_HOME named", err)
	}
}

// TestMachineDirUsesAnAbsoluteOdachiHomeVerbatim: the override names the
// machine's odachi folder itself, so the global review file is read from it.
func TestMachineDirUsesAnAbsoluteOdachiHomeVerbatim(t *testing.T) {
	want := filepath.Join(t.TempDir(), "odachi")
	got, err := layout.MachineDir(want, "/home/human")
	if err != nil || got != want {
		t.Errorf("MachineDir = %q, %v; want %q", got, err, want)
	}
}

// TestMachineDirDefaultsToDotOdachiUnderHome: unset, the machine folder is
// the one every global default already lives in.
func TestMachineDirDefaultsToDotOdachiUnderHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home", "human")
	got, err := layout.MachineDir("", home)
	if err != nil || got != filepath.Join(home, ".odachi") {
		t.Errorf("MachineDir = %q, %v; want %q", got, err, filepath.Join(home, ".odachi"))
	}
}
