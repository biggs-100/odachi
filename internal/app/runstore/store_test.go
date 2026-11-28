package runstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/run"
)

const (
	baseHash   = "1111111111111111111111111111111111111111"
	treeHash   = "2222222222222222222222222222222222222222"
	outputHash = "3333333333333333333333333333333333333333"
	taskPath   = "odd/tasks/0366-run-coordinator-runtime.md"
	surface    = "internal/app/runstore/wire.go"
	command    = "go test ./internal/app/runstore"
)

func fixtureRunID(t *testing.T, seed byte) run.RunID {
	t.Helper()
	var id run.RunID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("run id %x is invalid: %v", seed, err)
	}
	return id
}

func fixtureStepID(t *testing.T, seed byte) run.StepID {
	t.Helper()
	var id run.StepID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("step id %x is invalid: %v", seed, err)
	}
	return id
}

func fixtureAttemptID(t *testing.T, seed byte) run.AttemptID {
	t.Helper()
	var id run.AttemptID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("attempt id %x is invalid: %v", seed, err)
	}
	return id
}

func fixtureGrantID(t *testing.T, seed byte) grant.ID {
	t.Helper()
	var id grant.ID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("grant id %x is invalid: %v", seed, err)
	}
	return id
}

func fixtureKey(t *testing.T, value string) run.IdempotencyKey {
	t.Helper()
	key, err := run.ParseIdempotencyKey(value)
	if err != nil {
		t.Fatalf("key %q is invalid: %v", value, err)
	}
	return key
}

func fixtureAuthority(t *testing.T) run.Authority {
	t.Helper()
	digest, err := run.ParseDigest(strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("digest is invalid: %v", err)
	}
	return run.Authority{
		Mode: run.ModeChange,
		Task: run.Task{
			Path:        taskPath,
			Digest:      digest,
			Step:        "T5",
			Requirement: "R1",
		},
		Candidate: run.Candidate{Base: baseHash, Tree: treeHash},
		Surfaces:  []string{surface},
		Commands:  []string{command},
		Policy:    run.Revision(3),
		Timeout:   30 * time.Minute,
	}
}

func writerRouting(t *testing.T) run.Routing {
	t.Helper()
	return run.Routing{
		Phase:     run.PhaseImplement,
		Evidence:  run.Evidence{Calls: 1, Lookups: 2, Output: 3000, Context: 9000},
		Resumable: true,
		Risks:     []run.Risk{run.RiskConcurrency},
		Route: run.Route{
			Kind:    run.RouteDelegated,
			Reason:  run.ReasonIndependentParallelism,
			Trigger: "two disjoint storage steps run in parallel",
			Mission: &run.Mission{
				Role:        run.RoleWorker,
				Surfaces:    []string{surface},
				Commands:    []string{command},
				Skills:      []string{".agents/skills/tests/SKILL.md"},
				ReturnBound: 2000,
			},
		},
	}
}

// genesisRun is the authorized revision a test starts from.
func genesisRun(t *testing.T) run.Run {
	t.Helper()
	r, err := run.Authorize(fixtureRunID(t, 1), fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	return r
}

func commandFor(t *testing.T, r run.Run, key string, kind run.CommandKind) run.Command {
	t.Helper()
	return run.Command{
		RunID:    r.ID,
		Expected: r.Revision,
		Key:      fixtureKey(t, key),
		Kind:     kind,
	}
}

func pendingWorker(t *testing.T, r run.Run) run.Attempt {
	t.Helper()
	mission, err := r.MissionFor(run.RoleWorker)
	if err != nil {
		t.Fatalf("MissionFor(worker) error = %v", err)
	}
	return run.Attempt{
		ID:        fixtureAttemptID(t, 10),
		Run:       r.ID,
		Role:      run.RoleWorker,
		Runtime:   "opencode",
		Grant:     fixtureGrantID(t, 20),
		Session:   "ses_worker_1",
		Candidate: r.Candidate,
		Mission:   mission,
		Outcome:   run.OutcomePending,
	}
}

func settledWorker(t *testing.T, attempt run.Attempt) run.Attempt {
	t.Helper()
	attempt.Outcome = run.OutcomeSucceeded
	attempt.ObservedModel = "vendor/default"
	attempt.OutputTree = outputHash
	attempt.StartedAt = "2026-11-27T10:00:00Z"
	attempt.FinishedAt = "2026-11-27T10:05:00Z"
	return attempt
}

// dispatchCommand is one pending worker dispatch over the current revision.
func dispatchCommand(t *testing.T, r run.Run, key string) run.Command {
	t.Helper()
	attempt := pendingWorker(t, r)
	cmd := commandFor(t, r, key, run.CommandDispatch)
	cmd.Attempt = &attempt
	return cmd
}

// plannedRun starts a run and records its plan, so tests begin at revision 2.
func plannedRun(t *testing.T, root string) run.Run {
	t.Helper()
	if _, err := Start(root, fixtureRunID(t, 1), fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t)); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	planned, _, err := Apply(root, commandFor(t, genesisRun(t), "plan-1", run.CommandPlan))
	if err != nil {
		t.Fatalf("Apply(plan) error = %v", err)
	}
	return planned
}

