package doctor

import (
	"path/filepath"
	"strings"
	"testing"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
	"github.com/biggs-100/odachi/internal/domain/shellpath"
)

func shellPathOptions(exe string) Options {
	return Options{
		Dir: root, Home: homeRoot, Version: "0.5.0", Exe: exe,
		GOOS: "linux", Shell: "/bin/bash", Agents: fakeAgentSelection{},
	}
}

func TestDoctorShellPathBlockAnswersForANewLoginShell(t *testing.T) {
	binDir := "/home/ana/bin"

	t.Run("a matching block is ok", func(t *testing.T) {
		got := checkOf(t, Run(shellPathOptions(binDir+"/odachi"), configured(), cleanLookup(), cleanProfiles()), domaindoctor.CheckShellPath)
		if got.Status != domaindoctor.StatusOK {
			t.Fatalf("status = %v, want ok: %s", got.Status, domaindoctor.Line(got))
		}
		for _, want := range []string{"a new login shell reads " + binDir, "~/.profile"} {
			if !strings.Contains(got.Detail, want) {
				t.Errorf("detail %q does not name %q", got.Detail, want)
			}
		}
	})

	t.Run("a missing block warns with the export line and odachi setup", func(t *testing.T) {
		files := configured()
		delete(files.files, atHome(".profile"))
		got := checkOf(t, Run(shellPathOptions(binDir+"/odachi"), files, cleanLookup(), cleanProfiles()), domaindoctor.CheckShellPath)
		if got.Status != domaindoctor.StatusWarning {
			t.Fatalf("status = %v, want warning: %s", got.Status, domaindoctor.Line(got))
		}
		for _, want := range []string{"~/.profile does not put " + binDir, "odachi setup", shellpath.ExportLine(shellpath.POSIX, binDir)} {
			if !strings.Contains(got.Detail, want) {
				t.Errorf("detail %q does not name %q", got.Detail, want)
			}
		}
	})

	t.Run("a profile that already names the folder is ok", func(t *testing.T) {
		files := configured()
		files.putHome(".profile", "if [ -d \"$HOME/.local/bin\" ] ; then\n    PATH=\"$HOME/.local/bin:$PATH\"\nfi\n")
		localBin := filepath.ToSlash(filepath.Join(homeRoot, ".local", "bin"))
		got := checkOf(t, Run(shellPathOptions(localBin+"/odachi"), files, cleanLookup(), cleanProfiles()), domaindoctor.CheckShellPath)
		if got.Status != domaindoctor.StatusOK {
			t.Fatalf("status = %v, want ok: %s", got.Status, domaindoctor.Line(got))
		}
		if !strings.Contains(got.Detail, "already puts "+localBin+" on PATH") {
			t.Errorf("detail = %q, want the folder named", got.Detail)
		}
	})

	t.Run("a block for another folder warns and points at odachi setup", func(t *testing.T) {
		got := checkOf(t, Run(shellPathOptions("/opt/other/bin/odachi"), configured(), cleanLookup(), cleanProfiles()), domaindoctor.CheckShellPath)
		if got.Status != domaindoctor.StatusWarning {
			t.Fatalf("status = %v, want warning: %s", got.Status, domaindoctor.Line(got))
		}
		for _, want := range []string{"/home/ana/bin", "/opt/other/bin", "run odachi setup", shellpath.ExportLine(shellpath.POSIX, "/opt/other/bin")} {
			if !strings.Contains(got.Detail, want) {
				t.Errorf("detail %q does not name %q", got.Detail, want)
			}
		}
	})

	t.Run("a malformed block warns without touching it", func(t *testing.T) {
		files := configured()
		files.putHome(".profile", shellpath.Begin+"\n")
		got := checkOf(t, Run(shellPathOptions(binDir+"/odachi"), files, cleanLookup(), cleanProfiles()), domaindoctor.CheckShellPath)
		if got.Status != domaindoctor.StatusWarning {
			t.Fatalf("status = %v, want warning: %s", got.Status, domaindoctor.Line(got))
		}
		if !strings.Contains(got.Detail, "malformed") || !strings.Contains(got.Detail, "odachi setup") ||
			!strings.Contains(got.Detail, shellpath.ExportLine(shellpath.POSIX, binDir)) {
			t.Errorf("detail = %q, want the malformed block, the command and the export line", got.Detail)
		}
	})

	t.Run("an unsupported shell warns with the export line", func(t *testing.T) {
		opts := shellPathOptions(binDir + "/odachi")
		opts.Shell = "/bin/tcsh"
		got := checkOf(t, Run(opts, configured(), cleanLookup(), cleanProfiles()), domaindoctor.CheckShellPath)
		if got.Status != domaindoctor.StatusWarning {
			t.Fatalf("status = %v, want warning: %s", got.Status, domaindoctor.Line(got))
		}
		for _, want := range []string{"tcsh", shellpath.ExportLine(shellpath.POSIX, binDir)} {
			if !strings.Contains(got.Detail, want) {
				t.Errorf("detail %q does not name %q", got.Detail, want)
			}
		}
	})

	t.Run("windows keeps its PATH in the user environment", func(t *testing.T) {
		opts := shellPathOptions(binDir + "/odachi")
		opts.GOOS = "windows"
		files := configured()
		delete(files.files, atHome(".profile"))
		got := checkOf(t, Run(opts, files, cleanLookup(), cleanProfiles()), domaindoctor.CheckShellPath)
		if got.Status != domaindoctor.StatusOK || !strings.Contains(got.Detail, "Windows") {
			t.Fatalf("status = %v, detail %q; want ok naming Windows", got.Status, got.Detail)
		}
	})
}
