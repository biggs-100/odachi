package evidence_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/evidence"
	applock "github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/app/verify"
	proofdomain "github.com/biggs-100/odachi/internal/domain/proof"
	reviewdomain "github.com/biggs-100/odachi/internal/domain/review"
)

// importFakeLock records the deposit's lock: the store lock is taken for the
// deposit, like store move takes it, and released when the run ends.
type importFakeLock struct {
	acquired bool
	released bool
	path     string
	owner    string
}

func (l *importFakeLock) Acquire(path, owner string) (bool, string, error) {
	l.acquired, l.path, l.owner = true, path, owner
	return true, "", nil
}

func (l *importFakeLock) Release() error {
	l.released = true
	return nil
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// senderBundle exports the full fixture tree -verdict, verification, proof and
// every sidecar- from a fake sender clone and returns the bundle bytes.
func senderBundle(t *testing.T) []byte {
	t.Helper()
	dir, root, out, files := fixtures()
	files.files[filepath.Join(root, "reviews", testTree+".json")] = []byte(verdictText)
	files.files[filepath.Join(root, "verifications", testTree+".json")] = []byte(verifyText)
	files.files[filepath.Join(dir, "proof", "0001-close.txt")] = []byte(proofText)
	files.dirs[filepath.Join(dir, "proof")] = []string{"0001-close.txt"}
	putSidecars(files, root, dir)

	got := evidence.Run(evidence.Options{Dir: dir, Store: root, Tree: testTree, Out: out}, files, fakeGit{common: root})
	if got.Code != evidence.CodeOK {
		t.Fatalf("sender export: exit %d: %s", got.Code, got.Message)
	}
	data := files.written[out]
	if len(data) == 0 {
		t.Fatal("sender export wrote no bundle")
	}
	return append([]byte(nil), data...)
}

// taskDocRecording is a receiver task doc whose done step records this tree -
// the mark plan --done writes - so the proof home can be derived from it.
func taskDocRecording(tree string) string {
	return "# close\n\n" +
		"Base: ba993fc0b76974caaa\n\n" +
		"## Requirements (verbatim, from the user)\n" +
		"R1 · \"import the evidence\"\n\n" +
		"## Done when\n" +
		"- the gate accepts the imported proof\n\n" +
		"## Steps\n" +
		"- [x] T1 · close   R1 · tree:" + tree + "\n\n" +
		"## History\n" +
		"L1 · \"import the evidence\"\n"
}

// newReceiver is an empty receiving clone holding only the transported bundle
// and, unless docName is empty, one task doc under odd/tasks.
func newReceiver(t *testing.T, bundle []byte, docName, doc string) (dir, root, bundlePath string, files *fakeFiles) {
	t.Helper()
	dir, root, _, files = fixtures()
	bundlePath = filepath.Join(dir, "exports", "close.json")
	files.files[bundlePath] = append([]byte(nil), bundle...)
	if docName != "" {
		files.files[filepath.Join(dir, "odd", "tasks", docName)] = []byte(doc)
		files.dirs[filepath.Join(dir, "odd", "tasks")] = []string{docName}
	}
	return dir, root, bundlePath, files
}

func runImport(files *fakeFiles, dir, root, bundlePath string) (evidence.Result, *importFakeLock) {
	guard := &importFakeLock{}
	got := evidence.RunImport(evidence.ImportOptions{Dir: dir, Store: root, Bundle: bundlePath}, files, fakeGit{common: root}, guard)
	return got, guard
}

// manualBundle builds a bundle by hand -hashes computed over the parts as
// mutated- for the refusals an honest export can never produce.
func manualBundle(t *testing.T, mutate func(map[string]any)) []byte {
	t.Helper()
	b := map[string]any{
		"schema":       1,
		"tree":         testTree,
		"verdict":      verdictText,
		"verification": verifyText,
		"proof":        proofText,
	}
	rehashBundle(b)
	if mutate != nil {
		mutate(b)
	}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatalf("marshal the manual bundle: %v", err)
	}
	return append(data, '\n')
}

