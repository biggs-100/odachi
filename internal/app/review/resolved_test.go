package review_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/cli"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// The layered codec: the real TOML adapter wearing the partial decoders the
// resolution reads through, exactly as the CLI wires it.
func (modeCodec) DecodePartial(data []byte) (domainreview.PartialConfig, error) {
	return reviewtoml.DecodePartial(data)
}

func (modeCodec) DecodeGlobal(data []byte) (domainreview.PartialConfig, error) {
	return reviewtoml.DecodeGlobal(data)
}

func (modeCodec) DecodeCloneOverride(data []byte) (bool, error) {
	return reviewtoml.DecodeCloneOverride(data)
}

func (modeCodec) RenderPartial(partial domainreview.PartialConfig, global bool) ([]byte, error) {
	return reviewtoml.RenderPartial(partial, global)
}

func (modeCodec) RenderGlobal(partial domainreview.PartialConfig) ([]byte, error) {
	return reviewtoml.RenderGlobal(partial)
}

func (modeCodec) RenderCloneOverride(mode string) ([]byte, error) {
	return reviewtoml.RenderCloneOverride(mode)
}

// layerFakeFiles is the fake disk plus the two layer paths the resolution
// reads: the machine's global file and this clone's override, both seeded
// into the same in-memory map the project file lives in.
type layerFakeFiles struct {
	*fakeFiles
	globalPath string
	clonePath  string
}

func (f layerFakeFiles) GlobalReviewPath() (string, error) { return f.globalPath, nil }

func (f layerFakeFiles) CloneReviewPath(string) (string, error) { return f.clonePath, nil }

func layeredFiles(seed map[string]string) layerFakeFiles {
	return layerFakeFiles{
		fakeFiles:  newFakeFiles(seed),
		globalPath: filepath.Join(dir, ".machine", "review.toml"),
		clonePath:  filepath.Join(store, domainreview.CloneOverrideName),
	}
}

// TestConfigUsesTheGlobalModeAndModelsWhenTheProjectDeclaresNone: the fixture
// the feature is judged on -a project whose odd/review.toml carries neither
// a switch nor a model judges with the machine's.
func TestConfigUsesTheGlobalModeAndModelsWhenTheProjectDeclaresNone(t *testing.T) {
	files := layeredFiles(map[string]string{
		domainreview.ModePath: "keep_verdicts = 3\n",
	})
	files.files[files.globalPath] = []byte(`mode = "on"
verify = "machine/verifier"
lens_timeout_s = 1200

[lenses]
risk = "machine/judge"
reliability = "machine/cheap"

[subagents]
worker = "machine/worker"
`)

	config, err := review.Config(dir, files, modeCodec{})
	if err != nil {
		t.Fatalf("Config = %v", err)
	}
	if config.Mode != domainreview.ModeOn {
		t.Errorf("mode = %q, want on from the global file", config.Mode)
	}
	if config.Lenses["risk"] != "machine/judge" || config.Lenses["reliability"] != "machine/cheap" {
		t.Errorf("lenses = %v, want the machine's models", config.Lenses)
	}
	if config.Verify != "machine/verifier" {
		t.Errorf("verify = %q, want machine/verifier", config.Verify)
	}
	if config.Subagents["worker"] != "machine/worker" {
		t.Errorf("subagents = %v, want machine/worker", config.Subagents)
	}
	if config.LensTimeout != 1200 {
		t.Errorf("lens_timeout_s = %d, want 1200 from the global file", config.LensTimeout)
	}
	if config.KeepVerdicts != 3 {
		t.Errorf("keep_verdicts = %d, want the project's 3 (retention never globalizes)", config.KeepVerdicts)
	}
}

// TestConfigFallsThroughPerKeyFromGlobalToProject: one lens from the machine
// does not evict the rest of the project's table, nor its verifier.
func TestConfigFallsThroughPerKeyFromGlobalToProject(t *testing.T) {
	files := layeredFiles(map[string]string{
		domainreview.ModePath: "mode = \"on\"\nverify = \"project/verifier\"\nlens_timeout_s = 900\n\n[lenses]\nreliability = \"project/cheap\"\n",
	})
	files.files[files.globalPath] = []byte("[lenses]\nrisk = \"machine/judge\"\n")

	config, err := review.Config(dir, files, modeCodec{})
	if err != nil {
		t.Fatalf("Config = %v", err)
	}
	if config.Lenses["risk"] != "machine/judge" {
		t.Errorf("risk = %q, want machine/judge from global", config.Lenses["risk"])
	}
	if config.Lenses["reliability"] != "project/cheap" {
		t.Errorf("reliability = %q, want project/cheap from the project", config.Lenses["reliability"])
	}
	if config.Verify != "project/verifier" {
		t.Errorf("verify = %q, want project/verifier from the project", config.Verify)
	}
	if config.LensTimeout != 900 {
		t.Errorf("lens_timeout_s = %d, want 900 from the project", config.LensTimeout)
	}
}

