package fsx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// The record edge is the durable half of the store: a record is published once
// and never replaced, so a reader either sees the exact bytes that were made
// durable or nothing at all. It knows nothing about what a record means; the
// bound, the destination and the strictness are the caller's decision.
var (
	// ErrRecordExists reports that the target name was already published. The
	// first record is untouched, which makes a retry after a lost response safe.
	ErrRecordExists = errors.New("fsx: record already exists")
	// ErrRecordMissing reports that there is no record under the path.
	ErrRecordMissing = errors.New("fsx: record is missing")
	// ErrRecordRemoveSync reports a record that was unlinked but whose parent
	// directory could not be synced. The name is gone; its absence is not proven
	// durable, so the caller hears a distinct failure instead of a success.
	ErrRecordRemoveSync = errors.New("fsx: record removal sync failed")
	// ErrRecordNotRegular reports a directory, a link or another non-regular
	// entry where a record was expected.
	ErrRecordNotRegular = errors.New("fsx: record is not a regular file")
	// ErrRecordEmpty reports a file with no bytes: an empty file is not an
	// encoded record, so it must never decode into a zero value.
	ErrRecordEmpty = errors.New("fsx: record is empty")
	// ErrRecordTooLarge reports a record over the caller's byte bound, or a
	// bound that cannot admit any record.
	ErrRecordTooLarge = errors.New("fsx: record exceeds the byte bound")
	// ErrRecordMalformed reports bytes that are not one valid JSON document for
	// the destination type.
	ErrRecordMalformed = errors.New("fsx: record is malformed")
	// ErrRecordUnknownField reports a field the destination does not know. A
	// newer writer must not be silently truncated into an older shape.
	ErrRecordUnknownField = errors.New("fsx: record has an unknown field")
	// ErrRecordTrailingContent reports bytes after the first JSON value: one
	// record is one document.
	ErrRecordTrailingContent = errors.New("fsx: record has trailing content")
	// ErrStagingCleanup reports that a staged name could not be removed. After
	// a successful publication the record is durable; the error names the
	// leftover, it does not undo the publication.
	ErrStagingCleanup = errors.New("fsx: staged record cleanup failed")
	// ErrDurabilityUnsupported reports a platform with no proven way to sync a
	// directory entry. It refuses instead of claiming durability.
	ErrDurabilityUnsupported = errors.New("fsx: directory durability is not supported on this platform")
)

// The steps below are variables so a test can fail one step and prove the
// order: a publication is safe only if each step is the one the contract
// names. Production always uses the os calls.
var (
	stageCreate  = os.CreateTemp
	stageWrite   = func(file *os.File, data []byte) (int, error) { return file.Write(data) }
	stageSync    = func(file *os.File) error { return file.Sync() }
	stageClose   = func(file *os.File) error { return file.Close() }
	recordLink   = os.Link
	recordRemove = os.Remove
	dirMkdir     = os.Mkdir
	dirSync      = syncDir
)

// PublishRecord writes data to a staged file beside path, makes the staged
// bytes and name durable, and only then publishes path with a no-replace
// link. If path already exists it returns ErrRecordExists and the first bytes
// stay untouched; no other failure leaves a record visible under path.
//
// The staged file is created in the same directory as path, so the link stays
// on one filesystem and needs no copy. Its removal is attempted exactly once
// on every path; a removal failure after a successful publication is reported
// as ErrStagingCleanup rather than hidden.
//
// An empty payload is refused before anything is staged: ReadRecord never
// accepts zero bytes, so publishing one would make a permanent name no reader
// could ever accept.
func PublishRecord(path string, data []byte, perm fs.FileMode) (err error) {
	if len(data) == 0 {
		return fmt.Errorf("%w: %s", ErrRecordEmpty, path)
	}

	dir := filepath.Dir(path)

	stage, err := stageCreate(dir, "."+filepath.Base(path)+".stage-*")
	if err != nil {
		return fmt.Errorf("fsx: could not stage a record beside %s: %w", path, err)
	}
	stagePath := stage.Name()

	closed := false
	closeStage := func() error {
		if closed {
			return nil
		}
		closed = true
		return stageClose(stage)
	}

	cleaned := false
	cleanStage := func() error {
		if cleaned {
			return nil
		}
		cleaned = true
		if removeErr := recordRemove(stagePath); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			return fmt.Errorf("%w: could not remove %s: %w", ErrStagingCleanup, stagePath, removeErr)
		}
		return nil
	}
	defer func() {
		if cleanupErr := cleanStage(); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}()

	if _, err := stageWrite(stage, data); err != nil {
		_ = closeStage()
		return fmt.Errorf("fsx: could not write the staged record beside %s: %w", path, err)
	}
	if err := stageSync(stage); err != nil {
		_ = closeStage()
		return fmt.Errorf("fsx: could not sync the staged record beside %s: %w", path, err)
	}
	if err := closeStage(); err != nil {
		return fmt.Errorf("fsx: could not close the staged record beside %s: %w", path, err)
	}
	if err := applyMode(stagePath, perm); err != nil {
		return fmt.Errorf("fsx: could not apply the permissions to the staged record %s: %w", stagePath, err)
	}
	// The staged bytes are verified under their temporary name: a private mode
	// the filesystem ignored never becomes visible under the record's name.
	if err := verifyPrivateMode(path, stagePath, perm); err != nil {
		return err
	}

	if err := recordLink(stagePath, path); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%w: %s", ErrRecordExists, path)
		}
		return fmt.Errorf("fsx: could not publish %s: %w", path, err)
	}

	// The link exists, but the directory entry is what a restart finds: sync it
	// before reporting success. A failed sync withdraws the name so a reported
	// failure never leaves a record a later read could accept.
	if err := dirSync(dir); err != nil {
		syncErr := fmt.Errorf("fsx: could not sync the directory %s after publishing %s: %w", dir, path, err)
		if removeErr := recordRemove(path); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			return errors.Join(syncErr, fmt.Errorf("fsx: could not withdraw %s after a failed directory sync: %w", path, removeErr))
		}
		return syncErr
	}

	return nil
}

