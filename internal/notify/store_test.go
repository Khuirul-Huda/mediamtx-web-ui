package notify

import (
	"bytes"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

func TestSettingsAreSealedInTheDatabaseAndLoadedAgain(t *testing.T) {
	box, err := secretbox.New(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "mtx-ui.db"), box)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	n, err := New(t.Context(), st, newFakeClock(), logger)
	if err != nil {
		t.Fatal(err)
	}
	doc := &DiscordDocument{Filter: enabledFilter(), WebhookURL: "https://discord.com/api/webhooks/1/hook-secret"}
	if err := n.Save(t.Context(), CardDiscord, doc); err != nil {
		t.Fatalf("Save: %v", err)
	}

	raw, err := st.Setting(t.Context(), settingKey(CardDiscord))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("hook-secret")) {
		t.Fatal("the database holds the webhook in clear text")
	}
	reloaded, err := New(t.Context(), st, newFakeClock(), logger)
	if err != nil {
		t.Fatalf("New over the same store: %v", err)
	}
	if !reloaded.current(CardDiscord).Wants(onlineEvent()) {
		t.Fatal("the reloaded settings do not send the chosen event")
	}
	if got := *reloaded.current(CardDiscord).Secrets()[0]; got != doc.WebhookURL {
		t.Fatalf("reloaded webhook = %q", got)
	}
}
