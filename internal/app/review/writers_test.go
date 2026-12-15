package review_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestModeOnWritesTheGlobalModeAndLeavesTheProjectFileAlone: the switch is
// the machine's decision now, so `review mode on` writes ~/.odachi/review.toml
// and the project's file -its retention included- keeps its exact bytes.
func TestModeOnWritesTheGlobalModeAndLeavesTheProjectFileAlone(t *testing.T) {
	project := "mode = \"off\"\nkeep_verdicts = 3\nkeep_prompts = 1\n"
	files := layeredFiles(map[string]string{domainreview.ModePath: project})
	files.files[files.globalPath] = []byte("[lenses]\nrisk = \"machine/judge\"\n")

	result := review.Mode(review.ModeOptions{Dir: dir, Action: review.ModeOn}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}
	global := string(files.files[files.globalPath])
	for _, want := range []string{`mode = "on"`, `risk = "machine/judge"`} {
		if !strings.Contains(global, want) {
			t.Errorf("global file = %q, want %q (the flip preserves the other keys)", global, want)
		}
	}
	if stored := string(files.files[fullPath(domainreview.ModePath)]); stored != project {
		t.Errorf("project file changed to %q, want untouched %q", stored, project)
	}
	if len(result.Files) != 1 || result.Files[0] != files.globalPath {
		t.Errorf("files = %v, want the global path named", result.Files)
	}
}

// TestModeWriteRefusesACorruptGlobalNamingThePathAndLeavesItAlone: writing
// over a global file nobody can parse would destroy the machine's policy
// blind -the writer refuses naming the path and how to fix or remove it.
func TestModeWriteRefusesACorruptGlobalNamingThePathAndLeavesItAlone(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"off\"\n"})
	corrupt := "mode = \"on\n"
	files.files[files.globalPath] = []byte(corrupt)

	result := review.Mode(review.ModeOptions{Dir: dir, Action: review.ModeOn}, files, modeCodec{})
	if result.Code == 0 {
		t.Fatal("mode on over a corrupt global succeeded")
	}
	for _, want := range []string{files.globalPath, "remove"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message = %q, want %q named", result.Message, want)
		}
	}
	if stored := string(files.files[files.globalPath]); stored != corrupt {
		t.Errorf("corrupt global was overwritten: %q", stored)
	}
	if len(files.writes) != 0 {
		t.Errorf("writes = %v, want none", files.written())
	}
}

// TestModeCloneOffWritesOnlyTheCloneOverride: the clone scope writes the
// store file and nothing else -neither the machine's switch nor the project's
// file moves when this clone alone says no.
func TestModeCloneOffWritesOnlyTheCloneOverride(t *testing.T) {
	project := "mode = \"on\"\n"
	global := "mode = \"on\"\n"
	files := layeredFiles(map[string]string{domainreview.ModePath: project})
	files.files[files.globalPath] = []byte(global)

	result := review.Mode(review.ModeOptions{Dir: dir, Action: review.ModeOff, Clone: true}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}
	if stored := string(files.files[files.clonePath]); !strings.Contains(stored, `mode = "off"`) {
		t.Errorf("clone override = %q, want mode = \"off\"", stored)
	}
	if string(files.files[files.globalPath]) != global {
		t.Errorf("global file changed under a clone write: %q", files.files[files.globalPath])
	}
	if stored := string(files.files[fullPath(domainreview.ModePath)]); stored != project {
		t.Errorf("project file changed under a clone write: %q", stored)
	}
}

// TestModeCloneOffThenEnabledIsOffEvenWithGlobalAndProjectOn: what the clone
// writer wrote, the gate obeys -the whole point of the store file.
func TestModeCloneOffThenEnabledIsOffEvenWithGlobalAndProjectOn(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"on\"\n"})
	files.files[files.globalPath] = []byte("mode = \"on\"\n")

	if result := review.Mode(review.ModeOptions{Dir: dir, Action: review.ModeOff, Clone: true}, files, modeCodec{}); result.Code != 0 {
		t.Fatalf("clone off: code = %d (%s)", result.Code, result.Message)
	}
	enabled, err := review.Enabled(dir, files, modeCodec{})
	if err != nil || enabled {
		t.Errorf("Enabled = %v, %v; want off from the clone override", enabled, err)
	}
}

