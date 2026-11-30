package lease_test

import (
	"bytes"
	"errors"
	"os"
	"testing"

	applease "github.com/biggs-100/odachi/internal/app/lease"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
)

func closeRequest(created applease.Lease) applease.CloseRequest {
	return applease.CloseRequest{
		Run: created.Record.Run, Attempt: created.Record.Attempt, Owner: created.Record.Owner,
		BaseCommit: created.Record.BaseCommit, BaseTree: created.Record.BaseTree,
		Surfaces: created.Record.Surfaces, Record: created.Record,
	}
}

func TestCloseRemovesOnlyTheExactSettledLease(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	other := leaseOf(t, repo, base, 2)
	recordPath, worktreePath := leasePaths(t, repo, created)
	otherRecord, otherWorktree := leasePaths(t, repo, other)
	files := &orderedFiles{worktree: worktreePath}
	spy := &spyGit{}

	outcome, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
		Git: spy, Files: files, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if outcome.Kind != domainlease.KindStale || !outcome.WorktreeRemoved || !outcome.RecordRemoved {
		t.Fatalf("outcome = %+v, want the exact lease removed", outcome)
	}
	if !files.worktreeGone {
		t.Fatal("Close removed the record before its worktree")
	}
	if len(spy.removals) != 1 || spy.removals[0] != worktreePath {
		t.Fatalf("worktree removals = %v, want only %s", spy.removals, worktreePath)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requirePresent(t, tombstonePathOf(t, repo, created.Record.ID))
	if _, err := applease.Read(storeRootOf(t, repo), other.Record.ID); err != nil {
		t.Fatalf("foreign lease record was touched: %v", err)
	}
	requirePresent(t, otherRecord)
	requirePresent(t, otherWorktree)
}

func TestCloseJournalOnlyCandidateTreeUsesTheDurableBindingAcrossReplay(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 9)
	recordPath, worktreePath := leasePaths(t, repo, created)
	durableRecord := recordBytes(t, recordPath)
	request := closeRequest(created)
	request.Record = domainlease.Record{}
	request.BaseTree = alternateCloseHash(created.Record.BaseTree)

	first, err := applease.Close(t.Context(), repo, request, applease.Recovery{
		Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if first.Kind != domainlease.KindStale || !first.WorktreeRemoved || !first.RecordRemoved {
		t.Fatalf("first outcome = %+v, want cleanup from the durable base binding", first)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)
	tombstoneBytes, err := os.ReadFile(tombstone)
	if err != nil || !bytes.Equal(tombstoneBytes, durableRecord) {
		t.Fatalf("tombstone did not retain the durable record: equal=%v err=%v", bytes.Equal(tombstoneBytes, durableRecord), err)
	}

	second, err := applease.Close(t.Context(), repo, request, applease.Recovery{
		Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("replay Close() error = %v", err)
	}
	if second.Kind != domainlease.KindNone || !second.WorktreeRemoved || !second.RecordRemoved {
		t.Fatalf("replay outcome = %+v, want an idempotent no-op", second)
	}
	after, err := os.ReadFile(tombstone)
	if err != nil || !bytes.Equal(after, tombstoneBytes) {
		t.Fatalf("replay changed the tombstone: equal=%v err=%v", bytes.Equal(after, tombstoneBytes), err)
	}
}

func TestCloseJournalOnlyRequestRefusesChangedBinding(t *testing.T) {
	tests := []struct {
		name   string
		change func(*applease.CloseRequest)
	}{
		{name: "base commit", change: func(request *applease.CloseRequest) { request.BaseCommit = alternateCloseHash(request.BaseCommit) }},
		{name: "owner", change: func(request *applease.CloseRequest) { request.Owner = "intruder" }},
		{name: "surfaces", change: func(request *applease.CloseRequest) { request.Surfaces = []string{"other.txt"} }},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			repo, base := newRepo(t)
			created := leaseOf(t, repo, base, 10)
			recordPath, worktreePath := leasePaths(t, repo, created)
			request := closeRequest(created)
			request.Record = domainlease.Record{}
			testCase.change(&request)
			spy := &spyGit{}

			_, err := applease.Close(t.Context(), repo, request, applease.Recovery{
				Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
			})
			if !errors.Is(err, applease.ErrLeaseChanged) {
				t.Fatalf("Close() error = %v, want ErrLeaseChanged", err)
			}
			requirePresent(t, recordPath)
			requirePresent(t, worktreePath)
			requireMissing(t, tombstonePathOf(t, repo, created.Record.ID))
			if len(spy.removals) != 0 {
				t.Fatalf("changed journal-only binding reached git: %v", spy.removals)
			}
		})
	}
}

func alternateCloseHash(hash string) string {
	if hash[0] == '0' {
		return "1" + hash[1:]
	}
	return "0" + hash[1:]
}

func TestCloseRefusesAChangedRecordWithoutPublishingCleanupAuthority(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 3)
	recordPath, worktreePath := leasePaths(t, repo, created)
	changed := bytes.Replace(recordBytes(t, recordPath), []byte(`"owner":"odachi-worker"`), []byte(`"owner":"intruder"`), 1)
	if err := os.WriteFile(recordPath, changed, 0o600); err != nil {
		t.Fatal(err)
	}
	spy := &spyGit{}

	_, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if !errors.Is(err, applease.ErrLeaseChanged) {
		t.Fatalf("Close() error = %v, want ErrLeaseChanged", err)
	}
	if after, readErr := os.ReadFile(recordPath); readErr != nil || !bytes.Equal(after, changed) {
		t.Fatalf("changed record was not preserved: %q, %v", after, readErr)
	}
	requirePresent(t, worktreePath)
	requireMissing(t, tombstonePathOf(t, repo, created.Record.ID))
	if len(spy.removals) != 0 {
		t.Fatalf("changed record reached git: %v", spy.removals)
	}
}

