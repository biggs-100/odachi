package shellpath_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/shellpath"
)

const home = "/home/ana"

func only(names ...string) func(string) bool {
	return func(path string) bool {
		for _, name := range names {
			if path == filepath.Join(home, name) {
				return true
			}
		}
		return false
	}
}

func TestPlanPicksTheProfileEachShellReads(t *testing.T) {
	t.Run("bash with only .profile keeps .profile", func(t *testing.T) {
		got, reason := shellpath.Plan(home, "/bin/bash", "", "", only(".profile"))
		if reason != "" {
			t.Fatalf("reason = %q, want none", reason)
		}
		if got.Path != filepath.Join(home, ".profile") || got.Display != "~/.profile" || got.Kind != shellpath.POSIX {
			t.Fatalf("Plan = %+v, want ~/.profile POSIX", got)
		}
	})
	t.Run("bash with .bash_profile prefers it", func(t *testing.T) {
		got, _ := shellpath.Plan(home, "/bin/bash", "", "", only(".bash_profile", ".profile"))
		if got.Path != filepath.Join(home, ".bash_profile") || got.Display != "~/.bash_profile" {
			t.Fatalf("Plan = %+v, want ~/.bash_profile", got)
		}
	})
	t.Run("bash with only .bash_login keeps it", func(t *testing.T) {
		got, _ := shellpath.Plan(home, "/bin/bash", "", "", only(".bash_login"))
		if got.Path != filepath.Join(home, ".bash_login") {
			t.Fatalf("Plan = %+v, want ~/.bash_login", got)
		}
	})
	t.Run("bash with no profile creates .profile", func(t *testing.T) {
		got, _ := shellpath.Plan(home, "/bin/bash", "", "", only())
		if got.Path != filepath.Join(home, ".profile") {
			t.Fatalf("Plan = %+v, want ~/.profile", got)
		}
	})
	t.Run("zsh uses .zprofile and honours ZDOTDIR", func(t *testing.T) {
		got, _ := shellpath.Plan(home, "/usr/bin/zsh", "", "", only())
		if got.Path != filepath.Join(home, ".zprofile") || got.Display != "~/.zprofile" || got.Kind != shellpath.POSIX {
			t.Fatalf("Plan = %+v, want ~/.zprofile POSIX", got)
		}
		got, _ = shellpath.Plan(home, "/usr/bin/zsh", "/home/ana/dotfiles", "", only())
		if got.Path != filepath.Join(home, "dotfiles", ".zprofile") || got.Display != "~/dotfiles/.zprofile" {
			t.Fatalf("Plan with ZDOTDIR = %+v, want ~/dotfiles/.zprofile", got)
		}
	})
	t.Run("fish uses its own conf.d file and honours XDG_CONFIG_HOME", func(t *testing.T) {
		got, _ := shellpath.Plan(home, "/usr/bin/fish", "", "", only())
		want := filepath.Join(home, ".config", "fish", "conf.d", "odachi.fish")
		if got.Path != want || got.Display != "~/.config/fish/conf.d/odachi.fish" || got.Kind != shellpath.Fish {
			t.Fatalf("Plan = %+v, want %s Fish", got, want)
		}
		got, _ = shellpath.Plan(home, "/usr/bin/fish", "", "/home/ana/cfg", only())
		want = filepath.Join(home, "cfg", "fish", "conf.d", "odachi.fish")
		if got.Path != want || got.Display != "~/cfg/fish/conf.d/odachi.fish" {
			t.Fatalf("Plan with XDG_CONFIG_HOME = %+v, want %s", got, want)
		}
	})
	for _, shell := range []string{"/bin/sh", "/usr/bin/dash", "/bin/ksh"} {
		t.Run("sh family "+shell, func(t *testing.T) {
			got, reason := shellpath.Plan(home, shell, "", "", only())
			if reason != "" || got.Path != filepath.Join(home, ".profile") {
				t.Fatalf("Plan = %+v, reason %q; want ~/.profile", got, reason)
			}
		})
	}
	t.Run("unknown or unset shell names why", func(t *testing.T) {
		if _, reason := shellpath.Plan(home, "/bin/tcsh", "", "", only()); !strings.Contains(reason, "tcsh") {
			t.Errorf("reason = %q, want it to name tcsh", reason)
		}
		if _, reason := shellpath.Plan(home, "", "", "", only()); !strings.Contains(reason, "SHELL") {
			t.Errorf("reason = %q, want it to name SHELL", reason)
		}
	})
}

