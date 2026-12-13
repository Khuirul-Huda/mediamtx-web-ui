package httpapi

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

func TestWriteMTXErrorMapsEachFailureToItsAnswer(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "missing item in MediaMTX is 404",
			err:        fmt.Errorf("getting path: %w", mtx.ErrNotFound),
			wantStatus: 404,
			wantBody:   `{"error":"not found in MediaMTX"}`,
		},
		{
			name:       "MediaMTX API error is 502 with its message",
			err:        fmt.Errorf("adding: %w", mtx.APIError{Status: 400, Message: "path already exists"}),
			wantStatus: 502,
			wantBody:   `{"error":"MediaMTX answered: path already exists"}`,
		},
		{
			name:       "deadline is 502 unreachable",
			err:        context.DeadlineExceeded,
			wantStatus: 502,
			wantBody:   `{"error":"MediaMTX is not reachable"}`,
		},
		{
			name:       "transport failure is 502 unreachable and the detail stays out of the body",
			err:        errBoom,
			wantStatus: 502,
			wantBody:   `{"error":"MediaMTX is not reachable"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			writeMTXError(rec, tt.err)

			assertAnswer(t, rec, tt.wantStatus, tt.wantBody)
		})
	}
}
