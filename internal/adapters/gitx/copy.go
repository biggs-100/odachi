package gitx

import (
	"archive/tar"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Archive exports a tree into a new directory and returns its path. It is the
// copy the undo row judges: the repository is read, never written, and the
// worktree is not touched. A tree object is not a commit, so a worktree cannot
// hold it; a plain directory can, and the command that runs there needs no git.
//
// The caller owns the directory and must remove it when the row is done.
func Archive(root, tree string) (string, error) {
	tree = strings.TrimSpace(tree)
	if tree == "" {
		return "", fmt.Errorf("archive: no tree to export")
	}

	dir, err := os.MkdirTemp("", "odachi-undo-")
	if err != nil {
		return "", err
	}
	if err := ArchiveInto(root, tree, dir); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// candidateRunPrefix names the directory ArchiveRun and ArchiveScratch give
// one run: the root that holds the candidate and the rule beside it. A cleanup
// that fails leaves exactly this name in the temp folder, which is how a later
// run recognizes the leftover as its own to sweep.
const candidateRunPrefix = "odachi-review-"

// heartbeatFileName is the file inside a run root whose time answers whether
// the run still lives. Nothing about a candidate changes while its reviewer
// judges — the bytes are read, never written — so the root's own time
// cannot tell a long live run from the leftover a failed cleanup left
// behind; the heartbeat, refreshed for as long as the run lives, can.
const heartbeatFileName = ".heartbeat"

// heartbeatInterval is how often a live run refreshes its heartbeat. A
// package variable so a test shortens it instead of waiting half a minute
// for one tick.
var heartbeatInterval = 30 * time.Second

// deadHeartbeatAge is how long a heartbeat may go unrefreshed before the
// candidate it guards is judged a leftover: four missed beats at the
// production interval — past a scheduling hiccup, far short of the hour a
// heartbeat-less leftover waits. The trade-off is accepted on purpose: a
// process suspended longer than this threshold looks dead to a concurrent
// sweep, bounded by the fact that the sweep only runs at freeze time of a
// new run and a suspended run's own re-measure would then fail loudly
// rather than corrupt.
const deadHeartbeatAge = 2 * time.Minute

// heartbeatRegistry holds the stop signal of every run this process keeps
// alive, keyed by the run's directory: Discard stops the run it removes,
// and a directory this process never started stops nothing.
var heartbeatRegistry sync.Map

// heartbeatStarts and heartbeatStops count the goroutines this process
// started and stopped, so a test proves the registry keeps its promise
// without watching wall-clock time pass.
var (
	heartbeatStarts atomic.Int64
	heartbeatStops  atomic.Int64
)

// startHeartbeat opens one run's life signal: the heartbeat file is created
// and a goroutine refreshes its time every heartbeatInterval until
// stopHeartbeat closes it. Best-effort bookkeeping — a heartbeat that
// cannot be written leaves the run to the legacy root-age rule in the
// sweep, never worse off than a run with no heartbeat at all.
func startHeartbeat(run string) {
	stop := make(chan struct{})
	heartbeatRegistry.Store(run, stop)
	heartbeatStarts.Add(1)
	path := filepath.Join(run, heartbeatFileName)
	_ = os.WriteFile(path, nil, 0o644)
	interval := heartbeatInterval
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				_ = os.Chtimes(path, now, now)
			}
		}
	}()
}

// stopHeartbeat ends one run's life signal. A run this process never
// started — a directory Discard is asked to remove but no ArchiveRun here
// froze — is not an error and stops nothing: the registry has no signal
// for it, and the count records only stops it made.
func stopHeartbeat(run string) {
	signal, ok := heartbeatRegistry.LoadAndDelete(run)
	if !ok {
		return
	}
	close(signal.(chan struct{}))
	heartbeatStops.Add(1)
}

// ArchiveInto exports a tree into dir, which the caller owns and picks: the
// reviewer of a probe reads a copy that sits beside the arms it is measured
// against, and the canary needs a directory whose neighbours are known.
func ArchiveInto(root, tree, dir string) error {
	tree = strings.TrimSpace(tree)
	if tree == "" {
		return fmt.Errorf("archive: no tree to export")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	tarPath := filepath.Join(dir, ".odachi-undo.tar")
	if _, err := run(root, "archive", "--format=tar", "-o", tarPath, tree); err != nil {
		return err
	}

	if err := extractTar(tarPath, dir); err != nil {
		return err
	}
	_ = os.Remove(tarPath)
	return nil
}

// PatchReverse reverts a diff inside dir, and only for the paths it is given:
// the copy keeps its tests and loses the change.
func PatchReverse(dir, diff string, paths []string) error {
	if strings.TrimSpace(diff) == "" || len(paths) == 0 {
		return nil
	}

	patch, err := os.CreateTemp("", "odachi-undo-*.patch")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(patch.Name()) }()
	if _, err := patch.WriteString(diff); err != nil {
		_ = patch.Close()
		return err
	}
	if err := patch.Close(); err != nil {
		return err
	}

	args := []string{"apply", "-R", "--whitespace=nowarn"}
	for _, path := range paths {
		args = append(args, "--include="+path)
	}
	args = append(args, patch.Name())
	_, err = run(dir, args...)
	return err
}

