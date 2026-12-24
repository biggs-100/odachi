// Package runstate is the filesystem edge for the private status files of long
// proof, review and verify runs: atomic replacement, a heartbeat and cleanup.
package runstate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	domain "github.com/biggs-100/odachi/internal/domain/runstate"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
)

// Options is one run status write.
type Options struct {
	Store    string
	Purpose  string
	Command  string
	Tree     string
	PID      int
	Now      func() time.Time
	Interval time.Duration
}

// Begin writes a private status file under <store>/status and starts a heartbeat
// goroutine. The returned stop function removes the file; calling it more than
// once is safe. The store and status folder must not be symlinks.
func Begin(opts Options) (func(), error) {
	if strings.TrimSpace(opts.Store) == "" {
		return nil, fmt.Errorf("run status: no store directory")
	}
	purpose := strings.ToLower(strings.TrimSpace(opts.Purpose))
	if purpose == "" || strings.ContainsAny(purpose, `/\`) || strings.Contains(purpose, "..") {
		return nil, fmt.Errorf("run status: invalid purpose %q", opts.Purpose)
	}
	if opts.PID <= 0 {
		opts.PID = os.Getpid()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Interval <= 0 {
		opts.Interval = 10 * time.Second
	}
	dir := filepath.Join(opts.Store, domain.Dir)
	if err := ensurePrivateDir(opts.Store, dir); err != nil {
		return nil, err
	}
	command := strings.TrimSpace(sensitive.RedactCredentials(opts.Command))
	if len(command) > 300 {
		command = command[:300] + "…"
	}
	state := domain.State{
		Schema:    domain.Schema,
		Purpose:   purpose,
		Command:   command,
		PID:       opts.PID,
		StartedAt: opts.Now().UTC().Format(time.RFC3339),
		Tree:      strings.TrimSpace(opts.Tree),
	}
	state.UpdatedAt = state.StartedAt
	path := filepath.Join(dir, fmt.Sprintf("%s-%d.json", purpose, opts.PID))
	if err := fsx.WriteAtomic(path, domain.Render(state), 0o600); err != nil {
		return nil, err
	}

	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	var once sync.Once
	go func() {
		defer close(doneCh)
		ticker := time.NewTicker(opts.Interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				state.UpdatedAt = opts.Now().UTC().Format(time.RFC3339)
				_ = fsx.WriteAtomic(path, domain.Render(state), 0o600)
			case <-stopCh:
				return
			}
		}
	}()
	stop := func() {
		once.Do(func() {
			close(stopCh)
			<-doneCh
			_ = os.Remove(path)
		})
	}
	return stop, nil
}

// verifyPrivate checks that the status folder was stored owner-only. It is a
// variable so a test can simulate a filesystem that accepts chmod and ignores
// it, the way WSL's DrvFS does without the metadata option.
var verifyPrivate = fsx.VerifyPrivateMode

func ensurePrivateDir(store, dir string) error {
	created := make([]string, 0, 2)
	fail := func(err error) error {
		removeCreatedDirs(created)
		return err
	}
	for _, path := range []string{store, dir} {
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			if err := os.MkdirAll(path, 0o700); err != nil {
				return fail(fmt.Errorf("run status: could not create %s: %w", path, err))
			}
			created = append(created, path)
			info, err = os.Lstat(path)
		}
		if err != nil {
			return fail(fmt.Errorf("run status: could not read %s: %w", path, err))
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fail(fmt.Errorf("run status: refusing symlink %s", path))
		}
		if !info.IsDir() {
			return fail(fmt.Errorf("run status: %s is not a directory", path))
		}
	}
	// The status folder is private: if the filesystem ignored chmod (WSL DrvFS
	// without metadata), every status file inside it would be readable by others.
	if err := verifyPrivate(dir, 0o700); err != nil {
		return fail(err)
	}
	return nil
}

// removeCreatedDirs removes the empty directories this call created, newest
// first. It is best effort: the refusal is what the caller needs to see.
func removeCreatedDirs(dirs []string) {
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Remove(dirs[i])
	}
}
