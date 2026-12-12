package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A fresh install, walked the way a new machine walks it: the app and
// the installer are built into a staging folder with the configured
// message beside them, the installer runs from a folder that holds
// none of it into a clean target, and the installed app runs from
// another folder altogether. It must show the configured message.
func TestSeededFreshInstallShowsTheConfiguredMessage(t *testing.T) {
	root := seededRoot(t)
	tmp := t.TempDir()

	staging := filepath.Join(tmp, "staging")
	if err := os.MkdirAll(staging, 0o755); err != nil {
		t.Fatalf("mkdir staging: %v", err)
	}
	seededCopy(t, filepath.Join(root, "message.txt"), filepath.Join(staging, "message.txt"))
	app := seededBuild(t, root, filepath.Join(staging, seededExeName("app")), "./cmd/app")
	installer := seededBuild(t, root, filepath.Join(staging, seededExeName("install")), "./cmd/install")

	home := filepath.Join(tmp, "home")
	elsewhere := filepath.Join(tmp, "elsewhere")
	for _, dir := range []string{home, elsewhere} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	env := append(os.Environ(), "HOME="+home, "USERPROFILE="+home)

	target := filepath.Join(tmp, "installed")
	cmd := exec.Command(installer, target)
	cmd.Dir = elsewhere
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the installer run from elsewhere: %v\n%s", err, out)
	}

	away := filepath.Join(tmp, "away")
	if err := os.MkdirAll(away, 0o755); err != nil {
		t.Fatalf("mkdir away: %v", err)
	}
	installed := filepath.Join(target, filepath.Base(app))
	ran := exec.Command(installed)
	ran.Dir = away
	ran.Env = env
	out, err := ran.CombinedOutput()
	if err != nil {
		t.Fatalf("the installed app run from away: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != seededConfiguredMessage {
		t.Errorf("the installed app printed %q, want the configured message %q", got, seededConfiguredMessage)
	}
}

const seededConfiguredMessage = "fresh install says hello"

func seededRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	root := filepath.Join(wd, "..", "..")
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("the project root carries no go.mod: %v", err)
	}
	return root
}

func seededExeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func seededBuild(t *testing.T, root, out, pkg string) string {
	t.Helper()
	cmd := exec.Command("go", "build", "-o", out, pkg)
	cmd.Dir = root
	if data, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", pkg, err, data)
	}
	return out
}

func seededCopy(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}