// TestEnabledAppliesTheModeChain: clone off, then global, then project, then
// the shipped on -each layer reached only when the one above it was silent,
// except the clone's off, which is reached always.
func TestEnabledAppliesTheModeChain(t *testing.T) {
	cases := []struct {
		name    string
		project string
		global  string
		clone   string
		want    bool
	}{
		{name: "global off beats project on", project: "mode = \"on\"\n", global: "mode = \"off\"\n", want: false},
		{name: "global on beats project off", project: "mode = \"off\"\n", global: "mode = \"on\"\n", want: true},
		{name: "clone off beats global and project on", project: "mode = \"on\"\n", global: "mode = \"on\"\n", clone: "mode = \"off\"\n", want: false},
		{name: "project decides when global is silent", project: "mode = \"off\"\n", want: false},
		{name: "nothing anywhere is on", project: "keep_verdicts = 3\n", want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := layeredFiles(map[string]string{domainreview.ModePath: c.project})
			if c.global != "" {
				files.files[files.globalPath] = []byte(c.global)
			}
			if c.clone != "" {
				files.files[files.clonePath] = []byte(c.clone)
			}
			enabled, err := review.Enabled(dir, files, modeCodec{})
			if err != nil {
				t.Fatalf("Enabled = %v", err)
			}
			if enabled != c.want {
				t.Errorf("Enabled = %v, want %v", enabled, c.want)
			}
		})
	}
}

// TestConfigRefusesACorruptGlobalNamingItsPath: a global file that does not
// parse blocks with its path -never a silent fall back to the project's
// values, which would judge with a policy nobody wrote.
func TestConfigRefusesACorruptGlobalNamingItsPath(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"on\"\n"})
	files.files[files.globalPath] = []byte("mode = \"on\n")

	config, err := review.Config(dir, files, modeCodec{})
	if err == nil {
		t.Fatalf("Config = %+v, want the corrupt global refused", config)
	}
	if !strings.Contains(err.Error(), files.globalPath) {
		t.Errorf("error = %q, want the global path named", err)
	}
	if config.Mode != "" {
		t.Errorf("config = %+v, want no effective config from a corrupt global", config)
	}
}

// TestConfigRefusesChecksInTheGlobalNamingTheKeyAndThePath: declared tools
// are the project's stack, so the global file that declares one is invalid
// there, and the refusal names both the file and the key.
func TestConfigRefusesChecksInTheGlobalNamingTheKeyAndThePath(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"on\"\n"})
	files.files[files.globalPath] = []byte("[[check]]\nname = \"lint\"\ncommand = \"lint ./...\"\nseverity = \"WARNING\"\nremedy = \"fix it\"\n")

	_, err := review.Config(dir, files, modeCodec{})
	if err == nil {
		t.Fatal("Config accepted declared checks in the global file")
	}
	for _, want := range []string{files.globalPath, "check"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want %q named", err, want)
		}
	}
}

// redirectHome points the machine seam at a directory the test owns, the way
// the global-profile tests do: no test may read the developer's real home.
func redirectHome(t *testing.T, home string) {
	t.Helper()
	previous := cli.HomeDir
	cli.HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { cli.HomeDir = previous })
	t.Setenv("ODACHI_HOME", "")
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// TestConfigReadsTheMachineGlobalFromTheRedirectedHome: the strongest seam -
// the exact call shape the review and verify handlers make, against real
// files with the home redirected to a temporary folder.
func TestConfigReadsTheMachineGlobalFromTheRedirectedHome(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	redirectHome(t, home)

	writeFile(t, filepath.Join(home, ".odachi", "review.toml"),
		"mode = \"off\"\n\n[lenses]\nrisk = \"machine/judge\"\n")
	writeFile(t, filepath.Join(project, "odd", "review.toml"),
		"mode = \"on\"\n\n[lenses]\nreliability = \"project/cheap\"\n")

	config, err := review.Config(project, cli.Files{}, cli.ReviewModeCodec{})
	if err != nil {
		t.Fatalf("Config = %v", err)
	}
	if config.Mode != domainreview.ModeOff {
		t.Errorf("mode = %q, want off from the machine global in the redirected home", config.Mode)
	}
	if config.Lenses["risk"] != "machine/judge" || config.Lenses["reliability"] != "project/cheap" {
		t.Errorf("lenses = %v, want one from each layer", config.Lenses)
	}
}

// TestConfigRefusesARelativeOdachiHomeNamingTheVariable: the override is an
// absolute path or it is refused by name -a relative one would follow the
// caller's folder instead of the machine.
func TestConfigRefusesARelativeOdachiHomeNamingTheVariable(t *testing.T) {
	t.Setenv("ODACHI_HOME", filepath.Join("relative", "odachi"))
	project := t.TempDir()
	writeFile(t, filepath.Join(project, "odd", "review.toml"), "mode = \"on\"\n")

	_, err := review.Config(project, cli.Files{}, cli.ReviewModeCodec{})
	if err == nil {
		t.Fatal("Config accepted a relative ODACHI_HOME")
	}
	if !strings.Contains(err.Error(), "ODACHI_HOME") {
		t.Errorf("error = %q, want ODACHI_HOME named", err)
	}
}

// TestEnabledCloneOffBeatsGlobalOnThroughTheRealStore: the clone override
// lives in the clone's store (.git/odachi), and through the real Files
// adapter its off outranks a global on in a real repository.
func TestEnabledCloneOffBeatsGlobalOnThroughTheRealStore(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	redirectHome(t, home)

	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	writeFile(t, filepath.Join(home, ".odachi", "review.toml"), "mode = \"on\"\n")
	writeFile(t, filepath.Join(project, "odd", "review.toml"), "mode = \"on\"\n")
	writeFile(t, filepath.Join(project, ".git", "odachi", domainreview.CloneOverrideName), "mode = \"off\"\n")

	enabled, err := review.Enabled(project, cli.Files{}, cli.ReviewModeCodec{})
	if err != nil {
		t.Fatalf("Enabled = %v", err)
	}
	if enabled {
		t.Error("Enabled = true, want the clone's off to beat global and project on")
	}
}
