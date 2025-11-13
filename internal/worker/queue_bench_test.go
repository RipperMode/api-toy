package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func startCountingPool(ctx context.Context, q *Queue, workers int, processed *int64) {
	for i := 0; i < workers; i++ {
		q.wg.Add(1)
		go func() {
			defer q.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-q.ch:
					if !ok {
						return
					}
					if j.ID == -1 {
						panic("unreachable")
					}
					atomic.AddInt64(processed, 1)
				}
			}
		}()
	}
}

func benchQueue(b *testing.B, workers, buf int) {
	b.ReportAllocs()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	q := NewQueue(buf)
	var processed int64
	startCountingPool(ctx, q, workers, &processed)

	// warm-up
	for i := 0; i < 10_000; i++ {
		_ = q.Enqueue(Job{ID: int64(i)})
	}
	time.Sleep(50 * time.Millisecond)

	// measure enqueues (throughput proxy)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = q.Enqueue(Job{ID: int64(i)})
	}
	b.StopTimer()

	// drain
	deadline := time.Now().Add(2 * time.Second)
	for atomic.LoadInt64(&processed) < int64(b.N) && time.Now().Before(deadline) {
		time.Sleep(1 * time.Millisecond)
	}

	close(q.ch)
	q.wg.Wait()
}

func BenchmarkQueueWorkers1(b *testing.B)         { benchQueue(b, 1, 32768) }
func BenchmarkQueueWorkers2(b *testing.B)         { benchQueue(b, 2, 32768) }
func BenchmarkQueueWorkers4(b *testing.B)         { benchQueue(b, 4, 32768) }
func BenchmarkQueueWorkers8(b *testing.B)         { benchQueue(b, 8, 32768) }
func BenchmarkQueueSmallBufWorkers4(b *testing.B) { benchQueue(b, 4, 64) }
