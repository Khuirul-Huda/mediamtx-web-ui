package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// testSpacing is the least time between two Send test presses of one card.
const testSpacing = 10 * time.Second

// ErrTestTooSoon reports a Send test press that came before testSpacing had passed.
var ErrTestTooSoon = errors.New("a test message was sent less than ten seconds ago")

// Clock returns the current time; tests pass a fake.
type Clock interface{ Now() time.Time }

// Store keeps each card's settings sealed. It is the part of store.Store the notifier uses.
type Store interface {
	SecretSetting(ctx context.Context, key string) ([]byte, error)
	PutSecretSetting(ctx context.Context, key string, value []byte) error
}

// Status is what the notifications page shows about a card's last delivery.
type Status struct {
	LastError  string
	LastSentAt time.Time
}

// Notifier queues matching monitoring events and sends them to the enabled cards. It implements
// monitor.EventSink. Its zero value is not usable; build it with New.
type Notifier struct {
	store  Store
	clock  Clock
	logger *slog.Logger
	queue  *queue
	// saveMu serialises saves so that the stored settings and the ones in memory never diverge.
	saveMu sync.Mutex
	// mu guards the fields below.
	mu       sync.Mutex
	docs     map[Card]Document
	status   map[Card]Status
	lastTest map[Card]time.Time
	debounce *debouncer
}

// New loads the settings of every card from st. It fails when a stored card cannot be read.
func New(ctx context.Context, st Store, clock Clock, logger *slog.Logger) (*Notifier, error) {
	n := &Notifier{
		store: st, clock: clock, logger: logger, queue: newQueue(),
		docs: make(map[Card]Document), status: make(map[Card]Status), lastTest: make(map[Card]time.Time),
		debounce: newDebouncer(),
	}
	for _, card := range Cards() {
		doc, err := loadDocument(ctx, st, card)
		if err != nil {
			return nil, err
		}
		n.docs[card] = doc
	}
	return n, nil
}

// loadDocument returns the stored settings of card, or the defaults when none are stored.
func loadDocument(ctx context.Context, st Store, card Card) (Document, error) {
	raw, err := st.SecretSetting(ctx, settingKey(card))
	if errors.Is(err, store.ErrNotFound) {
		return newDocument(card), nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s settings: %w", card, err)
	}
	return DecodeSettings(card, raw)
}

// HandleMonitorEvent queues the messages that ev calls for. It never waits for a sender.
func (n *Notifier) HandleMonitorEvent(_ context.Context, ev monitor.Event) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, card := range Cards() {
		n.queueFor(card, ev)
	}
}

// queueFor queues ev for card when the card wants it and the debounce lets it through. The caller holds mu.
func (n *Notifier) queueFor(card Card, ev monitor.Event) {
	doc := n.docs[card]
	if !doc.Wants(ev) {
		return
	}
	suppressed, send := n.debounce.admit(debounceKey{card: card, path: ev.Path, kind: ev.Kind}, ev.At)
	if !send {
		return
	}
	n.queue.push(job{card: card, doc: doc, msg: describe(ev, suppressed)})
}

// Dropped returns how many messages were dropped because the queue was full.
func (n *Notifier) Dropped() int64 {
	return n.queue.droppedCount()
}

// Status returns what is known about the last delivery to card.
func (n *Notifier) Status(card Card) Status {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.status[card]
}

// current returns the settings of card in use.
func (n *Notifier) current(card Card) Document {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.docs[card]
}

// Masked returns the settings of card with every secret hidden.
func (n *Notifier) Masked(card Card) (Document, error) {
	return maskedCopy(card, n.current(card))
}

// Save stores incoming as the settings of card. A masked secret keeps the stored value. Settings that do not
// validate change nothing and return a ValidationError.
func (n *Notifier) Save(ctx context.Context, card Card, incoming Document) error {
	n.saveMu.Lock()
	defer n.saveMu.Unlock()
	keepMaskedSecrets(incoming, n.current(card))
	if err := incoming.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(incoming)
	if err != nil {
		return fmt.Errorf("encoding %s settings: %w", card, err)
	}
	if err := n.store.PutSecretSetting(ctx, settingKey(card), raw); err != nil {
		return fmt.Errorf("storing %s settings: %w", card, err)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.docs[card] = incoming
	return nil
}
