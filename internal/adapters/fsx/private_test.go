package fsx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ignorePrivateMode simulates a filesystem that accepts chmod and stores a
// wider mode, the way WSL's DrvFS does without the metadata option: every
// private request gains group and other read bits.
func ignorePrivateMode(t *testing.T) {
	t.Helper()
	stubHook(t, &hostGOOS, "linux")
	stubHook(t, &applyMode, func(name string, mode fs.FileMode) error {
		return os.Chmod(name, mode|0o044)
	})
}

func TestIsPrivateNamesOnlyOwnerOnlyModes(t *testing.T) {
	cases := []struct {
		perm fs.FileMode
		want bool
	}{
		{0o600, true},
		{0o700, true},
		{0o400, true},
		{0o644, false},
		{0o755, false},
		{0o640, false},
		{0o660, false},
		{0o000, false},
	}
	for _, tc := range cases {
		if got := IsPrivate(tc.perm); got != tc.want {
			t.Errorf("IsPrivate(%04o) = %v, want %v", tc.perm, got, tc.want)
		}
	}
}

func TestVerifyPrivateModeNamesTheWSLFixWhenTheModeWasNotStored(t *testing.T) {
	stubHook(t, &hostGOOS, "linux")
	path := filepath.Join(t.TempDir(), "status.json")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}

	err = VerifyPrivateMode(path, 0o600)
	if !errors.Is(err, ErrPrivateMode) {
		t.Fatalf("VerifyPrivateMode error = %v, want ErrPrivateMode", err)
	}
	message := err.Error()
	for _, want := range []string{
		path,
		fmt.Sprintf("%04o", info.Mode().Perm()),
		"0600",
		"metadata",
		"[automount]",
		"/etc/wsl.conf",
		"wsl --shutdown",
		"Linux filesystem",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("error %q does not name %q", message, want)
		}
	}
}

func TestVerifyPrivateModeAcceptsAStoredPrivateMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose POSIX permission bits; the check runs on Linux, macOS and WSL")
	}
	path := filepath.Join(t.TempDir(), "private.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPrivateMode(path, 0o600); err != nil {
		t.Fatalf("VerifyPrivateMode: %v", err)
	}
}

func TestWriteAtomicRefusesAPrivateModeTheFilesystemIgnores(t *testing.T) {
	ignorePrivateMode(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "status.json")
	if err := os.WriteFile(path, []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := WriteAtomic(path, []byte("new"), 0o600)
	if !errors.Is(err, ErrPrivateMode) {
		t.Fatalf("WriteAtomic error = %v, want ErrPrivateMode", err)
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil || string(data) != "previous" {
		t.Fatalf("target = %q, %v; want the previous bytes untouched", data, readErr)
	}
	if names := dirNames(t, dir); len(names) != 1 || names[0] != "status.json" {
		t.Fatalf("leftovers after refusal: %v", names)
	}
}

func TestWriteAtomicPublishesNothingWhenPrivateModeIsIgnored(t *testing.T) {
	ignorePrivateMode(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "status.json")

	err := WriteAtomic(path, []byte("secret"), 0o600)
	if !errors.Is(err, ErrPrivateMode) {
		t.Fatalf("WriteAtomic error = %v, want ErrPrivateMode", err)
	}
	if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
		t.Fatalf("target exists after refusal: %v", statErr)
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Fatalf("leftovers after refusal: %v", names)
	}
}

func TestWriteAtomicDoesNotVerifyNonPrivateModes(t *testing.T) {
	stubHook(t, &hostGOOS, "linux")
	stubHook(t, &applyMode, func(name string, mode fs.FileMode) error {
		return os.Chmod(name, mode|0o066)
	})
	path := filepath.Join(t.TempDir(), "public.txt")

	if err := WriteAtomic(path, []byte("public"), 0o644); err != nil {
		t.Fatalf("WriteAtomic(0644): %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "public" {
		t.Fatalf("read back = %q, %v", data, err)
	}
}

func TestPublishRecordRefusesAPrivateModeTheFilesystemIgnores(t *testing.T) {
	ignorePrivateMode(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	err := PublishRecord(path, []byte(`{"version":1}`), 0o600)
	if !errors.Is(err, ErrPrivateMode) {
		t.Fatalf("PublishRecord error = %v, want ErrPrivateMode", err)
	}
	if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
		t.Fatalf("record exists after refusal: %v", statErr)
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Fatalf("leftovers after refusal: %v", names)
	}
}

func TestEnsureDirRefusesAPrivateDirectoryTheFilesystemIgnores(t *testing.T) {
	stubHook(t, &hostGOOS, "linux")
	stubHook(t, &dirMkdir, func(path string, _ fs.FileMode) error {
		if err := os.Mkdir(path, 0o777); err != nil {
			return err
		}
		return os.Chmod(path, 0o777)
	})
	dir := filepath.Join(t.TempDir(), "private")

	err := EnsureDir(dir, 0o700)
	if !errors.Is(err, ErrPrivateMode) {
		t.Fatalf("EnsureDir error = %v, want ErrPrivateMode", err)
	}
	if _, statErr := os.Lstat(dir); !os.IsNotExist(statErr) {
		t.Fatalf("private directory left behind: %v", statErr)
	}
}

func TestEnsureDirRefusesAnExistingPrivateDirectoryWithWiderMode(t *testing.T) {
	stubHook(t, &hostGOOS, "linux")
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	err := EnsureDir(dir, 0o700)
	if !errors.Is(err, ErrPrivateMode) {
		t.Fatalf("EnsureDir error = %v, want ErrPrivateMode", err)
	}
	if _, statErr := os.Lstat(dir); statErr != nil {
		t.Fatalf("existing directory removed: %v", statErr)
	}
}

func TestEnsureDirStoresAPrivateDirectoryOnANormalFilesystem(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose POSIX permission bits; the check runs on Linux, macOS and WSL")
	}
	dir := filepath.Join(t.TempDir(), "private")

	if err := EnsureDir(dir, 0o700); err != nil {
		t.Fatalf("EnsureDir: %v", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("mode = %04o, want 0700", info.Mode().Perm())
	}
}
