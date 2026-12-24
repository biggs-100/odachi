package grant

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	domain "github.com/biggs-100/odachi/internal/domain/grant"
)

func skipUnlessPOSIX(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose POSIX permission bits; the check runs on Linux, macOS and WSL")
	}
}

func TestNewFileStoreRefusesAWorldReadableGrantNamespace(t *testing.T) {
	skipUnlessPOSIX(t)
	root := t.TempDir()
	namespace := filepath.Join(root, namespaceName)
	if err := os.Mkdir(namespace, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(namespace, 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := NewFileStore(root)
	if !errors.Is(err, ErrStorageFailure) || !errors.Is(err, fsx.ErrPrivateMode) {
		t.Fatalf("NewFileStore error = %v, want ErrStorageFailure wrapping fsx.ErrPrivateMode", err)
	}
	if message := err.Error(); !strings.Contains(message, namespace) || !strings.Contains(message, "metadata") {
		t.Fatalf("error %q does not name the path and the WSL metadata option", message)
	}
}

func TestNewFileStoreRefusesANamespaceCreatedWithAnIgnoredMode(t *testing.T) {
	skipUnlessPOSIX(t)
	root := t.TempDir()
	ensure := func(_ context.Context, path string) error {
		if err := os.MkdirAll(path, 0o755); err != nil {
			return err
		}
		return os.Chmod(path, 0o755)
	}

	_, err := newFileStore(root, ensure)
	if !errors.Is(err, ErrStorageFailure) || !errors.Is(err, fsx.ErrPrivateMode) {
		t.Fatalf("newFileStore error = %v, want ErrStorageFailure wrapping fsx.ErrPrivateMode", err)
	}
}

func TestNewFileStoreRemovesTheNamespaceItCreatedWhenPrivateModeIsIgnored(t *testing.T) {
	root := t.TempDir()
	previous := verifyPrivate
	verifyPrivate = func(string, fs.FileMode) error {
		return fmt.Errorf("%w: simulated DrvFS", fsx.ErrPrivateMode)
	}
	t.Cleanup(func() { verifyPrivate = previous })

	_, err := newFileStore(root, ensureDurableDirectory)
	if !errors.Is(err, ErrStorageFailure) || !errors.Is(err, fsx.ErrPrivateMode) {
		t.Fatalf("newFileStore error = %v, want ErrStorageFailure wrapping fsx.ErrPrivateMode", err)
	}
	if _, statErr := os.Lstat(filepath.Join(root, namespaceName)); !os.IsNotExist(statErr) {
		t.Fatalf("grant namespace left behind: %v", statErr)
	}
}

func TestPublishRecordRefusesAPrivateModeTheFilesystemIgnores(t *testing.T) {
	dir, root := newRecordRoot(t)
	name := filepath.Join(namespaceName, "grant.json")
	final := filepath.Join(dir, name)

	previous := verifyPrivate
	verifyPrivate = func(string, fs.FileMode) error {
		return fmt.Errorf("%w: simulated DrvFS", fsx.ErrPrivateMode)
	}
	t.Cleanup(func() { verifyPrivate = previous })

	err := publishRecordWith(context.Background(), root, name, []byte(`{"version":1}`), publisher{
		syncFile:   (*os.File).Sync,
		syncParent: syncParentDirectory,
	})
	if !errors.Is(err, ErrStorageFailure) || !errors.Is(err, fsx.ErrPrivateMode) {
		t.Fatalf("publishRecordWith error = %v, want ErrStorageFailure wrapping fsx.ErrPrivateMode", err)
	}
	if _, statErr := os.Lstat(final); !os.IsNotExist(statErr) {
		t.Fatalf("record exists after refusal: %v", statErr)
	}
	entries, readErr := os.ReadDir(filepath.Join(dir, namespaceName))
	if readErr != nil || len(entries) != 0 {
		t.Fatalf("leftovers after refusal: %v, %v", entries, readErr)
	}
}

func TestClaimMarkerIsNotLeftWhenPrivateModeIsIgnored(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store)
	issued := mustIssue(t, service, domain.Binding{1})

	previous := verifyPrivate
	verifyPrivate = func(string, fs.FileMode) error {
		return fmt.Errorf("%w: simulated DrvFS", fsx.ErrPrivateMode)
	}
	t.Cleanup(func() { verifyPrivate = previous })

	err := store.markClaimed(context.Background(), issued.ID)
	if !errors.Is(err, ErrStorageFailure) || !errors.Is(err, fsx.ErrPrivateMode) {
		t.Fatalf("markClaimed error = %v, want ErrStorageFailure wrapping fsx.ErrPrivateMode", err)
	}
	marker := grantFile(t, store, issued.ID, claimedSuffix)
	if _, statErr := os.Lstat(marker); !os.IsNotExist(statErr) {
		t.Fatalf("claim marker exists after refusal: %v", statErr)
	}

	verifyPrivate = previous
	if err := store.markClaimed(context.Background(), issued.ID); err != nil {
		t.Fatalf("markClaimed after restoring the filesystem: %v", err)
	}
}
