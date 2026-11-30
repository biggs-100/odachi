package fsx

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// recordPayload is the shape a caller hands to ReadRecord: the reader stays
// generic, so the strictness is proven on a shape the caller owns.
type recordPayload struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
}

// stubHook replaces one injectable filesystem step for a single test and puts
// the real one back afterwards, so a failure is ordered instead of accidental.
func stubHook[T any](t *testing.T, hook *T, replacement T) {
	t.Helper()
	previous := *hook
	*hook = replacement
	t.Cleanup(func() { *hook = previous })
}

// dirNames returns the entry names of dir, sorted, so a test can say exactly
// what is visible after a failure.
func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names
}

// TestPublishRecordWritesExactBytesWithNoStagedFileLeft: a published record is
// the bytes the caller gave, and the staging name is gone, so a reader can
// never see a half-written or duplicated file.
func TestPublishRecordWritesExactBytesWithNoStagedFileLeft(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	data := []byte(`{"version":1,"name":"uno"}`)

	if err := PublishRecord(path, data, 0o600); err != nil {
		t.Fatalf("PublishRecord: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the published record: %v", err)
	}
	if string(got) != string(data) {
		t.Errorf("published bytes = %q, want exactly %q", got, data)
	}
	if names := dirNames(t, dir); !slices.Equal(names, []string{"record.json"}) {
		t.Errorf("directory after publish = %v, want only record.json", names)
	}
}

// TestPublishRecordRefusesAnEmptyPayloadBeforeStaging: an empty payload would
// publish a name ReadRecord always refuses, so it must be refused before the
// staging file exists and before the target name is linked.
func TestPublishRecordRefusesAnEmptyPayloadBeforeStaging(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	staged := false
	stubHook(t, &stageCreate, func(dir, pattern string) (*os.File, error) {
		staged = true
		return os.CreateTemp(dir, pattern)
	})

	for _, data := range [][]byte{nil, {}} {
		err := PublishRecord(path, data, 0o600)
		if !errors.Is(err, ErrRecordEmpty) {
			t.Fatalf("PublishRecord with %d bytes error = %v, want ErrRecordEmpty", len(data), err)
		}
		if !strings.Contains(err.Error(), path) {
			t.Errorf("error %q does not name the target %s", err, path)
		}
	}
	if staged {
		t.Error("PublishRecord staged a file for an empty payload")
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Errorf("directory after an empty payload = %v, want no visible record", names)
	}
}

// TestPublishRecordRefusesASecondRecordAndKeepsTheFirstBytes: publication is
// no-replace, so a retry cannot overwrite the record already on disk.
func TestPublishRecordRefusesASecondRecordAndKeepsTheFirstBytes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := PublishRecord(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("first PublishRecord: %v", err)
	}

	err := PublishRecord(path, []byte(`{"version":2}`), 0o600)
	if !errors.Is(err, ErrRecordExists) {
		t.Fatalf("second PublishRecord error = %v, want ErrRecordExists", err)
	}

	got, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("read after the refused publish: %v", readErr)
	}
	if string(got) != `{"version":1}` {
		t.Errorf("the refused publish changed the bytes to %q", got)
	}
	if names := dirNames(t, dir); !slices.Equal(names, []string{"record.json"}) {
		t.Errorf("directory after the refused publish = %v, want only record.json", names)
	}
}

