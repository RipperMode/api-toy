package worker

import (
	"context"
	"log"
	"sync"
	"time"
)

type Job struct {
	ID      int64
	Payload string
}

type Queue struct {
	ch     chan Job
	events chan string
	wg     sync.WaitGroup
}

func NewQueue(buf int) *Queue {
	return &Queue{
		ch:     make(chan Job, buf),
		events: make(chan string, 100),
	}
}

func (q *Queue) Events() <-chan string {
	return q.events
}

func (q *Queue) StartPool(ctx context.Context, n int) {
	for i := 0; i < n; i++ {
		q.wg.Add(1)
		go func(id int) {
			defer q.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-q.ch:
					if !ok {
						return
					}
					log.Printf("[worker %d] start job=%d payload=%q", id, job.ID, job.Payload)
					time.Sleep(2 * time.Second)
					log.Printf("[worker %d] done  job=%d", id, job.ID)
				}
			}
		}(i + 1)
	}
}

func (q *Queue) Enqueue(job Job) bool {
	select {
	case q.ch <- job:
		return true
	default:
		return false // queue full
	}
}

func (q *Queue) Shutdown() {
	close(q.ch)
	q.wg.Wait()
}
