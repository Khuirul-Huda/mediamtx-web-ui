package notify

import (
	"context"
	"errors"
	"time"
)

// maxRetryAfter caps how long a provider's Retry-After may hold a message back.
const maxRetryAfter = time.Minute

// retryBackoff is the wait before each retry. A message gets one send and then one retry per entry.
var retryBackoff = []time.Duration{2 * time.Second, 10 * time.Second, 30 * time.Second}

// SendError is a failed delivery. Its text is safe to show and to log. Retryable says whether another try may
// succeed. RetryAfter is the wait the provider asked for, or zero.
type SendError struct {
	Text       string
	Retryable  bool
	RetryAfter time.Duration
}

// Error returns the text of the failure.
func (e *SendError) Error() string { return e.Text }

// Sender delivers one message to one destination.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// waitFunc waits for d or until ctx ends. Tests replace it so that no test sleeps.
type waitFunc func(ctx context.Context, d time.Duration) error

// sleepFor is the production waitFunc.
func sleepFor(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// deliver sends msg, retrying retryable failures on the backoff schedule.
func deliver(ctx context.Context, sender Sender, msg Message, wait waitFunc) error {
	for retry := 0; ; retry++ {
		err := sender.Send(ctx, msg)
		if err == nil {
			return nil
		}
		delay, again := retryDelay(err, retry)
		if !again {
			return err
		}
		if waitErr := wait(ctx, delay); waitErr != nil {
			return waitErr
		}
	}
}

// retryDelay says whether the failed try number retry may be followed by another, and after how long.
func retryDelay(err error, retry int) (time.Duration, bool) {
	var sendErr *SendError
	if !errors.As(err, &sendErr) || !sendErr.Retryable || retry >= len(retryBackoff) {
		return 0, false
	}
	if sendErr.RetryAfter > 0 {
		return min(sendErr.RetryAfter, maxRetryAfter), true
	}
	return retryBackoff[retry], true
}
