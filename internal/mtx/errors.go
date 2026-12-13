package mtx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ErrNotFound reports a 404 from MediaMTX, either for a missing item or for a disabled server.
var ErrNotFound = errors.New("mtx: not found")

// ErrUnknownKind reports a connection kind that has no kick endpoint.
var ErrUnknownKind = errors.New("mtx: unknown connection kind")

// ErrBadFormat reports a playback format other than fmp4 or mp4.
var ErrBadFormat = errors.New("mtx: playback format must be fmp4 or mp4")

// ErrBadMethod reports a WHEP method other than POST, PATCH or DELETE.
var ErrBadMethod = errors.New("mtx: WHEP method must be POST, PATCH or DELETE")

// APIError is a non-2xx answer from MediaMTX other than 404.
type APIError struct {
	Status  int
	Message string
}

// Error describes the HTTP status and the message MediaMTX gave.
func (e APIError) Error() string {
	return fmt.Sprintf("mtx: HTTP %d: %s", e.Status, e.Message)
}

// statusError turns a non-2xx response into ErrNotFound or an APIError and closes its body.
func statusError(resp *http.Response) error {
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	return APIError{Status: resp.StatusCode, Message: errorMessage(resp.StatusCode, body)}
}

// errorMessage prefers the JSON error field, then the raw body text, then the status text.
func errorMessage(status int, body []byte) string {
	var envelope struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &envelope) == nil && envelope.Error != "" {
		return envelope.Error
	}
	if text := strings.TrimSpace(string(body)); text != "" {
		return text
	}
	return http.StatusText(status)
}
