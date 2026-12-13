package notify

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// discordContentLimit is the most characters one Discord message may hold.
const discordContentLimit = 2000

// maxWebhookURLLength bounds a webhook address that is stored.
const maxWebhookURLLength = 512

// discordWebhookPath starts the path of every Discord webhook.
const discordWebhookPath = "/api/webhooks/"

// discordHosts are the hosts that Discord webhooks may use.
var discordHosts = []string{"discord.com", "discordapp.com"}

// DiscordDocument is the settings of the Discord card.
type DiscordDocument struct {
	Filter
	WebhookURL string `json:"webhookUrl"`
}

// Validate checks the webhook address.
func (d *DiscordDocument) Validate() error {
	if err := d.Filter.validate(); err != nil {
		return err
	}
	return checkWebhookURL(d.WebhookURL)
}

// Secrets returns the webhook address, which carries the webhook's token.
func (d *DiscordDocument) Secrets() []*string {
	return []*string{&d.WebhookURL}
}

// Sender returns the Discord sender for these settings.
func (d *DiscordDocument) Sender() Sender {
	return &DiscordSender{Endpoint: d.WebhookURL, Client: newHTTPClient()}
}

// checkWebhookURL accepts only an https webhook address on discord.com or discordapp.com, with no user
// information and no port.
func checkWebhookURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > maxWebhookURLLength || hasControl(raw) {
		return invalid("discord: the webhook address is not valid")
	}
	if !isDiscordWebhook(u) {
		return invalid("discord: the webhook must be an https://discord.com/api/webhooks/... address")
	}
	return nil
}

// isDiscordWebhook reports whether u has the form of a Discord webhook address.
func isDiscordWebhook(u *url.URL) bool {
	return u.Scheme == "https" && u.User == nil && u.Port() == "" &&
		slices.Contains(discordHosts, strings.ToLower(u.Hostname())) &&
		strings.HasPrefix(u.Path, discordWebhookPath) && len(u.Path) > len(discordWebhookPath)
}

// DiscordSender posts messages to one webhook.
type DiscordSender struct {
	Endpoint string
	Client   *http.Client
}

// discordRequest is the webhook body. Mentions are switched off so that a message cannot ping anyone.
type discordRequest struct {
	Content         string          `json:"content"`
	AllowedMentions discordMentions `json:"allowed_mentions"`
}

// discordMentions lists the mention kinds that Discord may parse. An empty list parses none.
type discordMentions struct {
	Parse []string `json:"parse"`
}

// Send posts msg to the webhook. The webhook address is removed from every error.
func (s *DiscordSender) Send(ctx context.Context, msg Message) error {
	return postJSON(ctx, httpCall{
		client:   s.Client,
		endpoint: s.Endpoint,
		body: discordRequest{
			Content:         truncateRunes(plainText(msg), discordContentLimit),
			AllowedMentions: discordMentions{Parse: []string{}},
		},
		secrets: []string{s.Endpoint},
	})
}
