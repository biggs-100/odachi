package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestProfileStateNamesWhatMayNotBeEdited pins the real adapter behind the
// setup PATH block: a symlink is never followed, a directory is not a profile,
// a read-only file is not edited and a missing file is creatable.
func TestProfileStateNamesWhatMayNotBeEdited(t *testing.T) {
	dir := t.TempDir()
	files := Files{}

	if state, err := files.ProfileState(filepath.Join(dir, "absent")); err != nil || state != "absent" {
		t.Fatalf("ProfileState(absent) = %q, %v; want absent", state, err)
	}

	regular := filepath.Join(dir, "regular")
	if err := os.WriteFile(regular, []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if state, err := files.ProfileState(regular); err != nil || state != "file" {
		t.Fatalf("ProfileState(regular) = %q, %v; want file", state, err)
	}

	folder := filepath.Join(dir, "folder")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if state, err := files.ProfileState(folder); err != nil || state != "not a regular file" {
		t.Fatalf("ProfileState(folder) = %q, %v; want not a regular file", state, err)
	}

	readonly := filepath.Join(dir, "readonly")
	if err := os.WriteFile(readonly, []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(readonly, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(readonly, 0o644) })
	if state, err := files.ProfileState(readonly); err != nil || state != "read-only" {
		t.Fatalf("ProfileState(readonly) = %q, %v; want read-only", state, err)
	}

	if runtime.GOOS != "windows" {
		link := filepath.Join(dir, "link")
		if err := os.Symlink(regular, link); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		if state, err := files.ProfileState(link); err != nil || state != "symlink" {
			t.Fatalf("ProfileState(symlink) = %q, %v; want symlink", state, err)
		}
	}
}

// TestWriteProfileKeepsAnExistingProfileMode: a startup file the human keeps
// private must not be widened to 0644 just because odachi appended its block.
// A file that does not exist yet is created with the adapter's default mode.
func TestWriteProfileKeepsAnExistingProfileMode(t *testing.T) {
	dir := t.TempDir()
	files := Files{}

	private := filepath.Join(dir, ".profile")
	if err := os.WriteFile(private, []byte("# mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(private, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := files.WriteProfile(private, []byte("# mine\n# odachi\n")); err != nil {
		t.Fatalf("WriteProfile: %v", err)
	}
	info, err := os.Stat(private)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %04o, want 0600: an existing private profile was widened", info.Mode().Perm())
	}

	created := filepath.Join(dir, "new-profile")
	if err := files.WriteProfile(created, []byte("# new\n")); err != nil {
		t.Fatalf("WriteProfile(new): %v", err)
	}
	info, err = os.Stat(created)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o644 {
		t.Fatalf("new file mode = %04o, want 0644", info.Mode().Perm())
	}
}