func TestCloseRefusesARequestForAnotherAttempt(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 4)
	request := closeRequest(created)
	request.Attempt = journalAttemptID(90)
	spy := &spyGit{}

	_, err := applease.Close(t.Context(), repo, request, applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if !errors.Is(err, applease.ErrLeaseForeign) {
		t.Fatalf("Close() error = %v, want ErrLeaseForeign", err)
	}
	recordPath, worktreePath := leasePaths(t, repo, created)
	requirePresent(t, recordPath)
	requirePresent(t, worktreePath)
	requireMissing(t, tombstonePathOf(t, repo, created.Record.ID))
	if len(spy.removals) != 0 {
		t.Fatalf("foreign request reached git: %v", spy.removals)
	}
}

func TestCloseResumesCleanupFromItsDurableTombstone(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 5)
	recordPath, worktreePath := leasePaths(t, repo, created)
	busy := errors.New("worktree busy")
	spy := &spyGit{removeErr: busy}
	attempts := &fixedAttempts{settled: true}

	first, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: attempts,
	})
	if !errors.Is(err, busy) || first.RecordRemoved || first.WorktreeRemoved {
		t.Fatalf("first Close() = %+v, %v; want worktree cleanup failure", first, err)
	}
	requirePresent(t, recordPath)
	requirePresent(t, worktreePath)
	requirePresent(t, tombstonePathOf(t, repo, created.Record.ID))

	spy.removeErr = nil
	second, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: attempts,
	})
	if err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
	if second.Kind != domainlease.KindStale || !second.WorktreeRemoved || !second.RecordRemoved {
		t.Fatalf("second outcome = %+v, want resumed cleanup", second)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requirePresent(t, tombstonePathOf(t, repo, created.Record.ID))
}

func TestCloseResumesATombstoneWithoutItsRecord(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 6)
	recordPath, worktreePath := leasePaths(t, repo, created)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)
	publishTombstone(t, tombstone, recordBytes(t, recordPath))
	if err := os.Remove(recordPath); err != nil {
		t.Fatal(err)
	}

	outcome, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
		Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if outcome.Kind != domainlease.KindStale || !outcome.WorktreeRemoved || !outcome.RecordRemoved {
		t.Fatalf("outcome = %+v, want tombstone-only cleanup", outcome)
	}
	requireMissing(t, worktreePath)
	requirePresent(t, tombstone)
}

