package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// telegramBody is a complete Telegram card with the given token.
func telegramBody(token string) map[string]any {
	return map[string]any{"enabled": true, "events": []string{"online"}, "paths": []string{}, "token": token, "chatId": "-10042"}
}

// emailBody is an email card that sends plain SMTP to the loopback port.
func emailBody(port int) map[string]any {
	return map[string]any{"enabled": true, "events": []string{"online"}, "paths": []string{},
		"host": "127.0.0.1", "port": port, "security": "none", "username": "", "password": "",
		"from": "alerts@example.com", "to": []string{"ops@example.com"}}
}

func TestNotificationsGetListsEveryCardWithSecretsMasked(t *testing.T) {
	env, _ := newNotifierTestEnv(t)
	adminSession(env)
	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/telegram", telegramBody("123:SECRET-TOKEN"))))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d: %s", rec.Code, rec.Body)
	}

	rec = env.serve(withSessionCookie(getRequest("/api/v1/notifications")))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "SECRET-TOKEN") {
		t.Fatalf("GET leaks the bot token: %s", body)
	}
	for _, want := range []string{`"email"`, `"telegram"`, `"discord"`, `"token":"********"`, `"dropped":0`} {
		if !strings.Contains(body, want) {
			t.Fatalf("GET is missing %s: %s", want, body)
		}
	}
}

func TestNotificationsPutKeepsAMaskedSecretAndAudits(t *testing.T) {
	env, secrets := newNotifierTestEnv(t)
	adminSession(env)
	first := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/telegram", telegramBody("123:REAL"))))
	if first.Code != http.StatusOK {
		t.Fatalf("first PUT status = %d: %s", first.Code, first.Body)
	}

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/telegram", telegramBody("********"))))

	if rec.Code != http.StatusOK {
		t.Fatalf("second PUT status = %d: %s", rec.Code, rec.Body)
	}
	if got := secrets.storedSettings(t, "telegram")["token"]; got != "123:REAL" {
		t.Fatalf("stored token = %v, want the earlier one", got)
	}
	audits := env.store.auditEntries()
	last := audits[len(audits)-1]
	if last.Action != notifyUpdateAction || last.Target != "telegram" || last.Outcome != "ok" {
		t.Fatalf("audit = %+v", last)
	}
}

func TestNotificationsPutRefusesInvalidSettingsWithTheReason(t *testing.T) {
	env, secrets := newNotifierTestEnv(t)
	adminSession(env)

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/telegram", telegramBody("not-a-token"))))

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "bot token") {
		t.Fatalf("status = %d body = %s, want 400 with the field message", rec.Code, rec.Body)
	}
	if len(secrets.values) != 0 {
		t.Fatal("an invalid save stored something")
	}
}

func TestNotificationsPutRejectsUnknownCardAndBodyThatIsNotAnObject(t *testing.T) {
	env, _ := newNotifierTestEnv(t)
	adminSession(env)

	unknown := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/sms", telegramBody("1:a"))))
	notObject := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/email", []string{"x"})))

	if unknown.Code != http.StatusNotFound {
		t.Fatalf("unknown card status = %d", unknown.Code)
	}
	if notObject.Code != http.StatusBadRequest {
		t.Fatalf("non-object body status = %d", notObject.Code)
	}
}

func TestNotificationsTestSendAnswers204AndThenRateLimits(t *testing.T) {
	env, _ := newNotifierTestEnv(t)
	adminSession(env)
	port := startLoopbackSMTP(t)
	if rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/email", emailBody(port)))); rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d: %s", rec.Code, rec.Body)
	}

	first := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/notifications/email/test", nil)))
	second := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/notifications/email/test", nil)))

	if first.Code != http.StatusNoContent {
		t.Fatalf("test status = %d: %s", first.Code, first.Body)
	}
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second test status = %d, want 429", second.Code)
	}
}

func TestNotificationsTestSendAnswers502WithTheProviderError(t *testing.T) {
	env, _ := newNotifierTestEnv(t)
	adminSession(env)
	port := closedLoopbackPort(t)
	if rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPut, "/api/v1/notifications/email", emailBody(port)))); rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d: %s", rec.Code, rec.Body)
	}

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/notifications/email/test", nil)))

	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "connecting") {
		t.Fatalf("status = %d body = %s, want 502 with the connection error", rec.Code, rec.Body)
	}
}

func TestNotificationsTestSendRefusesIncompleteSettingsWith400(t *testing.T) {
	env, _ := newNotifierTestEnv(t)
	adminSession(env)

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/notifications/discord/test", nil)))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for a card with no webhook", rec.Code)
	}
}

func TestNotificationsAnswer503WithoutANotifier(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)

	rec := env.serve(withSessionCookie(getRequest("/api/v1/notifications")))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestNotificationsAreForAdminsOnly(t *testing.T) {
	env, _ := newNotifierTestEnv(t)
	signedInAs(env, auth.Principal{UserID: 2, Name: "ops", Role: store.RoleOperator}, freshSession(testEpoch))

	rec := env.serve(withSessionCookie(getRequest("/api/v1/notifications")))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 for an operator", rec.Code)
	}
}