// TestPublishRecordSyncsTheStagedFileBeforeLinkingAndTheParentAfter: durability
// is an order, not a set of calls - a link before fsync can publish an empty
// name after a crash, and a missing parent sync can lose the name itself.
func TestPublishRecordSyncsTheStagedFileBeforeLinkingAndTheParentAfter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	var ops []string
	stubHook(t, &stageCreate, func(dir, pattern string) (*os.File, error) {
		ops = append(ops, "create")
		return os.CreateTemp(dir, pattern)
	})
	stubHook(t, &stageWrite, func(file *os.File, data []byte) (int, error) {
		ops = append(ops, "write")
		return file.Write(data)
	})
	stubHook(t, &stageSync, func(file *os.File) error {
		ops = append(ops, "sync-file")
		return file.Sync()
	})
	stubHook(t, &stageClose, func(file *os.File) error {
		ops = append(ops, "close")
		return file.Close()
	})
	stubHook(t, &recordLink, func(oldname, newname string) error {
		ops = append(ops, "link")
		return os.Link(oldname, newname)
	})
	stubHook(t, &dirSync, func(target string) error {
		ops = append(ops, "sync-dir")
		return syncDir(target)
	})
	stubHook(t, &recordRemove, func(name string) error {
		ops = append(ops, "remove-stage")
		return os.Remove(name)
	})

	if err := PublishRecord(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("PublishRecord: %v", err)
	}

	// remove-stage is the staging cleanup: exactly once, after the publication
	// link and after the parent directory was synced.
	want := []string{"create", "write", "sync-file", "close", "link", "sync-dir", "remove-stage"}
	if !slices.Equal(ops, want) {
		t.Errorf("publication order = %v, want %v", ops, want)
	}
}

// TestPublishRecordLeavesNoRecordWhenTheStagedWriteFails: a write error must
// never leave the target name behind, not even a complete-looking empty one.
func TestPublishRecordLeavesNoRecordWhenTheStagedWriteFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	stubHook(t, &stageWrite, func(*os.File, []byte) (int, error) {
		return 0, errors.New("injected write failure")
	})

	if err := PublishRecord(path, []byte(`{"version":1}`), 0o600); err == nil {
		t.Fatal("PublishRecord succeeded after an injected write failure")
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Errorf("directory after a write failure = %v, want no visible record", names)
	}
}

// TestPublishRecordLeavesNoRecordWhenTheStagedSyncFails: an unsynced file is
// not durable, so its name must never reach the target.
func TestPublishRecordLeavesNoRecordWhenTheStagedSyncFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	stubHook(t, &stageSync, func(*os.File) error { return errors.New("injected sync failure") })

	if err := PublishRecord(path, []byte(`{"version":1}`), 0o600); err == nil {
		t.Fatal("PublishRecord succeeded after an injected file sync failure")
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Errorf("directory after a file sync failure = %v, want no visible record", names)
	}
}

// TestPublishRecordLeavesNoRecordWhenTheStagedCloseFails: a close error is an
// unknown state, so the target stays absent and the staging name is removed.
func TestPublishRecordLeavesNoRecordWhenTheStagedCloseFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	stubHook(t, &stageClose, func(file *os.File) error {
		_ = file.Close()
		return errors.New("injected close failure")
	})

	if err := PublishRecord(path, []byte(`{"version":1}`), 0o600); err == nil {
		t.Fatal("PublishRecord succeeded after an injected close failure")
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Errorf("directory after a close failure = %v, want no visible record", names)
	}
}

// TestPublishRecordLeavesNoRecordWhenThePublicationLinkFails: a failed link is
// not a publication, so nothing under the target name exists afterwards.
func TestPublishRecordLeavesNoRecordWhenThePublicationLinkFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	stubHook(t, &recordLink, func(string, string) error { return errors.New("injected link failure") })

	if err := PublishRecord(path, []byte(`{"version":1}`), 0o600); err == nil {
		t.Fatal("PublishRecord succeeded after an injected link failure")
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Errorf("directory after a link failure = %v, want no visible record", names)
	}
}

// TestPublishRecordWithdrawsTheRecordWhenTheParentSyncFails: the name is only
// as durable as its directory entry, so a failed parent sync rolls the name
// back instead of reporting a failure while leaving it visible.
func TestPublishRecordWithdrawsTheRecordWhenTheParentSyncFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	stubHook(t, &dirSync, func(string) error { return errors.New("injected parent sync failure") })

	if err := PublishRecord(path, []byte(`{"version":1}`), 0o600); err == nil {
		t.Fatal("PublishRecord succeeded after an injected parent sync failure")
	}
	if _, err := os.ReadFile(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the record is still visible after a parent sync failure: %v", err)
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Errorf("directory after a parent sync failure = %v, want no visible record", names)
	}
}

