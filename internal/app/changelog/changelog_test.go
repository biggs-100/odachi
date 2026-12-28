package changelog_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	appchangelog "github.com/biggs-100/odachi/internal/app/changelog"
)

const dir = "/proyecto"

const fixture = `# Changelog

## Unreleased

- work in progress

## v0.88.4 - 2026-12-27

- newest release

## v0.88.3 - 2026-12-26

- older release
`

type fakeFiles struct {
	files     map[string][]byte
	existsErr error
	readErr   error
}

func fixtureFiles() *fakeFiles {
	return &fakeFiles{files: map[string][]byte{
		filepath.Join(dir, "CHANGELOG.md"): []byte(fixture),
	}}
}

func (f *fakeFiles) Exists(path string) (bool, error) {
	if f.existsErr != nil {
		return false, f.existsErr
	}
	_, ok := f.files[path]
	return ok, nil
}

func (f *fakeFiles) Read(path string) ([]byte, error) {
	if f.readErr != nil {
		return nil, f.readErr
	}
	data, ok := f.files[path]
	if !ok {
		return nil, errors.New("missing file: " + path)
	}
	return data, nil
}

func TestRunDefaultsToTheNewestSectionOnly(t *testing.T) {
	t.Parallel()
	res := appchangelog.Run(appchangelog.Options{Dir: dir}, fixtureFiles())

	if res.Code != appchangelog.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if len(res.Sections) != 1 || res.Sections[0].Title != "Unreleased" {
		t.Fatalf("sections = %+v, want only Unreleased", res.Sections)
	}
	text := strings.Join(res.Lines, "\n")
	if !strings.Contains(text, "work in progress") {
		t.Errorf("lines lack the newest section:\n%s", text)
	}
	for _, older := range []string{"newest release", "older release"} {
		if strings.Contains(text, older) {
			t.Errorf("default output leaked %q:\n%s", older, text)
		}
	}
}

func TestRunSelectsUnreleasedByFlag(t *testing.T) {
	t.Parallel()
	res := appchangelog.Run(appchangelog.Options{Dir: dir, Unreleased: true}, fixtureFiles())

	if res.Code != appchangelog.CodeOK || len(res.Sections) != 1 || res.Sections[0].Title != "Unreleased" {
		t.Fatalf("result = %+v", res)
	}
}

func TestRunSelectsOneVersionWithOrWithoutPrefix(t *testing.T) {
	t.Parallel()
	for _, version := range []string{"v0.88.3", "0.88.3"} {
		res := appchangelog.Run(appchangelog.Options{Dir: dir, Version: version}, fixtureFiles())
		if res.Code != appchangelog.CodeOK {
			t.Fatalf("version %q: code = %d, message = %q", version, res.Code, res.Message)
		}
		if len(res.Sections) != 1 || res.Sections[0].Title != "v0.88.3 - 2026-12-26" {
			t.Errorf("version %q: sections = %+v", version, res.Sections)
		}
	}
}

func TestRunLimitCapsTheNumberOfSections(t *testing.T) {
	t.Parallel()
	res := appchangelog.Run(appchangelog.Options{Dir: dir, Limit: 2}, fixtureFiles())

	if res.Code != appchangelog.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if len(res.Sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(res.Sections))
	}
	if res.Sections[0].Title != "Unreleased" || res.Sections[1].Title != "v0.88.4 - 2026-12-27" {
		t.Errorf("sections = %+v", res.Sections)
	}
}

func TestRunRefusesWhatItCannotFind(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		files  *fakeFiles
		opts   appchangelog.Options
		expect string
	}{
		{
			name:   "missing file",
			files:  &fakeFiles{files: map[string][]byte{}},
			opts:   appchangelog.Options{Dir: dir},
			expect: "CHANGELOG.md",
		},
		{
			name:   "unreadable file",
			files:  &fakeFiles{files: fixtureFiles().files, readErr: errors.New("permission denied")},
			opts:   appchangelog.Options{Dir: dir},
			expect: "permission denied",
		},
		{
			name:   "no Unreleased section",
			files:  &fakeFiles{files: map[string][]byte{filepath.Join(dir, "CHANGELOG.md"): []byte("## v0.88.4 - 2026-12-27\n\n- released\n")}},
			opts:   appchangelog.Options{Dir: dir, Unreleased: true},
			expect: "no Unreleased section",
		},
		{
			name:   "unknown version",
			files:  fixtureFiles(),
			opts:   appchangelog.Options{Dir: dir, Version: "v9.9.9"},
			expect: "no section for v9.9.9",
		},
		{
			name:   "file without sections",
			files:  &fakeFiles{files: map[string][]byte{filepath.Join(dir, "CHANGELOG.md"): []byte("# Changelog\n\nprose only\n")}},
			opts:   appchangelog.Options{Dir: dir},
			expect: "no sections",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := appchangelog.Run(tc.opts, tc.files)
			if res.Code != appchangelog.CodeBlocked {
				t.Fatalf("Code = %d, want blocked; message = %q", res.Code, res.Message)
			}
			if !strings.Contains(res.Message, tc.expect) {
				t.Errorf("message %q does not contain %q", res.Message, tc.expect)
			}
		})
	}
}
