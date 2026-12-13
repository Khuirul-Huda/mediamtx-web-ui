package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// newTestNotifier builds a notifier over an in-memory store and a fake clock.
func newTestNotifier(t *testing.T, clock *fakeClock) (*Notifier, *memStore) {
	t.Helper()
	st := newMemStore()
	n, err := New(t.Context(), st, clock, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return n, st
}

// onlineEvent is a source-connected event on cam at the fake epoch.
func onlineEvent() monitor.Event {
	return monitor.Event{Path: "cam", Kind: monitor.KindOnline, At: testEpoch, Details: map[string]string{"sourceType": "rtspSession"}}
}

func enabledFilter() Filter {
	return Filter{Enabled: true, Events: []string{string(monitor.KindOnline)}}
}

func TestHandleMonitorEventReturnsAtOnceWhileASenderIsStuck(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	stuck := newFakeSender()
	stuck.gate = make(chan struct{})
	t.Cleanup(func() { close(stuck.gate) })
	if err := n.Save(t.Context(), CardEmail, enabledDoc(stuck)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	done := make(chan struct{})

	go func() {
		n.HandleMonitorEvent(t.Context(), onlineEvent())
		n.HandleMonitorEvent(t.Context(), onlineEvent())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("HandleMonitorEvent waited for a stuck sender")
	}
}

func TestRunDeliversAMatchingEventToEnabledCardsOnly(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	on := newFakeSender()
	off := newFakeSender()
	if err := n.Save(t.Context(), CardEmail, enabledDoc(on)); err != nil {
		t.Fatal(err)
	}
	if err := n.Save(t.Context(), CardDiscord, &fakeDoc{sender: off}); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	go n.Run(ctx)

	n.HandleMonitorEvent(ctx, onlineEvent())

	select {
	case msg := <-on.sent:
		if msg.Subject != "[mtx-ui] cam: source connected (rtspSession)" {
			t.Fatalf("subject = %q", msg.Subject)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("enabled card sent nothing")
	}
	if len(off.sent) != 0 {
		t.Fatal("disabled card sent a message")
	}
}

func TestRunRecordsLastErrorAndLastSentAt(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	sender := newFakeSender(&SendError{Text: "provider said no"}, nil)
	if err := n.Save(t.Context(), CardEmail, enabledDoc(sender)); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	go n.Run(ctx)

	n.HandleMonitorEvent(ctx, onlineEvent())
	<-sender.sent
	waitForStatus(t, n, CardEmail, func(s Status) bool { return s.LastError == "provider said no" })
	n.HandleMonitorEvent(ctx, monitor.Event{Path: "garage", Kind: monitor.KindOnline, At: testEpoch})
	<-sender.sent
	waitForStatus(t, n, CardEmail, func(s Status) bool { return s.LastError == "" && !s.LastSentAt.IsZero() })
}

// waitForStatus polls the status until ok holds. The worker updates it just after Send returns.
func waitForStatus(t *testing.T, n *Notifier, card Card, ok func(Status) bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if ok(n.Status(card)) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("status of %s never changed: %+v", card, n.Status(card))
}

func TestSaveKeepsTheStoredSecretWhenTheMaskIsEchoed(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	first := &TelegramDocument{Filter: enabledFilter(), Token: "123:first-secret", ChatID: "42"}
	if err := n.Save(t.Context(), CardTelegram, first); err != nil {
		t.Fatalf("first Save: %v", err)
	}
	echoed := &TelegramDocument{Filter: enabledFilter(), Token: Mask, ChatID: "43"}

	if err := n.Save(t.Context(), CardTelegram, echoed); err != nil {
		t.Fatalf("second Save: %v", err)
	}

	got := n.current(CardTelegram).(*TelegramDocument)
	if got.Token != "123:first-secret" || got.ChatID != "43" {
		t.Fatalf("stored = %+v", got)
	}
}

func TestSaveRefusesInvalidSettingsAndKeepsTheOldOnes(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	if err := n.Save(t.Context(), CardTelegram, &TelegramDocument{Filter: enabledFilter(), Token: "1:ok", ChatID: "1"}); err != nil {
		t.Fatal(err)
	}

	err := n.Save(t.Context(), CardTelegram, &TelegramDocument{Filter: enabledFilter(), Token: "not a token", ChatID: "1"})

	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want a ValidationError", err)
	}
	if got := n.current(CardTelegram).(*TelegramDocument); got.Token != "1:ok" {
		t.Fatalf("token changed to %q after a refused save", got.Token)
	}
}

func TestNewRefusesStoredSettingsThatDoNotDecode(t *testing.T) {
	st := newMemStore()
	if err := st.PutSecretSetting(t.Context(), settingKey(CardEmail), []byte("{not json")); err != nil {
		t.Fatal(err)
	}

	_, err := New(t.Context(), st, newFakeClock(), slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err == nil {
		t.Fatal("New accepted settings it cannot read")
	}
}

func TestTestSendIsLimitedToOneEveryTenSeconds(t *testing.T) {
	clock := newFakeClock()
	n, _ := newTestNotifier(t, clock)
	if err := n.Save(t.Context(), CardEmail, enabledDoc(newFakeSender(nil, nil, nil))); err != nil {
		t.Fatal(err)
	}

	if err := n.Test(t.Context(), CardEmail); err != nil {
		t.Fatalf("first test: %v", err)
	}
	if err := n.Test(t.Context(), CardEmail); !errors.Is(err, ErrTestTooSoon) {
		t.Fatalf("second test err = %v, want ErrTestTooSoon", err)
	}
	clock.advance(testSpacing)

	if err := n.Test(t.Context(), CardEmail); err != nil {
		t.Fatalf("test after the spacing: %v", err)
	}
}

func TestTestSendReturnsTheProviderErrorAndRecordsIt(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	sender := newFakeSender(&SendError{Text: "chat not found"})
	if err := n.Save(t.Context(), CardEmail, enabledDoc(sender)); err != nil {
		t.Fatal(err)
	}

	err := n.Test(t.Context(), CardEmail)

	var sendErr *SendError
	if !errors.As(err, &sendErr) || sendErr.Text != "chat not found" {
		t.Fatalf("err = %v, want the provider's error", err)
	}
	if got := n.Status(CardEmail).LastError; got != "chat not found" {
		t.Fatalf("lastError = %q", got)
	}
}

func TestTestSendRefusesIncompleteSettingsWithoutSpendingTheQuota(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	invalid := &fakeDoc{Filter: enabledFilter(), validation: &ValidationError{Message: "host is required"}}
	if err := n.Save(t.Context(), CardEmail, invalid); err == nil {
		t.Fatal("Save accepted settings that fail validation")
	}
	n.docs[CardEmail] = invalid

	err := n.Test(t.Context(), CardEmail)

	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("err = %v, want a ValidationError", err)
	}
	if n.lastTest[CardEmail] != (time.Time{}) {
		t.Fatal("a refused test spent the quota")
	}
}

func TestDroppedCountIsReadFromTheQueue(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	if err := n.Save(t.Context(), CardEmail, enabledDoc(newFakeSender())); err != nil {
		t.Fatal(err)
	}
	for i := range queueCapacity + 3 {
		n.HandleMonitorEvent(t.Context(), monitor.Event{Path: fmt.Sprint("p", i), Kind: monitor.KindOnline, At: testEpoch})
	}

	if got := n.Dropped(); got != 3 {
		t.Fatalf("Dropped = %d, want 3", got)
	}
}

func TestMaskedReturnsTheSettingsWithSecretsHidden(t *testing.T) {
	n, _ := newTestNotifier(t, newFakeClock())
	if err := n.Save(t.Context(), CardTelegram, &TelegramDocument{Filter: enabledFilter(), Token: "1:abc", ChatID: "9"}); err != nil {
		t.Fatal(err)
	}

	masked, err := n.Masked(CardTelegram)

	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(masked)
	if strings.Contains(string(raw), "1:abc") || !strings.Contains(string(raw), Mask) {
		t.Fatalf("masked view = %s", raw)
	}
}