// TestPublishRecordReportsAStagingCleanupFailureAfterPublishing: once the
// record is published, failing to remove the staging name is reported, not
// swallowed - the caller has to know a duplicate was left behind.
func TestPublishRecordReportsAStagingCleanupFailureAfterPublishing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")

	stubHook(t, &recordRemove, func(name string) error {
		if strings.Contains(filepath.Base(name), ".stage-") {
			return errors.New("injected cleanup failure")
		}
		return os.Remove(name)
	})

	err := PublishRecord(path, []byte(`{"version":1}`), 0o600)
	if !errors.Is(err, ErrStagingCleanup) {
		t.Fatalf("PublishRecord error = %v, want ErrStagingCleanup", err)
	}
	got, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("the record was not published despite a successful link: %v", readErr)
	}
	if string(got) != `{"version":1}` {
		t.Errorf("published bytes = %q, want the staged bytes", got)
	}
	if names := dirNames(t, dir); len(names) != 2 {
		t.Errorf("directory after a cleanup failure = %v, want the record plus the leaked staging name", names)
	}
}

// TestReadRecordDecodesOneCompleteRecord: the happy path must accept a value
// followed only by whitespace, which is how an encoder ends a document.
func TestReadRecordDecodesOneCompleteRecord(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := os.WriteFile(path, []byte("{\"version\":3,\"name\":\"tres\"}\n"), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var got recordPayload
	if err := ReadRecord(path, 128, &got); err != nil {
		t.Fatalf("ReadRecord: %v", err)
	}
	want := recordPayload{Version: 3, Name: "tres"}
	if got != want {
		t.Errorf("decoded record = %+v, want %+v", got, want)
	}
}

// TestReadRecordRefusesAMissingRecord: an absent record is a refusal, never an
// empty value that a caller could mistake for a real state.
func TestReadRecordRefusesAMissingRecord(t *testing.T) {
	var got recordPayload
	err := ReadRecord(filepath.Join(t.TempDir(), "absent.json"), 128, &got)
	if !errors.Is(err, ErrRecordMissing) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordMissing", err)
	}
}

// TestReadRecordRefusesADirectoryTarget: a directory is not a record, and
// reading it would return platform-dependent nonsense.
func TestReadRecordRefusesADirectoryTarget(t *testing.T) {
	var got recordPayload
	err := ReadRecord(t.TempDir(), 128, &got)
	if !errors.Is(err, ErrRecordNotRegular) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordNotRegular", err)
	}
}

// TestReadRecordRefusesASymlinkTarget: a link is a second name the caller did
// not publish, so following it would read outside the record namespace.
func TestReadRecordRefusesASymlinkTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.json")
	if err := os.WriteFile(target, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("seed target: %v", err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("this machine refused to create a symlink, so refusing a link target cannot be proven here: %v", err)
	}

	var got recordPayload
	err := ReadRecord(link, 128, &got)
	if !errors.Is(err, ErrRecordNotRegular) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordNotRegular", err)
	}
}

// TestReadRecordRefusesAnEmptyRecord: zero bytes is not a JSON document, and
// decoding it would answer a zero value instead of a refusal.
func TestReadRecordRefusesAnEmptyRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.json")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("seed empty record: %v", err)
	}

	var got recordPayload
	err := ReadRecord(path, 128, &got)
	if !errors.Is(err, ErrRecordEmpty) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordEmpty", err)
	}
}