func rehashBundle(b map[string]any) {
	hashes := map[string]any{}
	for _, part := range []string{"verdict", "verification", "proof"} {
		if text, ok := b[part].(string); ok {
			hashes[part] = hashOf([]byte(text))
		}
	}
	if sidecars, ok := b["sidecars"].(map[string]any); ok {
		sideHashes := map[string]any{}
		for name, text := range sidecars {
			if s, ok := text.(string); ok {
				sideHashes[name] = hashOf([]byte(s))
			}
		}
		hashes["sidecars"] = sideHashes
	}
	b["sha256"] = hashes
}

// TestImportRoundTripDepositsEveryPartAtTheReaderPaths is the whole contract:
// a bundle another clone exported lands byte-identical at the exact paths the
// receiving gate reads, and each deposited part still parses there.
func TestImportRoundTripDepositsEveryPartAtTheReaderPaths(t *testing.T) {
	dir, root, bundlePath, files := newReceiver(t, senderBundle(t), "0001-close.md", taskDocRecording(testTree))

	got, guard := runImport(files, dir, root, bundlePath)
	if got.Code != evidence.CodeOK {
		t.Fatalf("import: exit %d: %s", got.Code, got.Message)
	}
	if !guard.acquired || !guard.released {
		t.Errorf("lock acquired/released = %v/%v, want the deposit under the store lock", guard.acquired, guard.released)
	}
	if guard.owner != "evidence import" {
		t.Errorf("lock owner = %q, want %q", guard.owner, "evidence import")
	}
	if want := filepath.Join(root, applock.File); guard.path != want {
		t.Errorf("lock path = %q, want %q", guard.path, want)
	}

	want := map[string]string{
		filepath.Join(root, "reviews", testTree+".json"):           verdictText,
		filepath.Join(root, "verifications", testTree+".json"):     verifyText,
		filepath.Join(root, "reviews", testTree+".refuted.json"):   refutedText,
		filepath.Join(root, "reviews", testTree+".refuted.2.json"): refutedTwoText,
		filepath.Join(root, "reviews", testTree+".dismissed.json"): dismissedText,
		filepath.Join(dir, "proof", "0001-close.txt"):              proofText,
		filepath.Join(dir, "proof", "0001-close.undone.txt"):       undoneText,
		filepath.Join(dir, "proof", "0001-close.mutated.txt"):      mutatedText,
	}
	if len(files.written) != len(want) {
		t.Errorf("deposited %d files, want %d: %v", len(files.written), len(want), files.written)
	}
	for path, text := range want {
		if string(files.files[path]) != text {
			t.Errorf("%s = %q, want the deposited bytes %q", path, files.files[path], text)
		}
	}
	// Nothing operational travelled: an import into an empty store creates no
	// checks.toml -local consent is this clone's own act, never the bundle's.
	if _, present := files.files[filepath.Join(root, "checks.toml")]; present {
		t.Error("the import created checks.toml in the receiving store")
	}

	// Receiver-side parses succeed from the deposited paths, like the gate's.
	verdictData, err := files.Read(filepath.Join(root, "reviews", testTree+".json"))
	if err != nil {
		t.Fatalf("read the deposited verdict: %v", err)
	}
	verdict, err := reviewdomain.Parse(verdictData)
	if err != nil {
		t.Fatalf("the deposited verdict does not parse: %v", err)
	}
	if verdict.Tree != testTree {
		t.Errorf("the deposited verdict's tree = %q, want %s", verdict.Tree, testTree)
	}
	recordData, err := files.Read(filepath.Join(root, "verifications", testTree+".json"))
	if err != nil {
		t.Fatalf("read the deposited verification: %v", err)
	}
	record, err := verify.ParseVerificationRecord(recordData)
	if err != nil {
		t.Fatalf("the deposited verification does not parse: %v", err)
	}
	if !record.Covers(testTree) {
		t.Errorf("the deposited verification covers %q, want %s", record.Tree, testTree)
	}
	proofData, err := files.Read(filepath.Join(dir, "proof", "0001-close.txt"))
	if err != nil {
		t.Fatalf("read the deposited proof: %v", err)
	}
	parsedProof, err := proofdomain.Parse(string(proofData))
	if err != nil {
		t.Fatalf("the deposited proof does not parse: %v", err)
	}
	if parsedProof.Tree != testTree {
		t.Errorf("the deposited proof's tree = %q, want %s", parsedProof.Tree, testTree)
	}

	// The command output is the audit record (P2): every part is named.
	joined := strings.Join(got.Lines, "\n")
	for _, part := range []string{"verdict", "verification", "refuted", "refuted.2", "dismissed", "proof", "undone", "mutated", testTree + ".json", "0001-close.txt", "0001-close.undone.txt"} {
		if !strings.Contains(joined, part) {
			t.Errorf("the import output does not name %q:\n%s", part, joined)
		}
	}
}