// fullChain is the deepest value a test round-trips: plan, dispatch, settle.
func fullChain(t *testing.T, root string) run.Run {
	t.Helper()
	planned := plannedRun(t, root)
	running, _, err := Apply(root, dispatchCommand(t, planned, "dispatch-1"))
	if err != nil {
		t.Fatalf("Apply(dispatch) error = %v", err)
	}
	pending, err := pendingAttempt(running)
	if err != nil {
		t.Fatalf("pendingAttempt() error = %v", err)
	}
	cmd := commandFor(t, running, "settle-1", run.CommandSettle)
	settled := settledWorker(t, pending)
	cmd.Attempt = &settled
	next, _, err := Apply(root, cmd)
	if err != nil {
		t.Fatalf("Apply(settle) error = %v", err)
	}
	return next
}

func pendingAttempt(r run.Run) (run.Attempt, error) {
	for _, attempt := range r.Attempts {
		if attempt.Outcome == run.OutcomePending {
			return attempt, nil
		}
	}
	return run.Attempt{}, errors.New("the run holds no pending attempt")
}

func records(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s) error = %v", dir, err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	slices.Sort(names)
	return names
}

func recordDir(t *testing.T, root string, id run.RunID, kind string) string {
	t.Helper()
	return filepath.Join(root, id.String(), kind)
}

// readLink is the same strict read the store performs, exposed to a test that
// pins the link fields.
func readLink(t *testing.T, root string, id run.RunID, revision run.Revision) linkWire {
	t.Helper()
	link, _, err := readEvent(filepath.Join(root, id.String()), id, revision)
	if err != nil {
		t.Fatalf("readEvent(%d) error = %v", revision, err)
	}
	return link
}

func snapshotBytes(t *testing.T, root string, id run.RunID, revision run.Revision) []byte {
	t.Helper()
	path, err := snapshotPath(filepath.Join(root, id.String()), revision)
	if err != nil {
		t.Fatalf("snapshotPath(%d) error = %v", revision, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", path, err)
	}
	return data
}

func rewrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", path, err)
	}
}

// sameRun compares two runs by the durable value they name, so a nil and an
// empty list are the same run and no test depends on slice headers.
func sameRun(t *testing.T, got, want run.Run) {
	t.Helper()
	gotData, err := encodeSnapshot(got)
	if err != nil {
		t.Fatalf("encodeSnapshot(got) error = %v", err)
	}
	wantData, err := encodeSnapshot(want)
	if err != nil {
		t.Fatalf("encodeSnapshot(want) error = %v", err)
	}
	if !slices.Equal(gotData, wantData) {
		t.Fatalf("run =\n%s\nwant\n%s", gotData, wantData)
	}
}

// reformatted rewrites the separators of one snapshot: the document still
// decodes to the same value, but the bytes are no longer the ones a writer
// published. It guards the reformat so a test cannot pass for the wrong reason.
func reformatted(t *testing.T, data []byte) []byte {
	t.Helper()
	reformatted := bytes.ReplaceAll(data, []byte(`","`), []byte(`", "`))
	if bytes.Equal(reformatted, data) {
		t.Fatal("the reformatting did not change the snapshot bytes")
	}
	if !json.Valid(reformatted) {
		t.Fatal("the reformatting produced an invalid document, so the refusal would not prove the hash")
	}
	return reformatted
}

// snapshotOnly publishes revision n+1 the way a writer does, but stops before
// the link, which is the state a crash between the two leaves behind.
func snapshotOnly(t *testing.T, root string, r run.Run, cmd run.Command) run.Run {
	t.Helper()
	next, _, err := r.Apply(cmd)
	if err != nil {
		t.Fatalf("domain Apply() error = %v", err)
	}
	data, err := encodeSnapshot(next)
	if err != nil {
		t.Fatalf("encodeSnapshot() error = %v", err)
	}
	path, err := snapshotPath(filepath.Join(root, r.ID.String()), next.Revision)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	if err := publish(path, data); err != nil {
		t.Fatalf("publish snapshot without its link: %v", err)
	}
	return next
}

func blockCommand(t *testing.T, r run.Run) run.Command {
	t.Helper()
	cmd := commandFor(t, r, "block-1", run.CommandBlock)
	cmd.Reason = "a human must choose the next attempt"
	return cmd
}
