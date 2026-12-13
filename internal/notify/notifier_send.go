package notify

import "context"

// Run sends queued messages until ctx ends. Start it once, in its own goroutine.
func (n *Notifier) Run(ctx context.Context) {
	for {
		j, ok := n.queue.pop(ctx)
		if !ok {
			return
		}
		n.send(ctx, j)
	}
}

// send delivers one queued message with retries and records the outcome.
func (n *Notifier) send(ctx context.Context, j job) {
	err := deliver(ctx, j.doc.Sender(), j.msg, sleepFor)
	n.record(j.card, err)
	if err != nil {
		n.logger.Warn("notification not sent", "card", string(j.card), "error", err.Error())
	}
}

// record stores the outcome of a delivery: its error, or the time of success.
func (n *Notifier) record(card Card, err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if err != nil {
		n.status[card] = Status{LastError: err.Error(), LastSentAt: n.status[card].LastSentAt}
		return
	}
	n.status[card] = Status{LastSentAt: n.clock.Now()}
}

// Test sends the test message to card now, with the saved settings. It is neither debounced nor retried. It
// returns a ValidationError for settings that cannot be used, ErrTestTooSoon within testSpacing of the last
// test, or the provider's *SendError.
func (n *Notifier) Test(ctx context.Context, card Card) error {
	doc := n.current(card)
	if err := doc.Validate(); err != nil {
		return err
	}
	if err := n.reserveTest(card); err != nil {
		return err
	}
	err := doc.Sender().Send(ctx, testMessage(n.clock.Now()))
	n.record(card, err)
	return err
}

// reserveTest spends the test quota of card, or returns ErrTestTooSoon.
func (n *Notifier) reserveTest(card Card) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	now := n.clock.Now()
	last := n.lastTest[card]
	if !last.IsZero() && now.Sub(last) < testSpacing {
		return ErrTestTooSoon
	}
	n.lastTest[card] = now
	return nil
}
