package notify

import (
	"context"
	"errors"
	"testing"
	"time"
)

// recordingWait records each requested delay and returns the scripted error.
type recordingWait struct {
	delays []time.Duration
	err    error
}

func (w *recordingWait) wait(_ context.Context, d time.Duration) error {
	w.delays = append(w.delays, d)
	return w.err
}

func retryable(after time.Duration) error {
	return &SendError{Text: "try again", Retryable: true, RetryAfter: after}
}

func TestDeliverRetriesRetryableErrorsWithTheBackoffSchedule(t *testing.T) {
	sender := newFakeSender(retryable(0), retryable(0), nil)
	w := &recordingWait{}

	err := deliver(context.Background(), sender, Message{Subject: "s"}, w.wait)

	if err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if len(sent(sender)) != 3 {
		t.Fatalf("sends = %d, want 3", len(sent(sender)))
	}
	want := []time.Duration{2 * time.Second, 10 * time.Second}
	if !equalDelays(w.delays, want) {
		t.Fatalf("waits = %v, want %v", w.delays, want)
	}
}

func TestDeliverGivesUpAfterThreeRetries(t *testing.T) {
	sender := newFakeSender(retryable(0), retryable(0), retryable(0), retryable(0), nil)
	w := &recordingWait{}

	err := deliver(context.Background(), sender, Message{}, w.wait)

	if err == nil {
		t.Fatal("deliver succeeded after the retries ran out")
	}
	if len(sent(sender)) != 4 {
		t.Fatalf("sends = %d, want 4 (one send and three retries)", len(sent(sender)))
	}
	want := []time.Duration{2 * time.Second, 10 * time.Second, 30 * time.Second}
	if !equalDelays(w.delays, want) {
		t.Fatalf("waits = %v, want %v", w.delays, want)
	}
}

func TestDeliverDoesNotRetryErrorsThatWouldRepeat(t *testing.T) {
	sender := newFakeSender(&SendError{Text: "bad request", Retryable: false}, nil)
	w := &recordingWait{}

	err := deliver(context.Background(), sender, Message{}, w.wait)

	if err == nil {
		t.Fatal("deliver hid a permanent error")
	}
	if len(sent(sender)) != 1 || len(w.delays) != 0 {
		t.Fatalf("sends=%d waits=%v, want one send and no wait", len(sent(sender)), w.delays)
	}
}

func TestDeliverHonoursRetryAfterUpToOneMinute(t *testing.T) {
	cases := []struct {
		name  string
		after time.Duration
		want  time.Duration
	}{
		{"short Retry-After is used", 5 * time.Second, 5 * time.Second},
		{"long Retry-After is capped at a minute", 300 * time.Second, time.Minute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sender := newFakeSender(retryable(tc.after), nil)
			w := &recordingWait{}

			if err := deliver(context.Background(), sender, Message{}, w.wait); err != nil {
				t.Fatalf("deliver: %v", err)
			}

			if !equalDelays(w.delays, []time.Duration{tc.want}) {
				t.Fatalf("waits = %v, want [%v]", w.delays, tc.want)
			}
		})
	}
}

func TestDeliverStopsWhenWaitingIsCancelled(t *testing.T) {
	sender := newFakeSender(retryable(0), nil)
	w := &recordingWait{err: context.Canceled}

	err := deliver(context.Background(), sender, Message{}, w.wait)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if len(sent(sender)) != 1 {
		t.Fatalf("sends = %d, want 1", len(sent(sender)))
	}
}

// sent drains the messages a fake sender recorded.
func sent(f *fakeSender) []Message {
	var out []Message
	for {
		select {
		case msg := <-f.sent:
			out = append(out, msg)
		default:
			return out
		}
	}
}

func equalDelays(got, want []time.Duration) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