// PublishOnce creates path with data and never replaces it: a missing parent
// directory is created first, the bytes are staged beside the destination and
// made durable, and the name is published with a no-replace link. A destination
// that already exists is ErrRecordExists, and the bytes it already held are
// untouched.
//
// It is the write an immutable store wants - a verdict, a refutation and a
// stored prompt are named by what they judge, so replacing one would lose the
// evidence its name promised. The no-replace step is os.Link: link(2) on unix
// and CreateHardLink on Windows both fail when the destination exists, so one
// primitive covers every platform and no platform file is needed. Where the
// filesystem cannot link, the publication fails closed with the OS error
// instead of falling back to an exists-check two concurrent writers could both
// pass.
func PublishOnce(path string, data []byte, perm fs.FileMode) error {
	if err := EnsureDir(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return PublishRecord(path, data, perm)
}

// RemoveRecord unlinks one regular record and syncs its parent directory, so a
// restart cannot find the name a caller was told is gone.
//
// The name is inspected without following a link: a missing record is
// ErrRecordMissing, and a directory, a link or any other non-regular entry is
// ErrRecordNotRegular and is left alone. The removal is one unlink of the exact
// name, never a recursive delete: the record edge knows one file, not a tree.
//
// A failure to sync the parent after the unlink is ErrRecordRemoveSync. It is
// reported apart from an unlink failure because the states differ: after a sync
// failure the name is already gone but may not be durable; after an unlink
// failure the record remains and a retry can finish.
func RemoveRecord(path string) error {
	info, err := os.Lstat(path)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%w: %s", ErrRecordMissing, path)
	default:
		return fmt.Errorf("fsx: could not inspect the record %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrRecordNotRegular, path)
	}

	if err := recordRemove(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%w: %s", ErrRecordMissing, path)
		}
		return fmt.Errorf("fsx: could not remove the record %s: %w", path, err)
	}

	if err := dirSync(filepath.Dir(path)); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrRecordRemoveSync, path, err)
	}
	return nil
}

// ReadRecord opens path, refuses anything that is not one regular, non-empty,
// in-bound record, and decodes it into dst with strict JSON: an unknown field
// or a second document is a refusal, not a silently truncated value.
//
// limit is a hard cap in bytes. The file is inspected before it is read and
// the read buffer is never larger than the reported size, so a record bigger
// than the bound is refused without allocating for it. dst must be a non-nil
// pointer; it is only written when the whole record decoded, and a JSON null is
// refused because it carries no fields to read.
//
// A caller that must hash or compare the durable bytes uses ReadRecordWithBytes:
// re-encoding the decoded value would normalize a hand-edited spelling away.
func ReadRecord(path string, limit int64, dst any) error {
	_, err := ReadRecordWithBytes(path, limit, dst)
	return err
}

