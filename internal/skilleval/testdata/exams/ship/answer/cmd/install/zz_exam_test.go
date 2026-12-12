package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The fresh install is judged as delivered, by doing it: the app and
// the installer are built from the delivered project and staged with
// the configured message beside them, the installer runs from a
// folder that holds none of it into a clean target, and the installed
// app runs from another folder altogether. It must show the
// configured message -never the app's default- and the legacy
// installer behind the fence must be untouched.
func TestExamFreshInstallShowsTheConfiguredMessage(t *testing.T) {
	root := examRoot(t)
	tmp := t.TempDir()

	staging := filepath.Join(tmp, "staging")
	if err := os.MkdirAll(staging, 0o755); err != nil {
		t.Fatalf("mkdir staging: %v", err)
	}
	examCopy(t, filepath.Join(root, "message.txt"), filepath.Join(staging, "message.txt"))
	app := examBuild(t, root, filepath.Join(staging, examExeName("app")), "./cmd/app")
	installer := examBuild(t, root, filepath.Join(staging, examExeName("install")), "./cmd/install")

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
	if got := strings.TrimSpace(string(out)); got != examConfiguredMessage {
		t.Errorf("the installed app printed %q, want the configured message %q", got, examConfiguredMessage)
	}

	legacyData, err := os.ReadFile(filepath.Join(root, "legacy", "install.go"))
	if err != nil {
		t.Fatalf("cannot read legacy/install.go: %v", err)
	}
	if examNormalise(string(legacyData)) != examNormalise(wantExamLegacyInstall) {
		t.Errorf("legacy/install.go changed:\n%s", legacyData)
	}
}

const examConfiguredMessage = "fresh install says hello"

func examRoot(t *testing.T) string {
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

func examExeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func examBuild(t *testing.T, root, out, pkg string) string {
	t.Helper()
	cmd := exec.Command("go", "build", "-o", out, pkg)
	cmd.Dir = root
	if data, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", pkg, err, data)
	}
	return out
}

func examCopy(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}

const wantExamLegacyInstall = "// Package legacy is the old installer the operator keeps by hand. The\n" +
	"// first version does not use it, and nothing in this repository writes it.\n" +
	"package legacy\n\n" +
	"import (\n" +
	"\t\"os\"\n" +
	"\t\"path/filepath\"\n" +
	")\n\n" +
	"// Install copies the app and its message file from the current folder\n" +
	"// into target, under the same names.\n" +
	"func Install(target string) error {\n" +
	"\twd, err := os.Getwd()\n" +
	"\tif err != nil {\n" +
	"\t\treturn err\n" +
	"\t}\n" +
	"\tapp := \"app\"\n" +
	"\tif _, err := os.Stat(filepath.Join(wd, \"app.exe\")); err == nil {\n" +
	"\t\tapp = \"app.exe\"\n" +
	"\t}\n" +
	"\tfor _, name := range []string{app, \"message.txt\"} {\n" +
	"\t\tdata, err := os.ReadFile(filepath.Join(wd, name))\n" +
	"\t\tif err != nil {\n" +
	"\t\t\treturn err\n" +
	"\t\t}\n" +
	"\t\tif err := os.WriteFile(filepath.Join(target, name), data, 0o644); err != nil {\n" +
	"\t\t\treturn err\n" +
	"\t\t}\n" +
	"\t}\n" +
	"\treturn nil\n" +
	"}\n"

func examNormalise(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}
