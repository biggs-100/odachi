package doctor

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/resume"
	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
	"github.com/biggs-100/odachi/internal/domain/proof"
	domainrun "github.com/biggs-100/odachi/internal/domain/runstate"
)

func TestDoctorMarksResumeStaleWhenProofChanges(t *testing.T) {
	files := configured()
	files.put("odd/tasks/0001-demo.md", "# demo\nBase: abc1234\n\n## Requirements (verbatim, from the user)\nR1 · \"demo\"\n\n## Done when\n- demo\n\n## Steps\n- [x] T1 · demo   R1 · tree:abc\n\n## History\nL1 · nota\n")
	treeA := strings.Repeat("a", 40)
	treeB := strings.Repeat("b", 40)
	files.put("proof/0001-demo.txt", proof.Render(proof.Proof{Tree: treeA, Command: "go test ./...", Output: "ok\n"}))
	_, doc, err := resume.Build(resume.Options{Dir: root, Store: at(".git/odachi"), Version: "0.5.0"}, files)
	if err != nil {
		t.Fatalf("resume.Build: %v", err)
	}
	files.put("docs/next-session.md", doc)
	result := runInARepository(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi", fakeGit{})
	if check := checkOf(t, result, domaindoctor.CheckNextSession); check.Status != domaindoctor.StatusOK {
		t.Fatalf("fresh next-session check = %v: %s", check.Status, check.Detail)
	}

	files.put("proof/0001-demo.txt", proof.Render(proof.Proof{Tree: treeB, Command: "go test ./...", Output: "ok\n"}))
	newSnap, _, err := resume.Build(resume.Options{Dir: root, Store: at(".git/odachi"), Version: "0.5.0"}, files)
	if err != nil {
		t.Fatalf("resume.Build after proof change: %v", err)
	}
	if stale := resume.Stale(doc, newSnap); len(stale) == 0 {
		t.Fatal("the fixture did not move the proof state")
	}
	result = runInARepository(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi", fakeGit{})
	check := checkOf(t, result, domaindoctor.CheckNextSession)
	if check.Status != domaindoctor.StatusWarning || !strings.Contains(check.Detail, "stale") || !strings.Contains(check.Detail, "proof") {
		t.Errorf("stale check = %v: %s", check.Status, check.Detail)
	}
}

func TestDoctorNamesLiveStuckOrphanAndCorruptRunStatus(t *testing.T) {
	files := configured()
	files.put(".git/odachi/status/proof-live.json", string(domainrun.Render(domainrun.State{
		Schema: domainrun.Schema, Purpose: "proof", Command: "go test", PID: os.Getpid(),
		StartedAt: time.Now().UTC().Format(time.RFC3339), UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	})))
	result := runInARepository(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi", fakeGit{})
	if check := checkOf(t, result, domaindoctor.CheckRuns); check.Status != domaindoctor.StatusOK || !strings.Contains(check.Detail, "proof pid") {
		t.Errorf("live run check = %v: %s", check.Status, check.Detail)
	}

	old := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)
	files.put(".git/odachi/status/review-stuck.json", string(domainrun.Render(domainrun.State{
		Schema: domainrun.Schema, Purpose: "review", Command: "revisor", PID: os.Getpid(), StartedAt: old, UpdatedAt: old,
	})))
	files.put(".git/odachi/status/verify-orphan.json", string(domainrun.Render(domainrun.State{
		Schema: domainrun.Schema, Purpose: "verify", Command: "verifier", PID: 999999, StartedAt: old, UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	})))
	files.put(".git/odachi/status/bad.json", "{not json")
	result = runInARepository(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi", fakeGit{})
	check := checkOf(t, result, domaindoctor.CheckRuns)
	if check.Status != domaindoctor.StatusWarning {
		t.Fatalf("stuck/orphan/corrupt run check = %v: %s", check.Status, check.Detail)
	}
	for _, want := range []string{"stuck", "orphan", "corrupt", "bad.json"} {
		if !strings.Contains(check.Detail, want) {
			t.Errorf("run check does not name %q: %s", want, check.Detail)
		}
	}
}