// TestImportRoundTripWithRuntimeReceipt: a managed verification's bundle
// carries the runtime receipt as its own key; the deposit is the verification
// bytes, which already carry the receipt, and no separate runtime file exists.
func TestImportRoundTripWithRuntimeReceiptDepositsNoRuntimeFile(t *testing.T) {
	dir, root, out, sender := fixtures()
	record := schemaTwoVerification(t, nil)
	sender.files[filepath.Join(root, "reviews", testTree+".json")] = []byte(verdictText)
	sender.files[filepath.Join(root, "verifications", testTree+".json")] = []byte(record)
	sender.files[filepath.Join(root, "reviews", testTree+".refuted.json")] = []byte(refutedText)

	exported := evidence.Run(evidence.Options{Dir: dir, Store: root, Tree: testTree, Out: out}, sender, fakeGit{common: root})
	if exported.Code != evidence.CodeOK {
		t.Fatalf("sender export: exit %d: %s", exported.Code, exported.Message)
	}

	rdir, rroot, bundlePath, files := newReceiver(t, sender.written[out], "", "")
	got, _ := runImport(files, rdir, rroot, bundlePath)
	if got.Code != evidence.CodeOK {
		t.Fatalf("import: exit %d: %s", got.Code, got.Message)
	}
	if len(files.written) != 3 {
		t.Fatalf("deposited %d files, want verdict, verification and refutation only: %v", len(files.written), files.written)
	}
	for path := range files.written {
		if strings.Contains(filepath.Base(path), "runtime") {
			t.Errorf("the import invented a runtime file %s", path)
		}
	}
	path := filepath.Join(rroot, "verifications", testTree+".json")
	if string(files.files[path]) != record {
		t.Errorf("the deposited verification = %q, want the sender bytes %q", files.files[path], record)
	}
	deposited, err := verify.ParseVerificationRecord(files.files[path])
	if err != nil {
		t.Fatalf("the deposited managed verification does not parse: %v", err)
	}
	if deposited.Runtime == nil {
		t.Error("the deposited verification lost its runtime receipt")
	}
}

// TestImportRefusesASha256MismatchNamingThePart: an altered part never lands,
// and the refusal names what was altered -in the primary parts and in a
// sidecar alike- with nothing written anywhere.
func TestImportRefusesASha256MismatchNamingThePart(t *testing.T) {
	cases := map[string]struct {
		bundle []byte
		want   string
	}{
		"proof": {
			bundle: manualBundle(t, func(b map[string]any) {
				b["proof"] = proofText + "tampered\n"
			}),
			want: "proof",
		},
		"refuted.2": {
			bundle: manualBundle(t, func(b map[string]any) {
				b["sidecars"] = map[string]any{"refuted.2": refutedTwoText}
				b["schema"] = 3
				rehashBundle(b)
				b["sidecars"].(map[string]any)["refuted.2"] = refutedTwoText + "tampered\n"
			}),
			want: "refuted.2",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, root, bundlePath, files := newReceiver(t, tc.bundle, "0001-close.md", taskDocRecording(testTree))
			got, guard := runImport(files, dir, root, bundlePath)
			if got.Code == evidence.CodeOK {
				t.Fatalf("a sha256 mismatch imported: %s", got.Message)
			}
			if !strings.Contains(got.Message, tc.want) || !strings.Contains(got.Message, "sha256") {
				t.Errorf("message %q does not name the mismatching part and its hash", got.Message)
			}
			if len(files.written) != 0 {
				t.Errorf("a refusal still wrote %v", files.written)
			}
			if guard.acquired {
				t.Error("a refused validation took the deposit lock")
			}
		})
	}
}

