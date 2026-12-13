package httpapi

import (
	"errors"
	"io"
	"net/http"
	"time"

	alerts "github.com/Khuirul-Huda/mediamtx-web-ui/internal/notify"
)

// notifyUpdateAction is the audit action of a change to a notification card.
const notifyUpdateAction = "notify.update"

// notificationCard is one card as GET /notifications answers it: its settings with secrets masked, and the
// outcome of its last delivery. LastSentAt is null until a message has gone out.
type notificationCard struct {
	Settings   alerts.Document `json:"settings"`
	LastError  string          `json:"lastError"`
	LastSentAt *time.Time      `json:"lastSentAt"`
}

// notificationsView is the body of GET /notifications.
type notificationsView struct {
	Dropped int64                            `json:"dropped"`
	Cards   map[alerts.Card]notificationCard `json:"cards"`
}

// handleNotifications answers GET /notifications with every card and the count of dropped messages.
func (s *Server) handleNotifications(w http.ResponseWriter, _ *http.Request) {
	n, ok := s.notifier(w)
	if !ok {
		return
	}
	view := notificationsView{Dropped: n.Dropped(), Cards: make(map[alerts.Card]notificationCard)}
	for _, card := range alerts.Cards() {
		item, err := notificationCardOf(n, card)
		if err != nil {
			writeInternal(w, err)
			return
		}
		view.Cards[card] = item
	}
	writeJSON(w, http.StatusOK, view)
}

// notificationCardOf returns the masked view of card.
func notificationCardOf(n *alerts.Notifier, card alerts.Card) (notificationCard, error) {
	settings, err := n.Masked(card)
	if err != nil {
		return notificationCard{}, err
	}
	status := n.Status(card)
	item := notificationCard{Settings: settings, LastError: status.LastError}
	if !status.LastSentAt.IsZero() {
		sent := status.LastSentAt
		item.LastSentAt = &sent
	}
	return item, nil
}

// handleNotificationPut answers PUT /notifications/{card}: it validates and stores the settings, then answers
// the masked card. A secret sent back as the mask keeps the stored value.
func (s *Server) handleNotificationPut(w http.ResponseWriter, r *http.Request) {
	n, ok := s.notifier(w)
	if !ok {
		return
	}
	card, ok := notifyCard(w, r)
	if !ok {
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBody))
	if err != nil {
		writeError(w, http.StatusBadRequest, "request body is too large or unreadable")
		return
	}
	doc, err := alerts.DecodeSettings(card, raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "body must be a JSON object of "+string(card)+" settings")
		return
	}
	if err := n.Save(r.Context(), card, doc); err != nil {
		writeNotifyError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: notifyUpdateAction, Target: string(card), Outcome: "ok"})
	item, err := notificationCardOf(n, card)
	if err != nil {
		writeInternal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// handleNotificationTest answers POST /notifications/{card}/test: it sends the test message now and answers 204,
// or 502 with the provider's error, or 429 when the card was tested less than ten seconds ago.
func (s *Server) handleNotificationTest(w http.ResponseWriter, r *http.Request) {
	n, ok := s.notifier(w)
	if !ok {
		return
	}
	card, ok := notifyCard(w, r)
	if !ok {
		return
	}
	err := n.Test(r.Context(), card)
	var invalid *alerts.ValidationError
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, alerts.ErrTestTooSoon):
		writeError(w, http.StatusTooManyRequests, err.Error())
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Message)
	default:
		writeError(w, http.StatusBadGateway, err.Error())
	}
}

// notifier returns the notifier, or answers 503 when the server was started without one.
func (s *Server) notifier(w http.ResponseWriter) (*alerts.Notifier, bool) {
	if s.cfg.Notifier == nil {
		writeError(w, http.StatusServiceUnavailable, "notifications are not set up on this server")
		return nil, false
	}
	return s.cfg.Notifier, true
}

// notifyCard reads the {card} path value, or answers 404 for a name that is not a card.
func notifyCard(w http.ResponseWriter, r *http.Request) (alerts.Card, bool) {
	card, ok := alerts.ParseCard(r.PathValue("card"))
	if !ok {
		writeError(w, http.StatusNotFound, "unknown notification card")
	}
	return card, ok
}

// writeNotifyError answers a refused save: 400 with the field message for invalid settings, 500 otherwise.
func writeNotifyError(w http.ResponseWriter, err error) {
	var invalid *alerts.ValidationError
	if errors.As(err, &invalid) {
		writeError(w, http.StatusBadRequest, invalid.Message)
		return
	}
	writeInternal(w, err)
}
