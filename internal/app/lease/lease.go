// Package lease creates and reads the durable lease of one managed worker
// attempt: a detached git worktree plus the record that binds it to the run, the
// attempt, the owner, the base tree and the surfaces the worker may edit.
//
// The order is the contract. Every input the domain can check is checked before
// git runs; the base is resolved before anything is created under the store; the
// worktree is created before the record, because the record is the claim; and a
// record that cannot be published removes the worktree this call created, so no
// unrecorded lease is left behind silently.
package lease

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

const (
	// Schema is the only record encoding this package writes or accepts. A newer
	// writer must not be silently read as an older shape.
	Schema = 1
	// MaxRecordBytes bounds every record this package reads, so a damaged or
	// hostile file cannot make a reader allocate without limit. A lease record is
	// a few hundred bytes.
	MaxRecordBytes int64 = 64 << 10
	// recordMode keeps a published record private to the clone that created it.
	recordMode fs.FileMode = 0o600
	// dirMode keeps the store's lease and worktree directories private.
	dirMode fs.FileMode = 0o700
	// nameSuffix is the one extension a record name carries.
	nameSuffix = ".json"
	// tombstoneSuffix names the durable tombstone a recovery publishes over a
	// settled lease: it preserves cleanup authority across a crash and keeps
	// Create from reusing the identity.
	tombstoneSuffix = ".recovered"
)

// The application names the states the domain cannot, because it owns no disk or
// repository. Each refusal wraps its cause, so errors.Is reaches both.
var (
	// ErrLeaseHeld reports an identity whose record or worktree already exists.
	ErrLeaseHeld = errors.New("lease is held")
	// ErrLeaseMissing reports an identity with no published record.
	ErrLeaseMissing = errors.New("lease record is missing")
	// ErrLeaseForeign reports a record whose own identity is not the one asked for.
	ErrLeaseForeign = errors.New("lease record belongs to another identity")
	// ErrSchemaUnknown reports a record whose schema this build does not speak.
	ErrSchemaUnknown = errors.New("lease record schema is unknown")
	// ErrBaseUnresolved reports a base that does not name a commit or whose tree
	// cannot be read.
	ErrBaseUnresolved = errors.New("lease base cannot be resolved")
	// ErrWorktreeUnavailable reports that the detached worktree could not be
	// created or prepared.
	ErrWorktreeUnavailable = errors.New("lease worktree is unavailable")
)

// Git is the repository edge the lease needs: where the clone store hangs from,
// how a base is resolved, and how a detached worktree is created and removed.
type Git interface {
	CommonDir(dir string) (string, error)
	Resolve(root, ref string) (string, error)
	TreeOf(root, commit string) (string, error)
	AddDetachedWorktree(root, path, base string) error
	RemoveWorktree(root, path string) error
}

// Files is the durable edge: ensuring the store directories exist, publishing
// a record that is never replaced, and removing one settled record.
type Files interface {
	EnsureDir(path string, perm fs.FileMode) error
	Publish(path string, data []byte, perm fs.FileMode) error
	RemoveRecord(path string) error
}

// Disk is the production Files over the fsx edge.
type Disk struct{}

// EnsureDir creates the missing directory levels and syncs each parent.
func (Disk) EnsureDir(path string, perm fs.FileMode) error { return fsx.EnsureDir(path, perm) }

// Publish publishes a record once; an existing name is refused.
func (Disk) Publish(path string, data []byte, perm fs.FileMode) error {
	return fsx.PublishRecord(path, data, perm)
}

// RemoveRecord unlinks one settled record and syncs its parent directory.
func (Disk) RemoveRecord(path string) error { return fsx.RemoveRecord(path) }

// Deps are the three edges a lease crosses: git, the filesystem and the clock.
// The clock is a port so a test can pin the record's canonical instant.
type Deps struct {
	Git   Git
	Files Files
	Now   func() time.Time
}

// validate refuses an unwired service before any work is attempted.
func (deps Deps) validate() error {
	switch {
	case deps.Git == nil:
		return errors.New("lease: the git adapter is missing")
	case deps.Files == nil:
		return errors.New("lease: the filesystem adapter is missing")
	case deps.Now == nil:
		return errors.New("lease: the clock is missing")
	default:
		return nil
	}
}

// Request is one lease to create. The identity is derived from Run and Attempt,
// never supplied: Base may be any spelling git resolves, and Surfaces are the
// repository-relative paths the worker is allowed to edit.
type Request struct {
	RepoDir  string
	Run      run.RunID
	Attempt  run.AttemptID
	Owner    string
	Base     string
	Surfaces []string
}

// Lease is what a created lease hands back: the record that is now durable, the
// absolute directory of the detached worktree, and the tree the base carries.
type Lease struct {
	Record   domainlease.Record
	Worktree string
	BaseTree string
}

