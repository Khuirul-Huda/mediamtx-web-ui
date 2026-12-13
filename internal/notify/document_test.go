package notify

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNewDocumentDefaultsToSourceConnectedAndDisconnected(t *testing.T) {
	doc := newDocument(CardEmail)

	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"events":["online","offline"]`) {
		t.Fatalf("default events missing from %s", raw)
	}
	if !strings.Contains(string(raw), `"enabled":false`) {
		t.Fatalf("new card is not off: %s", raw)
	}
}

func TestKeepMaskedSecretsKeepsStoredValueWhenMaskIsEchoed(t *testing.T) {
	stored := &TelegramDocument{Token: "123:stored-secret", ChatID: "1"}
	incoming := &TelegramDocument{Token: Mask, ChatID: "2"}

	keepMaskedSecrets(incoming, stored)

	if incoming.Token != "123:stored-secret" {
		t.Fatalf("token = %q, want the stored one", incoming.Token)
	}
	if incoming.ChatID != "2" {
		t.Fatalf("chat id changed to %q", incoming.ChatID)
	}
}

func TestKeepMaskedSecretsTakesNewValueWhenOneIsTyped(t *testing.T) {
	stored := &TelegramDocument{Token: "123:old"}
	incoming := &TelegramDocument{Token: "456:new"}

	keepMaskedSecrets(incoming, stored)

	if incoming.Token != "456:new" {
		t.Fatalf("token = %q, want the typed one", incoming.Token)
	}
}

func TestMaskedCopyHidesEverySecretAndLeavesTheStoredOneAlone(t *testing.T) {
	doc := &DiscordDocument{WebhookURL: "https://discord.com/api/webhooks/1/secret-token"}

	masked, err := maskedCopy(CardDiscord, doc)

	if err != nil {
		t.Fatal(err)
	}
	if got := *masked.Secrets()[0]; got != Mask {
		t.Fatalf("masked webhook = %q", got)
	}
	if doc.WebhookURL != "https://discord.com/api/webhooks/1/secret-token" {
		t.Fatal("masking changed the stored document")
	}
}
