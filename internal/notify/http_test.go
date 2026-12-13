package notify

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPostJSONRedactsASecretFromANetworkError(t *testing.T) {
	const secret = "123456:SECRETTOKEN"
	call := httpCall{client: newHTTPClient(), endpoint: "http://127.0.0.1:1/bot" + secret + "/sendMessage", body: map[string]string{}, secrets: []string{secret}}

	err := postJSON(context.Background(), call)

	var sendErr *SendError
	if !errors.As(err, &sendErr) || !sendErr.Retryable {
		t.Fatalf("err = %v, want a retryable SendError", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaks the token: %v", err)
	}
}

func TestPostJSONRedactsASecretEchoedByTheProvider(t *testing.T) {
	const secret = "webhook-secret-part"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no such hook "+secret, http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)

	err := postJSON(context.Background(), httpCall{client: newHTTPClient(), endpoint: server.URL, body: map[string]int{}, secrets: []string{secret}})

	if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), Mask) {
		t.Fatalf("err = %v, want the secret masked", err)
	}
}

func TestAnswerErrorClassifiesStatusCodes(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		header    string
		retryable bool
		after     time.Duration
	}{
		{"2xx is success", http.StatusNoContent, "", false, 0},
		{"400 is permanent", http.StatusBadRequest, "", false, 0},
		{"404 is permanent", http.StatusNotFound, "", false, 0},
		{"redirect is permanent", http.StatusFound, "", false, 0},
		{"429 is retried with Retry-After", http.StatusTooManyRequests, "7", true, 7 * time.Second},
		{"503 is retried", http.StatusServiceUnavailable, "", true, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tc.header != "" {
					w.Header().Set("Retry-After", tc.header)
				}
				w.WriteHeader(tc.status)
			}))
			t.Cleanup(server.Close)

			err := postJSON(context.Background(), httpCall{client: newHTTPClient(), endpoint: server.URL, body: map[string]int{}})

			if tc.status/100 == 2 {
				if err != nil {
					t.Fatalf("err = %v for a 2xx answer", err)
				}
				return
			}
			var sendErr *SendError
			if !errors.As(err, &sendErr) {
				t.Fatalf("err = %v, want a SendError", err)
			}
			if sendErr.Retryable != tc.retryable || sendErr.RetryAfter != tc.after {
				t.Fatalf("retryable=%v after=%v, want %v and %v", sendErr.Retryable, sendErr.RetryAfter, tc.retryable, tc.after)
			}
		})
	}
}
