package notify

import (
	"encoding/json"
	"fmt"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// Mask replaces a secret in every answer. A saved secret echoed back as Mask is kept as it was.
const Mask = "********"

// Document is one card's settings. Each card has its own type; every one embeds Filter.
type Document interface {
	// Wants reports whether the card sends ev.
	Wants(ev monitor.Event) bool
	// Validate refuses settings that cannot be used. It checks every field, whether the card is on or not.
	Validate() error
	// Secrets returns the secret fields, in a fixed order for each card type.
	Secrets() []*string
	// Sender returns the sender that delivers messages for these settings.
	Sender() Sender
}

// ValidationError is a settings field that cannot be used. Its message is shown to the user.
type ValidationError struct {
	Message string
}

// Error returns the message.
func (e *ValidationError) Error() string { return e.Message }

// invalid returns a ValidationError with a formatted message.
func invalid(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// newDocument returns the default settings of card: off, sending the default events.
func newDocument(card Card) Document {
	switch card {
	case CardEmail:
		return &EmailDocument{Filter: defaultFilter()}
	case CardTelegram:
		return &TelegramDocument{Filter: defaultFilter()}
	case CardDiscord:
		return &DiscordDocument{Filter: defaultFilter()}
	default:
		return nil
	}
}

// DecodeSettings reads the JSON settings of card over its defaults.
func DecodeSettings(card Card, raw []byte) (Document, error) {
	doc := newDocument(card)
	if doc == nil {
		return nil, fmt.Errorf("unknown card %q", card)
	}
	if err := json.Unmarshal(raw, doc); err != nil {
		return nil, fmt.Errorf("decoding %s settings: %w", card, err)
	}
	return doc, nil
}

// keepMaskedSecrets puts the stored secret back into every incoming secret field that holds the mask.
func keepMaskedSecrets(incoming, stored Document) {
	kept := stored.Secrets()
	for i, field := range incoming.Secrets() {
		if *field == Mask && i < len(kept) {
			*field = *kept[i]
		}
	}
}

// maskedCopy returns a copy of doc with every non-empty secret replaced by the mask.
func maskedCopy(card Card, doc Document) (Document, error) {
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("encoding %s settings: %w", card, err)
	}
	masked, err := DecodeSettings(card, raw)
	if err != nil {
		return nil, err
	}
	for _, field := range masked.Secrets() {
		if *field != "" {
			*field = Mask
		}
	}
	return masked, nil
}
