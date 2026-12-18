package cli

import (
	"io"
	"sync/atomic"
	"time"
)

// progressTarget gives check --run a writer for its progress lines. A terminal
// takes them directly; a pipe may have nobody draining it yet, so each write is
// bounded and a writer that blocks once is muted instead of holding the run.
func progressTarget(w io.Writer) io.Writer {
	if w == nil {
		return nil
	}
	if StreamTarget(w) != nil {
		return w
	}
	return &bestEffortWriter{w: w}
}

type bestEffortWriter struct {
	w    io.Writer
	dead atomic.Bool
}

func (b *bestEffortWriter) Write(p []byte) (int, error) {
	if b.dead.Load() {
		return len(p), nil
	}
	done := make(chan struct{})
	go func() {
		_, _ = b.w.Write(p)
		close(done)
	}()
	select {
	case <-done:
		return len(p), nil
	case <-time.After(100 * time.Millisecond):
		b.dead.Store(true)
		return len(p), nil
	}
}