// TestReadRecordRefusesARecordLargerThanTheBoundAndLeavesTheDestinationUntouched:
// the bound is a hard cap, so an oversized record is refused before any decode
// can write into the caller's destination.
func TestReadRecordRefusesARecordLargerThanTheBoundAndLeavesTheDestinationUntouched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"name":"demasiado largo"}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	got := recordPayload{Version: 7}
	err := ReadRecord(path, 8, &got)
	if !errors.Is(err, ErrRecordTooLarge) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordTooLarge", err)
	}
	if got.Version != 7 {
		t.Errorf("destination changed to %+v after an oversized refusal", got)
	}
}

// TestReadRecordAcceptsARecordExactlyAtTheBound: the bound is inclusive, so a
// caller that sizes it from the record is not refused by one byte.
func TestReadRecordAcceptsARecordExactlyAtTheBound(t *testing.T) {
	data := []byte(`{"version":1}`)
	path := filepath.Join(t.TempDir(), "exact.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var got recordPayload
	if err := ReadRecord(path, int64(len(data)), &got); err != nil {
		t.Fatalf("ReadRecord at the exact bound: %v", err)
	}
	if got.Version != 1 {
		t.Errorf("decoded version = %d, want 1", got.Version)
	}
}

// TestReadRecordRefusesMalformedJSON: a record that does not parse is a
// refusal, not a partially filled destination.
func TestReadRecordRefusesMalformedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte(`{"version":`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var got recordPayload
	err := ReadRecord(path, 128, &got)
	if !errors.Is(err, ErrRecordMalformed) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordMalformed", err)
	}
}

// TestReadRecordRefusesALiteralNullRecordAndLeavesTheDestinationUntouched: a
// JSON null is a valid value with no fields, so decoding it would answer a
// zero value as if a record had been read. The encoded form is the same value
// with surrounding whitespace, which an encoder may add.
func TestReadRecordRefusesALiteralNullRecordAndLeavesTheDestinationUntouched(t *testing.T) {
	for _, document := range []string{"null", "  null \n"} {
		t.Run(strings.TrimSpace(document), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "null.json")
			if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
				t.Fatalf("seed record: %v", err)
			}

			got := recordPayload{Version: 7, Name: "siete"}
			err := ReadRecord(path, 128, &got)
			if !errors.Is(err, ErrRecordMalformed) {
				t.Fatalf("ReadRecord error = %v, want ErrRecordMalformed", err)
			}
			if got != (recordPayload{Version: 7, Name: "siete"}) {
				t.Errorf("destination = %+v after a null record, want it untouched", got)
			}
		})
	}
}

// TestReadRecordLeavesEveryFieldUntouchedWhenTheDecodeFailsHalfway: the decoder
// fills fields as it reads them, so a record that fails on a later field or an
// unknown one must still leave the caller's value exactly as it arrived.
func TestReadRecordLeavesEveryFieldUntouchedWhenTheDecodeFailsHalfway(t *testing.T) {
	tests := []struct {
		name    string
		record  string
		wantErr error
	}{
		{"type-invalid field", `{"version":7,"name":5}`, ErrRecordMalformed},
		{"unknown field after a valid one", `{"version":7,"future":true}`, ErrRecordUnknownField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "partial.json")
			if err := os.WriteFile(path, []byte(tc.record), 0o600); err != nil {
				t.Fatalf("seed record: %v", err)
			}

			got := recordPayload{Version: 1, Name: "antes"}
			err := ReadRecord(path, 128, &got)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ReadRecord error = %v, want %v", err, tc.wantErr)
			}
			if got != (recordPayload{Version: 1, Name: "antes"}) {
				t.Errorf("destination = %+v after a refused decode, want it untouched", got)
			}
		})
	}
}

