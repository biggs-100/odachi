package commandcode

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentFreshSessionsAreDistinct(t *testing.T) {
	var counter atomic.Int64
	cfg := acpConfig{Model: "m/x"}
	base := cfg.handler()
	runner := &fakeRunner{handler: func(server *fakeACP, method string, id json.RawMessage, params json.RawMessage) error {
		if method == methodSessionNew {
			n := counter.Add(1)
			return acpConfig{
				SessionID: fmt.Sprintf("sess-%d", n), Model: "m/x",
			}.handler()(server, method, id, params)
		}
		return base(server, method, id, params)
	}}
	adapter := New(runner, PolicyWorker)
	dir := t.TempDir()
	type started struct {
		worker *Worker
		err    error
	}
	results := make(chan started, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker, err := adapter.StartFresh(context.Background(), WorkerRequest{Dir: dir})
			results <- started{worker: worker, err: err}
		}()
	}
	wg.Wait()
	close(results)
	workers := make([]*Worker, 0, 2)
	for result := range results {
		if result.err != nil {
			t.Errorf("StartFresh: %v", result.err)
			continue
		}
		workers = append(workers, result.worker)
	}
	if len(workers) != 2 {
		t.Fatalf("started %d workers, want 2", len(workers))
	}
	if workers[0].Session().ID == workers[1].Session().ID {
		t.Fatalf("two fresh sessions share identity %q", workers[0].Session().ID)
	}
	for _, worker := range workers {
		_ = worker.Close()
	}
}