// Create makes one detached worktree and publishes the record that claims it.
//
// The worktree and the record are both named by the derived identity, so a second
// call for the same run and attempt is refused instead of creating a second
// checkout. The base is resolved to a canonical commit before any directory
// exists; a publication that fails, including one that loses a no-replace race,
// removes only the worktree this call created.
func Create(request Request, deps Deps) (Lease, error) {
	if err := deps.validate(); err != nil {
		return Lease{}, err
	}
	draft, err := domainlease.NewDraft(request.Run, request.Attempt, request.Owner, request.Surfaces)
	if err != nil {
		return Lease{}, err
	}
	if strings.TrimSpace(request.RepoDir) == "" {
		return Lease{}, errors.New("lease: the repository directory is missing")
	}

	storeRoot, err := store.Root(request.RepoDir, deps.Git)
	if err != nil {
		return Lease{}, fmt.Errorf("lease: could not locate the clone store: %w", err)
	}
	worktree, err := WorktreePath(storeRoot, draft.ID())
	if err != nil {
		return Lease{}, err
	}
	recordPath, err := RecordPath(storeRoot, draft.ID())
	if err != nil {
		return Lease{}, err
	}
	tombstonePath, err := TombstonePath(storeRoot, draft.ID())
	if err != nil {
		return Lease{}, err
	}

	if err := refuseHeld("worktree", worktree); err != nil {
		return Lease{}, err
	}
	if err := refuseHeld("record", recordPath); err != nil {
		return Lease{}, err
	}
	// A tombstone owns the identity even after the old record is gone. Refusing
	// it here keeps a new worktree and record out of a cleanup that may still be
	// finishing, and stops the identity from being reused.
	if err := refuseHeld("tombstone", tombstonePath); err != nil {
		return Lease{}, err
	}

	baseCommit, err := deps.Git.Resolve(request.RepoDir, request.Base)
	if err != nil {
		return Lease{}, fmt.Errorf("%w: %w", ErrBaseUnresolved, err)
	}
	baseTree, err := deps.Git.TreeOf(request.RepoDir, baseCommit)
	if err != nil {
		return Lease{}, fmt.Errorf("%w: the tree of %s: %w", ErrBaseUnresolved, baseCommit, err)
	}

	record, err := draft.Record(baseCommit, baseTree, deps.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return Lease{}, err
	}
	data, err := encode(record)
	if err != nil {
		return Lease{}, err
	}

	if err := deps.Files.EnsureDir(store.Path(storeRoot, store.Worktrees), dirMode); err != nil {
		return Lease{}, fmt.Errorf("%w: %w", ErrWorktreeUnavailable, err)
	}
	if err := deps.Files.EnsureDir(filepath.Dir(recordPath), dirMode); err != nil {
		return Lease{}, fmt.Errorf("lease: could not prepare the record directory: %w", err)
	}

	if err := deps.Git.AddDetachedWorktree(request.RepoDir, worktree, baseCommit); err != nil {
		// Two creators can pass the existence check together; the loser of that
		// race meets the other's directory here and hears the identity is held.
		if present, checkErr := exists(worktree); checkErr == nil && present {
			return Lease{}, fmt.Errorf("%w: %s appeared while the lease was created: %w", ErrLeaseHeld, worktree, err)
		}
		return Lease{}, fmt.Errorf("%w: %s: %w", ErrWorktreeUnavailable, worktree, err)
	}

	if err := deps.Files.Publish(recordPath, data, recordMode); err != nil {
		published := fmt.Errorf("lease: could not publish %s: %w", recordPath, err)
		if errors.Is(err, fsx.ErrRecordExists) {
			published = fmt.Errorf("%w: %s was published while the lease was created: %w", ErrLeaseHeld, recordPath, err)
		}
		if cleanupErr := deps.Git.RemoveWorktree(request.RepoDir, worktree); cleanupErr != nil {
			return Lease{}, errors.Join(published, fmt.Errorf("lease: could not remove the unrecorded worktree %s: %w", worktree, cleanupErr))
		}
		return Lease{}, published
	}

	return Lease{Record: record, Worktree: worktree, BaseTree: baseTree}, nil
}

// Read returns the record published under id in the clone store at storeRoot. A
// record is read strictly: an unknown field, an unknown schema, a malformed value
// or another identity is refused, and only an absent name is ErrLeaseMissing.
func Read(storeRoot string, id domainlease.ID) (domainlease.Record, error) {
	recordPath, err := RecordPath(storeRoot, id)
	if err != nil {
		return domainlease.Record{}, err
	}

	var wire recordWire
	if err := fsx.ReadRecord(recordPath, MaxRecordBytes, &wire); err != nil {
		if errors.Is(err, fsx.ErrRecordMissing) {
			return domainlease.Record{}, fmt.Errorf("%w: %s", ErrLeaseMissing, recordPath)
		}
		return domainlease.Record{}, err
	}
	if wire.Schema != Schema {
		return domainlease.Record{}, fmt.Errorf("%w: %s holds schema %d and this build speaks %d", ErrSchemaUnknown, recordPath, wire.Schema, Schema)
	}

	record, err := recordFromWire(wire)
	if err != nil {
		return domainlease.Record{}, fmt.Errorf("lease: record %s: %w", recordPath, err)
	}
	if record.ID != id {
		return domainlease.Record{}, fmt.Errorf("%w: %s names %s", ErrLeaseForeign, recordPath, record.ID)
	}
	return record, nil
}