// TestReadRecordRefusesAnInvalidDestinationWithoutPanicking: the destination
// is the caller's value, and a nil or non-pointer one is a refusal, never a
// panic in the middle of a read.
func TestReadRecordRefusesAnInvalidDestinationWithoutPanicking(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	if err := os.WriteFile(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	tests := []struct {
		name    string
		dst     any
		wantErr error
	}{
		{"nil interface", nil, nil},
		{"typed nil pointer", (*recordPayload)(nil), ErrRecordMalformed},
		{"non-pointer", recordPayload{}, ErrRecordMalformed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ReadRecord(path, 128, tc.dst)
			if err == nil {
				t.Fatalf("ReadRecord accepted a %s destination", tc.name)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("ReadRecord error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// TestReadRecordRefusesAnUnknownField: strict decoding keeps a newer writer
// from silently dropping a fact this reader does not understand.
func TestReadRecordRefusesAnUnknownField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unknown.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"future":true}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var got recordPayload
	err := ReadRecord(path, 128, &got)
	if !errors.Is(err, ErrRecordUnknownField) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordUnknownField", err)
	}
}

// TestReadRecordRefusesTrailingContent: one record is one document, so bytes
// after the value are a refusal instead of a silently ignored second record.
func TestReadRecordRefusesTrailingContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trailing.json")
	if err := os.WriteFile(path, []byte(`{"version":1}{"version":2}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var got recordPayload
	err := ReadRecord(path, 128, &got)
	if !errors.Is(err, ErrRecordTrailingContent) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordTrailingContent", err)
	}
}

// TestReadRecordWithBytesReturnsTheExactValidatedBytes: hashing and idempotency
// must cover the bytes that were published, so the strict reader hands them back
// instead of forcing the caller to re-encode a normalized copy.
func TestReadRecordWithBytesReturnsTheExactValidatedBytes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	data := []byte("{\"version\": 3, \"name\": \"tres\"}\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var got recordPayload
	exact, err := ReadRecordWithBytes(path, int64(len(data)), &got)
	if err != nil {
		t.Fatalf("ReadRecordWithBytes: %v", err)
	}
	if !bytes.Equal(exact, data) {
		t.Errorf("returned bytes = %q, want exactly %q", exact, data)
	}
	if got != (recordPayload{Version: 3, Name: "tres"}) {
		t.Errorf("decoded record = %+v, want version 3 name tres", got)
	}

	// The bytes are the reader's copy: changing them cannot rewrite the record.
	exact[0] = 'X'
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the record after mutating the returned bytes: %v", err)
	}
	if !bytes.Equal(onDisk, data) {
		t.Errorf("record after mutating the returned bytes = %q, want %q", onDisk, data)
	}
}

// TestReadRecordWithBytesKeepsEveryRefusalAndReturnsNoBytes: the strict read is
// one implementation, so the byte-returning API refuses the same documents and
// never hands back bytes for a record it rejected.
func TestReadRecordWithBytesKeepsEveryRefusalAndReturnsNoBytes(t *testing.T) {
	tests := []struct {
		name     string
		document string
		bound    int64
		missing  bool
		want     error
	}{
		{"missing record", "", 128, true, ErrRecordMissing},
		{"empty record", "", 128, false, ErrRecordEmpty},
		{"malformed JSON", `{"version":`, 128, false, ErrRecordMalformed},
		{"unknown field", `{"version":1,"future":true}`, 128, false, ErrRecordUnknownField},
		{"trailing content", `{"version":1}{"version":2}`, 128, false, ErrRecordTrailingContent},
		{"null document", "  null \n", 128, false, ErrRecordMalformed},
		{"over the bound", `{"version":1}`, 4, false, ErrRecordTooLarge},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "record.json")
			if !tc.missing {
				if err := os.WriteFile(path, []byte(tc.document), 0o600); err != nil {
					t.Fatalf("seed record: %v", err)
				}
			}

			got := recordPayload{Version: 7, Name: "siete"}
			exact, err := ReadRecordWithBytes(path, tc.bound, &got)
			if !errors.Is(err, tc.want) {
				t.Fatalf("ReadRecordWithBytes error = %v, want %v", err, tc.want)
			}
			if exact != nil {
				t.Errorf("returned bytes = %q after %s, want none", exact, tc.name)
			}
			if got != (recordPayload{Version: 7, Name: "siete"}) {
				t.Errorf("destination = %+v after %s, want it untouched", got, tc.name)
			}
		})
	}
}

// TestReadRecordRefusesANonPositiveBound: a bound of zero cannot admit any
// record, so it is refused as a caller error instead of reading everything.
func TestReadRecordRefusesANonPositiveBound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	if err := os.WriteFile(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var got recordPayload
	err := ReadRecord(path, 0, &got)
	if !errors.Is(err, ErrRecordTooLarge) {
		t.Fatalf("ReadRecord error = %v, want ErrRecordTooLarge for a zero bound", err)
	}
}

// TestRemoveRecordUnlinksARegularRecordAndSyncsItsParent: a lease record is the
// claim, so removing it is one unlink of the exact name plus the parent sync that
// makes the absence durable.
func TestRemoveRecordUnlinksARegularRecordAndSyncsItsParent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := os.WriteFile(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	var ops []string
	stubHook(t, &recordRemove, func(name string) error {
		ops = append(ops, "remove")
		return os.Remove(name)
	})
	stubHook(t, &dirSync, func(target string) error {
		ops = append(ops, "sync-dir")
		return syncDir(target)
	})

	if err := RemoveRecord(path); err != nil {
		t.Fatalf("RemoveRecord: %v", err)
	}
	if got := []string{"remove", "sync-dir"}; !slices.Equal(ops, got) {
		t.Errorf("removal order = %v, want %v", ops, got)
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the record is still visible: %v", err)
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Errorf("directory after removal = %v, want it empty", names)
	}
}

// TestRemoveRecordRefusesAMissingRecord: an absent record is already the
// desired state, but it is reported so a caller knows it removed nothing.
func TestRemoveRecordRefusesAMissingRecord(t *testing.T) {
	err := RemoveRecord(filepath.Join(t.TempDir(), "absent.json"))
	if !errors.Is(err, ErrRecordMissing) {
		t.Fatalf("RemoveRecord error = %v, want ErrRecordMissing", err)
	}
}

// TestRemoveRecordRefusesADirectory: a directory is not a record, and deleting
// one through the record edge would remove a tree this edge never published.
func TestRemoveRecordRefusesADirectory(t *testing.T) {
	dir := t.TempDir()
	err := RemoveRecord(dir)
	if !errors.Is(err, ErrRecordNotRegular) {
		t.Fatalf("RemoveRecord error = %v, want ErrRecordNotRegular", err)
	}
	if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
		t.Fatalf("the refused directory is gone: %v", statErr)
	}
}

// TestRemoveRecordRefusesASymlinkAndKeepsItsTarget: a link is a second name the
// record edge did not publish, so removing through it would delete another
// caller's bytes.
func TestRemoveRecordRefusesASymlinkAndKeepsItsTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.json")
	if err := os.WriteFile(target, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("seed target: %v", err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("this machine refused to create a symlink, so refusing a link cannot be proven here: %v", err)
	}

	err := RemoveRecord(link)
	if !errors.Is(err, ErrRecordNotRegular) {
		t.Fatalf("RemoveRecord(link) error = %v, want ErrRecordNotRegular", err)
	}
	if _, statErr := os.Lstat(target); statErr != nil {
		t.Errorf("the link target was removed with the link: %v", statErr)
	}
	if _, statErr := os.Lstat(link); statErr != nil {
		t.Errorf("the refused link was removed: %v", statErr)
	}
}

// TestRemoveRecordReportsAFailedParentSyncAfterTheUnlink: the name is gone, but
// its absence is not durable, so the failure is a distinct typed error instead of
// a success or a generic unlink failure.
func TestRemoveRecordReportsAFailedParentSyncAfterTheUnlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := os.WriteFile(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	stubHook(t, &dirSync, func(string) error { return errors.New("injected parent sync failure") })

	err := RemoveRecord(path)
	if !errors.Is(err, ErrRecordRemoveSync) {
		t.Fatalf("RemoveRecord error = %v, want ErrRecordRemoveSync", err)
	}
	if errors.Is(err, ErrRecordMissing) {
		t.Errorf("a sync failure after the unlink was reported as a missing record: %v", err)
	}
	if _, statErr := os.Lstat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("the record survived a reported removal: %v", statErr)
	}
}

// TestRemoveRecordReportsAFailedUnlinkAndKeepsTheName: a removal that did not
// happen is an error, and the record stays readable so a retry can finish.
func TestRemoveRecordReportsAFailedUnlinkAndKeepsTheName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := os.WriteFile(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	stubHook(t, &recordRemove, func(string) error { return errors.New("injected unlink failure") })

	err := RemoveRecord(path)
	if err == nil || errors.Is(err, ErrRecordRemoveSync) {
		t.Fatalf("RemoveRecord error = %v, want the unlink failure", err)
	}
	if _, statErr := os.Lstat(path); statErr != nil {
		t.Errorf("the record is gone after a failed unlink: %v", statErr)
	}
}

// TestEnsureDirCreatesAncestorsAndSyncsEachNewEntry: the namespace is created
// whole, and a second call is a no-op rather than an error.
func TestEnsureDirCreatesAncestorsAndSyncsEachNewEntry(t *testing.T) {
	root := t.TempDir()
	want := filepath.Join(root, "runs", "0366", "events")

	if err := EnsureDir(want, 0o755); err != nil {
		t.Fatalf("EnsureDir: %v", err)
	}
	info, err := os.Stat(want)
	if err != nil {
		t.Fatalf("stat the created namespace: %v", err)
	}
	if !info.IsDir() {
		t.Errorf("%s is not a directory after EnsureDir", want)
	}
	if err := EnsureDir(want, 0o755); err != nil {
		t.Errorf("EnsureDir on an existing namespace: %v", err)
	}
}

// TestEnsureDirSyncsEachNewDirectoryEntryAncestorFirst: the parent of every
// created directory is synced in the same order the directories appear, so an
// interrupted creation can never leave an unsynced new level.
func TestEnsureDirSyncsEachNewDirectoryEntryAncestorFirst(t *testing.T) {
	root := t.TempDir()
	want := filepath.Join(root, "a", "b", "c")

	var ops []string
	stubHook(t, &dirMkdir, func(name string, perm fs.FileMode) error {
		ops = append(ops, "mkdir:"+strings.TrimPrefix(name, root))
		return os.Mkdir(name, perm)
	})
	stubHook(t, &dirSync, func(target string) error {
		ops = append(ops, "sync:"+strings.TrimPrefix(target, root))
		return syncDir(target)
	})

	if err := EnsureDir(want, 0o755); err != nil {
		t.Fatalf("EnsureDir: %v", err)
	}

	wantOps := []string{
		"mkdir:" + string(filepath.Separator) + "a",
		"sync:",
		"mkdir:" + string(filepath.Separator) + "a" + string(filepath.Separator) + "b",
		"sync:" + string(filepath.Separator) + "a",
		"mkdir:" + string(filepath.Separator) + "a" + string(filepath.Separator) + "b" + string(filepath.Separator) + "c",
		"sync:" + string(filepath.Separator) + "a" + string(filepath.Separator) + "b",
	}
	if !slices.Equal(ops, wantOps) {
		t.Errorf("namespace order = %v, want %v", ops, wantOps)
	}
}

// TestEnsureDirRefusesWhenACreatedPathIsAFile: creating a namespace through a
// regular file is impossible, and pretending it worked would hide a bad path.
func TestEnsureDirRefusesWhenACreatedPathIsAFile(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(root, "runs")
	if err := os.WriteFile(blocker, []byte("not a directory"), 0o600); err != nil {
		t.Fatalf("seed blocking file: %v", err)
	}

	if err := EnsureDir(filepath.Join(blocker, "events"), 0o755); err == nil {
		t.Fatal("EnsureDir accepted a path whose ancestor is a regular file")
	}
}