// TestImportRefusesAPartForAnotherTree: hashes that honestly cover bytes for
// another tree still refuse, naming the part that speaks for the wrong tree.
func TestImportRefusesAPartForAnotherTree(t *testing.T) {
	other := "fedcba9876543210fedcba9876543210fedcba98"
	cases := map[string]struct {
		bundle []byte
		want   string
	}{
		"verdict": {
			bundle: manualBundle(t, func(b map[string]any) {
				b["verdict"] = strings.Replace(verdictText, testTree, other, 1)
				rehashBundle(b)
			}),
			want: "verdict",
		},
		"proof": {
			bundle: manualBundle(t, func(b map[string]any) {
				b["proof"] = strings.Replace(proofText, testTree, other, 1)
				rehashBundle(b)
			}),
			want: "proof",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, root, bundlePath, files := newReceiver(t, tc.bundle, "0001-close.md", taskDocRecording(testTree))
			got, _ := runImport(files, dir, root, bundlePath)
			if got.Code == evidence.CodeOK {
				t.Fatalf("a part for another tree imported: %s", got.Message)
			}
			if !strings.Contains(got.Message, tc.want) || !strings.Contains(got.Message, other) {
				t.Errorf("message %q does not name the %s and the tree it names", got.Message, tc.want)
			}
			if len(files.written) != 0 {
				t.Errorf("a refusal still wrote %v", files.written)
			}
		})
	}
}

// TestImportRefusesAFutureSchemaWithUpgradeWording: a bundle this binary does
// not understand is not broken; it is newer, and the refusal says to upgrade.
func TestImportRefusesAFutureSchemaWithUpgradeWording(t *testing.T) {
	bundle := manualBundle(t, func(b map[string]any) { b["schema"] = 99 })
	dir, root, bundlePath, files := newReceiver(t, bundle, "0001-close.md", taskDocRecording(testTree))

	got, _ := runImport(files, dir, root, bundlePath)
	if got.Code == evidence.CodeOK {
		t.Fatalf("a future-schema bundle imported: %s", got.Message)
	}
	for _, want := range []string{"newer odachi", "schema 99", "upgrade"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("message %q does not say %q", got.Message, want)
		}
	}
	if len(files.written) != 0 {
		t.Errorf("a refusal still wrote %v", files.written)
	}
}

// forgedAuthorVerification is a managed record whose author differs from the
// receipt's observed model: the same validation store reads rejects it.
func forgedAuthorVerification(t *testing.T) string {
	t.Helper()
	record := schemaTwoVerification(t, nil)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(record), &fields); err != nil {
		t.Fatalf("the verification is not JSON: %v", err)
	}
	fields["by"] = json.RawMessage(`"anthropic/claude-forged"`)
	forged, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal the forged verification: %v", err)
	}
	return string(forged)
}

// TestImportRefusesForgedOrUnsealedVerification: the verification the bundle
// carries is parsed with the same rules export uses, so an unsealed receipt or
// a forged author refuses the whole import with nothing written.
func TestImportRefusesForgedOrUnsealedVerification(t *testing.T) {
	cases := map[string]struct {
		verification string
		want         string
	}{
		"forged author": {
			verification: forgedAuthorVerification(t),
			want:         "author",
		},
		"unsealed receipt": {
			verification: `{"schema":2,"tree":"` + testTree + `","by":"test","at":"2026-11-16T12:00:00Z","verdict":"verified","notes":[]}` + "\n",
			want:         "verification",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bundle := manualBundle(t, func(b map[string]any) {
				b["verification"] = tc.verification
				rehashBundle(b)
			})
			dir, root, bundlePath, files := newReceiver(t, bundle, "0001-close.md", taskDocRecording(testTree))
			got, _ := runImport(files, dir, root, bundlePath)
			if got.Code == evidence.CodeOK {
				t.Fatalf("a forged or unsealed verification imported: %s", got.Message)
			}
			if !strings.Contains(strings.ToLower(got.Message), tc.want) {
				t.Errorf("message %q does not name %q", got.Message, tc.want)
			}
			if len(files.written) != 0 {
				t.Errorf("a refusal still wrote %v", files.written)
			}
		})
	}
}

