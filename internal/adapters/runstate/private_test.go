package runstate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	domain "github.com/biggs-100/odachi/internal/domain/runstate"
)

func skipUnlessPOSIX(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose POSIX permission bits; the check runs on Linux, macOS and WSL")
	}
}

func TestBeginRefusesAStatusDirectoryWithWiderMode(t *testing.T) {
	skipUnlessPOSIX(t)
	store := filepath.Join(t.TempDir(), "store")
	dir := filepath.Join(store, domain.Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := Begin(Options{Store: store, Purpose: "review", Command: "revisor", PID: 9})
	if !errors.Is(err, fsx.ErrPrivateMode) {
		t.Fatalf("Begin error = %v, want fsx.ErrPrivateMode", err)
	}
	if message := err.Error(); !strings.Contains(message, dir) || !strings.Contains(message, "metadata") {
		t.Fatalf("error %q does not name the path and the WSL metadata option", message)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil || len(entries) != 0 {
		t.Fatalf("leftovers after refusal: %v, %v", entries, readErr)
	}
}

func TestBeginRemovesTheStatusDirectoryItCreatedWhenPrivateModeIsIgnored(t *testing.T) {
	previous := verifyPrivate
	verifyPrivate = func(string, fs.FileMode) error {
		return fmt.Errorf("%w: simulated DrvFS", fsx.ErrPrivateMode)
	}
	t.Cleanup(func() { verifyPrivate = previous })

	store := filepath.Join(t.TempDir(), "store")
	_, err := Begin(Options{Store: store, Purpose: "review", Command: "revisor", PID: 9})
	if !errors.Is(err, fsx.ErrPrivateMode) {
		t.Fatalf("Begin error = %v, want fsx.ErrPrivateMode", err)
	}
	if _, statErr := os.Lstat(store); !os.IsNotExist(statErr) {
		t.Fatalf("store directory left behind: %v", statErr)
	}
}

func TestBeginStoresPrivateStatusOnANormalFilesystem(t *testing.T) {
	skipUnlessPOSIX(t)
	store := filepath.Join(t.TempDir(), "store")
	stop, err := Begin(Options{Store: store, Purpose: "verify", Command: "x", PID: 4242})
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	defer stop()

	dirInfo, err := os.Lstat(filepath.Join(store, domain.Dir))
	if err != nil || dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("status dir mode = %v, %v; want 0700", dirInfo, err)
	}
	fileInfo, err := os.Lstat(filepath.Join(store, domain.Dir, "verify-4242.json"))
	if err != nil || fileInfo.Mode().Perm() != 0o600 {
		t.Fatalf("status file mode = %v, %v; want 0600", fileInfo, err)
	}
}
