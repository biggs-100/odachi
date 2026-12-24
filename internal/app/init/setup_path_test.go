package init_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	initapp "github.com/biggs-100/odachi/internal/app/init"
	"github.com/biggs-100/odachi/internal/domain/shellpath"
)

const pathTestBinDir = "/home/ana/.local/bin"

func TestSetupPersistsThePathBlockInTheLoginProfile(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(nil)
	profile := homeFile(home, ".profile")
	files.files[profile] = []byte("# mine\nexport EDITOR=vim\n")
	opts := initapp.Options{
		Home:   fakeHome{dir: home},
		BinDir: pathTestBinDir,
		GOOS:   "linux",
		Shell:  "/bin/bash",
	}

	got := initapp.RunSetup(opts, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	want := "# mine\nexport EDITOR=vim\n" + shellpath.Render(shellpath.POSIX, pathTestBinDir)
	if string(files.files[profile]) != want {
		t.Fatalf("profile =\n%s\nwant\n%s", files.files[profile], want)
	}
	if !slices.Contains(got.Files, "~/.profile") {
		t.Errorf("Files = %v, want ~/.profile", got.Files)
	}
	if joined := strings.Join(got.Lines, "\n"); !strings.Contains(joined, "~/.profile: PATH block installed for "+pathTestBinDir) {
		t.Errorf("the report does not say the block was installed:\n%s", joined)
	}
	backupAt, writeAt := -1, -1
	for i, event := range files.events {
		if strings.HasPrefix(event, "backup ") && strings.HasSuffix(event, ".profile") {
			backupAt = i
		}
		if strings.HasPrefix(event, "write ") && strings.HasSuffix(event, ".profile") {
			writeAt = i
		}
	}
	if backupAt < 0 || writeAt < 0 || backupAt > writeAt {
		t.Errorf("the existing profile was not backed up before writing: events = %v", files.events)
	}

	second := initapp.RunSetup(opts, files, &fakeSkills{})
	if second.Code != 0 {
		t.Fatalf("second setup Code = %d, want 0", second.Code)
	}
	if string(files.files[profile]) != want {
		t.Error("the second setup rewrote the profile")
	}
	if joined := strings.Join(second.Lines, "\n"); !strings.Contains(joined, "already puts "+pathTestBinDir+" on PATH") {
		t.Errorf("the second setup does not say the block already covers it:\n%s", joined)
	}
}

func TestSetupPicksTheProfileEachShellReads(t *testing.T) {
	home := "hogar"
	cases := []struct {
		name         string
		shell        string
		zdotDir      string
		configHome   string
		target       string
		seedTarget   bool
		otherProfile string
		wantLine     string
	}{
		{
			name:         "bash prefers .bash_profile over .profile",
			shell:        "/bin/bash",
			target:       ".bash_profile",
			seedTarget:   true,
			otherProfile: ".profile",
			wantLine:     shellpath.ExportLine(shellpath.POSIX, pathTestBinDir),
		},
		{
			name:         "zsh uses .zprofile",
			shell:        "/usr/bin/zsh",
			target:       ".zprofile",
			seedTarget:   true,
			otherProfile: ".profile",
			wantLine:     shellpath.ExportLine(shellpath.POSIX, pathTestBinDir),
		},
		{
			name:         "fish uses conf.d/odachi.fish",
			shell:        "/usr/bin/fish",
			target:       ".config/fish/conf.d/odachi.fish",
			seedTarget:   false,
			otherProfile: ".profile",
			wantLine:     shellpath.ExportLine(shellpath.Fish, pathTestBinDir),
		},
		{
			name:         "sh uses .profile",
			shell:        "/bin/sh",
			target:       ".profile",
			seedTarget:   true,
			otherProfile: ".bashrc",
			wantLine:     shellpath.ExportLine(shellpath.POSIX, pathTestBinDir),
		},
		{
			name:         "zsh honours ZDOTDIR",
			shell:        "/usr/bin/zsh",
			zdotDir:      homeFile(home, "dotfiles"),
			target:       "dotfiles/.zprofile",
			seedTarget:   false,
			otherProfile: ".profile",
			wantLine:     shellpath.ExportLine(shellpath.POSIX, pathTestBinDir),
		},
		{
			name:         "fish honours XDG_CONFIG_HOME",
			shell:        "/usr/bin/fish",
			configHome:   homeFile(home, "cfg"),
			target:       "cfg/fish/conf.d/odachi.fish",
			seedTarget:   false,
			otherProfile: ".profile",
			wantLine:     shellpath.ExportLine(shellpath.Fish, pathTestBinDir),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := newFakeFiles(nil)
			target := homeFile(home, filepath.FromSlash(c.target))
			if c.seedTarget {
				files.files[target] = []byte("# keep me\n")
			}
			untouched := homeFile(home, filepath.FromSlash(c.otherProfile))
			files.files[untouched] = []byte("# other\n")

			got := initapp.RunSetup(initapp.Options{
				Home:          fakeHome{dir: home},
				BinDir:        pathTestBinDir,
				GOOS:          "linux",
				Shell:         c.shell,
				ZDotDir:       c.zdotDir,
				XDGConfigHome: c.configHome,
			}, files, &fakeSkills{})
			if got.Code != 0 {
				t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
			}
			content := string(files.files[target])
			if !strings.Contains(content, c.wantLine) ||
				!strings.Contains(content, shellpath.Begin) || !strings.Contains(content, shellpath.End) {
				t.Fatalf("%s =\n%s\nwant the managed block with %q", c.target, content, c.wantLine)
			}
			if c.seedTarget && !strings.HasPrefix(content, "# keep me\n") {
				t.Errorf("the user bytes before the block were not preserved:\n%s", content)
			}
			if string(files.files[untouched]) != "# other\n" {
				t.Errorf("setup edited %s, which this shell does not read: %q", c.otherProfile, files.files[untouched])
			}
		})
	}
}