// TestImportSkipsAPartWhoseTargetHoldsDifferentBytes: T3's policy -bytes
// already present are never overwritten: that part is skipped and named, and
// the rest of the import proceeds around it. The verdict's own answers -
// the refutations and the dismissal- follow the verdict: skipped with it,
// they answer a verdict that is not the one standing here, and the gate
// would read them against the local verdict as invalid evidence.
func TestImportSkipsAPartWhoseTargetHoldsDifferentBytes(t *testing.T) {
	dir, root, bundlePath, files := newReceiver(t, senderBundle(t), "0001-close.md", taskDocRecording(testTree))
	existing := filepath.Join(root, "reviews", testTree+".json")
	files.files[existing] = []byte("already here\n")

	got, guard := runImport(files, dir, root, bundlePath)
	if got.Code != evidence.CodeOK {
		t.Fatalf("import beside a different-bytes verdict: exit %d: %s", got.Code, got.Message)
	}
	if string(files.files[existing]) != "already here\n" {
		t.Errorf("the existing verdict was overwritten: %q", files.files[existing])
	}
	if _, rewritten := files.written[existing]; rewritten {
		t.Error("the skipped verdict was rewritten")
	}
	// The gate-breaking artifact must not exist: no refutation or dismissal
	// file for this tree landed beside the receiver's own verdict.
	for _, name := range []string{testTree + ".refuted.json", testTree + ".refuted.2.json", testTree + ".refuted.3.json", testTree + ".dismissed.json"} {
		path := filepath.Join(root, "reviews", name)
		if _, present := files.files[path]; present {
			t.Errorf("%s landed beside a different verdict: %q", path, files.files[path])
		}
		if _, written := files.written[path]; written {
			t.Errorf("%s was written beside a different verdict", path)
		}
	}
	// Every part that does not answer the verdict still lands.
	for path, text := range map[string]string{
		filepath.Join(root, "verifications", testTree+".json"): verifyText,
		filepath.Join(dir, "proof", "0001-close.txt"):          proofText,
		filepath.Join(dir, "proof", "0001-close.undone.txt"):   undoneText,
		filepath.Join(dir, "proof", "0001-close.mutated.txt"):  mutatedText,
	} {
		if string(files.files[path]) != text {
			t.Errorf("%s = %q, want the deposited bytes %q", path, files.files[path], text)
		}
	}
	joined := strings.Join(got.Lines, "\n")
	if !strings.Contains(joined, "skipped verdict ->") || !strings.Contains(joined, "different bytes are already there") {
		t.Errorf("the output does not name the verdict as skipped for different bytes:\n%s", joined)
	}
	for _, part := range []string{"refuted", "refuted.2", "dismissed"} {
		if !strings.Contains(joined, "skipped "+part+" ->") || !strings.Contains(joined, "the verdict was skipped (different bytes are already there)") {
			t.Errorf("the output does not name %s as skipped because the verdict was:\n%s", part, joined)
		}
	}
	if !strings.Contains(joined, "imported verification ->") {
		t.Errorf("the output does not name the verification as deposited:\n%s", joined)
	}
	if !guard.acquired || !guard.released {
		t.Errorf("lock acquired/released = %v/%v, want the deposit under the store lock", guard.acquired, guard.released)
	}
}

