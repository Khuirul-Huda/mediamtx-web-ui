package notify

import (
	"context"
	"fmt"
	"testing"
)

func TestPushDropsTheOldestJobWhenFullAndCountsDrops(t *testing.T) {
	q := newQueue()
	total := queueCapacity + 44

	for i := range total {
		q.push(job{card: CardEmail, msg: Message{Subject: fmt.Sprint(i)}})
	}
	first, ok := q.pop(context.Background())

	if !ok {
		t.Fatal("pop found no job")
	}
	if first.msg.Subject != "44" {
		t.Fatalf("first job = %q, want 44 (the oldest after 44 drops)", first.msg.Subject)
	}
	if got := q.droppedCount(); got != 44 {
		t.Fatalf("dropped = %d, want 44", got)
	}
}

func TestPopReturnsFalseWhenTheContextEnds(t *testing.T) {
	q := newQueue()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, ok := q.pop(ctx)

	if ok {
		t.Fatal("pop returned a job from an empty queue")
	}
}