// WorktreePath names the detached worktree of one lease. Both halves come from
// the validated identity, never from caller text, so no spelling can escape the
// store's directory.
func WorktreePath(storeRoot string, id domainlease.ID) (string, error) {
	if err := id.Validate(); err != nil {
		return "", fmt.Errorf("lease: %w", err)
	}
	return storeEntry(storeRoot, store.Worktrees, id.String())
}

// RecordPath names the record of one lease.
func RecordPath(storeRoot string, id domainlease.ID) (string, error) {
	if err := id.Validate(); err != nil {
		return "", fmt.Errorf("lease: %w", err)
	}
	return storeEntry(storeRoot, store.Leases, id.String()+nameSuffix)
}

// TombstonePath names the durable tombstone one recovery publishes over a lease
// identity. The name is deterministic so Create can refuse it before creating
// anything.
func TombstonePath(storeRoot string, id domainlease.ID) (string, error) {
	if err := id.Validate(); err != nil {
		return "", fmt.Errorf("lease: %w", err)
	}
	return storeEntry(storeRoot, store.Leases, id.String()+tombstoneSuffix)
}

// storeEntry joins one validated name under one store entry, refusing a missing
// root so a relative join cannot resolve against the process directory.
func storeEntry(storeRoot, entry, name string) (string, error) {
	if strings.TrimSpace(storeRoot) == "" {
		return "", errors.New("lease: the store root is missing")
	}
	return store.Path(storeRoot, entry+"/"+name), nil
}

// refuseHeld turns an existing name into the held-lease refusal. Any other
// inspection failure fails closed, because a lease that cannot prove the name is
// free must not claim it.
func refuseHeld(kind, path string) error {
	present, err := exists(path)
	if err != nil {
		return err
	}
	if present {
		return fmt.Errorf("%w: the %s %s already exists", ErrLeaseHeld, kind, path)
	}
	return nil
}

// exists reports whether the name is taken, without following a link: a link
// where a lease belongs is still a held name.
func exists(path string) (bool, error) {
	_, err := os.Lstat(path)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, fmt.Errorf("lease: could not inspect %s: %w", path, err)
	}
}

// recordWire is the canonical document: one snake_case field per record field,
// every field present, so the bytes are a function of the value alone.
type recordWire struct {
	Schema     int      `json:"schema"`
	ID         string   `json:"id"`
	Run        string   `json:"run"`
	Attempt    string   `json:"attempt"`
	Owner      string   `json:"owner"`
	BaseCommit string   `json:"base_commit"`
	BaseTree   string   `json:"base_tree"`
	Surfaces   []string `json:"surfaces"`
	CreatedAt  string   `json:"created_at"`
}

// encode returns the canonical bytes of one record, validating it first so this
// package never publishes a value the domain refuses.
func encode(record domainlease.Record) ([]byte, error) {
	if err := record.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(recordWire{
		Schema:     Schema,
		ID:         record.ID.String(),
		Run:        record.Run.String(),
		Attempt:    record.Attempt.String(),
		Owner:      record.Owner,
		BaseCommit: record.BaseCommit,
		BaseTree:   record.BaseTree,
		Surfaces:   slices.Clone(record.Surfaces),
		CreatedAt:  record.CreatedAt,
	})
}

// recordFromWire rebuilds and validates the domain value a strict decode produced.
func recordFromWire(wire recordWire) (domainlease.Record, error) {
	id, err := domainlease.ParseID(wire.ID)
	if err != nil {
		return domainlease.Record{}, err
	}
	runID, err := run.ParseRunID(wire.Run)
	if err != nil {
		return domainlease.Record{}, err
	}
	attemptID, err := run.ParseAttemptID(wire.Attempt)
	if err != nil {
		return domainlease.Record{}, err
	}

	record := domainlease.Record{
		ID:         id,
		Run:        runID,
		Attempt:    attemptID,
		Owner:      wire.Owner,
		BaseCommit: wire.BaseCommit,
		BaseTree:   wire.BaseTree,
		Surfaces:   slices.Clone(wire.Surfaces),
		CreatedAt:  wire.CreatedAt,
	}
	if err := record.Validate(); err != nil {
		return domainlease.Record{}, err
	}
	return record, nil
}
