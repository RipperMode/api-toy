package worker

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestQueue_EnqueueProcessShutdown(t *testing.T) {
	q := NewQueue(64)

	var wg sync.WaitGroup
	var processed int64

	workers := 4
	wg.Add(workers)

	// Our own workers drain q.ch until it's closed by Shutdown.
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for range q.ch {
				atomic.AddInt64(&processed, 1)
			}
		}()
	}

	const N = 100
	var success int

	for i := 0; i < N; i++ {
		if q.Enqueue(Job{ID: int64(i), Payload: "x"}) {
			success++
		}
	}

	// Close channel and wait for all draining workers.
	q.Shutdown()
	wg.Wait()

	if success == 0 {
		t.Fatalf("expected at least one job to be enqueued successfully")
	}

	got := atomic.LoadInt64(&processed)
	if got != int64(success) {
		t.Fatalf("processed mismatch: enqueued %d successful jobs, processed %d", success, got)
	}
}