// TestImportSkipsAPartAlreadyPresentWithIdenticalBytes: the same bytes already
// there are not rewritten -the part is skipped and named as already present-
// and the rest of the import proceeds.
func TestImportSkipsAPartAlreadyPresentWithIdenticalBytes(t *testing.T) {
	dir, root, bundlePath, files := newReceiver(t, senderBundle(t), "0001-close.md", taskDocRecording(testTree))
	existing := filepath.Join(root, "reviews", testTree+".json")
	files.files[existing] = []byte(verdictText)

	got, _ := runImport(files, dir, root, bundlePath)
	if got.Code != evidence.CodeOK {
		t.Fatalf("import beside an identical verdict: exit %d: %s", got.Code, got.Message)
	}
	if _, rewritten := files.written[existing]; rewritten {
		t.Error("the identical verdict was rewritten instead of skipped")
	}
	if string(files.files[existing]) != verdictText {
		t.Errorf("the existing verdict changed: %q", files.files[existing])
	}
	joined := strings.Join(got.Lines, "\n")
	if !strings.Contains(joined, "skipped verdict ->") || !strings.Contains(joined, "already present with identical bytes") {
		t.Errorf("the output does not name the verdict as already present:\n%s", joined)
	}
	if !strings.Contains(joined, "imported proof ->") {
		t.Errorf("the output does not name the proof as deposited:\n%s", joined)
	}
	// The standing verdict IS the sender's (byte-identical), so its answers
	// follow their own landings and deposit normally.
	for path, text := range map[string]string{
		filepath.Join(root, "reviews", testTree+".refuted.json"):   refutedText,
		filepath.Join(root, "reviews", testTree+".refuted.2.json"): refutedTwoText,
		filepath.Join(root, "reviews", testTree+".dismissed.json"): dismissedText,
	} {
		if string(files.files[path]) != text {
			t.Errorf("%s = %q, want the deposited bytes %q beside the identical verdict", path, files.files[path], text)
		}
	}
	for _, part := range []string{"refuted", "refuted.2", "dismissed"} {
		if !strings.Contains(joined, "imported "+part+" ->") {
			t.Errorf("the output does not name %s as deposited beside the identical verdict:\n%s", part, joined)
		}
	}
}

// TestImportSkipsVerdictSidecarsWhenNoVerdictTravels: a bundle carrying
// refutations or a dismissal but no verdict cannot show that the sender's
// verdict is the one standing in the receiver, so its verdict-bound sidecars
// are skipped and named -the gate would otherwise read another clone's
// answers against whatever verdict lands here later.
func TestImportSkipsVerdictSidecarsWhenNoVerdictTravels(t *testing.T) {
	bundle := manualBundle(t, func(b map[string]any) {
		delete(b, "verdict")
		b["sidecars"] = map[string]any{"refuted": refutedText, "dismissed": dismissedText}
		b["schema"] = 3
		rehashBundle(b)
	})
	dir, root, bundlePath, files := newReceiver(t, bundle, "0001-close.md", taskDocRecording(testTree))

	got, _ := runImport(files, dir, root, bundlePath)
	if got.Code != evidence.CodeOK {
		t.Fatalf("import without a verdict: exit %d: %s", got.Code, got.Message)
	}
	for _, name := range []string{testTree + ".refuted.json", testTree + ".dismissed.json"} {
		if _, present := files.files[filepath.Join(root, "reviews", name)]; present {
			t.Errorf("%s landed without its verdict travelling: %q", name, files.files[filepath.Join(root, "reviews", name)])
		}
	}
	if string(files.files[filepath.Join(root, "verifications", testTree+".json")]) != verifyText {
		t.Error("the verification did not deposit beside the skipped sidecars")
	}
	if string(files.files[filepath.Join(dir, "proof", "0001-close.txt")]) != proofText {
		t.Error("the proof did not deposit beside the skipped sidecars")
	}
	joined := strings.Join(got.Lines, "\n")
	for _, part := range []string{"refuted", "dismissed"} {
		if !strings.Contains(joined, "skipped "+part+" ->") || !strings.Contains(joined, "no verdict travelled in the bundle") {
			t.Errorf("the output does not name %s as skipped for want of a travelling verdict:\n%s", part, joined)
		}
	}
}

