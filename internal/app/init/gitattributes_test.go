package init_test

import (
	"slices"
	"strings"
	"testing"

	initapp "github.com/biggs-100/odachi/internal/app/init"
)

// A project with no .gitattributes gets exactly the LF line, and the report
// names the file the way the .gitignore block is named. A brand-new file needs
// no backup.
func TestInitWritesGitattributesWhenTheProjectHasNone(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	content, ok := files.get(".gitattributes")
	if !ok {
		t.Fatalf(".gitattributes was not written; events: %v", files.events)
	}
	if want := "* text=auto eol=lf\n"; content != want {
		t.Errorf(".gitattributes = %q, want exactly %q", content, want)
	}
	if !slices.Contains(got.Files, ".gitattributes") {
		t.Errorf("Files = %v, want it to list .gitattributes", got.Files)
	}
	wantLine := ".gitattributes: created with the odachi line: * text=auto eol=lf keeps line endings LF on every platform"
	if !slices.Contains(got.Lines, wantLine) {
		t.Errorf("Lines = %q, want it to name the creation %q", got.Lines, wantLine)
	}
	if slices.Contains(files.events, "backup .gitattributes") {
		t.Errorf("events = %v, want no backup of a brand-new file", files.events)
	}
}

// An existing .gitattributes is the human's, byte for byte: init does not
// rewrite it, does not back it up, and the report names it as already there.
func TestInitLeavesAnExistingGitattributesUntouchedAndSaysSo(t *testing.T) {
	custom := "*.sh text eol=lf\r\n*.bat text eol=crlf\r\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":      "ref: refs/heads/main\n",
		".gitattributes": custom,
	})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	after, ok := files.get(".gitattributes")
	if !ok {
		t.Fatalf(".gitattributes vanished; events: %v", files.events)
	}
	if after != custom {
		t.Errorf(".gitattributes changed:\n%q\nwant byte-identical %q", after, custom)
	}
	if slices.Contains(files.events, "write .gitattributes") {
		t.Errorf("events = %v, want no write of an existing .gitattributes", files.events)
	}
	if slices.Contains(files.events, "backup .gitattributes") {
		t.Errorf("events = %v, want no backup of a file init does not touch", files.events)
	}
	wantLine := ".gitattributes: unchanged, it is already here and init does not rewrite it"
	if !slices.Contains(got.Lines, wantLine) {
		t.Errorf("Lines = %q, want it to name the file as already there %q", got.Lines, wantLine)
	}
	if slices.Contains(got.Files, ".gitattributes") {
		t.Errorf("Files = %v, want no .gitattributes written", got.Files)
	}
}

// Running init twice leaves the same bytes and writes nothing the second time.
func TestInitRerunningKeepsTheGitattributesBytes(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	if code := run(files).Code; code != 0 {
		t.Fatalf("first run code = %d", code)
	}
	first, _ := files.get(".gitattributes")

	files.events = nil
	got := run(files)

	if got.Code != 0 {
		t.Fatalf("second run code = %d (message %q)", got.Code, got.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("second run touched %v, want no writes, backups or chmods", files.events)
	}
	if second, _ := files.get(".gitattributes"); second != first {
		t.Errorf(".gitattributes changed on a rerun:\n%q\nvs\n%q", second, first)
	}
	if !strings.Contains(got.Message, "unchanged") {
		t.Errorf("Message = %q, want it to say nothing changed", got.Message)
	}
}

// Adopting a repository that already lives follows the .gitignore precedent:
// the minimal footprint writes .gitignore there too, so it writes
// .gitattributes there too.
func TestInitAdoptingALivingRepositoryAlsoWritesGitattributes(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := initapp.Run(initapp.Options{Dir: dir, Existing: true}, files, &fakeSkills{})

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	content, ok := files.get(".gitattributes")
	if !ok {
		t.Fatalf("adopting init wrote no .gitattributes; events: %v", files.events)
	}
	if want := "* text=auto eol=lf\n"; content != want {
		t.Errorf(".gitattributes = %q, want exactly %q", content, want)
	}
}
