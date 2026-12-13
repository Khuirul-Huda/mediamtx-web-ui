package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// httpTimeout bounds one request to a provider.
const httpTimeout = 15 * time.Second

// maxErrorBodyBytes bounds how much of a provider's error answer is kept.
const maxErrorBodyBytes = 512

// httpCall is one JSON POST to a provider. secrets are removed from every error text.
type httpCall struct {
	client   *http.Client
	endpoint string
	body     any
	secrets  []string
}

// newHTTPClient returns the client that talks to a provider. It does not follow redirects.
func newHTTPClient() *http.Client {
	return &http.Client{Timeout: httpTimeout, CheckRedirect: refuseRedirect}
}

// refuseRedirect hands a redirect answer back to the caller, which treats it as a failure.
func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// postJSON sends call.body as JSON and classifies the answer. Network errors are retryable.
func postJSON(ctx context.Context, call httpCall) error {
	payload, err := json.Marshal(call.body)
	if err != nil {
		return fmt.Errorf("encoding message: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, call.endpoint, bytes.NewReader(payload))
	if err != nil {
		return &SendError{Text: redactText(err.Error(), call.secrets...)}
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := call.client.Do(req)
	if err != nil {
		return &SendError{Text: redactText(err.Error(), call.secrets...), Retryable: true}
	}
	defer func() { _ = resp.Body.Close() }()
	return answerError(resp, call.secrets)
}

// answerError returns nil for a 2xx answer, and a SendError describing any other.
func answerError(resp *http.Response, secrets []string) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	text := fmt.Sprintf("provider answered HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	return &SendError{
		Text:       redactText(text, secrets...),
		Retryable:  isRetryableStatus(resp.StatusCode),
		RetryAfter: retryAfterOf(resp.Header.Get("Retry-After")),
	}
}

// isRetryableStatus reports whether an HTTP status may succeed on another try: rate limits and server errors.
func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
}

// retryAfterOf reads a Retry-After header given in seconds. Any other value means no wait is asked for.
func retryAfterOf(value string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

// redactText replaces every secret in text with the mask.
func redactText(text string, secrets ...string) string {
	pairs := make([]string, 0, 2*len(secrets))
	for _, secret := range secrets {
		if secret != "" {
			pairs = append(pairs, secret, Mask)
		}
	}
	return strings.NewReplacer(pairs...).Replace(text)
}