// TestImportSecondRunSkipsEveryPartAsAlreadyPresent: importing the same
// bundle twice succeeds both times; the second run deposits nothing new,
// names every part as already present, and leaves every file identical.
func TestImportSecondRunSkipsEveryPartAsAlreadyPresent(t *testing.T) {
	dir, root, bundlePath, files := newReceiver(t, senderBundle(t), "0001-close.md", taskDocRecording(testTree))

	first, _ := runImport(files, dir, root, bundlePath)
	if first.Code != evidence.CodeOK {
		t.Fatalf("first import: exit %d: %s", first.Code, first.Message)
	}
	want := map[string]string{
		filepath.Join(root, "reviews", testTree+".json"):           verdictText,
		filepath.Join(root, "verifications", testTree+".json"):     verifyText,
		filepath.Join(root, "reviews", testTree+".refuted.json"):   refutedText,
		filepath.Join(root, "reviews", testTree+".refuted.2.json"): refutedTwoText,
		filepath.Join(root, "reviews", testTree+".dismissed.json"): dismissedText,
		filepath.Join(dir, "proof", "0001-close.txt"):              proofText,
		filepath.Join(dir, "proof", "0001-close.undone.txt"):       undoneText,
		filepath.Join(dir, "proof", "0001-close.mutated.txt"):      mutatedText,
	}
	files.written = map[string][]byte{}

	second, _ := runImport(files, dir, root, bundlePath)
	if second.Code != evidence.CodeOK {
		t.Fatalf("second import: exit %d: %s", second.Code, second.Message)
	}
	if len(files.written) != 0 {
		t.Errorf("the second import rewrote %v", files.written)
	}
	for path, text := range want {
		if string(files.files[path]) != text {
			t.Errorf("%s = %q after the second import, want %q", path, files.files[path], text)
		}
	}
	joined := strings.Join(second.Lines, "\n")
	if got := strings.Count(joined, "already present with identical bytes"); got != len(want) {
		t.Errorf("the second import named %d parts already present, want every one of %d:\n%s", got, len(want), joined)
	}
	for _, part := range []string{"verdict", "verification", "refuted", "refuted.2", "dismissed", "proof", "undone", "mutated"} {
		if !strings.Contains(joined, "skipped "+part+" ->") {
			t.Errorf("the second import does not name %s as skipped:\n%s", part, joined)
		}
	}
}

// TestImportValidationStillRefusesAtomicallyBesideAConflict: skip-and-name is
// a deposit policy, never a validation bypass -a sha mismatch refuses the
// whole import before any write, and the conflicting file stays untouched.
func TestImportValidationStillRefusesAtomicallyBesideAConflict(t *testing.T) {
	bundle := manualBundle(t, func(b map[string]any) {
		b["proof"] = proofText + "tampered\n"
	})
	dir, root, bundlePath, files := newReceiver(t, bundle, "0001-close.md", taskDocRecording(testTree))
	existing := filepath.Join(root, "reviews", testTree+".json")
	files.files[existing] = []byte("already here\n")

	got, guard := runImport(files, dir, root, bundlePath)
	if got.Code == evidence.CodeOK {
		t.Fatalf("a sha-mismatched bundle imported beside a conflict: %s", got.Message)
	}
	if !strings.Contains(got.Message, "proof") || !strings.Contains(got.Message, "sha256") {
		t.Errorf("message %q does not name the mismatching part and its hash", got.Message)
	}
	if len(files.written) != 0 {
		t.Errorf("a validation refusal still wrote %v", files.written)
	}
	if string(files.files[existing]) != "already here\n" {
		t.Errorf("the conflicting file was touched: %q", files.files[existing])
	}
	if guard.acquired {
		t.Error("a validation refusal took the deposit lock")
	}
}

// TestImportLeavesChecksTomlUntouched pins the nothing-consented invariant:
// checks.toml is this clone's own local approval, and an import neither
// creates it in an empty store nor modifies one already there.
func TestImportLeavesChecksTomlUntouched(t *testing.T) {
	dir, root, bundlePath, files := newReceiver(t, senderBundle(t), "0001-close.md", taskDocRecording(testTree))
	checks := filepath.Join(root, "checks.toml")
	files.files[checks] = []byte("local consent stays local\n")

	got, _ := runImport(files, dir, root, bundlePath)
	if got.Code != evidence.CodeOK {
		t.Fatalf("import: exit %d: %s", got.Code, got.Message)
	}
	if string(files.files[checks]) != "local consent stays local\n" {
		t.Errorf("checks.toml was modified by the import: %q", files.files[checks])
	}
	if _, written := files.written[checks]; written {
		t.Error("the import wrote checks.toml")
	}
}

// TestImportRefusesAnUnknownTopLevelField: nothing executable or operational
// smuggles in beside the evidence; an unknown key refuses the bundle whole.
func TestImportRefusesAnUnknownTopLevelField(t *testing.T) {
	bundle := manualBundle(t, func(b map[string]any) {
		b["checks"] = map[string]any{"approve": "echo pwned"}
	})
	dir, root, bundlePath, files := newReceiver(t, bundle, "0001-close.md", taskDocRecording(testTree))

	got, _ := runImport(files, dir, root, bundlePath)
	if got.Code == evidence.CodeOK {
		t.Fatalf("a bundle with an unknown field imported: %s", got.Message)
	}
	if !strings.Contains(got.Message, "checks") {
		t.Errorf("message %q does not name the unknown field", got.Message)
	}
	if len(files.written) != 0 {
		t.Errorf("a refusal still wrote %v", files.written)
	}
}