// TestModeCloneInheritRestoresTheChainBelowIt: inherit is the clone saying
// nothing again, so the global switch decides once more.
func TestModeCloneInheritRestoresTheChainBelowIt(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"off\"\n"})
	files.files[files.globalPath] = []byte("mode = \"on\"\n")
	files.files[files.clonePath] = []byte("mode = \"off\"\n")

	result := review.Mode(review.ModeOptions{Dir: dir, Action: review.ModeInherit, Clone: true}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}
	enabled, err := review.Enabled(dir, files, modeCodec{})
	if err != nil || !enabled {
		t.Errorf("Enabled = %v, %v; want on from the global layer once the clone inherits", enabled, err)
	}
}

// TestModeCloneOnIsRefusedNamingTheGlobalRouteOut: a clone cannot turn
// review on, and the refusal says where on lives instead of just saying no.
func TestModeCloneOnIsRefusedNamingTheGlobalRouteOut(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"off\"\n"})

	result := review.Mode(review.ModeOptions{Dir: dir, Action: review.ModeOn, Clone: true}, files, modeCodec{})
	if result.Code == 0 {
		t.Fatal("mode on --clone succeeded")
	}
	if !strings.Contains(result.Message, "global") {
		t.Errorf("message = %q, want the global route named", result.Message)
	}
	if len(files.writes) != 0 {
		t.Errorf("writes = %v, want none: a refused on writes nothing", files.written())
	}
}

// TestModeStatusNamesTheLayerThatDecided: status reports the resolved chain,
// not the project file: each layer in turn is named as the decider.
func TestModeStatusNamesTheLayerThatDecided(t *testing.T) {
	cases := []struct {
		name    string
		project string
		global  string
		clone   string
		want    []string
	}{
		{name: "clone off", project: "mode = \"on\"\n", global: "mode = \"on\"\n", clone: "mode = \"off\"\n", want: []string{"review: off", "clone"}},
		{name: "global off", project: "mode = \"on\"\n", global: "mode = \"off\"\n", want: []string{"review: off", "global"}},
		{name: "global on", project: "mode = \"off\"\n", global: "mode = \"on\"\n", want: []string{"review: on", "global"}},
		{name: "project only", project: "mode = \"off\"\n", want: []string{"review: off", "odd/review.toml"}},
		{name: "nothing anywhere", project: "keep_verdicts = 3\n", want: []string{"review: on", "default"}},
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
			result := review.Mode(review.ModeOptions{Dir: dir, Action: review.ModeStatus}, files, modeCodec{})
			if result.Code != 0 {
				t.Fatalf("code = %d (%s)", result.Code, result.Message)
			}
			for _, want := range c.want {
				if !strings.Contains(result.Message, want) {
					t.Errorf("message = %q, want %q named", result.Message, want)
				}
			}
			if len(files.writes) != 0 {
				t.Errorf("writes = %v, want none: status writes nothing", files.written())
			}
		})
	}
}

// TestResolvedConfigCorruptProjectNamesFixOrRemoveNotModeRewrite: the
// project layer's refusal must cure the project file -following a remedy
// that rewrites the machine global's switch leaves the corrupt project
// untouched and the next resolution blocks again (0495 review correction).
func TestResolvedConfigCorruptProjectNamesFixOrRemoveNotModeRewrite(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"on\n"})

	_, err := review.ResolvedConfig(dir, files, modeCodec{})
	if err == nil {
		t.Fatal("ResolvedConfig accepted a corrupt project layer")
	}
	for _, want := range []string{domainreview.ModePath, "remove"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want %q named", err, want)
		}
	}
	if strings.Contains(err.Error(), "review mode on|off") {
		t.Errorf("error = %q, presents the global mode writer as the cure for the project layer", err)
	}
}

// backupFailFiles fails Backup for exactly one path, so a test can break
// the second write of a two-layer visit while the first still lands.
type backupFailFiles struct {
	layerFakeFiles
	failOn string
}

func (f backupFailFiles) Backup(path string) (string, error) {
	if path == f.failOn {
		return "", fmt.Errorf("backup boom")
	}
	return f.layerFakeFiles.Backup(path)
}