// extractTar writes every entry under dir. An entry that would escape dir is
// refused: a tar from git carries repository paths, and a copy that writes
// outside the copy is not a copy.
func extractTar(path, dir string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	reader := tar.NewReader(file)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		name := filepath.Clean(filepath.FromSlash(header.Name))
		if name == "." {
			continue
		}
		if filepath.IsAbs(name) || strings.HasPrefix(name, ".."+string(filepath.Separator)) || name == ".." {
			return fmt.Errorf("archive: %q escapes the copy", header.Name)
		}
		target := filepath.Join(dir, name)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode)&0o777)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, reader); err != nil {
				_ = out.Close()
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(header.Linkname, target); err != nil {
				return err
			}
		}
	}
}

// discardAttempts is how many times Discard tries to remove a copy before it
// answers the failure it could not clear. Twenty, because a stopped reviewer
// — and the grandchildren it spawned, which inherit the frozen cwd and can
// outlive the shell its command waited for — can hold the candidate's files
// well past the old ten-try window (measured on Windows: the warning fired
// on nearly every close while the sweep took the leftover a run later).
// Bounded, because a copy whose handles never close must not hang the verb
// that owned it.
const discardAttempts = 20

// discardDelay is the first wait between removal tries, and
// discardMaxDelay caps each wait: the wait doubles from 25ms to the 5s cap
// and stays there, so the twenty tries wait about 61 seconds in all —
// long enough for a reviewer's grandchildren to finish exiting and close
// their handles, bounded so a copy that will never move still answers.
// The happy path pays none of it: a first-try removal returns before the
// first wait.
var discardDelay = 25 * time.Millisecond

// discardMaxDelay caps one wait between removal tries: past the doubling
// ramp the tries poll at this spacing, so a release is noticed within
// seconds instead of after one long blind sleep (0501).
const discardMaxDelay = 5 * time.Second

// removeAll is os.RemoveAll behind a variable, so a test can fail a counted
// number of removals instead of holding a real handle open to make the same
// point.
var removeAll = os.RemoveAll

// sleep is time.Sleep behind a variable, so a test records the backoff
// instead of paying it.
var sleep = time.Sleep

// Discard removes the copy. A directory that is already gone is not an error:
// the row has nothing left to clean. The run's heartbeat stops first — a
// discarded run must not go on answering sweeps — and a removal that fails
// — on Windows a stopped reviewer still holding handles does exactly that
// — is retried with a growing wait, and only the deletion is retried:
// after the bounded tries the last failure is the error the caller names,
// never a success the removal did not earn.
func Discard(dir string) error {
	if dir == "" {
		return nil
	}
	owned := isOwnedRun(dir)
	info, statErr := os.Lstat(dir)
	exists := statErr == nil
	if exists {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("view: refusing to remove %s: it is a symlink", dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("view: refusing to remove %s: it is not a directory", dir)
		}
		if !owned {
			return fmt.Errorf("view: refusing to remove %s: odachi does not own it", dir)
		}
	} else if !os.IsNotExist(statErr) {
		return statErr
	}
	stopHeartbeat(dir)
	if exists {
		if err := prepareRemoval(dir); err != nil {
			return err
		}
	}
	var err error
	delay := discardDelay
	for attempt := 0; attempt < discardAttempts; attempt++ {
		if err = removeAll(dir); err == nil {
			return nil
		}
		if attempt+1 < discardAttempts {
			sleep(delay)
			delay *= 2
			if delay > discardMaxDelay {
				delay = discardMaxDelay
			}
		}
	}
	return err
}

func isOwnedRun(dir string) bool {
	base := filepath.Base(filepath.Clean(dir))
	if strings.HasPrefix(base, candidateRunPrefix) || strings.HasPrefix(base, "odachi-undo-") {
		return true
	}
	_, ok := heartbeatRegistry.Load(dir)
	return ok
}