// TestImportRefusesAnUnknownSidecarName: a sidecar this clone has no reader
// path for refuses instead of landing anywhere a name in the bundle points.
func TestImportRefusesAnUnknownSidecarName(t *testing.T) {
	bundle := manualBundle(t, func(b map[string]any) {
		b["sidecars"] = map[string]any{"evil": "payload\n"}
		b["schema"] = 3
		rehashBundle(b)
	})
	dir, root, bundlePath, files := newReceiver(t, bundle, "0001-close.md", taskDocRecording(testTree))

	got, _ := runImport(files, dir, root, bundlePath)
	if got.Code == evidence.CodeOK {
		t.Fatalf("an unknown sidecar imported: %s", got.Message)
	}
	if !strings.Contains(got.Message, "evil") {
		t.Errorf("message %q does not name the unknown sidecar", got.Message)
	}
	if len(files.written) != 0 {
		t.Errorf("a refusal still wrote %v", files.written)
	}
}

// TestImportDerivesTheProofNameFromTheReceivingTaskDoc pins P1: the proof's
// name is derived receiver-side with check's proofPathFor logic from the
// feature whose task doc records this tree -here 0007-evidence-import, a name
// the sender's bundle never carried- and its side rows land beside it.
func TestImportDerivesTheProofNameFromTheReceivingTaskDoc(t *testing.T) {
	dir, root, bundlePath, files := newReceiver(t, senderBundle(t), "0007-evidence-import.md", taskDocRecording(testTree))

	got, _ := runImport(files, dir, root, bundlePath)
	if got.Code != evidence.CodeOK {
		t.Fatalf("import: exit %d: %s", got.Code, got.Message)
	}
	proofPath := filepath.Join(dir, "proof", "0007-evidence-import.txt")
	if string(files.files[proofPath]) != proofText {
		t.Errorf("proof at the derived path = %q, want %q", files.files[proofPath], proofText)
	}
	for path, text := range map[string]string{
		filepath.Join(dir, "proof", "0007-evidence-import.undone.txt"):  undoneText,
		filepath.Join(dir, "proof", "0007-evidence-import.mutated.txt"): mutatedText,
	} {
		if string(files.files[path]) != text {
			t.Errorf("%s = %q, want %q derived beside the placed proof", path, files.files[path], text)
		}
	}
	if _, landed := files.written[filepath.Join(dir, "proof", "0001-close.txt")]; landed {
		t.Error("the proof landed under the sender's file name instead of the receiver's derived one")
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "0007-evidence-import.txt") {
		t.Errorf("the output does not name the derived proof path:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// TestImportRefusesAProofWithNoHomeHere: when no receiver task doc records the
// bundle's tree, the proof has no home here and the whole import refuses
// before anything -verdicts included- is written.
func TestImportRefusesAProofWithNoHomeHere(t *testing.T) {
	otherDoc := "# other\n\n" +
		"## Requirements (verbatim, from the user)\n" +
		"R1 · \"something else\"\n\n" +
		"## Done when\n" +
		"- ok\n\n" +
		"## Steps\n" +
		"- [x] T1 · other   R1 · abc1234\n\n" +
		"## History\n" +
		"L1 · \"something else\"\n"
	dir, root, bundlePath, files := newReceiver(t, senderBundle(t), "0003-other.md", otherDoc)

	got, guard := runImport(files, dir, root, bundlePath)
	if got.Code == evidence.CodeOK {
		t.Fatalf("a proof with no home here imported: %s", got.Message)
	}
	if !strings.Contains(got.Message, "proof") || !strings.Contains(got.Message, "no home here") {
		t.Errorf("message %q does not name the homeless proof", got.Message)
	}
	if len(files.written) != 0 {
		t.Errorf("a refusal still wrote %v", files.written)
	}
	if guard.acquired {
		t.Error("a homeless proof took the deposit lock")
	}
}