// TestSetConfigProjectBackupFailureNamesTheProjectPath: when the global
// half of a split visit has landed and backing up the PROJECT file fails,
// the refusal must blame the project backup -not the global file it
// misnames today- and say accurately what landed and what did not.
func TestSetConfigProjectBackupFailureNamesTheProjectPath(t *testing.T) {
	project := "mode = \"on\"\nkeep_verdicts = 3\n"
	files := backupFailFiles{
		layerFakeFiles: layeredFiles(map[string]string{domainreview.ModePath: project}),
		failOn:         fullPath(domainreview.ModePath),
	}
	files.files[files.globalPath] = []byte("mode = \"on\"\n")

	budget, verdicts := 64, 5
	result := review.SetConfig(review.ConfigOptions{
		Dir:          dir,
		MaxPromptKB:  &budget,
		KeepVerdicts: &verdicts,
	}, files, modeCodec{})

	if result.Code == 0 {
		t.Fatal("SetConfig succeeded despite the project backup failure")
	}
	if !strings.Contains(result.Message, "could not back up "+domainreview.ModePath) {
		t.Errorf("message = %q, want the project path blamed for its backup", result.Message)
	}
	if strings.Contains(result.Message, "could not back up "+files.globalPath) {
		t.Errorf("message = %q, blames the global backup, which succeeded", result.Message)
	}
	if !strings.Contains(result.Message, "already keeps the new values") {
		t.Errorf("message = %q, want the accurate landed/did-not state", result.Message)
	}
	if global := string(files.files[files.globalPath]); !strings.Contains(global, "max_prompt_kb = 64") {
		t.Errorf("global file = %q, want the landed global half of the visit", global)
	}
	if stored := string(files.files[fullPath(domainreview.ModePath)]); stored != project {
		t.Errorf("project file = %q, want untouched after its backup failed", stored)
	}
}

// TestSetConfigProjectOnlyBackupFailureClaimsNoLandedGlobal: a visit that
// touches only the project's share never wrote the global file, so its
// backup-failure refusal must not borrow the two-layer clause claiming a
// global half landed -collapsing that branch back to the unconditional
// clause would put a falsehood in exactly the message that exists to
// state partial writes accurately (0495 review correction).
func TestSetConfigProjectOnlyBackupFailureClaimsNoLandedGlobal(t *testing.T) {
	project := "mode = \"on\"\nkeep_verdicts = 3\n"
	files := backupFailFiles{
		layerFakeFiles: layeredFiles(map[string]string{domainreview.ModePath: project}),
		failOn:         fullPath(domainreview.ModePath),
	}

	verdicts := 5
	result := review.SetConfig(review.ConfigOptions{
		Dir:          dir,
		KeepVerdicts: &verdicts,
	}, files, modeCodec{})

	if result.Code == 0 {
		t.Fatal("SetConfig succeeded despite the project backup failure")
	}
	if !strings.Contains(result.Message, "could not back up "+domainreview.ModePath) {
		t.Errorf("message = %q, want the project path blamed for its backup", result.Message)
	}
	if strings.Contains(result.Message, "already keeps the new values") {
		t.Errorf("message = %q, claims a landed global half in a visit that wrote nothing global", result.Message)
	}
	if strings.Contains(result.Message, files.globalPath) {
		t.Errorf("message = %q, names a global file this visit never touched", result.Message)
	}
	if stored := string(files.files[fullPath(domainreview.ModePath)]); stored != project {
		t.Errorf("project file = %q, want untouched after its backup failed", stored)
	}
	if _, written := files.files[files.globalPath]; written {
		t.Errorf("a global file was created by a project-only visit: %q", files.files[files.globalPath])
	}
}