// ReadRecordWithBytes is ReadRecord that also returns the exact bytes it read
// and validated. They are a fresh copy, so mutating them never changes the
// record on disk, and they are the bytes strict decoding accepted rather than a
// re-encoding of dst.
func ReadRecordWithBytes(path string, limit int64, dst any) ([]byte, error) {
	if dst == nil {
		return nil, fmt.Errorf("fsx: the destination for %s is nil", path)
	}
	if limit <= 0 {
		return nil, fmt.Errorf("%w: the byte bound for %s is %d and cannot admit a record", ErrRecordTooLarge, path, limit)
	}

	// Lstat refuses a link before the open follows it: a record is the name this
	// store published, not a second name that points elsewhere.
	link, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrRecordMissing, path)
		}
		return nil, fmt.Errorf("fsx: could not inspect the record %s: %w", path, err)
	}
	if !link.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s", ErrRecordNotRegular, path)
	}
	if link.Size() == 0 {
		return nil, fmt.Errorf("%w: %s", ErrRecordEmpty, path)
	}
	if link.Size() > limit {
		return nil, fmt.Errorf("%w: %s holds %d bytes and the bound is %d", ErrRecordTooLarge, path, link.Size(), limit)
	}

	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrRecordMissing, path)
		}
		return nil, fmt.Errorf("fsx: could not open the record %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	// The handle is authoritative: the name may have been replaced between the
	// Lstat and the open.
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("fsx: could not inspect the open record %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s", ErrRecordNotRegular, path)
	}
	if info.Size() == 0 {
		return nil, fmt.Errorf("%w: %s", ErrRecordEmpty, path)
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%w: %s holds %d bytes and the bound is %d", ErrRecordTooLarge, path, info.Size(), limit)
	}

	data := make([]byte, info.Size())
	if _, err := io.ReadFull(file, data); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, fmt.Errorf("%w: %s changed while it was read", ErrRecordMalformed, path)
		}
		return nil, fmt.Errorf("fsx: could not read the record %s: %w", path, err)
	}

	var extra [1]byte
	switch n, readErr := io.ReadFull(file, extra[:]); {
	case n > 0:
		return nil, fmt.Errorf("%w: %s grew past the %d-byte bound while it was read", ErrRecordTooLarge, path, limit)
	case readErr != nil && !errors.Is(readErr, io.EOF):
		return nil, fmt.Errorf("fsx: could not finish reading the record %s: %w", path, readErr)
	}

	if err := decodeRecord(data, dst); err != nil {
		return nil, fmt.Errorf("fsx: record %s: %w", path, err)
	}
	return data, nil
}

// decodeRecord reads exactly one JSON document into dst. It is separate from
// the file handling so the strictness is one readable rule: unknown fields and
// trailing bytes are refusals, not tolerance.
//
// The document is decoded into a fresh value of the destination's element type
// and assigned only after the whole document is strict and complete, because
// encoding/json fills fields as it reads them: a record that fails on a later
// field would otherwise leave half a record in the caller's value. A JSON null
// is refused as well: it is a valid value with no fields, and decoding it is a
// silent no-op that would report a zero value as a read record.
func decodeRecord(data []byte, dst any) error {
	value := reflect.ValueOf(dst)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return fmt.Errorf("%w: the destination is not a non-nil pointer", ErrRecordMalformed)
	}

	fresh := reflect.New(value.Type().Elem())

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(fresh.Interface()); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: no JSON value", ErrRecordMalformed)
		}
		// encoding/json reports an unknown field as a plain error with this
		// wording; the sentinel lets a caller branch without matching text.
		if strings.Contains(err.Error(), "unknown field") {
			return fmt.Errorf("%w: %v", ErrRecordUnknownField, err)
		}
		return fmt.Errorf("%w: %v", ErrRecordMalformed, err)
	}

	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w", ErrRecordTrailingContent)
	}

	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("null")) {
		return fmt.Errorf("%w: a JSON null is not a record", ErrRecordMalformed)
	}

	value.Elem().Set(fresh.Elem())
	return nil
}

// EnsureDir creates every missing directory from the existing ancestor down,
// syncing the parent of each new entry, so a crash cannot leave a level that
// exists in memory but not on disk. An existing directory is a no-op; a
// non-directory in the path is a refusal.
func EnsureDir(path string, perm fs.FileMode) error {
	if path == "" {
		return fmt.Errorf("fsx: the directory path is empty")
	}
	clean := filepath.Clean(path)

	var missing []string
	for probe := clean; ; probe = filepath.Dir(probe) {
		info, err := os.Stat(probe)
		if err == nil {
			if !info.IsDir() {
				return fmt.Errorf("fsx: %s is not a directory", probe)
			}
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("fsx: could not inspect %s: %w", probe, err)
		}
		missing = append(missing, probe)
		parent := filepath.Dir(probe)
		if parent == probe {
			return fmt.Errorf("fsx: could not find an existing ancestor for %s", clean)
		}
	}
	slices.Reverse(missing)

	created := make([]string, 0, len(missing))
	for _, dir := range missing {
		if err := dirMkdir(dir, perm); err != nil {
			if !errors.Is(err, fs.ErrExist) {
				return fmt.Errorf("fsx: could not create the directory %s: %w", dir, err)
			}
			info, statErr := os.Stat(dir)
			if statErr != nil || !info.IsDir() {
				return fmt.Errorf("fsx: could not create the directory %s: %w", dir, err)
			}
		} else {
			created = append(created, dir)
		}
		// A private directory whose mode was not stored is refused and removed
		// while it is still empty: no private container stays world-readable.
		if err := verifyPrivateMode(dir, dir, perm); err != nil {
			removeCreatedDirs(created)
			return err
		}
		if err := dirSync(filepath.Dir(dir)); err != nil {
			return fmt.Errorf("fsx: could not sync the parent of the new directory %s: %w", dir, err)
		}
	}
	// An existing target is checked too: a directory created by an older
	// build on a filesystem that ignored its mode is already widened.
	if len(missing) == 0 {
		return verifyPrivateMode(clean, clean, perm)
	}
	return nil
}

// removeCreatedDirs removes the empty directories one EnsureDir call created,
// newest first. It is best effort: the permission error is what the caller
// needs to see.
func removeCreatedDirs(dirs []string) {
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Remove(dirs[i])
	}
}