func TestRenderQuotesTheDirectory(t *testing.T) {
	dir := "/home/o'brien/bin"
	posix := shellpath.Render(shellpath.POSIX, dir)
	wantPOSIX := shellpath.Begin + "\n" +
		`export PATH='/home/o'\''brien/bin':"$PATH"` + "\n" +
		shellpath.End + "\n"
	if posix != wantPOSIX {
		t.Fatalf("POSIX render =\n%s\nwant\n%s", posix, wantPOSIX)
	}
	fish := shellpath.Render(shellpath.Fish, dir)
	wantFish := shellpath.Begin + "\n" +
		`set -gx PATH '/home/o\'brien/bin' $PATH` + "\n" +
		shellpath.End + "\n"
	if fish != wantFish {
		t.Fatalf("fish render =\n%s\nwant\n%s", fish, wantFish)
	}
}

func TestUpdateAppendsReplacesAndStaysIdempotent(t *testing.T) {
	dir := "/home/ana/.local/bin"

	t.Run("appends to an existing profile without touching its bytes", func(t *testing.T) {
		before := "# my profile\nexport EDITOR=vim" // no trailing newline
		got, changed, err := shellpath.Update([]byte(before), shellpath.POSIX, dir)
		if err != nil || !changed {
			t.Fatalf("Update: changed=%v err=%v", changed, err)
		}
		want := before + "\n" + shellpath.Render(shellpath.POSIX, dir)
		if string(got) != want {
			t.Fatalf("Update =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("empty profile gets only the block", func(t *testing.T) {
		got, changed, err := shellpath.Update(nil, shellpath.POSIX, dir)
		if err != nil || !changed || string(got) != shellpath.Render(shellpath.POSIX, dir) {
			t.Fatalf("Update = %q, changed=%v, err=%v", got, changed, err)
		}
	})

	t.Run("same block is no change", func(t *testing.T) {
		first, _, err := shellpath.Update([]byte("# mine\n"), shellpath.POSIX, dir)
		if err != nil {
			t.Fatal(err)
		}
		second, changed, err := shellpath.Update(first, shellpath.POSIX, dir)
		if err != nil || changed || string(second) != string(first) {
			t.Fatalf("second Update changed=%v err=%v, want unchanged", changed, err)
		}
	})

	t.Run("replaces only the block when the directory changed", func(t *testing.T) {
		old := "# before\n" + shellpath.Render(shellpath.POSIX, "/opt/old/bin") + "# after\n"
		got, changed, err := shellpath.Update([]byte(old), shellpath.POSIX, dir)
		if err != nil || !changed {
			t.Fatalf("Update: changed=%v err=%v", changed, err)
		}
		want := "# before\n" + shellpath.Render(shellpath.POSIX, dir) + "# after\n"
		if string(got) != want {
			t.Fatalf("Update =\n%s\nwant\n%s", got, want)
		}
	})

	t.Run("keeps CRLF when the block used it", func(t *testing.T) {
		old := "# before\r\n" + strings.ReplaceAll(shellpath.Render(shellpath.POSIX, "/opt/old/bin"), "\n", "\r\n") + "# after\r\n"
		got, changed, err := shellpath.Update([]byte(old), shellpath.POSIX, dir)
		if err != nil || !changed {
			t.Fatalf("Update: changed=%v err=%v", changed, err)
		}
		want := "# before\r\n" + strings.ReplaceAll(shellpath.Render(shellpath.POSIX, dir), "\n", "\r\n") + "# after\r\n"
		if string(got) != want {
			t.Fatalf("Update =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("round trip with a quote", func(t *testing.T) {
		quoted := "/home/o'brien/bin"
		got, _, err := shellpath.Update(nil, shellpath.POSIX, quoted)
		if err != nil {
			t.Fatal(err)
		}
		found, ok, err := shellpath.Inspect(got, shellpath.POSIX)
		if err != nil || !ok || found != quoted {
			t.Fatalf("Inspect = %q, %v, %v; want %q", found, ok, err, quoted)
		}
		fish, _, err := shellpath.Update(nil, shellpath.Fish, quoted)
		if err != nil {
			t.Fatal(err)
		}
		found, ok, err = shellpath.Inspect(fish, shellpath.Fish)
		if err != nil || !ok || found != quoted {
			t.Fatalf("fish Inspect = %q, %v, %v; want %q", found, ok, err, quoted)
		}
	})
}

func TestUpdateRefusesWhatItDidNotWrite(t *testing.T) {
	dir := "/home/ana/.local/bin"
	cases := []struct {
		name    string
		content string
	}{
		{"only the begin marker", shellpath.Begin + "\nexport PATH='/old':\"$PATH\"\n"},
		{"only the end marker", "export PATH='/old':\"$PATH\"\n" + shellpath.End + "\n"},
		{"two blocks", shellpath.Render(shellpath.POSIX, "/a") + shellpath.Render(shellpath.POSIX, "/b")},
		{"edited export line", shellpath.Begin + "\nexport PATH=\"$HOME/bin:$PATH\"\n" + shellpath.End + "\n"},
		{"markers in reverse order", shellpath.End + "\nexport PATH='/a':\"$PATH\"\n" + shellpath.Begin + "\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, changed, err := shellpath.Update([]byte(c.content), shellpath.POSIX, dir)
			if err == nil {
				t.Fatalf("Update accepted malformed content: %q (changed=%v)", got, changed)
			}
			if changed {
				t.Fatal("Update reported a change for malformed content")
			}
		})
	}
	t.Run("empty or multiline directory", func(t *testing.T) {
		for _, bad := range []string{"", "   ", "/home/a\nb"} {
			if _, _, err := shellpath.Update(nil, shellpath.POSIX, bad); err == nil {
				t.Errorf("Update accepted directory %q", bad)
			}
		}
	})
}

func TestInspectReportsMalformedAndMissing(t *testing.T) {
	if _, found, err := shellpath.Inspect([]byte("# mine\n"), shellpath.POSIX); found || err != nil {
		t.Fatalf("Inspect(no block) = found %v, err %v", found, err)
	}
	if _, _, err := shellpath.Inspect([]byte(shellpath.Begin+"\n"), shellpath.POSIX); err == nil {
		t.Fatal("Inspect accepted a block with no end")
	}
}

func TestNamesDirFindsTheFolderTheProfileExports(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    bool
	}{
		{"ubuntu default", "if [ -d \"$HOME/.local/bin\" ] ; then\n    PATH=\"$HOME/.local/bin:$PATH\"\nfi\n", true},
		{"tilde form", "export PATH=\"~/.local/bin:$PATH\"\n", true},
		{"braced home", "export PATH=\"${HOME}/.local/bin:$PATH\"\n", true},
		{"literal path", "export PATH=\"/home/ana/.local/bin:$PATH\"\n", true},
		{"only in a comment", "# export PATH=\"$HOME/.local/bin:$PATH\"\n", false},
		{"another folder", "export PATH=\"$HOME/.cargo/bin:$PATH\"\n", false},
		{"nothing", "export EDITOR=vim\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := shellpath.NamesDir([]byte(c.content), home, "/home/ana/.local/bin"); got != c.want {
				t.Errorf("NamesDir = %v, want %v", got, c.want)
			}
		})
	}
}