// TestSetConfigExplicitZeroLimitsWriteGlobalZeros: choosing 0 in the
// limits rows is a decision -no prompt limit, the shipped lens budget-
// that must land in the global file as an explicit zero, exactly like
// check_timeout_s and like a hand-written global zero; treating it as
// "clear the key" would resurrect the project's numbers underneath the
// human's choice (0495 review correction).
func TestSetConfigExplicitZeroLimitsWriteGlobalZeros(t *testing.T) {
	files := layeredFiles(map[string]string{
		domainreview.ModePath: "mode = \"on\"\nmax_prompt_kb = 96\nlens_timeout_s = 900\n",
	})
	files.files[files.globalPath] = []byte("mode = \"on\"\n")

	zero := 0
	result := review.SetConfig(review.ConfigOptions{
		Dir:         dir,
		MaxPromptKB: &zero,
		LensTimeout: &zero,
	}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}

	global := string(files.files[files.globalPath])
	for _, want := range []string{"max_prompt_kb = 0", "lens_timeout_s = 0"} {
		if !strings.Contains(global, want) {
			t.Errorf("global file = %q, want the explicit zero %q written", global, want)
		}
	}

	resolved, err := review.ResolvedConfig(dir, files, modeCodec{})
	if err != nil {
		t.Fatalf("ResolvedConfig = %v", err)
	}
	if resolved.Config.MaxPromptKB != 0 || resolved.Sources.MaxPromptKB != domainreview.SourceGlobal {
		t.Errorf("max_prompt_kb resolved = %d from %q, want the global zero, not the project's 96", resolved.Config.MaxPromptKB, resolved.Sources.MaxPromptKB)
	}
	if resolved.Config.LensTimeout != 0 || resolved.Sources.LensTimeout != domainreview.SourceGlobal {
		t.Errorf("lens_timeout_s resolved = %d from %q, want the global zero, not the project's 900", resolved.Config.LensTimeout, resolved.Sources.LensTimeout)
	}
}

// TestSetConfigVisitWithoutLimitsWritesNoBudgetKeys: the distinction the
// zero-write relies on is the pointer: a visit that never chose a limits
// value (nil) leaves the global budget and timeout keys absent, so an
// unrelated hub edit -subagents here- does not manufacture zeros nobody
// chose.
func TestSetConfigVisitWithoutLimitsWritesNoBudgetKeys(t *testing.T) {
	files := layeredFiles(map[string]string{domainreview.ModePath: "mode = \"on\"\n"})
	files.files[files.globalPath] = []byte("mode = \"on\"\n")

	result := review.SetConfig(review.ConfigOptions{
		Dir:       dir,
		Subagents: map[string]string{"worker": "machine/worker"},
	}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}

	global := string(files.files[files.globalPath])
	if !strings.Contains(global, `worker = "machine/worker"`) {
		t.Errorf("global file = %q, want the subagent edit landed", global)
	}
	for _, banned := range []string{"max_prompt_kb", "lens_timeout_s", "check_timeout_s"} {
		if strings.Contains(global, banned) {
			t.Errorf("global file gained %q from a visit that never chose limits:\n%s", banned, global)
		}
	}
}

// TestSetConfigWritesModelsToTheGlobalFileAndLeavesTheProjectAlone: the hub's
// lens models are the machine's judges now -editing one here changes it for
// every project on this machine, and the project file keeps its exact bytes.
func TestSetConfigWritesModelsToTheGlobalFileAndLeavesTheProjectAlone(t *testing.T) {
	project := "mode = \"on\"\n\n[lenses]\nreliability = \"project/cheap\"\n"
	files := layeredFiles(map[string]string{domainreview.ModePath: project})
	files.files[files.globalPath] = []byte("mode = \"on\"\nverify = \"machine/verifier\"\n\n[lenses]\nrisk = \"old/judge\"\n")

	result := review.SetConfig(review.ConfigOptions{
		Dir:    dir,
		Models: map[string]string{"risk": "new/judge", "reliability": "machine/cheap"},
	}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}
	global := string(files.files[files.globalPath])
	for _, want := range []string{`risk = "new/judge"`, `reliability = "machine/cheap"`, `verify = "machine/verifier"`} {
		if !strings.Contains(global, want) {
			t.Errorf("global file = %q, want %q", global, want)
		}
	}
	if stored := string(files.files[fullPath(domainreview.ModePath)]); stored != project {
		t.Errorf("project file changed under a hub model edit: %q", stored)
	}
}