// prepareRemoval clears the attributes and links a read-only view owns before
// the removal loop runs. It never follows a symlink or junction: this run's
// dependency links are unlinked first, and every other link is removed as a
// link, never as its target.
func prepareRemoval(dir string) error {
	// A malformed or missing receipt must not make an owned view impossible to
	// remove: the walk below still unlinks symlinks and clears read-only bits,
	// and never descends into a writable directory that could be a dependency
	// link with an unreadable receipt.
	links, _ := scratchLinks(dir)
	candidate := filepath.Join(dir, "candidate")
	for _, link := range links {
		rel := filepath.FromSlash(link.Path)
		if rel == "" || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
			return fmt.Errorf("%w: receipt link %q escapes %s", ErrViewUnsafePath, link.Path, dir)
		}
		path := filepath.Join(candidate, rel)
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
			_ = os.Remove(path)
		} else if err == nil {
			// A junction on Windows can surface as a directory entry; removing
			// the link itself still never touches its target.
			_ = os.Remove(path)
		}
	}
	dirs := []string{}
	walkErr := filepath.WalkDir(dir, func(path string, item os.DirEntry, pathErr error) error {
		if pathErr != nil {
			return nil
		}
		if path == dir {
			return nil
		}
		if item.Type()&os.ModeSymlink != 0 {
			_ = os.Remove(path)
			return nil
		}
		if item.IsDir() {
			info, infoErr := item.Info()
			if infoErr == nil && info.Mode().Perm()&0o222 != 0 {
				// A dependency link whose receipt could not be read can surface
				// as a writable directory. Unlink it and never descend into the
				// workspace target.
				_ = os.Remove(path)
				return filepath.SkipDir
			}
			dirs = append(dirs, path)
			return nil
		}
		_ = os.Chmod(path, 0o666)
		return nil
	})
	if walkErr != nil {
		return walkErr
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Chmod(dirs[i], 0o755)
	}
	return nil
}

// scratchLinks reads a scratch receipt when the run carries one. A missing
// receipt is ordinary for a reviewer view.
func scratchLinks(run string) ([]DependencyLink, error) {
	path := filepath.Join(run, ScratchReceiptFile)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var receipt ScratchReceipt
	if err := json.Unmarshal(data, &receipt); err != nil {
		return nil, fmt.Errorf("view: scratch receipt cannot be read: %w", err)
	}
	return receipt.Linked, nil
}

// staleCandidateAge is how long a heartbeat-less run root may sit in the
// temp folder before a later run removes it. It judges only leftovers from
// before runs kept a heartbeat: a run with one is judged by
// deadHeartbeatAge however old its root grows, because a long review is a
// live run and nothing about its candidate changes while it judges.
const staleCandidateAge = time.Hour

// SweepStaleCandidates removes the frozen-candidate directories earlier runs
// left in the temp folder: the ones a failed Discard could not take, named
// with candidateRunPrefix. A run is stale when its heartbeat has gone
// unrefreshed past deadHeartbeatAge — the process that owned it is gone —
// or, carrying no heartbeat at all, when the run root itself is older than
// staleCandidateAge. A fresh heartbeat always survives, however old the
// root. It answers the paths it removed, in the temp folder's name order,
// so the caller can name what it cleaned.
// Best-effort per entry: a directory that cannot be read, a leftover still
// locked or already gone, is skipped silently — it may be in flight, and a
// later run sweeps again. A candidate whose liveness cannot be judged is
// never touched.
func SweepStaleCandidates() []string {
	return sweepStaleCandidates(os.TempDir(), time.Now())
}

// sweepStaleCandidates is SweepStaleCandidates with its folder and its
// instant given, so a test seeds both instead of waiting an hour.
func sweepStaleCandidates(dir string, now time.Time) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var removed []string
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		if !strings.HasPrefix(entry.Name(), candidateRunPrefix) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if !candidateStale(path, info.ModTime(), now) {
			continue
		}
		if err := prepareRemoval(path); err != nil {
			continue
		}
		if err := removeAll(path); err != nil {
			continue
		}
		removed = append(removed, path)
	}
	return removed
}

// candidateStale answers whether one run directory may be swept at now. A
// heartbeat present is the whole judgment — fresh or dead by
// deadHeartbeatAge, whatever the root's age says — because the heartbeat is
// the one signal a live run renews. Absent, the run predates heartbeats
// and only its root's age speaks. A heartbeat that cannot be read at all
// keeps the candidate: unjudged is not dead, and the next sweep judges
// again.
func candidateStale(run string, rootModified, now time.Time) bool {
	if info, err := os.Stat(filepath.Join(run, heartbeatFileName)); err == nil {
		return now.Sub(info.ModTime()) > deadHeartbeatAge
	} else if !os.IsNotExist(err) {
		return false
	}
	return now.Sub(rootModified) > staleCandidateAge
}
