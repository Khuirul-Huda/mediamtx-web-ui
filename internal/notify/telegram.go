package notify

import (
	"context"
	"net/http"
	"regexp"
)

// telegramAPIBase is the Telegram Bot API. Tests point a sender at a fake server instead.
const telegramAPIBase = "https://api.telegram.org"

// telegramTextLimit is the most characters one Telegram message may hold.
const telegramTextLimit = 4096

var (
	telegramTokenPattern = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)
	telegramChatPattern  = regexp.MustCompile(`^(-?[0-9]+|@[A-Za-z][A-Za-z0-9_]{4,})$`)
)

// TelegramDocument is the settings of the Telegram card.
type TelegramDocument struct {
	Filter
	Token  string `json:"token"`
	ChatID string `json:"chatId"`
}

// Validate checks the bot token and the chat id.
func (d *TelegramDocument) Validate() error {
	if err := d.Filter.validate(); err != nil {
		return err
	}
	if !telegramTokenPattern.MatchString(d.Token) {
		return invalid("telegram: the bot token must look like 123456:ABC-def, as @BotFather gives it")
	}
	if !telegramChatPattern.MatchString(d.ChatID) {
		return invalid("telegram: the chat id must be a number such as -1001234567890, or a @channel name")
	}
	return nil
}

// Secrets returns the bot token.
func (d *TelegramDocument) Secrets() []*string {
	return []*string{&d.Token}
}

// Sender returns the Telegram sender for these settings.
func (d *TelegramDocument) Sender() Sender {
	return &TelegramSender{BaseURL: telegramAPIBase, Token: d.Token, ChatID: d.ChatID, Client: newHTTPClient()}
}

// TelegramSender posts messages to one chat through the Bot API.
type TelegramSender struct {
	BaseURL string
	Token   string
	ChatID  string
	Client  *http.Client
}

// telegramRequest is the sendMessage body. No parse_mode is sent, so the text is shown as it is.
type telegramRequest struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

// Send posts msg to the chat. The token is removed from every error.
func (s *TelegramSender) Send(ctx context.Context, msg Message) error {
	return postJSON(ctx, httpCall{
		client:   s.Client,
		endpoint: s.BaseURL + "/bot" + s.Token + "/sendMessage",
		body:     telegramRequest{ChatID: s.ChatID, Text: truncateRunes(plainText(msg), telegramTextLimit)},
		secrets:  []string{s.Token},
	})
}