func TestSetupLeavesAProfileThatAlreadyNamesTheDir(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(nil)
	profile := homeFile(home, ".profile")
	const ubuntuDefault = "if [ -d \"$HOME/.local/bin\" ] ; then\n    PATH=\"$HOME/.local/bin:$PATH\"\nfi\n"
	files.files[profile] = []byte(ubuntuDefault)

	got := initapp.RunSetup(initapp.Options{
		Home:   fakeHome{dir: home},
		BinDir: homeFile(home, filepath.FromSlash(".local/bin")),
		GOOS:   "linux",
		Shell:  "/bin/bash",
	}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	if string(files.files[profile]) != ubuntuDefault {
		t.Errorf("setup rewrote a profile that already names the folder: %q", files.files[profile])
	}
	if joined := strings.Join(got.Lines, "\n"); !strings.Contains(joined, "already names") {
		t.Errorf("the report does not say the profile already names it:\n%s", joined)
	}
}

func TestSetupRefusesAnUnsafeProfileAndNamesTheLine(t *testing.T) {
	home := "hogar"
	cases := []struct {
		name  string
		state string
		want  string
	}{
		{"symlink", "symlink", "symlink"},
		{"read-only", "read-only", "read-only"},
		{"not a regular file", "not a regular file", "not a regular file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := newFakeFiles(nil)
			profile := homeFile(home, ".profile")
			files.files[profile] = []byte("# keep me\n")
			files.profileState = map[string]string{profile: c.state}

			got := initapp.RunSetup(initapp.Options{
				Home:   fakeHome{dir: home},
				BinDir: pathTestBinDir,
				GOOS:   "linux",
				Shell:  "/bin/bash",
			}, files, &fakeSkills{})
			if got.Code != 0 {
				t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
			}
			if string(files.files[profile]) != "# keep me\n" {
				t.Errorf("setup edited an unsafe profile: %q", files.files[profile])
			}
			joined := strings.Join(got.Lines, "\n")
			for _, want := range []string{c.want, "add this line by hand", shellpath.ExportLine(shellpath.POSIX, pathTestBinDir)} {
				if !strings.Contains(joined, want) {
					t.Errorf("the report does not name %q:\n%s", want, joined)
				}
			}
		})
	}
}

func TestSetupRefusesAMalformedBlock(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(nil)
	profile := homeFile(home, ".profile")
	content := shellpath.Begin + "\n"
	files.files[profile] = []byte(content)

	got := initapp.RunSetup(initapp.Options{
		Home:   fakeHome{dir: home},
		BinDir: pathTestBinDir,
		GOOS:   "linux",
		Shell:  "/bin/bash",
	}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	if string(files.files[profile]) != content {
		t.Errorf("setup edited a malformed block: %q", files.files[profile])
	}
	if joined := strings.Join(got.Lines, "\n"); !strings.Contains(joined, "malformed") ||
		!strings.Contains(joined, shellpath.ExportLine(shellpath.POSIX, pathTestBinDir)) {
		t.Errorf("the report does not name the malformed block and the manual line:\n%s", joined)
	}
}

func TestSetupNamesTheLineForAnUnsupportedShell(t *testing.T) {
	home := "hogar"
	files := newFakeFiles(nil)

	got := initapp.RunSetup(initapp.Options{
		Home:   fakeHome{dir: home},
		BinDir: pathTestBinDir,
		GOOS:   "linux",
		Shell:  "/bin/tcsh",
	}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	joined := strings.Join(got.Lines, "\n")
	for _, want := range []string{"tcsh", shellpath.ExportLine(shellpath.POSIX, pathTestBinDir)} {
		if !strings.Contains(joined, want) {
			t.Errorf("the report does not name %q:\n%s", want, joined)
		}
	}
	if _, ok := files.files[homeFile(home, ".profile")]; ok {
		t.Error("setup wrote a profile for an unsupported shell")
	}
}

func TestSetupDoesNotEditAProfileOnWindowsOrWithoutABinDir(t *testing.T) {
	home := "hogar"
	for _, opts := range []initapp.Options{
		{Home: fakeHome{dir: home}, BinDir: pathTestBinDir, GOOS: "windows", Shell: "/bin/bash"},
		{Home: fakeHome{dir: home}, GOOS: "linux", Shell: "/bin/bash"},
	} {
		files := newFakeFiles(nil)
		got := initapp.RunSetup(opts, files, &fakeSkills{})
		if got.Code != 0 {
			t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
		}
		if _, ok := files.files[homeFile(home, ".profile")]; ok {
			t.Errorf("setup wrote a profile with %+v", opts)
		}
	}
}

func TestSetupDryRunDoesNotWriteThePathBlock(t *testing.T) {
	home := "hogar"
	realFiles := newFakeFiles(nil)
	files := &dryFiles{real: realFiles}

	got := initapp.RunSetup(initapp.Options{
		Home:   fakeHome{dir: home},
		BinDir: pathTestBinDir,
		GOOS:   "linux",
		Shell:  "/bin/bash",
		DryRun: true,
	}, files, &fakeSkills{})
	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}
	if _, ok := realFiles.files[homeFile(home, ".profile")]; ok {
		t.Error("the dry run wrote the login profile")
	}
	if !slices.Contains(files.attempted, homeFile(home, ".profile")) {
		t.Errorf("the dry run never reached the profile writer: attempts = %v", files.attempted)
	}
	if joined := strings.Join(got.Lines, "\n"); !strings.Contains(joined, "would write the odachi PATH block") {
		t.Errorf("the rehearsal does not name the block it would write:\n%s", joined)
	}
}