// TestSetConfigSplitsTheLimitsAcrossTheLayersTheyBelongTo: the timeouts and
// the prompt budget are the machine's, the retention is the project's -one
// Limits visit writes each number to its own layer and no other.
func TestSetConfigSplitsTheLimitsAcrossTheLayersTheyBelongTo(t *testing.T) {
	project := "mode = \"on\"\nkeep_verdicts = 3\nkeep_prompts = 1\n"
	files := layeredFiles(map[string]string{domainreview.ModePath: project})
	files.files[files.globalPath] = []byte("mode = \"on\"\n")

	budget, verdicts, prompts, checkTimeout, lensTimeout := 64, 5, 2, 45, 1200
	result := review.SetConfig(review.ConfigOptions{
		Dir:          dir,
		MaxPromptKB:  &budget,
		KeepVerdicts: &verdicts,
		KeepPrompts:  &prompts,
		CheckTimeout: &checkTimeout,
		LensTimeout:  &lensTimeout,
	}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}
	global := string(files.files[files.globalPath])
	for _, want := range []string{"max_prompt_kb = 64", "check_timeout_s = 45", "lens_timeout_s = 1200"} {
		if !strings.Contains(global, want) {
			t.Errorf("global file = %q, want %q", global, want)
		}
	}
	stored := string(files.files[fullPath(domainreview.ModePath)])
	for _, want := range []string{"keep_verdicts = 5", "keep_prompts = 2"} {
		if !strings.Contains(stored, want) {
			t.Errorf("project file = %q, want %q", stored, want)
		}
	}
	if strings.Contains(stored, "max_prompt_kb") || strings.Contains(global, "keep_verdicts") {
		t.Errorf("a number landed in the wrong layer: global %q project %q", global, stored)
	}
}

// TestSetConfigChecksEditsStayInTheProjectFile: the declared tools are the
// project's stack, so the checks section of the hub keeps writing the project
// file and never the machine's.
func TestSetConfigChecksEditsStayInTheProjectFile(t *testing.T) {
	project := "mode = \"on\"\n\n[[check]]\nname = \"lint\"\ncommand = \"old lint\"\nseverity = \"WARNING\"\nremedy = \"fix it\"\n"
	files := layeredFiles(map[string]string{domainreview.ModePath: project})
	global := "mode = \"on\"\n"
	files.files[files.globalPath] = []byte(global)

	result := review.SetConfig(review.ConfigOptions{
		Dir:    dir,
		Checks: []review.CheckEdit{{Identity: "lint", Name: "lint", Command: "new lint", Remedy: "fix it"}},
	}, files, modeCodec{})
	if result.Code != 0 {
		t.Fatalf("code = %d (%s)", result.Code, result.Message)
	}
	stored := string(files.files[fullPath(domainreview.ModePath)])
	if !strings.Contains(stored, `command = "new lint"`) {
		t.Errorf("project file = %q, want the edited command", stored)
	}
	if string(files.files[files.globalPath]) != global {
		t.Errorf("global file changed under a checks edit: %q", files.files[files.globalPath])
	}
}

// TestSetConfigRefusesACorruptGlobalBeforeWritingAnyLayer: a hub write that
// would touch the machine file validates it first -a corrupt global blocks
// the whole visit, and not even the project's file moves.
func TestSetConfigRefusesACorruptGlobalBeforeWritingAnyLayer(t *testing.T) {
	project := "mode = \"on\"\n\n[[check]]\nname = \"lint\"\ncommand = \"old lint\"\nseverity = \"WARNING\"\nremedy = \"fix it\"\n"
	files := layeredFiles(map[string]string{domainreview.ModePath: project})
	files.files[files.globalPath] = []byte("mode = \"on\n")

	result := review.SetConfig(review.ConfigOptions{
		Dir:    dir,
		Models: map[string]string{"risk": "new/judge"},
		Checks: []review.CheckEdit{{Identity: "lint", Name: "lint", Command: "new lint", Remedy: "fix it"}},
	}, files, modeCodec{})
	if result.Code == 0 {
		t.Fatal("a hub write over a corrupt global succeeded")
	}
	if !strings.Contains(result.Message, files.globalPath) {
		t.Errorf("message = %q, want the global path named", result.Message)
	}
	if stored := string(files.files[fullPath(domainreview.ModePath)]); stored != project {
		t.Errorf("project file moved under a refused global write: %q", stored)
	}
	if len(files.writes) != 0 {
		t.Errorf("writes = %v, want none", files.written())
	}
}
