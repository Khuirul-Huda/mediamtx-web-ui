package notify

import (
	"context"
	"sync"
)

// queueCapacity bounds the messages waiting for the worker.
const queueCapacity = 256

// job is one message waiting to be sent to one card with the settings it was queued under.
type job struct {
	card Card
	doc  Document
	msg  Message
}

// queue is a bounded FIFO. When it is full a push drops the oldest job and counts the drop.
type queue struct {
	mu      sync.Mutex
	items   []job
	dropped int64
	ready   chan struct{}
}

// newQueue returns an empty queue.
func newQueue() *queue {
	return &queue{ready: make(chan struct{}, 1)}
}

// push queues j without blocking. It drops the oldest job when the queue is full.
func (q *queue) push(j job) {
	q.mu.Lock()
	if len(q.items) == queueCapacity {
		q.items = q.items[1:]
		q.dropped++
	}
	q.items = append(q.items, j)
	q.mu.Unlock()
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

// pop waits for the next job. It returns false when ctx ends first.
func (q *queue) pop(ctx context.Context) (job, bool) {
	for {
		if j, ok := q.take(); ok {
			return j, true
		}
		select {
		case <-ctx.Done():
			return job{}, false
		case <-q.ready:
		}
	}
}

// take removes the oldest job without waiting.
func (q *queue) take() (job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return job{}, false
	}
	j := q.items[0]
	q.items = q.items[1:]
	return j, true
}

// droppedCount returns how many jobs were dropped because the queue was full.
func (q *queue) droppedCount() int64 {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.dropped
}