func TestClosePreservesAChangedRecordBesideItsTombstone(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 7)
	recordPath, worktreePath := leasePaths(t, repo, created)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)
	publishTombstone(t, tombstone, recordBytes(t, recordPath))
	changed := bytes.Replace(recordBytes(t, recordPath), []byte(`"owner":"odachi-worker"`), []byte(`"owner":"intruder"`), 1)
	if err := os.WriteFile(recordPath, changed, 0o600); err != nil {
		t.Fatal(err)
	}
	spy := &spyGit{}

	_, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if !errors.Is(err, applease.ErrLeaseChanged) {
		t.Fatalf("Close() error = %v, want ErrLeaseChanged", err)
	}
	if after, readErr := os.ReadFile(recordPath); readErr != nil || !bytes.Equal(after, changed) {
		t.Fatalf("changed record was not preserved: %q, %v", after, readErr)
	}
	requirePresent(t, worktreePath)
	requirePresent(t, tombstone)
	if len(spy.removals) != 0 {
		t.Fatalf("changed record reached git: %v", spy.removals)
	}
}

func TestClosePreservesAPendingAttempt(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 8)
	recordPath, worktreePath := leasePaths(t, repo, created)
	spy := &spyGit{}

	outcome, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: false},
	})
	if err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if outcome.Kind != domainlease.KindLiveOrUnknown || outcome.Settlement != domainlease.SettlementRunning {
		t.Fatalf("outcome = %+v, want pending preservation", outcome)
	}
	requirePresent(t, recordPath)
	requirePresent(t, worktreePath)
	requireMissing(t, tombstonePathOf(t, repo, created.Record.ID))
	if len(spy.removals) != 0 {
		t.Fatalf("pending attempt reached git: %v", spy.removals)
	}
}

// TestCloseRemovesOnlyTheExactAbortProof: an aborted dispatch is cleanup
// authority only when the journal holds the same lease binding, and a changed
// proof preserves the record and its worktree.
func TestCloseRemovesOnlyTheExactAbortProof(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*applease.AbortProof)
		aborted bool
	}{
		{name: "exact proof", aborted: true},
		{name: "another lease", aborted: true, change: func(proof *applease.AbortProof) { proof.Lease = "ff" + proof.Lease[2:] }},
		{name: "another owner", aborted: true, change: func(proof *applease.AbortProof) { proof.Owner = "intruder" }},
		{name: "another surface", aborted: true, change: func(proof *applease.AbortProof) { proof.Surfaces = []string{"other.txt"} }},
		{name: "another base", aborted: true, change: func(proof *applease.AbortProof) { proof.BaseCommit = alternateCloseHash(proof.BaseCommit) }},
		{name: "not recorded", aborted: false},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			repo, base := newRepo(t)
			created := leaseOf(t, repo, base, 11)
			recordPath, worktreePath := leasePaths(t, repo, created)
			proof := applease.AbortProofOf(created.Record)
			if testCase.change != nil {
				testCase.change(&proof)
			}
			spy := &spyGit{}

			outcome, err := applease.Close(t.Context(), repo, closeRequest(created), applease.Recovery{
				Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{aborted: testCase.aborted, proof: proof},
			})
			if err != nil {
				t.Fatalf("Close() error = %v", err)
			}
			removed := outcome.WorktreeRemoved && outcome.RecordRemoved
			wantRemoved := testCase.name == "exact proof"
			if removed != wantRemoved {
				t.Fatalf("Close() removed = %v, want %v (outcome %+v)", removed, wantRemoved, outcome)
			}
			if wantRemoved {
				requireMissing(t, recordPath)
				requireMissing(t, worktreePath)
				return
			}
			requirePresent(t, recordPath)
			requirePresent(t, worktreePath)
			requireMissing(t, tombstonePathOf(t, repo, created.Record.ID))
			if len(spy.removals) != 0 {
				t.Fatalf("an unproven abort reached git: %v", spy.removals)
			}
		})
	}
}
